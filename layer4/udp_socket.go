package layer4

import (
	"magi/errs"
)

// UDPSocket represents a UDP socket for connectionless datagram communication
type UDPSocket struct {
	localIP   string
	localPort uint16
	isBound   bool
	closed    bool

	// Datagram queue - each entry preserves message boundaries
	queue       []UDPSegment
	maxQueueLen int

	// Source info of last received datagram (for ReceiveFrom)
	lastSrcIP   string
	lastSrcPort uint16
}

func NewUDPSocket() *UDPSocket {
	return &UDPSocket{
		localIP:     "",
		localPort:   0,
		isBound:     false,
		closed:      false,
		queue:       make([]UDPSegment, 0),
		maxQueueLen: 64, // prevent memory exhaustion
	}
}

// Bind binds the socket to a local IP and port
func (s *UDPSocket) Bind(ip string, port uint16) error {
	if s.closed {
		return errs.ErrSocketClosed
	}
	if s.isBound {
		return errs.ErrSocketNotBound
	}

	s.localIP = ip
	s.localPort = port
	s.isBound = true
	return nil
}

// SendTo sends a datagram to the specified destination
func (s *UDPSocket) SendTo(data []uint8, destIP string, destPort uint16) ([]uint8, error) {
	if s.closed {
		return nil, errs.ErrSocketClosed
	}
	if !s.isBound {
		return nil, errs.ErrSocketNotBound
	}

	segment := &UDPSegment{
		SrcPort:  s.localPort,
		DestPort: destPort,
		Payload:  data,
	}

	// Calculate checksum using pseudo-header (src=localIP, dst=destIP)
	segment.RecomputeChecksum(s.localIP, destIP)
	return segment.ToBytes(), nil
}

// ReceiveFrom receives a datagram and returns the data along with sender info
func (s *UDPSocket) ReceiveFrom() ([]uint8, string, uint16, error) {
	if s.closed {
		return nil, "", 0, errs.ErrSocketClosed
	}

	if len(s.queue) == 0 {
		return nil, "", 0, errs.ErrNoDatagram
	}

	// Dequeue the oldest datagram (FIFO - preserves message boundaries)
	segment := s.queue[0]
	s.queue = s.queue[1:]

	return segment.Payload, s.lastSrcIP, s.lastSrcPort, nil
}

// Enqueue adds a received datagram to the socket's queue
// This is called by the transport layer dispatcher when a packet arrives
func (s *UDPSocket) Enqueue(segment *UDPSegment, srcIP string) error {
	if s.closed {
		return errs.ErrSocketClosed
	}

	// Check destination port matches
	if s.isBound && segment.DestPort != s.localPort {
		return errs.ErrPortMismatch
	}

	// Prevent queue overflow (DoS protection)
	if len(s.queue) >= s.maxQueueLen {
		return errs.ErrQueueFull
	}

	// Copy the segment to preserve message boundaries
	segmentCopy := UDPSegment{
		SrcPort:  segment.SrcPort,
		DestPort: segment.DestPort,
		Length:   segment.Length,
		Checksum: segment.Checksum,
		Payload:  make([]uint8, len(segment.Payload)),
	}
	copy(segmentCopy.Payload, segment.Payload)

	// Update last sender info
	s.lastSrcIP = srcIP
	s.lastSrcPort = segment.SrcPort

	// Enqueue datagram
	s.queue = append(s.queue, segmentCopy)
	return nil
}

// Peek returns the oldest datagram without removing it
func (s *UDPSocket) Peek() ([]uint8, string, uint16, error) {
	if len(s.queue) == 0 {
		return nil, "", 0, errs.ErrNoDatagram
	}

	segment := s.queue[0]
	return segment.Payload, s.lastSrcIP, s.lastSrcPort, nil
}

// QueueLength returns the number of datagrams in the queue
func (s *UDPSocket) QueueLength() int {
	return len(s.queue)
}

// GetLocalAddr returns the bound local address
func (s *UDPSocket) GetLocalAddr() (string, uint16) {
	return s.localIP, s.localPort
}

// IsBound returns whether the socket is bound to an address
func (s *UDPSocket) IsBound() bool {
	return s.isBound
}

// Close closes the socket and clears the queue
func (s *UDPSocket) Close() error {
	s.closed = true
	s.isBound = false
	s.queue = nil // Help GC
	return nil
}

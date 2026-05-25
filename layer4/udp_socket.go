package layer4

import (
	"fmt"
	"magi/errs"
	"magi/layer3"
	"magi/utils"
)

// UDPSocket represents a UDP socket for connectionless datagram communication
type UDPSocket struct {
	host layer3.HostContext

	localIP     string
	localPort   uint16
	remoteIP    string
	remotePort  uint16
	isBound     bool
	isConnected bool
	closed      bool

	// Datagram queue - each entry preserves message boundaries
	queue       []UDPSegment
	maxQueueLen int

	// Source info of last received datagram (for ReceiveFrom)
	lastSrcIP   string
	lastSrcPort uint16

	onReceive func(payload []uint8, srcIP string, srcPort uint16)
}

type udpSocketRegistrar interface {
	RegisterUDPSocket(socket *UDPSocket) error
	UnregisterUDPSocket(port uint16)
}

func NewUDPSocket(host layer3.HostContext) *UDPSocket {
	return &UDPSocket{
		host:        host,
		localIP:     "",
		localPort:   0,
		isBound:     false,
		isConnected: false,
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
		return fmt.Errorf("[UDP] socket already bound")
	}

	s.localIP = ip
	s.localPort = port
	s.isBound = true

	if registrar, ok := s.host.(udpSocketRegistrar); ok {
		if err := registrar.RegisterUDPSocket(s); err != nil {
			s.localIP = ""
			s.localPort = 0
			s.isBound = false
			return err
		}
	}

	return nil
}

// Connect stores the remote endpoint for subsequent Send calls
func (s *UDPSocket) Connect(ip string, port uint16) error {
	if s.closed {
		return errs.ErrSocketClosed
	}
	if !s.isBound {
		return errs.ErrSocketNotBound
	}

	s.remoteIP = ip
	s.remotePort = port
	s.isConnected = true
	return nil
}

// Send transmits a datagram to the connected remote endpoint
func (s *UDPSocket) Send(data []uint8) error {
	if !s.isConnected {
		return fmt.Errorf("[UDP] socket belum connect ke remote endpoint")
	}
	return s.SendTo(data, s.remoteIP, s.remotePort)
}

// SendTo sends a datagram to the specified destination
func (s *UDPSocket) SendTo(data []uint8, destIP string, destPort uint16) error {
	if s.closed {
		return errs.ErrSocketClosed
	}
	if !s.isBound {
		return errs.ErrSocketNotBound
	}
	if s.host == nil {
		return fmt.Errorf("[UDP] host context is nil")
	}

	srcIP := s.localIP
	if srcIP == "" {
		srcIP = s.host.GetLocalIPv4()
	}

	segment := &UDPSegment{
		SrcPort:  s.localPort,
		DestPort: destPort,
		Payload:  data,
	}

	segment.RecomputeChecksum(srcIP, destIP)
	packet := &layer3.IPPacket{
		VersionIHL: 0x45,
		TTL:        64,
		Protocol:   layer3.IPProtocolUDP,
		SourceIP:   srcIP,
		DestIP:     destIP,
		Payload:    segment.ToBytes(),
	}

	if utils.NormalizeIPv4Address(destIP) == "255.255.255.255" {
		s.host.SendBroadcastIPPacket(packet)
		return nil
	}

	s.host.SendIPPacket(destIP, packet)
	return nil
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

// Recv matches the MagiSocket wrapper semantics
func (s *UDPSocket) Recv(bufferSize int) ([]uint8, error) {
	payload, _, _, err := s.ReceiveFrom()
	if err != nil {
		return nil, err
	}
	if bufferSize > 0 && len(payload) > bufferSize {
		return payload[:bufferSize], nil
	}
	return payload, nil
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

	if s.onReceive != nil {
		payloadCopy := make([]uint8, len(segmentCopy.Payload))
		copy(payloadCopy, segmentCopy.Payload)
		s.onReceive(payloadCopy, srcIP, segment.SrcPort)
	}

	return nil
}

func (s *UDPSocket) SetReceiveHandler(handler func(payload []uint8, srcIP string, srcPort uint16)) {
	s.onReceive = handler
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
	if registrar, ok := s.host.(udpSocketRegistrar); ok {
		registrar.UnregisterUDPSocket(s.localPort)
	}

	s.closed = true
	s.isBound = false
	s.isConnected = false
	s.queue = nil // Help GC
	return nil
}

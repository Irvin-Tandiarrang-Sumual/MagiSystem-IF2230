package layer4

import (
	"magi/errs"
	"sync"
)

// ## - No securityyyyyyyyyyyyyyy
var globalSeq uint32 = 1

func generateISN() uint32 {
	globalSeq += 1000
	return globalSeq
}

// ## - Basic struct yea
type TCPSocket struct {
	state       string
	localIP     string
	localPort   uint16
	remoteIP    string
	remotePort  uint16
	seqNum      uint32
	expectedAck uint32

	// Reassembly buffer or queue for out-of-order segments
	rcvBuffer *ReassemblyBuffer

	// accepted marks whether a listening child socket has been returned by Accept
	accepted bool
}

const (
	TCP_STATE_CLOSED      = "CLOSED"      // No active connection
	TCP_STATE_LISTEN      = "LISTEN"      // Waiting for incoming SYN
	TCP_STATE_SYN_SENT    = "SYN_SENT"    // Client sent SYN, waiting for SYN-ACK
	TCP_STATE_SYN_RCVD    = "SYN_RCVD"    // Server received SYN, sent SYN-ACK, waiting for ACK
	TCP_STATE_ESTABLISHED = "ESTABLISHED" // Connection established, data can be sent/received
	TCP_STATE_FINWAIT_1   = "FINWAIT_1"   // Client sent FIN, waiting for ACK or FIN
	TCP_STATE_FINWAIT_2   = "FINWAIT_2"   // Client received ACK for FIN, waiting for FIN from server
	TCP_STATE_CLOSEWAIT   = "CLOSEWAIT"   // Server received FIN, sent ACK, waiting for application to close
	TCP_STATE_CLOSING     = "CLOSING"     // Both sides have sent FIN
	TCP_STATE_LAST_ACK    = "LAST_ACK"    // Server sent FIN, waiting for ACK
	TCP_STATE_TIMEWAIT    = "TIMEWAIT"    // Client received FIN, sent ACK, waiting to ensure server received ACK before fully closing
)

func NewTCPSocket() *TCPSocket {
	return &TCPSocket{
		state:     TCP_STATE_CLOSED,
		rcvBuffer: NewReassemblyBuffer(0),
	}
}

// ## = ReassemblyBuffer - manages out-of-order segment reassembly
// Known as Reassembly Queue

type ReassemblyBuffer struct {
	segments map[uint32][]uint8
	nextSeq  uint32
	mu       sync.Mutex
}

func NewReassemblyBuffer(initialSeq uint32) *ReassemblyBuffer {
	return &ReassemblyBuffer{
		segments: make(map[uint32][]uint8),
		nextSeq:  initialSeq,
	}
}

// Add stores a segment and returns any contiguous data available for delivery
func (rb *ReassemblyBuffer) Add(seqNum uint32, data []uint8) []uint8 {
	rb.mu.Lock()
	defer rb.mu.Unlock()

	// Ignore duplicates
	if seqNum < rb.nextSeq {
		return nil
	}

	// Store segment
	rb.segments[seqNum] = data

	// Reassemble contiguous data
	return nil
}

// reassemble extracts all contiguous data from buffer
func (rb *ReassemblyBuffer) reassemble() []uint8 {
	var result []uint8

	for {
		if len(rb.segments) == 0 {
			break
		}

		// Find lowest sequence number
		var lowestSeq uint32
		var lowestData []uint8
		first := true
		for seq, data := range rb.segments {
			if first || seq < lowestSeq {
				lowestSeq = seq
				lowestData = data
				first = false
			}
		}

		if lowestSeq == rb.nextSeq {
			result = append(result, lowestData...)
			rb.nextSeq += uint32(len(lowestData))
			delete(rb.segments, lowestSeq)
		} else {
			// Gap in sequence - wait for missing data
			break
		}
	}

	return result
}

// GetContiguous returns any contiguous data available without modifying the buffer state beyond normal reassembly.
func (rb *ReassemblyBuffer) GetContiguous() []uint8 {
	rb.mu.Lock()
	defer rb.mu.Unlock()
	data := rb.reassemble()
	return data
}

func (rb *ReassemblyBuffer) GetNextExpected() uint32 { return rb.nextSeq }

func (rb *ReassemblyBuffer) Reset(initialSeq uint32) {
	rb.mu.Lock()
	defer rb.mu.Unlock()
	rb.segments = make(map[uint32][]uint8)
	rb.nextSeq = initialSeq
}

func (rb *ReassemblyBuffer) HasGap() bool {
	rb.mu.Lock()
	defer rb.mu.Unlock()
	if len(rb.segments) == 0 {
		return false
	}
	var lowestSeq uint32
	first := true
	for seq := range rb.segments {
		if first || seq < lowestSeq {
			lowestSeq = seq
			first = false
		}
	}
	return lowestSeq > rb.nextSeq
}

// ## = TCPSocket - Connection to remote host, manages state and buffers for a TCP connection

// Transition: CLOSED -> SYN-SENT
func (s *TCPSocket) Connect(localIP, remoteIP string, localPort, remotePort uint16) error {
	if s.state != TCP_STATE_CLOSED {
		return errs.ErrSocketNotClosed
	}
	s.localIP = localIP
	s.localPort = localPort
	s.remoteIP = remoteIP
	s.remotePort = remotePort
	s.seqNum = generateISN()
	s.expectedAck = s.seqNum + 1
	s.rcvBuffer.Reset(0)
	s.state = TCP_STATE_SYN_SENT
	return nil
}

// Transition: CLOSED -> LISTEN
func (s *TCPSocket) Listen(localIP string, localPort uint16) error {
	s.localIP = localIP
	s.localPort = localPort
	s.state = TCP_STATE_LISTEN
	return nil
}

// Explanation: connection alr ESTABLISHED, can send data. Otherwise, return error.
// Transition: ESTABLISHED -> ESTABLISHED (data transfer)
func (s *TCPSocket) Send(data []uint8) (*TCPSegment, error) {
	if s.state != TCP_STATE_ESTABLISHED {
		return nil, errs.ErrDataNotEstablished
	}
	seg := &TCPSegment{
		SrcPort: s.localPort, DestPort: s.remotePort,
		SeqNum: s.seqNum, Flags: TCP_FLAG_PSH | TCP_FLAG_ACK,
		WindowSize: 65535, Payload: data,
	}
	s.seqNum += uint32(len(data))
	return seg, nil
}

// Transition: ESTABLISHED -> ESTABLISHED (data reception), or other states for connection teardown
func (s *TCPSocket) ReceiveFrom() ([]uint8, error) {
	valid := map[string]bool{
		TCP_STATE_ESTABLISHED: true,
		TCP_STATE_FINWAIT_1:   true,
		TCP_STATE_FINWAIT_2:   true,
		TCP_STATE_CLOSEWAIT:   true,
	}
	if !valid[s.state] {
		return nil, errs.ErrNotReceiveableState
	}

	// Get all contiguous data from buffer
	data := s.rcvBuffer.GetContiguous()
	if len(data) == 0 && !s.rcvBuffer.HasGap() {
		return nil, errs.ErrNoDataAvailable
	}
	return data, nil
}

// Transition: ESTABLISHED -> FINWAIT_1 (active close), or CLOSEWAIT -> LAST_ACK (passive close)
func (s *TCPSocket) Close(m *TCPSocketManager) error {
	switch s.state {
	case TCP_STATE_ESTABLISHED:
		s.state = TCP_STATE_FINWAIT_1
		s.seqNum++
	case TCP_STATE_CLOSEWAIT:
		s.state = TCP_STATE_LAST_ACK
		s.seqNum++
	default:
		return errs.ErrCannotClose
	}
	key := ConnectionKey{SrcIP: s.localIP, SrcPort: s.localPort, DstIP: s.remoteIP, DstPort: s.remotePort}
    m.UnregisterConnection(key)
	return nil
}

// Helper functions to create segments for state transitions
func (s *TCPSocket) CreateFIN() *TCPSegment {
	return &TCPSegment{
		SrcPort: s.localPort, DestPort: s.remotePort,
		SeqNum: s.seqNum, Flags: TCP_FLAG_FIN | TCP_FLAG_ACK,
		WindowSize: 65535,
	}
}

// CreateACK creates an ACK segment acknowledging the given sequence number
func (s *TCPSocket) CreateACK(ackNum uint32) *TCPSegment {
	return &TCPSegment{
		SrcPort: s.localPort, DestPort: s.remotePort,
		SeqNum: s.seqNum, AckNum: ackNum,
		Flags: TCP_FLAG_ACK, WindowSize: 65535,
	}
}

// Getters for socket state and addresses
func (s *TCPSocket) GetState() string                { return s.state }
func (s *TCPSocket) IsConnected() bool               { return s.state == TCP_STATE_ESTABLISHED }
func (s *TCPSocket) GetLocalAddr() (string, uint16)  { return s.localIP, s.localPort }
func (s *TCPSocket) GetRemoteAddr() (string, uint16) { return s.remoteIP, s.remotePort }
func (s *TCPSocket) IsAccepted() bool                { return s.accepted }
func (s *TCPSocket) MarkAccepted()                   { s.accepted = true }

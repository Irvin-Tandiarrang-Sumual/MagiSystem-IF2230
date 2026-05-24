package layer4

// ## = State Machine Handlers

func (s *TCPSocket) HandleSegment(seg *TCPSegment) *TCPSegment {
	switch s.state {
	case TCP_STATE_CLOSED:
		return s.HandleClosed(seg)
	case TCP_STATE_LISTEN:

		return s.HandleListen(seg)
	case TCP_STATE_SYN_SENT:
		return s.HandleSynSent(seg)
	case TCP_STATE_SYN_RCVD:
		return s.HandleSynRcvd(seg)
	case TCP_STATE_ESTABLISHED:
		return s.HandleEstablished(seg)
	case TCP_STATE_FINWAIT_1:
		return s.HandleFinWait1(seg)
	case TCP_STATE_FINWAIT_2:
		return s.HandleFinWait2(seg)
	case TCP_STATE_CLOSEWAIT:
		return s.HandleCloseWait(seg)
	case TCP_STATE_CLOSING:
		return s.HandleClosing(seg)
	case TCP_STATE_LAST_ACK:
		return s.HandleLastAck(seg)
	case TCP_STATE_TIMEWAIT:
		return nil
	}
	return nil
}

// Process incoming segment based on current state and segment flags, return reply segment if needed
func (s *TCPSocket) HandleClosed(seg *TCPSegment) *TCPSegment {
	if seg.HasFlag(TCP_FLAG_RST) {
		return nil
	}
	return nil
}

// Process incoming segment in LISTEN state, Handle SYN to move to SYN_RCVD and send SYN-ACK
func (s *TCPSocket) HandleListen(seg *TCPSegment) *TCPSegment {
	if seg.HasFlag(TCP_FLAG_SYN) && !seg.HasFlag(TCP_FLAG_ACK) {
		s.remotePort = seg.SrcPort
		irs := seg.SeqNum
		s.expectedAck = irs + 1
		// Initialize receive buffer expected sequence to peer's next sequence
		if s.rcvBuffer != nil {
			s.rcvBuffer.Reset(irs + 1)
		}
		s.seqNum = generateISN()
		s.state = TCP_STATE_SYN_RCVD
		return &TCPSegment{
			SrcPort: s.localPort, DestPort: seg.SrcPort,
			SeqNum: s.seqNum, AckNum: irs + 1,
			Flags: TCP_FLAG_SYN | TCP_FLAG_ACK, WindowSize: 65535,
		}
	}
	if seg.HasFlag(TCP_FLAG_RST) {
		return nil
	}
	return nil
}

// Process incoming segment in SYN_SENT state, Handle SYN-ACK to move to ESTABLISHED, or SYN to move to SYN_RCVD
func (s *TCPSocket) HandleSynSent(seg *TCPSegment) *TCPSegment {
	if seg.HasFlag(TCP_FLAG_SYN) && seg.HasFlag(TCP_FLAG_ACK) && seg.AckNum == s.expectedAck {
		s.expectedAck = seg.SeqNum + 1
		s.seqNum = seg.AckNum

		if s.rcvBuffer != nil {
			s.rcvBuffer.Reset(seg.SeqNum + 1)
		}

		s.state = TCP_STATE_ESTABLISHED
		return s.CreateACK(seg.SeqNum + 1)
	}
	if seg.HasFlag(TCP_FLAG_SYN) && !seg.HasFlag(TCP_FLAG_ACK) {
		s.expectedAck = seg.SeqNum + 1
		if s.rcvBuffer != nil {
			s.rcvBuffer.Reset(seg.SeqNum + 1)
		}
		s.state = TCP_STATE_SYN_RCVD
		return s.CreateACK(seg.SeqNum + 1)
	}
	if seg.HasFlag(TCP_FLAG_RST) {
		s.state = TCP_STATE_CLOSED
	}
	return nil
}

// Process incoming segment in SYN_RCVD state, Handle ACK to move to ESTABLISHED
func (s *TCPSocket) HandleSynRcvd(seg *TCPSegment) *TCPSegment {
	if seg.HasFlag(TCP_FLAG_ACK) && seg.AckNum >= s.seqNum {
		s.seqNum = seg.AckNum
		s.state = TCP_STATE_ESTABLISHED
		return nil
	}
	if seg.HasFlag(TCP_FLAG_RST) {
		s.state = TCP_STATE_CLOSED
	}
	return nil
}

// Process incoming segment in ESTABLISHED state, Handle data reception, FIN for connection teardown, and ACK for flow control
func (s *TCPSocket) HandleEstablished(seg *TCPSegment) *TCPSegment {
	if seg.HasFlag(TCP_FLAG_ACK) && seg.AckNum >= s.seqNum {
		s.expectedAck = seg.AckNum
	}
	if len(seg.Payload) > 0 {
		s.rcvBuffer.Add(seg.SeqNum, seg.Payload)
	}
	if seg.HasFlag(TCP_FLAG_FIN) {
		s.expectedAck = seg.SeqNum + uint32(len(seg.Payload)) + 1
		s.state = TCP_STATE_CLOSEWAIT
		return s.CreateACK(s.expectedAck)
	}
	if seg.HasFlag(TCP_FLAG_RST) {
		s.state = TCP_STATE_CLOSED
	}
	return nil
}

// Process incoming segment in FINWAIT_1 state, Handle ACK for our FIN to move to FINWAIT_2, or FIN-ACK from peer to move to CLOSING
func (s *TCPSocket) HandleFinWait1(seg *TCPSegment) *TCPSegment {
	if seg.HasFlag(TCP_FLAG_FIN) && seg.HasFlag(TCP_FLAG_ACK) {
		s.expectedAck = seg.SeqNum + 1
		s.seqNum = seg.AckNum
		s.state = TCP_STATE_CLOSING
		return s.CreateACK(s.expectedAck)
	}
	if seg.HasFlag(TCP_FLAG_ACK) {
		s.seqNum = seg.AckNum
		s.state = TCP_STATE_FINWAIT_2
		return nil
	}
	return s.HandleEstablished(seg)
}

// Process incoming segment in FINWAIT_2 state, Handle FIN from peer to move to TIMEWAIT
func (s *TCPSocket) HandleFinWait2(seg *TCPSegment) *TCPSegment {
	if seg.HasFlag(TCP_FLAG_FIN) {
		s.expectedAck = seg.SeqNum + 1
		s.state = TCP_STATE_TIMEWAIT
		return s.CreateACK(s.expectedAck)
	}
	return s.HandleEstablished(seg)
}

// Process incoming segment in CLOSEWAIT state, Handle FIN from peer to move to LAST_ACK
func (s *TCPSocket) HandleCloseWait(seg *TCPSegment) *TCPSegment {
	if seg.HasFlag(TCP_FLAG_FIN) {
		s.expectedAck = seg.SeqNum + 1
		return s.CreateACK(s.expectedAck)
	}
	return nil
}

// Process incoming segment in CLOSING state, Handle ACK for our FIN to move to TIMEWAIT
func (s *TCPSocket) HandleClosing(seg *TCPSegment) *TCPSegment {
	if seg.HasFlag(TCP_FLAG_ACK) {
		s.state = TCP_STATE_TIMEWAIT
	}
	return nil
}

// Process incoming segment in LAST_ACK state, Handle ACK for our FIN to move to CLOSED
func (s *TCPSocket) HandleLastAck(seg *TCPSegment) *TCPSegment {
	if seg.HasFlag(TCP_FLAG_ACK) {
		s.state = TCP_STATE_CLOSED
	}
	return nil
}

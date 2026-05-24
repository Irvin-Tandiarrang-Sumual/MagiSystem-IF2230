package layer4

import (
	"fmt"
	"magi/layer3"
	"strings"
)

// TCP Handler implements ProtocolHandler for TCP protocol

type TCPLogEntry struct {
	ConnKey  string
	From, To string
	Event    string
}

type TCPHandler struct {
	manager *TCPSocketManager
	logs    []TCPLogEntry
}

func NewTCPHandler() *TCPHandler {
	return &TCPHandler{manager: NewTCPSocketManager(), logs: make([]TCPLogEntry, 0)}
}

// Getter Functions
func (h *TCPHandler) GetManager() *TCPSocketManager { return h.manager }

// HandlePacket handles incoming TCP packet from IPv4
func (h *TCPHandler) HandlePacket(host layer3.HostContext, packet *layer3.IPPacket) {
	srcIP, dstIP := packet.SourceIP, packet.DestIP
	seg := &TCPSegment{}
	if err := seg.FromBytes(packet.Payload); err != nil {
		return
	}

	// Drop corrupt TCP
	if !seg.IsChecksumValid(srcIP, dstIP) {
		h.log("?", "?", "?", fmt.Sprintf("Checksum invalid from %s:%d", srcIP, seg.SrcPort))
		return
	}

	// Find or create socket for this segment
	socket := h.FindOrCreateSocket(srcIP, dstIP, seg.SrcPort, seg.DestPort)
	if socket == nil {
		if seg.HasFlag(TCP_FLAG_SYN) && !seg.HasFlag(TCP_FLAG_ACK) {
			rst := &TCPSegment{
				SrcPort:    seg.DestPort,
				DestPort:   seg.SrcPort,
				SeqNum:     0,
				AckNum:     seg.SeqNum + 1,
				Flags:      TCP_FLAG_RST | TCP_FLAG_ACK,
				WindowSize: 0,
			}
			rst.RecomputeChecksum(dstIP, srcIP)
			host.SendIPPacket(srcIP, &layer3.IPPacket{
				VersionIHL: 0x45, TTL: 64, Protocol: layer3.IPProtocolTCP,
				SourceIP: dstIP, DestIP: srcIP, Payload: rst.ToBytes(),
			})
			h.log("?", "REFUSED", fmt.Sprintf("%s:%d -> %s:%d", srcIP, seg.SrcPort, dstIP, seg.DestPort),
				fmt.Sprintf("[RST] No listener on %s:%d", dstIP, seg.DestPort))
		}
		return
	}

	oldState := socket.state
	reply := socket.HandleSegment(seg)
	h.LogStateChange(socket, oldState, socket.state, seg)

	if reply != nil {
		reply.RecomputeChecksum(dstIP, srcIP)
		host.SendIPPacket(srcIP, &layer3.IPPacket{
			VersionIHL: 0x45, TTL: 64, Protocol: layer3.IPProtocolTCP,
			SourceIP: dstIP, DestIP: srcIP, Payload: reply.ToBytes(),
		})
	}

	if socket.state == TCP_STATE_CLOSED {
		h.manager.UnregisterConnection(ConnectionKey{SrcIP: dstIP, SrcPort: seg.DestPort, DstIP: srcIP, DstPort: seg.SrcPort})
	}
}

// FindOrCreateSocket finds or creates a socket for an incoming segment
// Returns nil if no listener exists (connection refused)
func (h *TCPHandler) FindOrCreateSocket(srcIP, dstIP string, srcPort, dstPort uint16) *TCPSocket {
	m := h.manager

	// Check existing bidirectional connection
	s := m.FindByDest(dstIP, dstPort, srcPort, srcIP)
	if s != nil {
		// Jika socket sudah CLOSED, jangan dipakai lagi
        if s.state == TCP_STATE_CLOSED {
            m.UnregisterConnection(ConnectionKey{SrcIP: dstIP, SrcPort: dstPort, DstIP: srcIP, DstPort: srcPort})
            return nil // Paksa buat socket baru
        }
		return s
	}

	// Look for existing LISTEN socket
	listener := m.FindListener(dstIP, dstPort)
	if listener == nil {
		// No listener - connection refused
		return nil
	}

	// Listener exists - create child socket for this connection
	s = m.CreateSocket()
	_ = s.Listen(dstIP, dstPort)
	s.remoteIP, s.remotePort = srcIP, srcPort

	// Register the new connection using the reverse key (server->client)
	m.RegisterConnection(ConnectionKey{
		SrcIP: dstIP, SrcPort: dstPort,
		DstIP: srcIP, DstPort: srcPort,
	}, s)

	return s
}

// InitiateConnect starts 3-way handshake (client-side)
// CLOSED -> SYN_SENT -> ESTABLISHED
func (h *TCPHandler) InitiateConnect(host layer3.HostContext, localIP, remoteIP string, localPort, remotePort uint16) (string, error) {
	socket := h.manager.CreateSocket()

	// Move socket to SYN_SENT state and send SYN
	if err := socket.Connect(localIP, remoteIP, localPort, remotePort); err != nil {
		return "", err
	}

	// Build SYN segment
	syn := &TCPSegment{
		SrcPort: socket.localPort, DestPort: socket.remotePort,
		SeqNum: socket.seqNum, Flags: TCP_FLAG_SYN, WindowSize: 65535,
	}
	h.LogStateChange(socket, TCP_STATE_CLOSED, TCP_STATE_SYN_SENT, syn)
	syn.RecomputeChecksum(localIP, remoteIP)

	// Add to manager BEFORE sending SYN to avoid race where server processes SYN
	// before the client connection is registered
	h.manager.RegisterConnection(
		ConnectionKey{SrcIP: localIP, SrcPort: localPort, DstIP: remoteIP, DstPort: remotePort},
		socket,
	)

	// Send SYN segment
	host.SendIPPacket(remoteIP, &layer3.IPPacket{
		VersionIHL: 0x45, TTL: 64, Protocol: layer3.IPProtocolTCP,
		SourceIP: localIP, DestIP: remoteIP, Payload: syn.ToBytes(),
	})

	if socket.GetState() == TCP_STATE_CLOSED {
		h.manager.UnregisterConnection(ConnectionKey{SrcIP: localIP, SrcPort: localPort, DstIP: remoteIP, DstPort: remotePort})
		return "", fmt.Errorf("connection refused")
	}

	return fmt.Sprintf("TCP: %s:%d -> %s:%d\nState: %s\nSeqNum: %d",
		localIP, localPort, remoteIP, remotePort, socket.state, socket.seqNum), nil
}

// ## - Log Script for TCP events (like spek)

func FlagsToString(flags uint8) string {
	result := []string{}

	if flags&TCP_FLAG_SYN != 0 {
		result = append(result, "SYN")
	}

	if flags&TCP_FLAG_ACK != 0 {
		result = append(result, "ACK")
	}

	if flags&TCP_FLAG_FIN != 0 {
		result = append(result, "FIN")
	}

	if flags&TCP_FLAG_PSH != 0 {
		result = append(result, "PSH")
	}

	if flags&TCP_FLAG_RST != 0 {
		result = append(result, "RST")
	}

	if len(result) == 0 {
		return "NONE"
	}

	return strings.Join(result, "+")
}

func (h *TCPHandler) LogStateChange(s *TCPSocket, from, to string, seg *TCPSegment) {
	h.log(
		from, to, s.String(),
		fmt.Sprintf(
			"[%s] Seq=%d Ack=%d Len=%d",
			FlagsToString(seg.Flags),
			seg.SeqNum,
			seg.AckNum,
			len(seg.Payload),
		),
	)
}

func (h *TCPHandler) log(from, to, connKey, event string) {
	h.logs = append(h.logs, TCPLogEntry{ConnKey: connKey, From: from, To: to, Event: event})
}

func (s *TCPSocket) String() string {
	return fmt.Sprintf("%s:%d -> %s:%d", s.localIP, s.localPort, s.remoteIP, s.remotePort)
}

func (h *TCPHandler) GetLogs() []TCPLogEntry {
	res := make([]TCPLogEntry, len(h.logs))
	copy(res, h.logs)
	return res
}

func (h *TCPHandler) FormatLogs() string {
	logs := h.GetLogs()
	if len(logs) == 0 {
		return "No TCP events logged"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "=== TCP Event Log ===\n\n")
	for i, e := range logs {
		fmt.Fprintf(&b, "[%d] %s\n    %s -> %s\n    %s\n\n", i+1, e.ConnKey, e.From, e.To, e.Event)
	}
	return b.String()
}

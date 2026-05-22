package layer3

import (
	"encoding/binary"
	"magi/utils"
)

const (
	ICMPTypeEchoReply              = 0
	ICMPTypeDestinationUnreachable = 3
	ICMPTypeEchoRequest            = 8
	ICMPTypeTimeExceeded           = 11
)

type ICMPMessage struct {
	Type     uint8 // 8: Echo Req, 0: Echo Reply, 3: Unreachable, 11: Time Exceeded
	Code     uint8
	Checksum uint16
	Payload  []byte
}

func (m *ICMPMessage) ToBytes() []byte {
	data := make([]byte, 4+len(m.Payload))
	data[0] = m.Type
	data[1] = m.Code
	binary.BigEndian.PutUint16(data[2:4], m.Checksum)
	copy(data[4:], m.Payload)
	return data
}

func (m *ICMPMessage) FromBytes(data []byte) error {
	if len(data) < 4 {
		m.Type = 0
		m.Code = 0
		m.Checksum = 0
		m.Payload = nil
		return nil
	}

	m.Type = data[0]
	m.Code = data[1]
	m.Checksum = binary.BigEndian.Uint16(data[2:4])
	m.Payload = make([]byte, len(data[4:]))
	copy(m.Payload, data[4:])
	return nil
}

// Handler ==============
type ICMPEvent struct { // Use for knowing TTL exceeded or destination unreachable
	SourceIP string
	Type     uint8
	Code     uint8
}

type ICMPHandler struct {
	echoReplies map[string]int
	events      []ICMPEvent
}

func NewICMPHandler() *ICMPHandler {
	return &ICMPHandler{
		echoReplies: make(map[string]int),
		events:      make([]ICMPEvent, 0),
	}
}

// This is what to handle when a packet arrive at a node.
func (h *ICMPHandler) HandlePacket(host HostContext, packet *IPPacket) {
	icmp := &ICMPMessage{}
	if err := icmp.FromBytes(packet.Payload); err != nil {
		return
	}

	h.events = append(h.events, ICMPEvent{
		SourceIP: packet.SourceIP,
		Type:     icmp.Type,
		Code:     icmp.Code,
	})

	switch icmp.Type {
	case ICMPTypeEchoRequest:
		reply := &ICMPMessage{
			Type:    ICMPTypeEchoReply,
			Code:    0,
			Payload: icmp.Payload,
		}

		replyPacket := &IPPacket{
			VersionIHL: 0x45,
			TTL:        64,
			Protocol:   1,
			SourceIP:   host.GetLocalIPv4(),
			DestIP:     packet.SourceIP,
			Payload:    reply.ToBytes(),
		}

		host.SendIPPacket(packet.SourceIP, replyPacket)
	case ICMPTypeEchoReply:
		h.echoReplies[utils.NormalizeIPv4Address(packet.SourceIP)]++
	case ICMPTypeTimeExceeded:
	case ICMPTypeDestinationUnreachable:
	}
}

// Count the number of reply from a sepcific IP
func (h *ICMPHandler) EchoReplyCount(sourceIP string) int {
	return h.echoReplies[utils.NormalizeIPv4Address(sourceIP)]
}

// How many events happen
func (h *ICMPHandler) EventCount() int {
	return len(h.events)
}

// Handy pick a specific event
func (h *ICMPHandler) EventsFrom(index int) []ICMPEvent {
	if index >= len(h.events) {
		return []ICMPEvent{}
	}
	if index < 0 {
		index = 0
	}

	events := make([]ICMPEvent, len(h.events[index:]))
	copy(events, h.events[index:]) // copy for best practice
	return events
}

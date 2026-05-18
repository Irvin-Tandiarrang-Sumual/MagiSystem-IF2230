// NOTE: This file haven't been tested.

package layer2

import (
	"magi/core"
	"magi/layer3"
	"magi/utils"
)

const BroadcastMAC = "FF:FF:FF:FF:FF:FF"

type Host struct {
	*core.BaseNode
	IpAddress              string
	Gateway                string
	ARPCache               *ARPCache
	ReceivedICMPEchoReplys map[string]int
}

// I am not sure which should we implement, but:
/*
	The physical hardware (NIC, Wi-Fi adapter) connecting the host to a local network.
	Usually only one so uhh?
*/
func (h *Host) getInterface(x int) *core.L3Interface {
	iface, ok := h.Interfaces[x].(*core.L3Interface)
	if !ok {
		return nil
	}
	return iface
}

func NewHost(name string) *Host {
	h := &Host{
		BaseNode:               core.NewBaseNode(name),
		IpAddress:              "",
		Gateway:                "",
		ARPCache:               NewARPCache(),
		ReceivedICMPEchoReplys: make(map[string]int),
	}
	return h
}

// Check ARPCache -> Hit? -> If yes, encapsulate to ethernet. If no, send ARP req.
func (h *Host) SendLayer3Packet(targetIP string, l3Bytes []byte) {
	iface := h.getInterface(1)
	if iface == nil {
		return
	}

	nextHopIP := NormalizeIPv4Address(targetIP)
	if !IPv4InSameSubnet(h.IpAddress, targetIP) && h.Gateway != "" {
		nextHopIP = NormalizeIPv4Address(h.Gateway)
	}

	// Cek ARP Cache, jika hit -> Ethernet. Jika miss -> Queue & Broadcast ARP.
	macAddress, exist := h.ARPCache.Lookup(nextHopIP)

	if !exist {
		shouldSendARP := !h.ARPCache.HasQueuedPackets(nextHopIP)
		h.ARPCache.QueuePacket(nextHopIP, l3Bytes)
		if !shouldSendARP {
			return
		}

		arp := &ARPMessage{
			opcode:    ARPRequest,
			senderMac: iface.MacAddress,
			senderIp:  NormalizeIPv4Address(h.IpAddress),

			targetMac: "00:00:00:00:00:00",
			targetIp:  nextHopIP,
		}

		frame := &EthernetFrame{
			DstMac:    BroadcastMAC,
			SrcMac:    iface.MacAddress,
			EtherType: EtherTypeARP,
			Payload:   arp.ToBytes(),
		}

		iface.Send(frame.ToBytes())
		return
	}

	mac, _ := h.ARPCache.Lookup(targetIP)
	frame := &EthernetFrame{
		DstMac:    mac,
		SrcMac:    iface.MacAddress,
		EtherType: EtherTypeIPv4,
		Payload:   l3Bytes,
	}
	iface.Send(frame.ToBytes())
}

func (h *Host) HandleReceive(inIface core.Interface, rawBytes []byte) {
	iface, ok := inIface.(*core.L3Interface)
	if !ok {
		return
	}

	frame := &EthernetFrame{}
	frame.FromBytes(rawBytes)

	// Check whether or not that frame is for us
	if frame.DstMac != iface.MacAddress &&
		frame.DstMac != BroadcastMAC {
		return
	}

	switch frame.EtherType {

	// Case if ARP, finding addr
	case EtherTypeARP:

		// Parse
		arp := &ARPMessage{}
		arp.FromBytes(frame.Payload)

		h.ARPCache.Insert(
			arp.senderIp,
			arp.senderMac,
		)

		if arp.opcode == ARPRequest && arp.targetIp == NormalizeIPv4Address(h.IpAddress) {

			reply := &ARPMessage{
				opcode:    ARPReply,
				senderMac: iface.MacAddress,
				senderIp:  NormalizeIPv4Address(h.IpAddress),

				targetMac: arp.senderMac,
				targetIp:  arp.senderIp,
			}

			replyFrame := &EthernetFrame{
				DstMac:    arp.senderMac,
				SrcMac:    iface.MacAddress,
				EtherType: EtherTypeARP,
				Payload:   reply.ToBytes(),
			}

			iface.Send(replyFrame.ToBytes())
		}

		// If it is a reply, then:
		if arp.opcode == ARPReply {

			packets := h.ARPCache.PopQueuedPackets(
				arp.senderIp,
			)

			for _, packet := range packets {

				frame := &EthernetFrame{
					DstMac:    arp.senderMac,
					SrcMac:    iface.MacAddress,
					EtherType: EtherTypeIPv4,
					Payload:   packet,
				}

				iface.Send(frame.ToBytes())
			}
		}
	case EtherTypeIPv4:
		packet := &layer3.IPPacket{}
		if err := packet.FromBytes(frame.Payload); err != nil {
			return
		}

		if packet.DestIP != NormalizeIPv4Address(h.IpAddress) {
			return
		}

		if packet.Protocol != 1 {
			return
		}

		icmp := &layer3.ICMPMessage{}
		if err := icmp.FromBytes(packet.Payload); err != nil {
			return
		}

		if icmp.Type == 8 {
			reply := &layer3.ICMPMessage{
				Type:    0,
				Code:    0,
				Payload: icmp.Payload,
			}

			replyPacket := &layer3.IPPacket{
				VersionIHL: 4,
				TTL:        64,
				Protocol:   1,
				SourceIP:   NormalizeIPv4Address(h.IpAddress),
				DestIP:     packet.SourceIP,
				Payload:    reply.ToBytes(),
			}

			h.SendLayer3Packet(packet.SourceIP, replyPacket.ToBytes())
		}

		if icmp.Type == 0 {
			h.ReceivedICMPEchoReplys[packet.SourceIP]++
		}
	}
}

func (h *Host) GetICMPEchoReplyCount(sourceIP string) int {
	return h.ReceivedICMPEchoReplys[NormalizeIPv4Address(sourceIP)]
}

func (h *Host) GetType() string {
	return "host"
}

var _ core.Node = (*Host)(nil)

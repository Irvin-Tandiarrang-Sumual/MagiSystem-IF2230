package devices

import (
	"magi/core"
	"magi/layer2"
	"magi/layer3"
	"magi/layer4"
	"magi/utils"
	"strings"
)

const BroadcastMAC = "ff:ff:ff:ff:ff:ff"

type Host struct {
	*core.BaseNode
	IpAddress        string // CIDR format: "192.168.1.10/24"
	Gateway          string
	ARPCache         *layer2.ARPCache
	ProtocolHandlers map[uint8]layer3.ProtocolHandler
}

type ICMPEvent = layer3.ICMPEvent

func (h *Host) GetInterface(x int) *core.L3Interface {
	iface, ok := h.Interfaces[x].(*core.L3Interface)
	if !ok {
		return nil
	}
	return iface
}

func NewHost(name string) *Host {
	h := &Host{
		BaseNode:         core.NewBaseNode(name),
		IpAddress:        "0.0.0.0/0",
		Gateway:          "0.0.0.0",
		ARPCache:         layer2.NewARPCache(),
		ProtocolHandlers: make(map[uint8]layer3.ProtocolHandler),
	}
	h.RegisterProtocolHandler(layer3.IPProtocolICMP, layer3.NewICMPHandler())
	h.RegisterProtocolHandler(layer3.IPProtocolTCP, layer4.NewTCPHandler())

	// Initialize default interface: An assumption that host only have one by default
	h.Interfaces[1] = &core.L3Interface{
		BaseInterface: core.NewBaseInterface(h, 1),
		MacAddress:    utils.GenerateMacAddress(),
		IpAddress:     "0.0.0.0/0",
	}

	return h
}

func (h *Host) RegisterProtocolHandler(protocolID uint8, handler layer3.ProtocolHandler) {
	h.ProtocolHandlers[protocolID] = handler
}

func (h *Host) GetLocalIPv4() string {
	return utils.NormalizeIPv4Address(h.IpAddress)
}

func (h *Host) GetCIDR() string {
	return h.IpAddress
}

func (h *Host) SendIPPacket(targetIP string, packet *layer3.IPPacket) {
	h.SendLayer3Packet(targetIP, packet.ToBytes())
}

func (h *Host) SendLayer3Packet(targetIP string, l3Bytes []byte) {
	iface := h.GetInterface(1)
	if iface == nil {
		return
	}

	nextHopIP := targetIP
	if !utils.IPv4InSameSubnet(h.IpAddress, targetIP) && h.Gateway != "" && h.Gateway != "0.0.0.0" {
		nextHopIP = h.Gateway
	}

	macAddress, exist := h.ARPCache.Lookup(nextHopIP)

	if !exist {
		shouldSendARP := !h.ARPCache.HasQueuedPackets(nextHopIP)
		h.ARPCache.QueuePacket(nextHopIP, l3Bytes)
		if !shouldSendARP {
			return
		}

		arp := &layer2.ARPMessage{
			Opcode:    layer2.ARPRequest,
			SenderMac: iface.MacAddress,
			SenderIp:  h.GetLocalIPv4(),
			TargetMac: "00:00:00:00:00:00",
			TargetIp:  nextHopIP,
		}

		frame := &layer2.EthernetFrame{
			DstMac:    BroadcastMAC,
			SrcMac:    iface.MacAddress,
			EtherType: layer2.EtherTypeARP,
			Payload:   arp.ToBytes(),
		}

		iface.Send(frame.ToBytes())
		return
	}

	frame := &layer2.EthernetFrame{
		DstMac:    macAddress,
		SrcMac:    iface.MacAddress,
		EtherType: layer2.EtherTypeIPv4,
		Payload:   l3Bytes,
	}
	iface.Send(frame.ToBytes())
}

func (h *Host) HandleReceive(inIface core.Interface, rawBytes []byte) {

	iface, ok := inIface.(*core.L3Interface)
	if !ok {
		return
	}

	frame := &layer2.EthernetFrame{}
	frame.FromBytes(rawBytes)

	// Case-insensitive MAC comparison
	frameDstMac := strings.ToLower(frame.DstMac)
	ifaceMac := strings.ToLower(iface.MacAddress)
	broadcastMac := strings.ToLower(BroadcastMAC)

	if frameDstMac != ifaceMac && frameDstMac != broadcastMac {
		return
	}

	switch frame.EtherType {

	case layer2.EtherTypeARP:
		arp := &layer2.ARPMessage{}
		arp.FromBytes(frame.Payload)

		h.ARPCache.Insert(arp.SenderIp, arp.SenderMac)

		if arp.Opcode == layer2.ARPRequest && arp.TargetIp == h.GetLocalIPv4() {
			reply := &layer2.ARPMessage{
				Opcode:    layer2.ARPReply,
				SenderMac: iface.MacAddress,
				SenderIp:  h.GetLocalIPv4(),
				TargetMac: arp.SenderMac,
				TargetIp:  arp.SenderIp,
			}

			replyFrame := &layer2.EthernetFrame{
				DstMac:    arp.SenderMac,
				SrcMac:    iface.MacAddress,
				EtherType: layer2.EtherTypeARP,
				Payload:   reply.ToBytes(),
			}

			iface.Send(replyFrame.ToBytes())
		}

		if arp.Opcode == layer2.ARPReply {
			packets := h.ARPCache.PopQueuedPackets(arp.SenderIp)

			for _, packet := range packets {
				frame := &layer2.EthernetFrame{
					DstMac:    arp.SenderMac,
					SrcMac:    iface.MacAddress,
					EtherType: layer2.EtherTypeIPv4,
					Payload:   packet,
				}
				iface.Send(frame.ToBytes())
			}
		}
	case layer2.EtherTypeIPv4:
		packet := &layer3.IPPacket{}
		if err := packet.FromBytes(frame.Payload); err != nil {
			return
		}

		if !packet.IsChecksumValid() {
			return
		}

		if packet.DestIP != h.GetLocalIPv4() {
			return
		}

		handler, exists := h.ProtocolHandlers[packet.Protocol]
		if !exists {
			return
		}

		handler.HandlePacket(h, packet)
	}
}

func (h *Host) GetICMPEchoReplyCount(sourceIP string) int {
	handler, ok := h.ProtocolHandlers[layer3.IPProtocolICMP].(*layer3.ICMPHandler)
	if !ok {
		return 0
	}
	return handler.EchoReplyCount(sourceIP)
}

func (h *Host) GetICMPEventCount() int {
	handler, ok := h.ProtocolHandlers[layer3.IPProtocolICMP].(*layer3.ICMPHandler)
	if !ok {
		return 0
	}
	return handler.EventCount()
}

func (h *Host) GetICMPEventsFrom(index int) []ICMPEvent {
	handler, ok := h.ProtocolHandlers[layer3.IPProtocolICMP].(*layer3.ICMPHandler)
	if !ok {
		return []ICMPEvent{}
	}
	return handler.EventsFrom(index)
}

func (h *Host) GetType() string {
	return "host"
}

var _ core.Node = (*Host)(nil)

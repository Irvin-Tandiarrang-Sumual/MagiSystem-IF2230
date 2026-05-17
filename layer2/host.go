// NOTE: This file haven't been tested.

package layer2

import (
	"magi/core"
	"magi/utils"
)

const BroadcastMAC = "FF:FF:FF:FF:FF:FF"

type Host struct {
	*core.BaseNode
	IpAddress string
	Gateway   string
	ARPCache  *ARPCache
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
		BaseNode:  core.NewBaseNode(name),
		IpAddress: "",
		Gateway:   "",
		ARPCache:  NewARPCache(),
	}
	h.Interfaces[1] = &core.L3Interface{
		BaseInterface: core.NewBaseInterface(h, 1),
		MacAddress:    utils.GenerateMacAddress(),
		IpAddress:     h.IpAddress,
	}
	return h
}

// Check ARPCache -> Hit? -> If yes, encapsulate to ethernet. If no, send ARP req.
func (h *Host) SendLayer3Packet(targetIP string, l3Bytes []byte) {

	// TO DO: Hi Irvin, for now, I am still reading on this.
	iface := h.getInterface(1)

	// Cek ARP Cache, jika hit -> Ethernet. Jika miss -> Queue & Broadcast ARP.
	_, exist := h.ARPCache.Lookup(targetIP)

	if !exist {
		h.ARPCache.QueuePacket(targetIP, l3Bytes)

		arp := &ARPMessage{
			opcode:    ARPRequest,
			senderMac: iface.MacAddress,
			senderIp:  h.IpAddress,

			targetMac: "00:00:00:00:00:00",
			targetIp:  targetIP,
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

		// Handle req (based on opcode) and if its target was us
		if arp.opcode == ARPRequest && arp.targetIp == h.IpAddress {

			reply := &ARPMessage{
				opcode:    ARPReply,
				senderMac: iface.MacAddress,
				senderIp:  h.IpAddress,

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
	}
}

func (h *Host) GetType() string {
	return "host"
}

var _ core.Node = (*Host)(nil)

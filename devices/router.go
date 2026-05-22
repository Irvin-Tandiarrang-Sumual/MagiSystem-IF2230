package devices

import (
	"fmt"
	"magi/core"
	"magi/layer2"
	"magi/layer3"
	"magi/utils"
	"strings"
)

type queuedPacket struct {
	outPort  int
	vlanID   int
	targetIP string
	payload  []byte
}

type Router struct {
	*core.BaseNode
	RoutingTable []layer3.RoutingTableEntry
	ARPCache     map[string]string
	Pending      map[string][]queuedPacket
}

func NewRouter(name string) *Router {
	r := &Router{
		BaseNode:     core.NewBaseNode(name),
		RoutingTable: []layer3.RoutingTableEntry{},
		ARPCache:     make(map[string]string),
		Pending:      make(map[string][]queuedPacket),
	}

	for i := 1; i <= 4; i++ {
		r.Interfaces[i] = &core.L3Interface{
			BaseInterface: core.NewBaseInterface(r, i),
			MacAddress:    utils.GenerateMacAddress(),
			IpAddress:     "",
		}
	}

	return r
}

func (r *Router) GetInterface(port int) *core.L3Interface {
	iface, ok := r.Interfaces[port].(*core.L3Interface)
	if !ok {
		return nil
	}
	return iface
}

func (r *Router) RegisterConnectedRoute(cidr string, outPort int) {
	network, prefixLen, valid := utils.ParseCIDR(cidr)
	if !valid {
		return
	}

	for _, entry := range r.RoutingTable {
		if entry.DestNetwork == network && entry.OutInterface == outPort && entry.NextHopIP == "" {
			return
		}
	}

	r.RoutingTable = append(r.RoutingTable, layer3.RoutingTableEntry{
		DestNetwork:  network,
		PrefixLen:    prefixLen,
		NextHopIP:    "",
		OutInterface: outPort,
	})
}

// Longest Prefix Match
func (r *Router) findRoute(destIP string) *layer3.RoutingTableEntry {

	var best *layer3.RoutingTableEntry
	bestPrefix := -1

	for i := range r.RoutingTable {
		entry := &r.RoutingTable[i]
		cidr := fmt.Sprintf("%s/%d", entry.DestNetwork, entry.PrefixLen)
		if utils.IPInCIDR(destIP, cidr) {
			if entry.PrefixLen > bestPrefix {
				best = entry
				bestPrefix = entry.PrefixLen
			}
		}
	}

	if best != nil {
	} else {
	}

	return best
}

func (r *Router) isLocalDestination(ip string) bool {
	ip = utils.NormalizeIPv4Address(ip)
	for _, iface := range r.Interfaces {
		l3iface, ok := iface.(*core.L3Interface)
		if !ok {
			continue
		}
		if utils.NormalizeIPv4Address(l3iface.IpAddress) == ip {
			return true
		}
	}
	return false
}

func (r *Router) getLocalIPForPort(port int) string {
	iface := r.GetInterface(port)
	if iface == nil {
		return ""
	}
	return utils.NormalizeIPv4Address(iface.IpAddress)
}

func (r *Router) getConnectedPort() int {
	for port := range r.Interfaces {
		if l3iface, ok := r.Interfaces[port].(*core.L3Interface); ok && l3iface.GetLink() != nil {
			return port
		}
	}
	return 0
}

func (r *Router) queuePacket(nextHopIP string, packet queuedPacket) {
	r.Pending[nextHopIP] = append(r.Pending[nextHopIP], packet)
}

func (r *Router) popQueued(nextHopIP string) []queuedPacket {
	packets := r.Pending[nextHopIP]
	delete(r.Pending, nextHopIP)
	return packets
}

func (r *Router) sendARPRequest(outPort int, vlanID int, senderIP string, targetIP string) {

	iface := r.GetInterface(outPort)
	if iface == nil || iface.GetLink() == nil {
		// Fall back to connected port for router-on-a-stick
		connectedPort := r.getConnectedPort()
		iface = r.GetInterface(connectedPort)
		if iface == nil {
			return
		}
		outPort = connectedPort
	}

	arp := &layer2.ARPMessage{
		Opcode:    layer2.ARPRequest,
		SenderMac: iface.MacAddress,
		SenderIp:  senderIP,
		TargetMac: "00:00:00:00:00:00",
		TargetIp:  targetIP,
	}

	frame := &layer2.EthernetFrame{
		DstMac:    BroadcastMAC,
		SrcMac:    iface.MacAddress,
		EtherType: layer2.EtherTypeARP,
		VlanId:    vlanID,
		Payload:   arp.ToBytes(),
	}

	iface.Send(frame.ToBytes())
}

func (r *Router) sendIPv4Frame(outPort int, vlanID int, dstMac string, payload []byte) {
	iface := r.GetInterface(outPort)
	if iface == nil || iface.GetLink() == nil {
		// Fall back to connected port for router-on-a-stick
		connectedPort := r.getConnectedPort()
		iface = r.GetInterface(connectedPort)
		if iface == nil {
			return
		}
		outPort = connectedPort
	}

	frame := &layer2.EthernetFrame{
		DstMac:    dstMac,
		SrcMac:    iface.MacAddress,
		EtherType: layer2.EtherTypeIPv4,
		VlanId:    vlanID,
		Payload:   payload,
	}

	iface.Send(frame.ToBytes())
}

func (r *Router) resolveAndSend(outPort int, vlanID int, nextHopIP string, payload []byte) {

	if mac, ok := r.ARPCache[nextHopIP]; ok {
		r.sendIPv4Frame(outPort, vlanID, mac, payload)
		return
	}

	r.queuePacket(nextHopIP, queuedPacket{
		outPort:  outPort,
		vlanID:   vlanID,
		targetIP: nextHopIP,
		payload:  payload,
	})

	if len(r.Pending[nextHopIP]) == 1 {
		r.sendARPRequest(outPort, vlanID, r.getLocalIPForPort(outPort), nextHopIP)
	}
}

func (r *Router) emitICMPError(outPort int, vlanID int, srcIP string, dstIP string, icmpType uint8, icmpCode uint8, original []byte) {
	reply := &layer3.ICMPMessage{
		Type:    icmpType,
		Code:    icmpCode,
		Payload: original,
	}

	packet := &layer3.IPPacket{
		VersionIHL: 0x45,
		TTL:        64,
		Protocol:   layer3.IPProtocolICMP,
		SourceIP:   srcIP,
		DestIP:     dstIP,
		Payload:    reply.ToBytes(),
	}

	r.resolveAndSend(outPort, vlanID, dstIP, packet.ToBytes())
}

func (r *Router) RoutePacket(inPort int, inVLAN int, packet *layer3.IPPacket) {
	if !packet.IsChecksumValid() {
		return
	}

	if packet.TTL <= 1 {
		r.emitICMPError(inPort, inVLAN, r.getLocalIPForPort(inPort), packet.SourceIP, layer3.ICMPTypeTimeExceeded, 0, packet.ToBytes())
		return
	}

	route := r.findRoute(packet.DestIP)
	if route == nil {
		r.emitICMPError(inPort, inVLAN, r.getLocalIPForPort(inPort), packet.SourceIP, layer3.ICMPTypeDestinationUnreachable, 0, packet.ToBytes())
		return
	}

	forwarded := *packet
	forwarded.TTL--

	nextHopIP := packet.DestIP
	if route.NextHopIP != "" {
		nextHopIP = utils.NormalizeIPv4Address(route.NextHopIP)
	}

	// Get VLAN from interface's VlanID
	outIface := r.GetInterface(route.OutInterface)
	outVLAN := inVLAN
	if outIface != nil {
		outVLAN = outIface.VlanID
		if outVLAN == 0 {
			outVLAN = inVLAN // Fallback
		}
	}

	r.resolveAndSend(route.OutInterface, outVLAN, nextHopIP, forwarded.ToBytes())
}

func (r *Router) handleARP(iface *core.L3Interface, frame *layer2.EthernetFrame) {
	arp := &layer2.ARPMessage{}
	arp.FromBytes(frame.Payload)

	r.ARPCache[arp.SenderIp] = arp.SenderMac

	if arp.Opcode == layer2.ARPRequest && arp.TargetIp == utils.NormalizeIPv4Address(iface.IpAddress) {
		reply := &layer2.ARPMessage{
			Opcode:    layer2.ARPReply,
			SenderMac: iface.MacAddress,
			SenderIp:  utils.NormalizeIPv4Address(iface.IpAddress),
			TargetMac: arp.SenderMac,
			TargetIp:  arp.SenderIp,
		}

		replyFrame := &layer2.EthernetFrame{
			DstMac:    arp.SenderMac,
			SrcMac:    iface.MacAddress,
			EtherType: layer2.EtherTypeARP,
			VlanId:    frame.VlanId,
			Payload:   reply.ToBytes(),
		}
		iface.Send(replyFrame.ToBytes())
	}

	if arp.Opcode == layer2.ARPReply {
		for _, packet := range r.popQueued(arp.SenderIp) {
			r.sendIPv4Frame(packet.outPort, packet.vlanID, arp.SenderMac, packet.payload)
		}
	}
}

func (r *Router) handleLocalIP(inPort int, inVLAN int, packet *layer3.IPPacket) {

	if packet.Protocol != layer3.IPProtocolICMP {
		return
	}

	icmp := &layer3.ICMPMessage{}
	icmp.FromBytes(packet.Payload)

	if icmp.Type != layer3.ICMPTypeEchoRequest {
		return
	}

	reply := &layer3.ICMPMessage{
		Type:    layer3.ICMPTypeEchoReply,
		Code:    0,
		Payload: icmp.Payload,
	}

	// Get VLAN from interface's configured VlanID, fallback to incoming VLAN
	replyIface := r.GetInterface(inPort)
	replyVLAN := inVLAN
	if replyIface != nil && replyIface.VlanID != 0 {
		replyVLAN = replyIface.VlanID
	}

	replyPacket := &layer3.IPPacket{
		VersionIHL: 0x45,
		TTL:        64,
		Protocol:   layer3.IPProtocolICMP,
		SourceIP:   r.getLocalIPForPort(inPort),
		DestIP:     packet.SourceIP,
		Payload:    reply.ToBytes(),
	}

	r.resolveAndSend(inPort, replyVLAN, packet.SourceIP, replyPacket.ToBytes())
}

func (r *Router) HandleReceive(iface core.Interface, rawBytes []byte) {
	l3iface, ok := iface.(*core.L3Interface)
	if !ok {
		return
	}

	frame := &layer2.EthernetFrame{}
	frame.FromBytes(rawBytes)

	// Case-insensitive MAC comparison
	frameDstMac := strings.ToLower(frame.DstMac)
	ifaceMac := strings.ToLower(l3iface.MacAddress)
	broadcastMac := strings.ToLower(BroadcastMAC)

	if frameDstMac != ifaceMac && frameDstMac != broadcastMac {
		return
	}

	switch frame.EtherType {
	case layer2.EtherTypeARP:
		r.handleARP(l3iface, frame)
	case layer2.EtherTypeIPv4:
		packet := &layer3.IPPacket{}
		packet.FromBytes(frame.Payload)
		if r.isLocalDestination(packet.DestIP) {
			r.handleLocalIP(l3iface.GetPortNumber(), l3iface.VlanID, packet)
			return
		}
		r.RoutePacket(l3iface.GetPortNumber(), l3iface.VlanID, packet)
	}
}

func (r *Router) GetType() string {
	return "router"
}

var _ core.Node = (*Router)(nil)

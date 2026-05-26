package devices

import (
	"encoding/binary"
	"fmt"
	"magi/core"
	"magi/layer2"
	"magi/layer3"
	"magi/layer4"
	"magi/utils"
	"strings"
)

type queuedPacket struct {
	outPort  int
	vlanID   int
	targetIP string
	payload  []byte
}

type ACLRule struct {
	Action   string // "permit", "deny"
	Protocol string // "tcp", "udp", "icmp", "any"
	SrcIP    string // IP address, CIDR, "any"
	DstIP    string // IP address, CIDR, "any"
	DstPort  int    // 0 berarti any port
}

type Router struct {
	*core.BaseNode
	RoutingTable []layer3.RoutingTableEntry
	ARPCache    *layer2.ARPCache
	ACLRules     []ACLRule
	UDPSockets   map[uint16]*layer4.UDPSocket
}

func NewRouter(name string) *Router {
	r := &Router{
		BaseNode:     core.NewBaseNode(name),
		RoutingTable: []layer3.RoutingTableEntry{},
		ARPCache:    layer2.NewARPCache(),
		ACLRules:     []ACLRule{},
		UDPSockets:   make(map[uint16]*layer4.UDPSocket),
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
	if !valid { return }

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
		Metric:       0, // Jaringan terkoneksi langsung punya metric 0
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
	if mac, ok := r.ARPCache.Lookup(nextHopIP); ok {
		r.sendIPv4Frame(outPort, vlanID, mac, payload)
		return
	}

	shouldSendARP := r.ARPCache.QueuePacket(nextHopIP, outPort, vlanID, payload)
	
    if shouldSendARP {
		iface := r.GetInterface(outPort)
		if iface == nil || iface.GetLink() == nil {
			connectedPort := r.getConnectedPort()
			iface = r.GetInterface(connectedPort)
			if iface == nil {
				return
			}
			outPort = connectedPort
		}
		
        reqBytes := layer2.GenerateARPRequest(iface.MacAddress, r.getLocalIPForPort(outPort), nextHopIP, vlanID)
		iface.Send(reqBytes)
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

	if !r.CheckACL(packet) {
		// Silent Drop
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

	r.ARPCache.Insert(arp.SenderIp, arp.SenderMac)

	if arp.Opcode == layer2.ARPRequest && arp.TargetIp == utils.NormalizeIPv4Address(iface.IpAddress) {
        replyBytes := layer2.GenerateARPReply(iface.MacAddress, utils.NormalizeIPv4Address(iface.IpAddress), arp.SenderMac, arp.SenderIp, frame.VlanId)
		iface.Send(replyBytes)
	} else if arp.Opcode == layer2.ARPReply {
		for _, pkt := range r.ARPCache.PopQueuedPackets(arp.SenderIp) {
			r.sendIPv4Frame(pkt.OutPort, pkt.VlanID, arp.SenderMac, pkt.Payload)
		}
	}
}

func (r *Router) handleLocalIP(inPort int, inVLAN int, packet *layer3.IPPacket) {
	if !r.CheckACL(packet) {
		return 
	}

	if packet.Protocol == layer3.IPProtocolUDP { // UDP
		segment := &layer4.UDPSegment{}
		if err := segment.FromBytes(packet.Payload); err == nil {
			// Lempar ke socket jika port-nya terdaftar (misal Port 520 milik RIP)
			if socket, exists := r.UDPSockets[segment.DestPort]; exists {
				_ = socket.Enqueue(segment, packet.SourceIP)
			}
		}
		return
	}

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
		if packet.DestIP == "255.255.255.255" || r.isLocalDestination(packet.DestIP) {
			r.handleLocalIP(l3iface.GetPortNumber(), l3iface.VlanID, packet)
			return
		}
		r.RoutePacket(l3iface.GetPortNumber(), l3iface.VlanID, packet)
	}
}

func (r *Router) GetType() string {
	return "router"
}

// Mengembalikan true jika paket diizinkan (permit), false jika diblokir (deny)
func (r *Router) CheckACL(packet *layer3.IPPacket) bool {
	if len(r.ACLRules) == 0 {
		return true // Jika tidak ada aturan, izinkan semua (Default Permit)
	}

	// Deteksi protokol
	pktProto := "unknown"
	var dstPort int

	switch packet.Protocol {
	case layer3.IPProtocolICMP: // 1
		pktProto = "icmp"
	case 6: // layer3.IPProtocolTCP
		pktProto = "tcp"
		if len(packet.Payload) >= 4 {
			dstPort = int(binary.BigEndian.Uint16(packet.Payload[2:4])) // Dest Port di TCP/UDP
		}
	case 17: // layer3.IPProtocolUDP
		pktProto = "udp"
		if len(packet.Payload) >= 4 {
			dstPort = int(binary.BigEndian.Uint16(packet.Payload[2:4]))
		}
	}

	for _, rule := range r.ACLRules {
		// Cek Protokol
		if rule.Protocol != "any" && rule.Protocol != pktProto {
			continue
		}

		// Cek Port
		if rule.DstPort != 0 && rule.DstPort != dstPort {
			continue 
		}

		// Cek Source IP
		srcMatch := false
		if rule.SrcIP == "any" || rule.SrcIP == packet.SourceIP {
			srcMatch = true
		} else if strings.Contains(rule.SrcIP, "/") && utils.IPInCIDR(packet.SourceIP, rule.SrcIP) {
			srcMatch = true
		}

		// Cek Dest IP
		dstMatch := false
		if rule.DstIP == "any" || rule.DstIP == packet.DestIP {
			dstMatch = true
		} else if strings.Contains(rule.DstIP, "/") && utils.IPInCIDR(packet.DestIP, rule.DstIP) {
			dstMatch = true
		}

		// Jika semuanya cocok, terapkan aksi
		if srcMatch && dstMatch {
			if rule.Action == "deny" {
				fmt.Printf("[Firewall] Paket %s dari %s ke %s:%d DIBLOKIR oleh ACL!\n", pktProto, packet.SourceIP, packet.DestIP, dstPort)
				return false
			}
			return true // Permit
		}
	}

	// Jika tidak ada aturan yang cocok sama sekali di akhir, default-nya permit
	return true
}

var _ core.Node = (*Router)(nil)

// Implementasi interface untuk RIPServer
func (r *Router) GetRoutingTable() []layer3.RoutingTableEntry {
	return r.RoutingTable
}

func (r *Router) AddOrUpdateRoute(network string, prefixLen int, nextHopIP string, outPort int, metric int) bool {
	// Coba update jika rute sudah ada dan metric-nya lebih baik
	for i := range r.RoutingTable {
		entry := &r.RoutingTable[i]
		if entry.DestNetwork == network && entry.PrefixLen == prefixLen {
			if metric < entry.Metric {
				entry.Metric = metric
				entry.NextHopIP = nextHopIP
				entry.OutInterface = outPort 
				return true
			}
			return false
		}
	}

	// Jika belum ada, tambahkan rute baru
	r.RoutingTable = append(r.RoutingTable, layer3.RoutingTableEntry{
		DestNetwork:  network,
		PrefixLen:    prefixLen,
		NextHopIP:    nextHopIP,
		OutInterface: outPort,
		Metric:       metric,
	})
	return true
}

func (r *Router) SendIPPacket(destIP string, packet *layer3.IPPacket) {
	r.RoutePacket(0, 0, packet) // Simplified untuk router mengirim paketnya sendiri
}

func (r *Router) SendBroadcastIPPacket(packet *layer3.IPPacket) {
	// Kirim ke semua interface aktif
	for port, iface := range r.Interfaces {
		if l3iface, ok := iface.(*core.L3Interface); ok && l3iface.GetLink() != nil {
			r.sendIPv4Frame(port, l3iface.VlanID, "ff:ff:ff:ff:ff:ff", packet.ToBytes())
		}
	}
}

// Implementasi udpSocketRegistrar agar layer4.UDPSocket bisa Bind()
func (r *Router) RegisterUDPSocket(socket *layer4.UDPSocket) error {
	_, port := socket.GetLocalAddr()
	r.UDPSockets[port] = socket
	return nil
}

func (r *Router) UnregisterUDPSocket(port uint16) {
	delete(r.UDPSockets, port)
}

// Implementasi method agar Router memenuhi interface layer7.RIPRouter
func (r *Router) GetLocalIPv4() string {
    // Cari interface pertama yang punya IP address
    for i := 1; i <= len(r.Interfaces); i++ {
        iface, ok := r.Interfaces[i].(*core.L3Interface)
        if ok && iface.IpAddress != "" {
            // Gunakan fungsi utility yang sudah ada
            return utils.NormalizeIPv4Address(iface.IpAddress)
        }
    }
    return "0.0.0.0" // Nilai default jika tidak ada IP
}

package app

import (
	"fmt"
	"magi/devices"
	"magi/layer3"
	"magi/layer4"
	"magi/layer7"
	"magi/utils"
	"math/rand"
	"strings"
	"sync"
	"time"
)

// Tabel Ephemeral Port
var (
	portTableMutex  sync.Mutex
	activeHostPorts = make(map[string]map[uint16]bool)
)

// Mencari dan mem-booking port kosong untuk sebuah Host
func allocateEphemeralPort(hostName string) (uint16, error) {
	portTableMutex.Lock()
	defer portTableMutex.Unlock()

	if activeHostPorts[hostName] == nil {
		activeHostPorts[hostName] = make(map[uint16]bool)
	}

	minPort := 49152
	maxPort := 65535

	// Cari port secara acak, maksimal percobaan sesuai jumlah range port
	for i := 0; i < (maxPort - minPort + 1); i++ {
		port := uint16(rand.Intn(maxPort-minPort+1) + minPort)
		if !activeHostPorts[hostName][port] {
			activeHostPorts[hostName][port] = true // Booking port!
			return port, nil
		}
	}
	return 0, fmt.Errorf("semua ephemeral port pada %s penuh", hostName)
}

// Mlepaskan booking port setelah koneksi selesai
func freeEphemeralPort(hostName string, port uint16) {
	portTableMutex.Lock()
	defer portTableMutex.Unlock()
	if activeHostPorts[hostName] != nil {
		delete(activeHostPorts[hostName], port)
	}
}

func (s *State) Ping(hostName string, targetIp string) string {
	node, exists := s.Nodes[hostName]
	if !exists {
		return fmt.Sprintf("host %s tidak ditemukan", hostName)
	}

	host, ok := node.(*devices.Host)
	if !ok {
		return fmt.Sprintf("%s bukan host", hostName)
	}

	// Validate target IP
	normalizedTargetIP := utils.NormalizeIPv4Address(targetIp)
	if _, valid := utils.IPv4ToUint32(normalizedTargetIP); !valid {
		return fmt.Sprintf("Invalid IP address: %s", targetIp)
	}
	if normalizedTargetIP == host.GetLocalIPv4() {
		return fmt.Sprintf("Reply from %s: bytes=%d time=0.00ms", normalizedTargetIP, len("ping"))
	}
	before := host.GetICMPEchoReplyCount(normalizedTargetIP)
	eventBefore := host.GetICMPEventCount()

	icmp := &layer3.ICMPMessage{
		Type:    layer3.ICMPTypeEchoRequest,
		Code:    0,
		Payload: []byte("ping"),
	}

	packet := &layer3.IPPacket{
		VersionIHL: 0x45,
		TTL:        64,
		Protocol:   1,
		SourceIP:   host.GetLocalIPv4(), // refactor
		DestIP:     normalizedTargetIP,
		Payload:    icmp.ToBytes(),
	}

	start := time.Now()
	host.SendLayer3Packet(normalizedTargetIP, packet.ToBytes())
	rtt := time.Since(start)

	after := host.GetICMPEchoReplyCount(normalizedTargetIP)
	if after > before {
		return fmt.Sprintf("Reply from %s: bytes=%d time=%.2fms", normalizedTargetIP, len(icmp.Payload), float64(rtt.Microseconds())/1000.0)
	}

	for _, event := range host.GetICMPEventsFrom(eventBefore) {
		if event.Type == layer3.ICMPTypeDestinationUnreachable {
			return fmt.Sprintf("Reply from %s: Destination Unreachable", event.SourceIP)
		}
		if event.Type == layer3.ICMPTypeTimeExceeded {
			return fmt.Sprintf("Reply from %s: Time Exceeded", event.SourceIP)
		}
	}

	return fmt.Sprintf("Request timed out for %s", normalizedTargetIP)
}

func (s *State) TraceRoute(hostName string, targetIp string) string {
	node, exists := s.Nodes[hostName]
	if !exists {
		return fmt.Sprintf("host %s tidak ditemukan", hostName)
	}

	host, ok := node.(*devices.Host)
	if !ok {
		return fmt.Sprintf("%s bukan host", hostName)
	}

	normalizedTargetIP := utils.NormalizeIPv4Address(targetIp)
	lines := make([]string, 0, 10)
	lines = append(lines, fmt.Sprintf("%-10s %-18s %s", "No.", "IP Address", "RTT"))
	lines = append(lines, fmt.Sprintf("%-10s %-18s %s", "---", "------------------", "----"))

	for ttl := 1; ttl <= 8; ttl++ {
		beforeReply := host.GetICMPEchoReplyCount(normalizedTargetIP)
		beforeEvents := host.GetICMPEventCount()

		icmp := &layer3.ICMPMessage{
			Type:    layer3.ICMPTypeEchoRequest,
			Code:    0,
			Payload: []byte("trace"),
		}

		packet := &layer3.IPPacket{
			VersionIHL: 0x45,
			TTL:        uint8(ttl),
			Protocol:   1,
			SourceIP:   host.GetLocalIPv4(),
			DestIP:     normalizedTargetIP,
			Payload:    icmp.ToBytes(),
		}

		start := time.Now()
		host.SendLayer3Packet(normalizedTargetIP, packet.ToBytes())

		// Small delay to allow packet processing through the network
		time.Sleep(10 * time.Millisecond)
		rtt := float64(time.Since(start).Microseconds()) / 1000.0

		if host.GetICMPEchoReplyCount(normalizedTargetIP) > beforeReply {
			lines = append(lines, fmt.Sprintf("%d  %s  %.2fms", ttl, normalizedTargetIP, rtt))
			break
		}

		events := host.GetICMPEventsFrom(beforeEvents)
		hop := "*"
		stop := false
		for _, event := range events {
			if event.Type == layer3.ICMPTypeTimeExceeded {
				hop = event.SourceIP
				break
			}
			if event.Type == layer3.ICMPTypeDestinationUnreachable {
				hop = event.SourceIP + " !N"
				stop = true
				break
			}
		}

		if hop == "*" {
			lines = append(lines, fmt.Sprintf("%-10d %-18s %.2fms", ttl, "*", rtt))
		} else {
			lines = append(lines, fmt.Sprintf("%-10d %-18s %.2fms", ttl, hop, rtt))
		}

		if stop {
			break
		}
	}

	return strings.Join(lines, "\n")
}

func (s *State) TcpConnect(hostName string, targetIP string, portNumber int) (string, error) {
	node, exists := s.Nodes[hostName]
	if !exists {
		return "", fmt.Errorf("Host %s not found", hostName)
	}

	host, ok := node.(*devices.Host)
	if !ok {
		return "", fmt.Errorf("Host %s is not a host", hostName)
	}

	// Get TCP handler from protocol handlers
	handler, exists := host.ProtocolHandlers[layer3.IPProtocolTCP]
	if !exists {
		return "", fmt.Errorf("TCP not registered on %s", hostName)
	}

	tcpHandler, ok := handler.(*layer4.TCPHandler)
	if !ok {
		return "", fmt.Errorf("Invalid TCP handler type on %s", hostName)
	}

	// Cari port kosong dari tabel
	randomSourcePort, err := allocateEphemeralPort(hostName)
	if err != nil {
		return "", err
	}

	// Memastikan port dilepas kembali
	defer freeEphemeralPort(hostName, randomSourcePort)

	// Connect them together
	result, err := tcpHandler.InitiateConnect(
		host,
		host.GetLocalIPv4(),
		targetIP,
		randomSourcePort, 
		uint16(portNumber),
	)

	if err != nil {
		return "", err
	}

	return result, nil
}

func (s *State) HttpGet(hostName string, url string) string {
	node, exists := s.Nodes[hostName]
	if !exists {
		return fmt.Sprintf("host %s tidak ditemukan", hostName)
	}

	_, ok := node.(*devices.Host)
	if !ok {
		return fmt.Sprintf("%s bukan host", hostName)
	}

	target := strings.TrimSpace(url)
	target = strings.TrimPrefix(target, "http://")
	target = strings.TrimPrefix(target, "https://")
	if idx := strings.Index(target, "/"); idx >= 0 {
		target = target[:idx]
	}
	target = utils.NormalizeIPv4Address(target)

	if _, valid := utils.IPv4ToUint32(target); !valid {
		return fmt.Sprintf("HTTP GET belum mendukung URL domain langsung: %s", url)
	}

	host := node.(*devices.Host)

	resp, err := layer7.HttpGet(host, target, "/")
	if err != nil {
		return fmt.Sprintf("HTTP GET gagal: %v", err)
	}
	return resp
}

func (s *State) HttpServerStart(hostName string, fileName string) string {
	node, exists := s.Nodes[hostName]
	if !exists {
		return fmt.Sprintf("host %s tidak ditemukan", hostName)
	}
	host, ok := node.(*devices.Host)
	if !ok {
		return fmt.Sprintf("%s bukan host", hostName)
	}

	if _, exists := s.HTTPServers[hostName]; exists {
		return fmt.Sprintf("HTTP server pada %s sudah aktif", hostName)
	}

	server, err := layer7.NewHTTPServer(host)
	if err != nil {
		return fmt.Sprintf("HTTP server gagal dijalankan: %v", err)
	}
	server.Start()
	s.HTTPServers[hostName] = server
	return fmt.Sprintf("HTTP server aktif di %s:80", host.GetLocalIPv4())
}

func (s *State) HttpServerStop(hostName string) string {
	if srv, ok := s.HTTPServers[hostName]; ok {
		srv.Stop()
		delete(s.HTTPServers, hostName)
		return fmt.Sprintf("HTTP server di %s dihentikan", hostName)
	}
	return fmt.Sprintf("HTTP server pada %s tidak aktif", hostName)
}

func (s *State) DnsServerStart(hostName string) string {
	node, exists := s.Nodes[hostName]
	if !exists {
		return fmt.Sprintf("host %s tidak ditemukan", hostName)
	}

	host, ok := node.(*devices.Host)
	if !ok {
		return fmt.Sprintf("%s bukan host", hostName)
	}

	if _, exists := s.DNSServers[hostName]; exists {
		return fmt.Sprintf("DNS server pada %s sudah aktif", hostName)
	}

	server, err := layer7.NewDNSServer(host, nil)
	if err != nil {
		return fmt.Sprintf("DNS server gagal dijalankan: %v", err)
	}

	s.DNSServers[hostName] = server

	return fmt.Sprintf("DNS server aktif di %s:53 dengan %d record", host.GetLocalIPv4(), len(server.Domains()))
}

func (s *State) DhcpServerStart(hostName string) string {
	node, exists := s.Nodes[hostName]
	if !exists {
		return fmt.Sprintf("host %s tidak ditemukan", hostName)
	}

	host, ok := node.(*devices.Host)
	if !ok {
		return fmt.Sprintf("%s bukan host", hostName)
	}

	if _, exists := s.DHCPServers[hostName]; exists {
		return fmt.Sprintf("DHCP server pada %s sudah aktif", hostName)
	}

	server, err := layer7.NewDHCPServer(host, nil)
	if err != nil {
		return fmt.Sprintf("DHCP server gagal dijalankan: %v", err)
	}

	s.DHCPServers[hostName] = server

	return fmt.Sprintf("DHCP server aktif di %s:67", host.GetLocalIPv4())
}

func (s *State) DnsResolve(hostName string, serverIP string, domain string) string {
	node, exists := s.Nodes[hostName]
	if !exists {
		return fmt.Sprintf("host %s tidak ditemukan", hostName)
	}

	host, ok := node.(*devices.Host)
	if !ok {
		return fmt.Sprintf("%s bukan host", hostName)
	}

	client := layer7.NewDNSClient(host, serverIP)
	resolvedIP, err := client.Resolve(domain)
	if err != nil {
		return fmt.Sprintf("DNS resolve gagal: %v", err)
	}

	return fmt.Sprintf("%s -> %s", domain, resolvedIP)
}

func (s *State) DhcpDiscover(hostName string) string {
	node, exists := s.Nodes[hostName]
	if !exists {
		return fmt.Sprintf("host %s tidak ditemukan", hostName)
	}

	host, ok := node.(*devices.Host)
	if !ok {
		return fmt.Sprintf("%s bukan host", hostName)
	}

	client := layer7.NewDHCPClient(host)
	offeredIP, err := client.Discover()
	if err != nil {
		return fmt.Sprintf("DHCP discovery gagal: %v", err)
	}

	if err := s.SetIp(hostName, 1, offeredIP+"/24"); err != nil {
		return fmt.Sprintf("DHCP discovery berhasil, set IP gagal: %v", err)
	}

	return fmt.Sprintf("DHCP berhasil: %s mendapatkan IP %s/24", hostName, offeredIP)
}

// GetTCPHandler retrieves TCP handler from a host
func (s *State) GetTCPHandler(hostName string) *layer4.TCPHandler {
	node, exists := s.Nodes[hostName]
	if !exists {
		return nil
	}
	host, ok := node.(*devices.Host)
	if !ok {
		return nil
	}
	handler, exists := host.ProtocolHandlers[layer3.IPProtocolTCP]
	if !exists {
		return nil
	}
	tcpHandler, ok := handler.(*layer4.TCPHandler)
	if !ok {
		return nil
	}
	return tcpHandler
}

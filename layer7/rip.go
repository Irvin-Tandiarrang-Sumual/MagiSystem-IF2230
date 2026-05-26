package layer7

import (
	"fmt"
	"magi/layer3"
	"magi/layer4"
	"magi/utils"
	"strconv"
	"strings"
)

// Interface agar RIP bisa mengontrol Router tanpa menyebabkan cyclic import
type RIPRouter interface {
	layer3.HostContext
	GetName() string
	GetRoutingTable() []layer3.RoutingTableEntry
	AddOrUpdateRoute(network string, prefixLen int, nextHopIP string, outPort int, metric int) bool
}

type RIPServer struct {
	router RIPRouter
	socket *layer4.UDPSocket
}

func NewRIPServer(router RIPRouter) *RIPServer {
	s := &RIPServer{
		router: router,
		socket: layer4.NewUDPSocket(router),
	}
	return s
}

func (s *RIPServer) Start() error {
	// RIP berjalan di UDP Port 520
	localIP := s.router.GetLocalIPv4()
	if localIP == "0.0.0.0" {
		localIP = ""
	}
	err := s.socket.Bind(localIP, 520)
	if err != nil {
		return err
	}
	s.socket.SetReceiveHandler(s.handleReceive)
	return nil
}

// Broadcast memicu router untuk mengirimkan rutenya ke tetangga
func (s *RIPServer) Broadcast() {
	var routes []string
	for _, entry := range s.router.GetRoutingTable() {
		if entry.DestNetwork == "0.0.0.0" {
			continue // Jangan sebarkan default route
		}
		routes = append(routes, fmt.Sprintf("%s/%d|%d", entry.DestNetwork, entry.PrefixLen, entry.Metric))
	}
	
	if len(routes) == 0 {
		return
	}

	payloadStr := "RIPv2;" + strings.Join(routes, ";")
	
	// Kirim ke Broadcast IP menggunakan UDP Socket
	_ = s.socket.SendTo([]byte(payloadStr), "255.255.255.255", 520)
}

func (s *RIPServer) findOutInterfaceForIP(ip string) int {
	for _, entry := range s.router.GetRoutingTable() {
		if entry.NextHopIP != "" {
			continue
		}
		cidr := fmt.Sprintf("%s/%d", entry.DestNetwork, entry.PrefixLen)
		if utils.IPInCIDR(ip, cidr) {
			return entry.OutInterface
		}
	}
	return 0
}

func (s *RIPServer) handleReceive(payload []uint8, srcIP string, srcPort uint16) {
	ripData := string(payload)
	parts := strings.Split(ripData, ";")
	if len(parts) == 0 || parts[0] != "RIPv2" {
		return
	}

	for i := 1; i < len(parts); i++ {
		routeInfo := strings.Split(parts[i], "|")
		if len(routeInfo) != 2 {
			continue
		}

		cidr := routeInfo[0]
		metric, _ := strconv.Atoi(routeInfo[1])
		newMetric := metric + 1 // Tambah 1 lompatan karena melewati kabel

		if newMetric >= 16 {
			continue // Hop maksimal tercapai
		}

		network, prefixLen, valid := utils.ParseCIDR(cidr)
		if !valid {
			continue
		}

		// Tentukan interface output yang menuju neighbor srcIP
		outPort := s.findOutInterfaceForIP(srcIP)
		updated := s.router.AddOrUpdateRoute(network, prefixLen, srcIP, outPort, newMetric)
		if updated {
			fmt.Printf("[RIPv2] %s memperbarui/mempelajari rute ke %s (via %s, Hop: %d)\n", s.router.GetName(), cidr, srcIP, newMetric)
		}
	}
}
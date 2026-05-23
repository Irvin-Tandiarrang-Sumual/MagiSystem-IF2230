package layer7

import (
	"fmt"
	"magi/devices"
	"sort"
	"strings"
)

type DNSServer struct {
	host    *devices.Host
	socket  *MagiSocket
	records map[string]string
}

func NewDNSServer(host *devices.Host, records map[string]string) (*DNSServer, error) {
	if records == nil {
		records = map[string]string{
			"www.magi.com": "192.168.1.10",
		}
	}

	normalized := make(map[string]string, len(records))
	for domain, ip := range records {
		normalized[strings.ToLower(strings.TrimSpace(domain))] = strings.TrimSpace(ip)
	}

	socket := NewMagiSocket(host, AF_INET, SOCK_DGRAM)
	if err := socket.Bind("0.0.0.0", 53); err != nil {
		return nil, err
	}

	server := &DNSServer{
		host:    host,
		socket:  socket,
		records: normalized,
	}
	socket.SetUDPReceiveHandler(server.handleQuery)
	return server, nil
}

func (s *DNSServer) handleQuery(payload []uint8, srcIP string, srcPort uint16) {
	domain := strings.ToLower(strings.TrimSpace(string(payload)))
	if domain == "" {
		return
	}

	answer := s.records[domain]
	_ = s.socket.SendTo([]byte(answer), srcIP, srcPort)
}

func (s *DNSServer) Records() map[string]string {
	result := make(map[string]string, len(s.records))
	for domain, ip := range s.records {
		result[domain] = ip
	}
	return result
}

func (s *DNSServer) Domains() []string {
	domains := make([]string, 0, len(s.records))
	for domain := range s.records {
		domains = append(domains, domain)
	}
	sort.Strings(domains)
	return domains
}

type DNSClient struct {
	host     *devices.Host
	serverIP string
}

var nextDNSClientPort uint16 = 40000

func NewDNSClient(host *devices.Host, serverIP string) *DNSClient {
	return &DNSClient{host: host, serverIP: serverIP}
}

func (c *DNSClient) Resolve(domain string) (string, error) {
	socket := NewMagiSocket(c.host, AF_INET, SOCK_DGRAM)
	if err := socket.Bind(c.host.GetLocalIPv4(), nextDNSPort()); err != nil {
		return "", err
	}
	defer socket.Close()

	if err := socket.SendTo([]byte(strings.TrimSpace(domain)), c.serverIP, 53); err != nil {
		return "", err
	}

	payload, err := socket.Recv(512)
	if err != nil {
		return "", err
	}

	answer := strings.TrimSpace(string(payload))
	if answer == "" {
		return "", fmt.Errorf("[DNS] domain %s tidak ditemukan", domain)
	}

	return answer, nil
}

func nextDNSPort() uint16 {
	nextDNSClientPort++
	if nextDNSClientPort < 40000 {
		nextDNSClientPort = 40000
	}
	return nextDNSClientPort
}

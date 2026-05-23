package layer7

import (
	"fmt"
	"magi/devices"
	"magi/utils"
	"strings"
)

const (
	DHCPMessageDiscover uint8 = 1
	DHCPMessageOffer    uint8 = 2
	DHCPMessageRequest  uint8 = 3
	DHCPMessageAck      uint8 = 4
)

type DHCPMessage struct {
	MessageType uint8
	SenderMAC   string
	OfferedIP   string
}

func (m *DHCPMessage) ToBytes() []byte {
	data := make([]byte, 11)
	data[0] = m.MessageType

	macBytes, _ := utils.MacStringToBytes(m.SenderMAC)
	ipBytes, _ := utils.IPv4StringToBytes(utils.NormalizeIPv4Address(m.OfferedIP))
	copy(data[1:7], macBytes)
	copy(data[7:11], ipBytes)
	return data
}

func (m *DHCPMessage) FromBytes(data []byte) error {
	if len(data) < 11 {
		return fmt.Errorf("[DHCP] message terlalu pendek")
	}

	m.MessageType = data[0]
	m.SenderMAC = utils.MacBytesToString(data[1:7])
	m.OfferedIP = utils.IPv4BytesToString(data[7:11])
	return nil
}

type DHCPServer struct {
	host    *devices.Host
	socket  *MagiSocket
	pool    []string
	leases  map[string]string
	offered map[string]string
	next    int
}

func defaultDHCPPool() []string {
	pool := make([]string, 0, 50)
	for i := 100; i < 150; i++ {
		pool = append(pool, fmt.Sprintf("192.168.1.%d", i))
	}
	return pool
}

func NewDHCPServer(host *devices.Host, pool []string) (*DHCPServer, error) {
	if len(pool) == 0 {
		pool = defaultDHCPPool()
	}

	socket := NewMagiSocket(host, AF_INET, SOCK_DGRAM)
	if err := socket.Bind("0.0.0.0", 67); err != nil {
		return nil, err
	}

	server := &DHCPServer{
		host:    host,
		socket:  socket,
		pool:    pool,
		leases:  make(map[string]string),
		offered: make(map[string]string),
	}
	socket.SetUDPReceiveHandler(server.handleDatagram)
	return server, nil
}

func (s *DHCPServer) handleDatagram(payload []uint8, srcIP string, srcPort uint16) {
	_ = srcIP
	_ = srcPort

	message := &DHCPMessage{}
	if err := message.FromBytes(payload); err != nil {
		return
	}

	clientMAC := strings.ToLower(message.SenderMAC)
	switch message.MessageType {
	case DHCPMessageDiscover:
		assignedIP, ok := s.allocateIP(clientMAC)
		if !ok {
			return
		}
		s.offered[clientMAC] = assignedIP
		offer := &DHCPMessage{
			MessageType: DHCPMessageOffer,
			SenderMAC:   message.SenderMAC,
			OfferedIP:   assignedIP,
		}
		_ = s.socket.SendTo(offer.ToBytes(), "255.255.255.255", 68)

	case DHCPMessageRequest:
		assignedIP := message.OfferedIP
		if assignedIP == "0.0.0.0" || assignedIP == "" {
			assignedIP = s.offered[clientMAC]
		}
		if assignedIP == "" {
			return
		}
		s.leases[clientMAC] = assignedIP
		delete(s.offered, clientMAC)

		ack := &DHCPMessage{
			MessageType: DHCPMessageAck,
			SenderMAC:   message.SenderMAC,
			OfferedIP:   assignedIP,
		}
		_ = s.socket.SendTo(ack.ToBytes(), "255.255.255.255", 68)
	}
}

func (s *DHCPServer) allocateIP(clientMAC string) (string, bool) {
	if ip, ok := s.leases[clientMAC]; ok {
		return ip, true
	}
	if ip, ok := s.offered[clientMAC]; ok {
		return ip, true
	}

	for attempts := 0; attempts < len(s.pool); attempts++ {
		candidate := s.pool[(s.next+attempts)%len(s.pool)]
		if !s.ipInUse(candidate) {
			s.next = (s.next + attempts + 1) % len(s.pool)
			return candidate, true
		}
	}

	return "", false
}

func (s *DHCPServer) ipInUse(ip string) bool {
	for _, leasedIP := range s.leases {
		if leasedIP == ip {
			return true
		}
	}
	for _, offeredIP := range s.offered {
		if offeredIP == ip {
			return true
		}
	}
	return false
}

type DHCPClient struct {
	host *devices.Host
}

func NewDHCPClient(host *devices.Host) *DHCPClient {
	return &DHCPClient{host: host}
}

func (c *DHCPClient) Discover() (string, error) {
	iface := c.host.GetInterface(1)
	if iface == nil {
		return "", fmt.Errorf("[DHCP] interface utama tidak ditemukan")
	}

	socket := NewMagiSocket(c.host, AF_INET, SOCK_DGRAM)
	if err := socket.Bind("0.0.0.0", 68); err != nil {
		return "", err
	}
	defer socket.Close()

	clientMAC := iface.MacAddress
	discover := &DHCPMessage{
		MessageType: DHCPMessageDiscover,
		SenderMAC:   clientMAC,
	}
	if err := socket.SendTo(discover.ToBytes(), "255.255.255.255", 67); err != nil {
		return "", err
	}

	offer, err := c.waitForMessage(socket, DHCPMessageOffer, clientMAC)
	if err != nil {
		return "", err
	}

	request := &DHCPMessage{
		MessageType: DHCPMessageRequest,
		SenderMAC:   clientMAC,
		OfferedIP:   offer.OfferedIP,
	}
	if err := socket.SendTo(request.ToBytes(), "255.255.255.255", 67); err != nil {
		return "", err
	}

	ack, err := c.waitForMessage(socket, DHCPMessageAck, clientMAC)
	if err != nil {
		return "", err
	}

	if ack.OfferedIP == "" {
		return "", fmt.Errorf("[DHCP] server tidak mengembalikan IP")
	}

	return ack.OfferedIP, nil
}

func (c *DHCPClient) waitForMessage(socket *MagiSocket, expectedType uint8, clientMAC string) (*DHCPMessage, error) {
	for attempts := 0; attempts < 16; attempts++ {
		payload, err := socket.Recv(512)
		if err != nil {
			return nil, err
		}

		message := &DHCPMessage{}
		if err := message.FromBytes(payload); err != nil {
			continue
		}

		if message.MessageType != expectedType {
			continue
		}
		if !strings.EqualFold(message.SenderMAC, clientMAC) {
			continue
		}

		return message, nil
	}

	return nil, fmt.Errorf("[DHCP] tidak menerima respons yang diharapkan")
}

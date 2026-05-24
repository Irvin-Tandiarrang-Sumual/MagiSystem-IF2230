package layer4

import "errors"

// For mapping connection keys to sockets, and listener keys to sockets

type ConnectionKey struct {
	SrcIP, DstIP     string
	SrcPort, DstPort uint16
}

type ListenKey struct {
	IP   string
	Port uint16
}

// TCPSocketManager for knooling TCP sockets, listeners, and connections

type TCPSocketManager struct {
	listeners map[ListenKey]*TCPSocket
	connects  map[ConnectionKey]*TCPSocket
	sockets   []*TCPSocket
}

func NewTCPSocketManager() *TCPSocketManager {
	return &TCPSocketManager{
		listeners: make(map[ListenKey]*TCPSocket),
		connects:  make(map[ConnectionKey]*TCPSocket),
		sockets:   make([]*TCPSocket, 0),
	}
}

func (m *TCPSocketManager) CreateSocket() *TCPSocket {
	s := NewTCPSocket()
	m.sockets = append(m.sockets, s)
	return s
}

func (m *TCPSocketManager) RegisterListener(ip string, port uint16, s *TCPSocket) error {
	key := ListenKey{IP: ip, Port: port}
	if _, exists := m.listeners[key]; exists {
		return errors.New("port already in use")
	}
	m.listeners[key] = s
	return nil
}

func (m *TCPSocketManager) FindListener(ip string, port uint16) *TCPSocket {
	return m.listeners[ListenKey{IP: ip, Port: port}]
}

func (m *TCPSocketManager) UnregisterListener(ip string, port uint16) {
	delete(m.listeners, ListenKey{IP: ip, Port: port})
}

func (m *TCPSocketManager) RegisterConnection(key ConnectionKey, s *TCPSocket) {
	m.connects[key] = s
}

func (m *TCPSocketManager) UnregisterConnection(key ConnectionKey) {
	delete(m.connects, key)
}

func (m *TCPSocketManager) FindConnection(key ConnectionKey) *TCPSocket {
	return m.connects[key]
}

// FindByDest tries to find connection by destination fields
func (m *TCPSocketManager) FindByDest(dstIP string, dstPort, srcPort uint16, srcIP string) *TCPSocket {
	// Try reverse (server-side)
	key := ConnectionKey{SrcIP: dstIP, SrcPort: dstPort, DstIP: srcIP, DstPort: srcPort}
	if s, ok := m.connects[key]; ok {
		return s
	}
	// Try forward (client-side)
	key.SrcIP, key.DstIP = srcIP, dstIP
	key.SrcPort, key.DstPort = srcPort, dstPort
	if s, ok := m.connects[key]; ok {
		return s
	}
	return nil
}

func (m *TCPSocketManager) GetAllSockets() []*TCPSocket {
	res := make([]*TCPSocket, len(m.sockets))
	copy(res, m.sockets)
	return res
}

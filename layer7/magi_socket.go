package layer7

import (
	"errors"
	"magi/devices"
	"magi/layer4"
)

type AddressFamily int
type SocketType int

const (
	AF_INET AddressFamily = 2
)

const (
	SOCK_STREAM SocketType = 1 // TCP
	SOCK_DGRAM  SocketType = 2 // UDP
)

type MagiSocket struct {
	node *devices.Host

	family     AddressFamily
	typeSocket SocketType

	// Pointer ke L4
	tcp *layer4.TCPSocket
	udp *layer4.UDPSocket
}

func NewMagiSocket(node *devices.Host, family AddressFamily, typeSocket SocketType) *MagiSocket {
	sock := &MagiSocket{
		node:       node,
		family:     family,
		typeSocket: typeSocket,
	}

	// Alokasi mesin Layer 4 sesuai tipe socket
	if typeSocket == SOCK_STREAM {
		sock.tcp = layer4.NewTCPSocket(node)
	} else if typeSocket == SOCK_DGRAM {
		sock.udp = layer4.NewUDPSocket(node)
	}

	return sock
}

func (s *MagiSocket) Bind(ip string, port uint16) error {
	if s.typeSocket == SOCK_STREAM && s.tcp != nil {
		return s.tcp.Bind(ip, port)
	} else if s.typeSocket == SOCK_DGRAM && s.udp != nil {
		return s.udp.Bind(ip, port)
	}
	return errors.New("tipe soket tidak valid")
}

func (s *MagiSocket) Listen(backlog int) error {
	if s.typeSocket != SOCK_STREAM || s.tcp == nil {
		return errors.New("listen hanya didukung pada SOCK_STREAM (TCP)")
	}
	return s.tcp.Listen(backlog)
}

func (s *MagiSocket) Accept() (*MagiSocket, error) {
	if s.typeSocket != SOCK_STREAM || s.tcp == nil {
		return nil, errors.New("accept hanya didukung pada SOCK_STREAM (TCP)")
	}
	
	// Memanggil Accept dari TCP L4 yang mengembalikan koneksi baru
	newTCPConn, err := s.tcp.Accept()
	if err != nil {
		return nil, err
	}

	// Wrap koneksi TCP klien yang baru ke dalam MagiSocket baru
	clientSocket := &MagiSocket{
		node:       s.node,
		family:     s.family,
		typeSocket: s.typeSocket,
		tcp:        newTCPConn,
	}
	return clientSocket, nil
}

func (s *MagiSocket) Connect(ip string, port uint16) error {
	if s.typeSocket == SOCK_STREAM && s.tcp != nil {
		return s.tcp.Connect(ip, port) // TCP 3-Way Handshake
	}
	if s.typeSocket == SOCK_DGRAM && s.udp != nil {
		return s.udp.Connect(ip, port) // UDP Set Remote IP/Port
	}
	return errors.New("tipe soket tidak valid")
}

func (s *MagiSocket) Send(data []byte) error {
	if s.typeSocket == SOCK_STREAM && s.tcp != nil {
		return s.tcp.Send(data) // TCP Data Stream
	} else if s.typeSocket == SOCK_DGRAM && s.udp != nil {
		return s.udp.Send(data) // UDP Datagram
	}
	return errors.New("tipe soket tidak valid")
}

func (s *MagiSocket) SendTo(data []byte, destIP string, destPort uint16) error {
	if s.typeSocket == SOCK_DGRAM && s.udp != nil {
		return s.udp.SendTo(data, destIP, destPort)
	}
	return errors.New("SendTo hanya didukung pada SOCK_DGRAM (UDP)")
}

func (s *MagiSocket) Recv(bufferSize int) ([]byte, error) {
	if s.typeSocket == SOCK_STREAM && s.tcp != nil {
		return s.tcp.Recv(bufferSize) // TCP Read Buffer
	} else if s.typeSocket == SOCK_DGRAM && s.udp != nil {
		return s.udp.Recv(bufferSize) // UDP Read Datagram
	}
	return nil, errors.New("tipe soket tidak valid")
}

func (s *MagiSocket) SetUDPReceiveHandler(handler func(payload []byte, srcIP string, srcPort uint16)) {
	if s.typeSocket == SOCK_DGRAM && s.udp != nil {
		s.udp.SetReceiveHandler(handler)
	}
}

func (s *MagiSocket) Close() error {
	if s.typeSocket == SOCK_STREAM && s.tcp != nil {
		return s.tcp.Close() // TCP 4-Way Teardown
	} else if s.typeSocket == SOCK_DGRAM && s.udp != nil {
		return s.udp.Close() // UDP Clean up
	}
	return nil
}
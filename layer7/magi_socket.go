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
		sock.tcp = layer4.NewTCPSocket()
	} else if typeSocket == SOCK_DGRAM {
		sock.udp = layer4.NewUDPSocket(node)
	}

	return sock
}

func (s *MagiSocket) Bind(ip string, port uint16) error {
	if s.typeSocket == SOCK_STREAM && s.tcp != nil {
		return s.tcp.Listen(ip, port)
	} else if s.typeSocket == SOCK_DGRAM && s.udp != nil {
		return s.udp.Bind(ip, port)
	}
	return errors.New("tipe soket tidak valid")
}

func (s *MagiSocket) Listen(backlog int) error {
	if s.typeSocket != SOCK_STREAM || s.tcp == nil {
		return errors.New("listen hanya didukung pada SOCK_STREAM (TCP)")
	}
	_ = backlog
	return nil
}

func (s *MagiSocket) Accept() (*MagiSocket, error) {
	if s.typeSocket != SOCK_STREAM || s.tcp == nil {
		return nil, errors.New("accept hanya didukung pada SOCK_STREAM (TCP)")
	}

	// Wrapper TCP saat ini belum menyediakan accept queue terpisah.
	// Kembalikan socket baru agar API tetap kompatibel.
	clientSocket := &MagiSocket{
		node:       s.node,
		family:     s.family,
		typeSocket: s.typeSocket,
		tcp:        layer4.NewTCPSocket(),
	}
	return clientSocket, nil
}

func (s *MagiSocket) Connect(ip string, port uint16) error {
	if s.typeSocket == SOCK_STREAM && s.tcp != nil {
		return s.tcp.Connect(s.node.GetLocalIPv4(), ip, 12345, port) // TCP 3-Way Handshake
	}
	if s.typeSocket == SOCK_DGRAM && s.udp != nil {
		return s.udp.Connect(ip, port) // UDP Set Remote IP/Port
	}
	return errors.New("tipe soket tidak valid")
}

func (s *MagiSocket) Send(data []byte) error {
	if s.typeSocket == SOCK_STREAM && s.tcp != nil {
		_, err := s.tcp.Send(data) // TCP Data Stream
		return err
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
		data, err := s.tcp.ReceiveFrom() // TCP Read Buffer
		if err != nil {
			return nil, err
		}
		if bufferSize > 0 && len(data) > bufferSize {
			return data[:bufferSize], nil
		}
		return data, nil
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
package layer7

import (
	"errors"
	"magi/devices"
	"magi/layer3"
	"magi/layer4"
	"sync/atomic"
	"time"
)

var tcpEphemeralCounter uint32 = 30000

func nextEphemeralTCPPort() uint16 {
	n := atomic.AddUint32(&tcpEphemeralCounter, 1)
	return uint16(30000 + ((n - 30000) % 30000))
}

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
		if err := s.tcp.Listen(ip, port); err != nil {
			return err
		}

		// Register listener in TCP handler manager so incoming SYNs are accepted
		if h, ok := s.node.ProtocolHandlers[layer3.IPProtocolTCP].(*layer4.TCPHandler); ok {
			_ = h.GetManager().RegisterListener(ip, port, s.tcp)
		}
		return nil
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

	handler, ok := s.node.ProtocolHandlers[layer3.IPProtocolTCP].(*layer4.TCPHandler)
	if !ok {
		return nil, errors.New("TCP handler tidak tersedia pada host")
	}

	manager := handler.GetManager()
	listenIP, listenPort := s.tcp.GetLocalAddr()

	for attempts := 0; attempts < 200; attempts++ {
		sockets := manager.GetAllSockets()
		for _, sock := range sockets {
			if sock == s.tcp {
				continue
			}
			lip, lport := sock.GetLocalAddr()
			
			if sock.IsAccepted() {
				continue
			}
			if lip == listenIP && lport == listenPort && sock.IsConnected() {
				sock.MarkAccepted()
				return &MagiSocket{node: s.node, family: s.family, typeSocket: s.typeSocket, tcp: sock}, nil
			}
		}
		time.Sleep(25 * time.Millisecond)
	}

	return nil, errors.New("accept timeout")
}

func (s *MagiSocket) Connect(ip string, port uint16) error {
	if s.typeSocket == SOCK_STREAM && s.tcp != nil {
		handler, ok := s.node.ProtocolHandlers[layer3.IPProtocolTCP].(*layer4.TCPHandler)
		if !ok {
			return errors.New("TCP handler tidak tersedia pada host")
		}

		localIP := s.node.GetLocalIPv4()
		var localPort uint16
		foundPort := false
		for i := 0; i < 200; i++ {
			candidate := nextEphemeralTCPPort()
			key := layer4.ConnectionKey{SrcIP: localIP, SrcPort: candidate, DstIP: ip, DstPort: port}
			if handler.GetManager().FindConnection(key) == nil {
				localPort = candidate
				foundPort = true
				break
			}
		}
		if !foundPort {
			return errors.New("gagal mengalokasikan ephemeral TCP source port")
		}
		// var localPort uint16 = 30000

		// Mulai pengiriman SYN (State -> SYN_SENT)
		_, err := handler.InitiateConnect(s.node, localIP, ip, localPort, port)
		if err != nil {
			return err
		}

		// Tunggu sampai paket SYN-ACK kembali dan state berubah jadi ESTABLISHED
		var conn *layer4.TCPSocket
		for i := 0; i < 200; i++ {
			conn = handler.GetManager().FindConnection(layer4.ConnectionKey{SrcIP: localIP, SrcPort: localPort, DstIP: ip, DstPort: port})
			
			// Hanya return access jika sudah ESTABLISHED
			if conn != nil && conn.GetState() == layer4.TCP_STATE_ESTABLISHED {
				s.tcp = conn
				return nil
			}
			if conn != nil && conn.GetState() == layer4.TCP_STATE_CLOSED {
				return errors.New("connection refused")
			}
			time.Sleep(20 * time.Millisecond)
		}

		return errors.New("timeout: gagal membangun koneksi TCP (Handshake belum selesai)")
	}
	if s.typeSocket == SOCK_DGRAM && s.udp != nil {
		return s.udp.Connect(ip, port)
	}
	return errors.New("tipe soket tidak valid")
}

func (s *MagiSocket) Send(data []byte) error {
	if s.typeSocket == SOCK_STREAM && s.tcp != nil {
		seg, err := s.tcp.Send(data) // build TCP segment
		if err != nil {
			return err
		}
		srcIP, _ := s.tcp.GetLocalAddr()
		dstIP, _ := s.tcp.GetRemoteAddr()
		seg.RecomputeChecksum(srcIP, dstIP)
		s.node.SendIPPacket(dstIP, &layer3.IPPacket{VersionIHL: 0x45, TTL: 64, Protocol: layer3.IPProtocolTCP, SourceIP: srcIP, DestIP: dstIP, Payload: seg.ToBytes()})
		return nil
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
		// Tunggu sampai data benar-benar tiba di buffer
		for i := 0; i < 200; i++ {
			data, err := s.tcp.ReceiveFrom()
			
			// Jika berhasil baca data
			if err == nil && len(data) > 0 {
				return data, nil
			}
			
			// Berhenti menunggu jika koneksi sudah diputus
			state := s.tcp.GetState()
			if state == layer4.TCP_STATE_CLOSED || state == layer4.TCP_STATE_TIMEWAIT {
				break
			}
			
			// Tunggu 50ms agar paket punya waktu lewat router
			time.Sleep(50 * time.Millisecond)
		}
		return nil, errors.New("recv timeout atau koneksi kosong")
		
	} else if s.typeSocket == SOCK_DGRAM && s.udp != nil {
		return s.udp.Recv(bufferSize)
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
		handler, ok := s.node.ProtocolHandlers[layer3.IPProtocolTCP].(*layer4.TCPHandler)
		if !ok {
			return errors.New("TCP handler tidak tersedia pada host")
		}
		return s.tcp.Close(handler.GetManager()) // TCP 4-Way Teardown
	} else if s.typeSocket == SOCK_DGRAM && s.udp != nil {
		return s.udp.Close() // UDP Clean up
	}
	return errors.New("tipe soket tidak valid")
}

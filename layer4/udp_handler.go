package layer4

import (
	"fmt"
	"magi/layer3"
)

type UDPHandler struct {
	sockets map[uint16]*UDPSocket
}

func NewUDPHandler() *UDPHandler {
	return &UDPHandler{
		sockets: make(map[uint16]*UDPSocket),
	}
}

func (h *UDPHandler) RegisterSocket(socket *UDPSocket) error {
	if socket == nil {
		return fmt.Errorf("[UDP] socket is nil")
	}
	if socket.localPort == 0 {
		return fmt.Errorf("[UDP] socket must be bound before registration")
	}
	if existing, ok := h.sockets[socket.localPort]; ok && existing != socket {
		return fmt.Errorf("[UDP] port %d already in use", socket.localPort)
	}
	h.sockets[socket.localPort] = socket
	return nil
}

func (h *UDPHandler) UnregisterSocket(port uint16) {
	delete(h.sockets, port)
}

func (h *UDPHandler) HandlePacket(host layer3.HostContext, packet *layer3.IPPacket) {
	segment := &UDPSegment{}
	if err := segment.FromBytes(packet.Payload); err != nil {
		return
	}

	if !segment.IsChecksumValid(packet.SourceIP, packet.DestIP) {
		return
	}

	socket, exists := h.sockets[segment.DestPort]
	if !exists || socket == nil {
		return
	}

	_ = host
	_ = socket.Enqueue(segment, packet.SourceIP)
}

package layer3

// This is a protocol handler so Host doesn't need to know about ICMP/TCP/UDP details
// and only need to call SendIPPacket with target IP and payload (which is the raw packet from protocol handler)
const (
	IPProtocolICMP = 1
	IPProtocolTCP  = 6
	IPProtocolUDP  = 17
)

type HostContext interface { // Interact with Host without using host idk
	GetLocalIPv4() string                           // Get the local IP address of the host (for reply packets)
	SendIPPacket(targetIP string, packet *IPPacket) // Send an IP packet to the target IP (Host will handle ARP resolution and next hop logic)
	SendBroadcastIPPacket(packet *IPPacket)         // Send an IP packet using Ethernet broadcast
}

type ProtocolHandler interface {
	// Handle an incoming IP packet. The host
	// context can be used to send replies if needed.
	HandlePacket(host HostContext, packet *IPPacket)
}

// For now, ICMPHandler is build in icmp.go, I am not sure where to put it.

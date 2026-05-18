package app

import (
	"fmt"
	"magi/layer2"
	"magi/layer3"
)

/*
Notes: masih belom tahu si perlu return atau engga h3h3
*/

func (s *State) Ping(hostName string, targetIp string) string {
	node, exists := s.Nodes[hostName]
	if !exists {
		return fmt.Sprintf("host %s tidak ditemukan", hostName)
	}

	host, ok := node.(*layer2.Host)
	if !ok {
		return fmt.Sprintf("%s bukan host", hostName)
	}

	normalizedTargetIP := layer2.NormalizeIPv4Address(targetIp)
	before := host.GetICMPEchoReplyCount(normalizedTargetIP)

	icmp := &layer3.ICMPMessage{
		Type:    8,
		Code:    0,
		Payload: []byte("ping"),
	}

	packet := &layer3.IPPacket{
		VersionIHL: 4,
		TTL:        64,
		Protocol:   1,
		SourceIP:   layer2.NormalizeIPv4Address(host.IpAddress),
		DestIP:     normalizedTargetIP,
		Payload:    icmp.ToBytes(),
	}

	host.SendLayer3Packet(normalizedTargetIP, packet.ToBytes())

	after := host.GetICMPEchoReplyCount(normalizedTargetIP)
	if after > before {
		return fmt.Sprintf("Reply from %s: bytes=%d", normalizedTargetIP, len(icmp.Payload))
	}

	return fmt.Sprintf("Request timed out for %s", normalizedTargetIP)
}

func (s *State) TraceRoute(hostName string, targetIp string) string {
	return "hai 2"
}

func (s *State) TcpConnect(hostName string, targetIp string, portNumber int) string {
	return "hai 3"
}

func (s *State) HttpGet(hostName string, url string) string {
	return "hai 4"
}

func (s *State) HttpServerStart(hostName string, fileName string) string {
	return "hai 5"
}

func (s *State) HttpServerStop(hostName string) string {
	return "hai 6"
}

func (s *State) DhcpDiscover(hostName string) string {
	return "hai 7"
}

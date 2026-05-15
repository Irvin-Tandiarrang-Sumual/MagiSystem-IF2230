package layer2

import (
	"magi/core"
)

type Host struct {
	*core.BaseNode
	IpAddress string
	Gateway   string
	ARPCache  *ARPCache
}

func NewHost(name string) *Host {
	h := &Host{
		BaseNode:  core.NewBaseNode(name),
		IpAddress: "",
		Gateway:   "",
		ARPCache:  nil,
	}
	return h
}
func (h *Host) SendLayer3Packet(targetIP string, l3Bytes []byte) {
	// Cek ARP Cache, jika hit -> Ethernet. Jika miss -> Queue & Broadcast ARP.
}

func (h *Host) HandleReceive(rawBytes []byte) {

}

func (h *Host) GetType() string {
	return "host"
}

var _ core.Node = (*Host)(nil)

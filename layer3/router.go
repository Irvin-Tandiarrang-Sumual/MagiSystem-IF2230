package layer3

import (
	"magi/core"
	"magi/utils"
)

type Router struct {
	*core.BaseNode // Embedded Node base struct
	RoutingTable   []RoutingTableEntry
	ARPCache       map[string]string
}

func NewRouter(name string) *Router {
	r := &Router{
		BaseNode:     core.NewBaseNode(name),
		RoutingTable: []RoutingTableEntry{},
		ARPCache:     make(map[string]string),
	}

	// Nambahin portnya bang, sekarang 4 dulu nanti ganti aja :D
	for i := 1; i <= 4; i++ {
		r.Interfaces[i] = &core.L3Interface{
			BaseInterface: core.NewBaseInterface(r, i),
			MacAddress:    utils.GenerateMacAddress(),
			IpAddress:     "",
		}
	}

	return r
}

func (r *Router) RoutePacket(inInterface core.Interface, packet IPPacket) {
	// 1. Decrement TTL & Recalculate Checksum
	// 2. Longest Prefix Match mencari rute di RoutingTable
	// 3. Resolusi MAC next_hop via ARP Cache. 4. Enkapsulasi ke Frame & Kirim
}

func (r *Router) HandleReceive(iface core.Interface, rawBytes []byte) {
	_ = iface
	_ = rawBytes
	return
}

func (r *Router) GetType() string {
	return "router"
}

var _ core.Node = (*Router)(nil)

package layer3

type RoutingTableEntry struct {
    DestNetwork  string // Format CIDR, contoh: "192.168.1.0/24"
    PrefixLen    int
    NextHopIP    string
    OutInterface int
}

type Router struct {
    core.BaseNode // Embedded Node base struct
    RoutingTable []RoutingTableEntry
    ARPCache     map[string]string
}

func (r *Router) RoutePacket(inInterface *Interface, packet IPPacket) {
    // 1. Decrement TTL & Recalculate Checksum
    // 2. Longest Prefix Match mencari rute di RoutingTable
    // 3. Resolusi MAC next_hop via ARP Cache. 4. Enkapsulasi ke Frame & Kirim
}

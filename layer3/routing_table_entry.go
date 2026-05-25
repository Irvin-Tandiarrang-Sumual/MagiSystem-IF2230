package layer3

type RoutingTableEntry struct {
	DestNetwork  string // Format CIDR, contoh: "192.168.1.0/24"
	PrefixLen    int
	NextHopIP    string
	OutInterface int
	Metric       int // (Hop Count)
}

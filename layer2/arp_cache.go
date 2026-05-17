// NOTE: This file haven't been tested.

package layer2

// To store mapping from IP to MAC and backwards.

// For now, it will contain internet addr, phys addr, and type.
type ARPCache struct {
	table map[string]string
	queue map[string][][]byte
}

func NewARPCache() *ARPCache {
	return &ARPCache{
		table: make(map[string]string),
		queue: make(map[string][][]byte),
	}
}

func (a *ARPCache) Insert(ip string, mac string) {
	a.table[ip] = mac
}

func (a *ARPCache) Lookup(ip string) (string, bool) {
	mac, ok := a.table[ip]
	return mac, ok
}

func (a *ARPCache) QueuePacket(ip string, data []byte) {
	a.queue[ip] = append(a.queue[ip], data)
}

func (a *ARPCache) PopQueuedPackets(ip string) [][]byte {
	packets := a.queue[ip]
	delete(a.queue, ip)
	return packets
}

func (a *ARPCache) Entries() map[string]string {
	out := make(map[string]string)
	for k, v := range a.table {
		out[k] = v
	}
	return out
}

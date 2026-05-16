package cli

import (
	"fmt"
	"sort"
	"magi/layer2"
	"magi/layer3"
)

/*
<router> route
Menampilkan Routing Table internal router.
*/
func (c *CLI) HandleRoute(args []string) {

}

/*
<switch> mac
Menampilkan MAC Address Table internal switch.
*/
func (c *CLI) HandleMac(args []string) {
	if len(args) < 1 {
		fmt.Println("[Error] Penggunaan: mac <switch_name>")
		return
	}

	name := args[0]
	node := c.state.GetNode(name)
	if node == nil {
		fmt.Printf("[Error] Node %s tidak ditemukan\n", name)
		return
	}

	sw, ok := node.(*layer2.Switch)
	if !ok {
		fmt.Printf("[Error] %s bukan switch\n", name)
		return
	}

	keys := make([]string, 0, len(sw.MacTable))
	for k := range sw.MacTable {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	fmt.Printf("MAC table for %s:\n", name)
	for _, mac := range keys {
		fmt.Printf("- %s -> port %d\n", mac, sw.MacTable[mac])
	}
}

/*
<host|router> arp
Menampilkan ARP Cache.
*/
func (c *CLI) HandleArp(args []string) {
	if len(args) < 1 {
		fmt.Println("[Error] Penggunaan: arp <host_or_router_name>")
		return
	}

	name := args[0]
	node := c.state.GetNode(name)
	if node == nil {
		fmt.Printf("[Error] Node %s tidak ditemukan\n", name)
		return
	}

	if h, ok := node.(*layer2.Host); ok {
		entries := h.ARPCache.Entries()
		if len(entries) == 0 {
			fmt.Println("(ARP cache kosong)")
			return
		}
		fmt.Printf("ARP cache for %s:\n", name)
		for ip, mac := range entries {
			fmt.Printf("- %s -> %s\n", ip, mac)
		}
		return
	}

	if r, ok := node.(*layer3.Router); ok {
		if len(r.ARPCache) == 0 {
			fmt.Println("(ARP cache kosong)")
			return
		}
		fmt.Printf("ARP cache for %s:\n", name)
		for ip, mac := range r.ARPCache {
			fmt.Printf("- %s -> %s\n", ip, mac)
		}
		return
	}

	fmt.Printf("[Error] %s bukan host atau router\n", name)
}

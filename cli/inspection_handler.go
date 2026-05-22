package cli

import "fmt"

/*
<router> route
Menampilkan Routing Table internal router.
*/
func (c *CLI) HandleRoute(args []string) {
	if len(args) < 1 {
		fmt.Println("[Error] Penggunaan: <router> route")
		return
	}
	fmt.Println(c.state.Route(args[0]))
}

/*
<switch> mac
Menampilkan MAC Address Table internal switch.
*/
func (c *CLI) HandleMac(args []string) {
	if len(args) < 1 {
		return
	}
	fmt.Println(c.state.Mac(args[0]))
}

/*
<host|router> arp
Menampilkan ARP Cache.
*/
func (c *CLI) HandleArp(args []string) {
	if len(args) < 1 {
		return
	}
	fmt.Println(c.state.Arp(args[0]))
}

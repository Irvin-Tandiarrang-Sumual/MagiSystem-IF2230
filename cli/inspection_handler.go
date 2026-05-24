package cli

import (
	"fmt"
	"magi/errs"
)

/*
<router> route
Menampilkan Routing Table internal router.
*/
func (c *CLI) HandleRoute(args []string) {
	if len(args) < 1 {
		errs.PrintUsageError("Penggunaan: <router> route")
		return
	}
	fmt.Printf("[System] %s\n", c.state.Route(args[0]))
}

/*
<switch> mac
Menampilkan MAC Address Table internal switch.
*/
func (c *CLI) HandleMac(args []string) {
	if len(args) < 1 {
		return
	}
	fmt.Printf("[System] %s\n", c.state.Mac(args[0]))
}

/*
<host|router> arp
Menampilkan ARP Cache.
*/
func (c *CLI) HandleArp(args []string) {
	if len(args) < 1 {
		return
	}
	fmt.Printf("[System] %s\n", c.state.Arp(args[0]))
}

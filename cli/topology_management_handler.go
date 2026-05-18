package cli

import (
	"fmt"
	"strconv"
)

/*
create <host|router|switch> <name>
Membuat instance entitas device baru ke dalam arena simulasi.
*/
func (c *CLI) HandleCreate(args []string) {
	if len(args) < 2 {
		fmt.Println("[Error] Penggunaan: create <host|router|switch> <name>")
		return
	}

	nodeType := args[0]
	name := args[1]

	err := c.state.Create(nodeType, name)
	if err != nil {
		fmt.Printf("[Error] %v\n", err)
		return
	}
	fmt.Printf("[System] Berhasil membuat %s %s\n", nodeType, name)
}

/*
link <device1> <device2>
Menyambungkan kabel antara dua antarmuka perangkat.
*/
func (c *CLI) HandleLink(args []string) {
	if len(args) < 2 {
		fmt.Println("[Error] Penggunaan: link <node1:port> <node2:port> [delay]")
		return
	}

	delay := 0
	if len(args) >= 3 {
		if d, err := strconv.Atoi(args[2]); err == nil {
			delay = d
		}
	}

	err := c.state.Link(args[0], args[1], delay)
	if err != nil {
		fmt.Printf("[Error] %v\n", err)
	} else {
		fmt.Printf("[System] Berhasil menyambungkan %s ke %s (Delay: %dms)\n", args[0], args[1], delay)
	}
}

/*
unlink <device1> <device2>
Memutuskan sambungan kabel antara dua antarmuka perangkat.
*/
func (c *CLI) HandleUnlink(args []string) {
	if len(args) < 2 {
		fmt.Println("[Error] Penggunaan: unlink <node1:port> <node2:port>")
		return
	}

	err := c.state.Unlink(args[0], args[1])

	if err != nil {
		fmt.Printf("[Error] %v\n", err)
	} else {
		fmt.Printf("[System] Berhasil memutuskan kabel antara %s dan %s.\n", args[0], args[1])
	}
}

/*
topology
Mencetak deskripsi singkat layout topologi jaringan aktif ke layar terminal.
*/
func (c *CLI) HandleTopology(args []string) {
	// ga perlu args, cuma biar konsisten sajah :v
	fmt.Println(c.state.Topology())
}

/*
exit / quit
Menutup simulator.
*/
func (c *CLI) HandleQuit(args []string) {
	// ga perlu args, cuma biar konsisten sajah :v
}

// Handle set ip and getaway
func (c *CLI) HandleSetIp(args []string) {
	if len(args) < 3 {
		fmt.Println("[Error] Penggunaan: ip_set <device> <port> <ip_address>")
		return
	}
	deviceName := args[0]
	port := 0
	if p, err := strconv.Atoi(args[1]); err == nil {
		port = p
	}
	ipAddress := args[2]
	err := c.state.SetIp(deviceName, port, ipAddress)
	if err != nil {
		fmt.Printf("[Error] %v\n", err)
	} else {
		fmt.Printf("[System] Berhasil mengatur IP %s pada device %s dengan port %d.\n", ipAddress, deviceName, port)
	}
}

func (c *CLI) HandleSetGateway(args []string) {
	if len(args) < 2 {
		fmt.Println("[Error] Penggunaan: gateway_set <device> <gateway_ip>")
		return
	}
	deviceName := args[0]
	gatewayIP := args[1]
	err := c.state.SetGateway(deviceName, gatewayIP)
	if err != nil {
		fmt.Printf("[Error] %v\n", err)
	} else {
		fmt.Printf("[System] Berhasil mengatur gateway %s pada device %s.\n", gatewayIP, deviceName)
	}
}

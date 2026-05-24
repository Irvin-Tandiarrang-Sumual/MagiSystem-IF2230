package cli

import (
	"fmt"
	"magi/errs"
	"strconv"
	"strings"
)

/*
create <host|router|switch> <name>
Membuat instance entitas device baru ke dalam arena simulasi.
*/
func (c *CLI) HandleCreate(args []string) {
	if len(args) < 2 {
		errs.PrintUsageError("Penggunaan: create <host|router|switch> <name>")
		return
	}

	nodeType := args[0]
	name := args[1]

	err := c.state.Create(nodeType, name)
	if err != nil {
		errs.PrintErrorf("%v", err)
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
		errs.PrintUsageError("Penggunaan: link <node1:port> <node2:port> [delay]")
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
		errs.PrintErrorf("%v", err)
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
		errs.PrintUsageError("Penggunaan: unlink <node1:port> <node2:port>")
		return
	}

	err := c.state.Unlink(args[0], args[1])

	if err != nil {
		errs.PrintErrorf("%v", err)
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
	fmt.Printf("[System] %s\n", c.state.Topology())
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
		errs.PrintUsageError("Penggunaan: ip_set <device> <port> <ip_address>")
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
		errs.PrintErrorf("%v", err)
	} else {
		fmt.Printf("[System] Berhasil mengatur IP %s pada device %s dengan port %d.\n", ipAddress, deviceName, port)
	}
}

func (c *CLI) HandleSetGateway(args []string) {
	if len(args) < 2 {
		errs.PrintUsageError("Penggunaan: gateway_set <device> <gateway_ip>")
		return
	}
	deviceName := args[0]
	gatewayIP := args[1]
	err := c.state.SetGateway(deviceName, gatewayIP)
	if err != nil {
		errs.PrintErrorf("%v", err)
	} else {
		fmt.Printf("[System] Berhasil mengatur gateway %s pada device %s.\n", gatewayIP, deviceName)
	}
}

/*
Mengatur VLAN config pada port switch.
*/
func (c *CLI) HandleVlanSet(args []string) {
	if len(args) < 3 {
		errs.PrintUsageError("Penggunaan: vlan_set <switch> <port> access <vlan-id> | trunk | none")
		return
	}

	switchName := args[0]
	port, err := strconv.Atoi(args[1])
	if err != nil {
		errs.PrintErrorf("Port harus angka: %v", err)
		return
	}

	mode := strings.ToLower(args[2])
	vlanID := 0

	switch mode {
	case "access":
		if len(args) < 4 {
			errs.PrintUsageError("Penggunaan: vlan_set <switch> <port> access <vlan-id>")
			return
		}
		vlanID, err = strconv.Atoi(args[3])
		if err != nil {
			errs.PrintErrorf("VLAN ID harus angka: %v", err)
			return
		}
	case "trunk":
		vlanID = 0
	case "none":
		mode = ""
		vlanID = 0
	default:
		errs.PrintErrorf("Mode tidak valid: %s. Gunakan 'access', 'trunk', atau 'none'", mode)
		return
	}

	err = c.state.SetVlan(switchName, port, mode, vlanID)
	if err != nil {
		errs.PrintErrorf("%v", err)
	} else {
		switch mode {
		case "access":
			fmt.Printf("[System] Port %d switch %s diatur sebagai Access VLAN %d\n", port, switchName, vlanID)
		case "trunk":
			fmt.Printf("[System] Port %d switch %s diatur sebagai Trunk\n", port, switchName)
		default:
			fmt.Printf("[System] VLAN config pada port %d switch %s dihapus\n", port, switchName)
		}
	}
}

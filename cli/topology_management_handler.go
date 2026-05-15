package cli

import (
	"fmt"
	"magi/core"
	"strconv"
	"strings"
)

/*
create <host|router|switch> <name>
Membuat instance entitas device baru ke dalam arena simulasi.
*/
func (c *CLI) HandleCreate(args []string) {
}

// Parse Node:Port jadi string node & int nomor port
func parseEndpointCLI(ep string) (string, int) {
	parts := strings.Split(ep, ":")
	if len(parts) != 2 {
		return ep, 1
	}
	port, err := strconv.Atoi(parts[1])
	if err != nil {
		return parts[0], 1
	}
	return parts[0], port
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

	nodeAName, portA := parseEndpointCLI(args[0])
	nodeBName, portB := parseEndpointCLI(args[1])

	delay := 0
	if len(args) >= 3 {
		if d, err := strconv.Atoi(args[2]); err == nil {
			delay = d
		}
	}

	nodeA := c.state.GetNode(nodeAName)
	nodeB := c.state.GetNode(nodeBName)

	if nodeA == nil || nodeB == nil {
		fmt.Println("[Error] Salah satu Node tidak ditemukan!")
		return
	}

	ifaceA := nodeA.GetInterfaceByPortNumber(portA)
	ifaceB := nodeB.GetInterfaceByPortNumber(portB)

	if ifaceA == nil || ifaceB == nil {
		fmt.Println("[Error] Salah satu Interface/Port tidak ditemukan!")
		return
	}

	if ifaceA.GetLink() != nil || ifaceB.GetLink() != nil {
		fmt.Println("[Error] Salah satu port sudah terhubung dengan kabel lain! Unlink terlebih dahulu.")
		return
	}

	newLink := core.NewLink(ifaceA, ifaceB, delay)
	c.state.AddNewLink(newLink)

	fmt.Printf("[System] Berhasil menyambungkan %s ke %s (Delay: %dms)\n", args[0], args[1], delay)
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

	nodeAName, portA := parseEndpointCLI(args[0])
	nodeBName, portB := parseEndpointCLI(args[1])

	nodeA := c.state.GetNode(nodeAName)
	nodeB := c.state.GetNode(nodeBName)

	if nodeA == nil || nodeB == nil {
		fmt.Println("[Error] Salah satu Node tidak ditemukan!")
		return
	}

	ifaceA := nodeA.GetInterfaceByPortNumber(portA)
	ifaceB := nodeB.GetInterfaceByPortNumber(portB)

	if ifaceA == nil || ifaceB == nil {
		fmt.Println("[Error] Salah satu Interface/Port tidak ditemukan!")
		return
	}

	linkA := ifaceA.GetLink()
	linkB := ifaceB.GetLink()

	if linkA == nil || linkB == nil || linkA != linkB {
		fmt.Println("[Error] Tidak ada kabel yang menghubungkan kedua port tersebut!")
		return
	}

	ifaceA.SetLink(nil)
	ifaceB.SetLink(nil)

	c.state.RemoveLink(linkA)

	fmt.Printf("[System] Berhasil memutuskan kabel antara %s dan %s.\n", args[0], args[1])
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

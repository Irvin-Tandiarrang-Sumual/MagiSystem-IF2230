package cli

import (
	"fmt"
	"magi/errs"
	"magi/devices"
	"strconv"
	"strings"
	"os"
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

func (c *CLI) HandleTopologyView(args []string) {
	filename := "topology.html"
	file, err := os.Create(filename)
	if err != nil {
		fmt.Printf("[Error] Gagal membuat file visualisasi: %v\n", err)
		return
	}
	defer file.Close()

	// Kumpulkan Data Nodes
	var nodesData []string
	for name, node := range c.state.Nodes {
		nodeType := strings.ToLower(node.GetType())
		
		// Kustomisasi visual tiap device
		shape := "dot"
		color := "#97C2FC"
		
		if nodeType == "router" {
			shape = "diamond"
			color = "#FF9999"
		} else if strings.Contains(nodeType, "switch") {
			shape = "square"
			color = "#99FF99"
		} else if nodeType == "host" {
			shape = "ellipse"
		}

		// Format string JSON untuk Vis.js
		nodesData = append(nodesData, fmt.Sprintf(`{id: "%s", label: "%s\n(%s)", shape: "%s", color: "%s"}`, name, name, node.GetType(), shape, color))
	}

	// Kumpulkan Data Links
	var edgesData []string
	for _, link := range c.state.Links {
		nodeA := link.InterfaceA.GetNode().GetName()
		nodeB := link.InterfaceB.GetNode().GetName()
		delay := link.DelayMs
		
		// Format edge + delay
		edgesData = append(edgesData, fmt.Sprintf(`{from: "%s", to: "%s", label: "%dms", font: {align: 'middle'}}`, nodeA, nodeB, delay))
	}

	// Susun HTML Template
	htmlTemplate := `<!DOCTYPE html>
<html>
<head>
    <title>MAGI System | Topology Visualizer</title>
    <script type="text/javascript" src="https://unpkg.com/vis-network/standalone/umd/vis-network.min.js"></script>
    <style type="text/css">
        body { font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif; background-color: #1e1e1e; color: white; text-align: center; margin: 0; padding: 20px;}
        h2 { color: #58a6ff; }
        #mynetwork {
            width: 90%%;
            height: 700px;
            margin: auto;
            border: 2px solid #444;
            border-radius: 10px;
            background-color: #2d2d2d;
        }
    </style>
</head>
<body>
    <h2>MAGI System - Topology Visualizer</h2>
    <p>Silakan drag perangkat. Scroll untok zoom in / out view.</p>
    <div id="mynetwork"></div>

    <script type="text/javascript">
        // Inject data dari Golang
        var nodes = new vis.DataSet([
            %s
        ]);

        var edges = new vis.DataSet([
            %s
        ]);

        var container = document.getElementById('mynetwork');
        var data = {
            nodes: nodes,
            edges: edges
        };
        
        var options = {
            physics: {
                enabled: true,
                barnesHut: { springLength: 200 },
                stabilization: {
                    enabled: true,
                    iterations: 150 // Sebarkan node di awal agar tidak saling menumpuk
                }
            },
            edges: { smooth: false, width: 2, color: '#888' },
            nodes: { font: { color: 'white', face: 'monospace' }, borderWidth: 2 }
        };
        
        var network = new vis.Network(container, data, options);

        // [TRIK KUNCI]: Matikan physics engine setelah render awal selesai!
        // Ini akan membuat node diam di tempat seperti benda padat.
        network.on("stabilizationIterationsDone", function () {
            network.setOptions( { physics: false } );
        });
    </script>
</body>
</html>`

	finalHTML := fmt.Sprintf(htmlTemplate, strings.Join(nodesData, ",\n"), strings.Join(edgesData, ",\n"))
	
	_, err = file.WriteString(finalHTML)
	if err != nil {
		fmt.Printf("[Error] Gagal menulis ke file html: %v\n", err)
		return
	}

	fmt.Printf("[System] Visualisasi topologi interaktif berhasil di-generate!\n")
	fmt.Printf("[System] Silakan buka file 'topology.html' di browser Anda.\n")
}

/*
<router> acl add <permit|deny> <protocol> <src_ip> <dst_ip> [dst_port]
<router> acl show
<router> acl clear
*/
func (c *CLI) HandleAcl(args []string) {
	if len(args) < 2 {
		fmt.Println("[Error] Penggunaan:\n  <router> acl add <permit|deny> <protocol> <src_ip> <dst_ip> [dst_port]\n  <router> acl show\n  <router> acl clear")
		return
	}

	routerName := args[0]
	node := c.state.GetNode(routerName)
	if node == nil {
		fmt.Printf("[Error] Perangkat %s tidak ditemukan di topologi\n", routerName)
		return
	}

	// Pastikan objek tersebut adalah Router
	router, ok := node.(*devices.Router)
	if !ok || node.GetType() != "router" {
		fmt.Printf("[Error] Perangkat %s bukan merupakan sebuah Router!\n", routerName)
		return
	}

	action := strings.ToLower(args[1])
	switch action {
	case "show":
		if len(router.ACLRules) == 0 {
			fmt.Printf("[System] Tidak ada aturan ACL pada %s (Default: Permit All)\n", routerName)
			return
		}
		fmt.Printf("[System] Daftar Aturan ACL Firewall pada %s:\n", routerName)
		for i, rule := range router.ACLRules {
			portStr := "any"
			if rule.DstPort != 0 {
				portStr = strconv.Itoa(rule.DstPort)
			}
			fmt.Printf("  [%d] %s %s | Source: %s -> Dest: %s (Port: %s)\n", 
				i+1, strings.ToUpper(rule.Action), strings.ToUpper(rule.Protocol), rule.SrcIP, rule.DstIP, portStr)
		}

	case "clear":
		router.ACLRules = []devices.ACLRule{}
		fmt.Printf("[System] Seluruh aturan ACL Firewall pada %s berhasil dibersihkan.\n", routerName)

	case "add":
		if len(args) < 6 {
			fmt.Println("[Error] Penggunaan: <router> acl add <permit|deny> <protocol> <src_ip> <dst_ip> [dst_port]")
			return
		}

		aclAction := strings.ToLower(args[2])
		if aclAction != "permit" && aclAction != "deny" {
			fmt.Printf("[Error] Aksi tidak valid: %s (Gunakan 'permit' atau 'deny')\n", aclAction)
			return
		}

		protocol := strings.ToLower(args[3])
		if protocol != "tcp" && protocol != "udp" && protocol != "icmp" && protocol != "any" {
			fmt.Printf("[Error] Protokol tidak valid: %s (Gunakan 'tcp', 'udp', 'icmp', atau 'any')\n", protocol)
			return
		}

		srcIP := args[4]
		dstIP := args[5]
		dstPort := 0

		if len(args) >= 7 {
			p, err := strconv.Atoi(args[6])
			if err != nil {
				fmt.Printf("[Error] Port tujuan harus berupa angka: %s\n", args[6])
				return
			}
			dstPort = p
		}

		// Daftarkan aturan baru ke memori router
		rule := devices.ACLRule{
			Action:   aclAction,
			Protocol: protocol,
			SrcIP:    srcIP,
			DstIP:    dstIP,
			DstPort:  dstPort,
		}

		router.ACLRules = append(router.ACLRules, rule)
		
		portDisplay := "any"
		if dstPort != 0 {
			portDisplay = strconv.Itoa(dstPort)
		}
		fmt.Printf("[System] Aturan Firewall berhasil dipasang di %s: %s %s [Src: %s] -> [Dst: %s:%s]\n", 
			routerName, strings.ToUpper(aclAction), strings.ToUpper(protocol), srcIP, dstIP, portDisplay)

	default:
		fmt.Printf("[Error] Sub-perintah acl tidak dikenal: %s (Gunakan 'add', 'show', atau 'clear')\n", action)
	}
}
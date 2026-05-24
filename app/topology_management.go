package app

import (
	"fmt"
	"magi/core"
	"magi/devices"
	"magi/errs"
	"magi/layer2"
	"magi/utils"
	"sort"
	"strings"
)

func (s *State) Create(nodeType string, name string) error {
	/*
		nodeType : host | router | switch
		name	 : harus unik
	*/
	var n core.Node
	switch strings.ToLower(nodeType) {
	case "switch":
		n = devices.NewSwitch(name)
	case "host":
		n = devices.NewHost(name)
	case "router":
		n = devices.NewRouter(name)
	default:
		return errs.InvalidNodeType
	}

	if s.AddNewNode(n) {
		return nil
	}
	return errs.NodeAlreadyExists
}

func (s *State) Link(endPointA string, endPointB string, delay int) error {
	nodeAName, portA := utils.ParseEndpointString(endPointA)
	nodeBName, portB := utils.ParseEndpointString(endPointB)

	nodeA := s.GetNode(nodeAName)
	nodeB := s.GetNode(nodeBName)

	if nodeA == nil || nodeB == nil {
		return errs.ErrNodeNotFound
	}

	ifaceA := nodeA.GetInterfaceByPortNumber(portA)
	ifaceB := nodeB.GetInterfaceByPortNumber(portB)

	if ifaceA == nil || ifaceB == nil {
		return errs.ErrInterfaceNotFound
	}

	if ifaceA.GetLink() != nil || ifaceB.GetLink() != nil {
		return errs.ErrPortOccupied
	}

	newLink := core.NewLink(ifaceA, ifaceB, delay)
	s.AddNewLink(newLink)

	// Auto-assign VLAN to endpoints based on switch port config
	s.autoAssignVLAN(nodeA, portA, nodeB)
	s.autoAssignVLAN(nodeB, portB, nodeA)

	return nil
}

// autoAssignVLAN assigns VLAN to L3Interface based on connected switch port config
// Only assigns if peer is a Switch with Access port config
func (s *State) autoAssignVLAN(node core.Node, port int, peer core.Node) {
	peerSwitch, ok := peer.(*devices.Switch)
	if !ok {
		return
	}

	config, exists := peerSwitch.VlanConfig[port]
	if !exists || config.Mode != layer2.AccessMode || config.VlanID == 0 {
		return
	}

	// Check if node has L3Interface at this port
	l3iface, ok := node.GetInterfaceByPortNumber(port).(*core.L3Interface)
	if !ok {
		return
	}

	l3iface.VlanID = config.VlanID
}

func (s *State) Unlink(endPointA string, endPointB string) error {
	nodeAName, portA := utils.ParseEndpointString(endPointA)
	nodeBName, portB := utils.ParseEndpointString(endPointB)

	nodeA := s.GetNode(nodeAName)
	nodeB := s.GetNode(nodeBName)
	if nodeA == nil || nodeB == nil {
		return errs.ErrNodeNotFound
	}

	ifaceA := nodeA.GetInterfaceByPortNumber(portA)
	ifaceB := nodeB.GetInterfaceByPortNumber(portB)
	if ifaceA == nil || ifaceB == nil {
		return errs.ErrInterfaceNotFound
	}

	linkA := ifaceA.GetLink()
	linkB := ifaceB.GetLink()
	if linkA == nil || linkB == nil || linkA != linkB {
		return errs.ErrLinkNotFound
	}

	ifaceA.SetLink(nil)
	ifaceB.SetLink(nil)
	s.RemoveLink(linkA)

	return nil
}

func (s *State) SetGateway(deviceName string, gatewayIP string) error {
	node := s.GetNode(deviceName)
	if node == nil {
		return errs.ErrNodeNotFound
	}

	host, ok := node.(*devices.Host)
	if !ok {
		return errs.InvalidNodeType
	}
	host.Gateway = gatewayIP
	return nil
}

func (s *State) SetIp(deviceName string, port int, ipAddress string) error {
	if !utils.IsValidCIDR(ipAddress) {
		return errs.ErrInvalidCIDRFormat
	}

	node := s.GetNode(deviceName)
	if node == nil {
		return errs.ErrNodeNotFound
	}

	iface := node.GetInterfaceByPortNumber(port)
	if iface == nil {
		return errs.ErrInterfaceNotFound
	}

	l3iface, ok := iface.(*core.L3Interface)
	if !ok {
		return errs.ErrInterfaceNotFound
	}

	switch d := node.(type) {
	case *devices.Host:
		// For Host, both Host.IpAddress and interface IpAddress should be in sync
		d.IpAddress = ipAddress                                   // Host.IpAddress keeps CIDR format
		l3iface.IpAddress = utils.NormalizeIPv4Address(ipAddress) // Interface uses normalized IP
	case *devices.Router:
		l3iface.IpAddress = utils.NormalizeIPv4Address(ipAddress)
		d.RegisterConnectedRoute(ipAddress, port)
	}

	return nil
}

func (s *State) SetVlan(switchName string, port int, mode string, vlanID int) error {
	node := s.GetNode(switchName)
	if node == nil {
		return errs.ErrNodeNotFound
	}

	sw, ok := node.(*devices.Switch)
	if !ok {
		return errs.ErrNodeNotFound // or a more specific error
	}

	if port < 1 || port > sw.NumPorts {
		return errs.ErrInterfaceNotFound
	}

	sw.VlanConfig[port] = layer2.VlanConfig{
		Mode:   mode,
		VlanID: vlanID,
	}
	return nil
}
func (s *State) Topology() string {
	var sb strings.Builder

	sb.WriteString("==================================================\n")
	sb.WriteString("               TOPOLOGI SIMULASI JARINGAN         \n")
	sb.WriteString("==================================================\n")

	// 1. ITERASI DAFTAR NODES
	sb.WriteString(fmt.Sprintf("\n--- [ DAFTAR NODES: %d Perangkat ] ---\n", len(s.Nodes)))
	for name, node := range s.Nodes {
		var nodeType string
		var extraInfo string
		var interfaces map[int]core.Interface

		// Lakukan Type Assertion untuk membaca data spesifik per turunan node
		switch v := node.(type) {
		case *devices.Switch:
			nodeType = "SWITCH"
			extraInfo = fmt.Sprintf("Total Port: %d, MAC Table Entries: %d", v.NumPorts, len(v.MacTable))
			interfaces = v.GetAllInterfaces() // Mengambil map interface dari BaseNode yang di-embed
		case *devices.Host:
			nodeType = "HOST/PC"
			extraInfo = fmt.Sprintf("IP Address: %s", v.IpAddress)
			interfaces = v.Interfaces
		case *devices.Router:
			nodeType = "ROUTER"
			extraInfo = fmt.Sprintf("Routing Rules: %d", len(v.RoutingTable))
			interfaces = v.Interfaces
		default:
			nodeType = "UNKNOWN NODE"
		}

		// Cetak baris informasi utama perangkat
		sb.WriteString(fmt.Sprintf("[%s] %s (%s)\n", nodeType, name, extraInfo))

		// Cetak status port/interface di bawah perangkat tersebut
		if interfaces != nil && len(interfaces) > 0 {
			// Ekstrak nomor port
			var ports []int
			for portNum := range interfaces {
				ports = append(ports, portNum)
			}

			// I love sorting
			sort.Ints(ports)

			for i, portNum := range ports {
				iface := interfaces[portNum]
				status := "Disconnected"
				if iface.GetLink() != nil {
					status = "Connected"
				}

				// Just for the aesthetic
				branchChar := "├──"
				if i == len(ports)-1 {
					branchChar = "└──"
				}

				if l3, ok := iface.(*core.L3Interface); ok {
					// Jika OK, berarti ini L3 (Host/Router) dan punya field MacAddress
					sb.WriteString(fmt.Sprintf("  %s Port %d: %s [%s]\n", branchChar, portNum, l3.MacAddress, status))
				} else {
					// Jika tidak, berarti ini L2 (Switch Port) yang tidak punya MAC Address sendiri
					sb.WriteString(fmt.Sprintf("  %s Port %d: - [%s]\n", branchChar, portNum, status))
				}
			}
		}
	}

	// 2. ITERASI DAFTAR LINKS
	sb.WriteString(fmt.Sprintf("\n--- [ DAFTAR LINKS: %d Kabel Terpasang ] ---\n", len(s.Links)))
	if len(s.Links) == 0 {
		sb.WriteString("(Belum ada kabel yang terhubung antar perangkat)\n")
	} else {
		for i, link := range s.Links {
			nodeAName := "Unknown"
			nodeBName := "Unknown"

			// Ambil nama node pengirim & penerima via interface Node
			if link.InterfaceA != nil && link.InterfaceA.GetNode() != nil {
				nodeAName = link.InterfaceA.GetNode().GetName()
			}
			if link.InterfaceB != nil && link.InterfaceB.GetNode() != nil {
				nodeBName = link.InterfaceB.GetNode().GetName()
			}

			sb.WriteString(fmt.Sprintf("Link #%d: [%s:Port %d] <============> [%s:Port %d]\n",
				i+1,
				nodeAName, link.InterfaceA.GetPortNumber(),
				nodeBName, link.InterfaceB.GetPortNumber(),
			))
		}
	}
	sb.WriteString("\n==================================================\n")

	return sb.String()
}

func (s *State) Quit() string {
	return "yey quit"
}

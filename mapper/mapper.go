package mapper

import (
	"magi/core"
	"magi/devices"
	"magi/dto"
	"magi/layer2"
	"magi/layer3"
	"magi/utils"
	"strconv"
	"strings"
)

/*
	isi interfacenya juga weeeeeeeeee arghh
*/

// host
func ToHost(h *dto.HostDTO) *devices.Host {
	host := devices.NewHost(h.Name)
	host.IpAddress = h.IpAddress // Keep CIDR format
	host.Gateway = h.DefaultGateway

	// Parse CIDR to get clean IP for interface
	ipOnly := utils.NormalizeIPv4Address(h.IpAddress)
	host.Interfaces[1] = &core.L3Interface{
		BaseInterface: core.NewBaseInterface(host, 1),
		IpAddress:      ipOnly,
		MacAddress:     utils.GenerateMacAddress(),
	}
	return host
}

func ToHostDTO(h *devices.Host) *dto.HostDTO {
	return &dto.HostDTO{
		Name:           h.Name,
		IpAddress:      h.IpAddress,
		DefaultGateway: h.Gateway,
	}
}

// switch
func ToSwitchDTO(s *devices.Switch) *dto.SwitchDTO {
	vlans := make([]dto.VlanConfigDTO, 0)
	for key, value := range s.VlanConfig {
		vlans = append(vlans, dto.VlanConfigDTO{
			Port:   key,
			Mode:   value.Mode,
			VlanID: value.VlanID,
		})
	}
	return &dto.SwitchDTO{
		Name:     s.Name,
		NumPorts: s.NumPorts,
		Vlans:    vlans,
	}
}

func ToSwitch(s *dto.SwitchDTO) *devices.Switch {
	// Isi vlan
	portToVlan := make(map[int]layer2.VlanConfig)
	for _, vlan := range s.Vlans {
		portToVlan[vlan.Port] = layer2.VlanConfig{
			Mode:   vlan.Mode,
			VlanID: vlan.VlanID, // kalo 0 artinya ga ada kyk di mode trunk gitu"
		}
	}
	// switch
	sw := &devices.Switch{
		BaseNode:   core.NewBaseNode(s.Name),
		MacTable:   make(map[string]int),
		NumPorts:   s.NumPorts,
		VlanConfig: portToVlan,
	}

	for i := 1; i <= s.NumPorts; i++ {
		sw.BaseNode.Interfaces[i] = &core.L2Interface{
			BaseInterface: core.NewBaseInterface(sw, i),
		}
	}

	return sw
}

// router
func ToRouterDTO(r *devices.Router) *dto.RouterDTO {
	// interfaces
	interfaces := make([]dto.L3InterfaceDTO, 0)
	for _, value := range r.Interfaces {
		if l3, ok := value.(*core.L3Interface); ok {
			interfaces = append(interfaces, dto.L3InterfaceDTO{
				Port:      l3.GetPortNumber(),
				IpAddress: l3.IpAddress,
				VlanID:    l3.VlanID,
			})
		}
	}

	// routing table
	routingTable := make([]dto.RoutingTableEntryDTO, 0)
	for _, value := range r.RoutingTable {
		routingTable = append(routingTable, dto.RoutingTableEntryDTO{
			Destination: value.DestNetwork,
			NextHop:     value.NextHopIP,
			Interface:   value.OutInterface, // ni bener (?)
		})
	}

	return &dto.RouterDTO{
		Name:         r.Name,
		Interfaces:   interfaces,
		RoutingTable: routingTable,
	}

}

func ToRouter(r *dto.RouterDTO) *devices.Router {
	router := devices.NewRouter(r.Name)
	router.RoutingTable = make([]layer3.RoutingTableEntry, 0)

	for _, value := range r.Interfaces {
		router.Interfaces[value.Port] = &core.L3Interface{
			BaseInterface: core.NewBaseInterface(router, value.Port),
			MacAddress:    utils.GenerateMacAddress(),
			IpAddress:     value.IpAddress,
			VlanID:        value.VlanID,
		}
		router.RegisterConnectedRoute(value.IpAddress, value.Port)
	}

	// cari prefix-nya
	for _, value := range r.RoutingTable {
		parse := strings.Split(value.Destination, "/")
		if len(parse) < 2 {
			continue // skrg skip aja dulu (?)
		}
		prefixLen, err := strconv.Atoi(parse[1])
		if err != nil {
			continue
		}
		router.RoutingTable = append(router.RoutingTable, layer3.RoutingTableEntry{
			DestNetwork:  value.Destination,
			PrefixLen:    prefixLen,
			NextHopIP:    value.NextHop,
			OutInterface: value.Interface, // bener?
		})
	}

	return router
}

func ToLinkDTO(l *core.Link) *dto.LinkDTO {
	if l == nil {
		return nil
	}

	// Ekstrak data InterfaceA
	nodeA := l.InterfaceA.GetNode()
	left := utils.FormatEndpoint(nodeA.GetName(), nodeA.GetType(), l.InterfaceA.GetPortNumber())

	// Ekstrak data InterfaceB
	nodeB := l.InterfaceB.GetNode()
	right := utils.FormatEndpoint(nodeB.GetName(), nodeB.GetType(), l.InterfaceB.GetPortNumber())

	return &dto.LinkDTO{
		Endpoints: []string{left, right},
		Delay:     l.DelayMs,
	}
}

func ToLink(d *dto.LinkDTO, nodes map[string]core.Node) *core.Link {
	if d == nil || len(d.Endpoints) < 2 {
		return nil
	}

	link := &core.Link{
		DelayMs: d.Delay,
	}

	var parsedInterfaces [2]core.Interface

	for i := 0; i < 2; i++ {
		endpointStr := d.Endpoints[i]

		// ngambil nama node sama port number
		nodeName, portNumber := utils.ParseEndpointString(endpointStr)

		node, exists := nodes[nodeName]
		if !exists {
			return nil
		}

		// cari interface-nya ada ga yang dituju (bukan buat baru)
		targetInterface := node.GetInterfaceByPortNumber(portNumber)
		if targetInterface == nil {
			return nil
		}

		targetInterface.SetLink(link)

		parsedInterfaces[i] = targetInterface
	}

	link.InterfaceA = parsedInterfaces[0]
	link.InterfaceB = parsedInterfaces[1]

	return link
}

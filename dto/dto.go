package dto

/*
NOTES : TOLONG CEK MANA YG SIFATNYA OPSIONAL
*/

type TopologyDTO struct {
	Hosts    []HostDTO   `json:"hosts"`
	Switches []SwitchDTO `json:"switches"`
	Routers  []RouterDTO `json:"routers"`
	Links    []LinkDTO   `json:"links"`
}
type HostDTO struct {
	Name           string `json:"name"`
	IpAddress      string `json:"ip_address"`
	DefaultGateway string `json:"default_gateway,omitempty"`
}

type SwitchDTO struct {
	Name     string    `json:"name"`
	NumPorts int       `json:"num_ports"`
	Vlans    []VlanDTO `json:"vlans"`
}

type VlanDTO struct {
	Port   int    `json:"port"`
	Mode   string `json:"mode"`
	VlanID int    `json:"vlan_id,omitempty"` // opsional (tolong cek lg)
}
type RouterDTO struct {
	Name          string            `json:"name"`
	Interfaces    []InterfaceDTO    `json:"interfaces"`
	RoutingTables []RoutingTableDTO `json:"routing_table"`
}

type InterfaceDTO struct {
	Port      int    `json:"port"`
	IpAddress string `json:"ip_address"`
}

type RoutingTableDTO struct {
	Destination string `json:"destination"`
	NextHop     string `json:"next_hop,omitempty"`
	Interface   int    `json:"interface"`
}

type LinkDTO struct {
	Endpoints []string `json:"endpoints"`
	Delay     int      `json:"delay"`
}

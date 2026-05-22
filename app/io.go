package app

import (
	"encoding/json"
	"magi/devices"
	"magi/dto"
	"magi/errs"
	"magi/mapper"
	"os"
)

func (s *State) Save(fileName string) error {
	topology := dto.TopologyDTO{
		Hosts:    []dto.HostDTO{},
		Switches: []dto.SwitchDTO{},
		Routers:  []dto.RouterDTO{},
		Links:    []dto.LinkDTO{},
	}

	// Mapping all Node to DTO
	for _, node := range s.Nodes {
		switch v := node.(type) {
		case *devices.Host:
			topology.Hosts = append(topology.Hosts, *mapper.ToHostDTO(v))
		case *devices.Switch:
			topology.Switches = append(topology.Switches, *mapper.ToSwitchDTO(v))
		case *devices.Router:
			topology.Routers = append(topology.Routers, *mapper.ToRouterDTO(v))
		}
	}

	// Mapping all Link to DTO
	for _, link := range s.Links {
		linkDTO := mapper.ToLinkDTO(link)
		if linkDTO != nil {
			topology.Links = append(topology.Links, *linkDTO)
		}
	}

	// Convert to JSON
	data, err := json.MarshalIndent(topology, "", "    ")
	if err != nil {
		return err
	}

	return os.WriteFile(fileName, data, 0644)
}

func (s *State) Load(fileName string) error {
	// baca json
	data, err := os.ReadFile(fileName)
	if err != nil {
		return err

	}
	var topology dto.TopologyDTO
	err = json.Unmarshal(data, &topology)
	if err != nil {
		return err
	}

	// Load Hosts
	err = s.loadHostsHelper(topology.Hosts)
	if err != nil {
		return err
	}

	// Load Switchses
	if err = s.loadSwitchesHelper(topology.Switches); err != nil {
		return err
	}

	// Load Routers
	if err = s.loadRoutersHelper(topology.Routers); err != nil {
		return err
	}

	// Load Link
	if err = s.loadLinksHelper(topology.Links); err != nil {
		return err
	}

	return nil
}

func (s *State) loadHostsHelper(hosts []dto.HostDTO) error {
	for _, h := range hosts {
		if !s.AddNewNode(mapper.ToHost(&h)) {
			return errs.NodeAlreadyExists
		}
	}

	return nil
}

func (s *State) loadSwitchesHelper(switches []dto.SwitchDTO) error {
	for _, sw := range switches {
		if !s.AddNewNode(mapper.ToSwitch(&sw)) {
			return errs.NodeAlreadyExists
		}
	}
	return nil
}

func (s *State) loadRoutersHelper(routers []dto.RouterDTO) error {
	for _, r := range routers {
		if !s.AddNewNode(mapper.ToRouter(&r)) {
			return errs.NodeAlreadyExists
		}
	}
	return nil
}

func (s *State) loadLinksHelper(links []dto.LinkDTO) error {
	for _, l := range links {
		link := mapper.ToLink(&l, s.Nodes)
		if link == nil {
			return errs.ErrInterfaceNotFound
		}
		if !s.AddNewLink(link) {
			return errs.ErrPortOccupied
		}

		// Auto-assign VLAN based on switch port config
		nodeA := link.InterfaceA.GetNode()
		nodeB := link.InterfaceB.GetNode()
		s.autoAssignVLAN(nodeA, link.InterfaceA.GetPortNumber(), nodeB)
		s.autoAssignVLAN(nodeB, link.InterfaceB.GetPortNumber(), nodeA)
	}
	return nil
}

package app

import (
	"errors"
	"fmt"
	"magi/core"
	"magi/errs"
	"magi/layer2"
	"magi/layer3"
	"magi/utils"
	"sort"
	"strings"
)

func (s *State) AddNewInterface(deviceName string, amount int) error {
	if amount <= 0 {
		return errs.ErrInvalidInterfaceAmount
	}

	node := s.GetNode(deviceName)
	if node == nil {
		return errs.ErrNodeNotFound
	}

	// Cek tipe node
	switch v := node.(type) {
	case *layer2.Host:
		return errs.ErrDynamicInterfaceHost
	
	case *layer3.Router:
		// Find the biggest no port
		maxPort := 0
		for portNum := range v.Interfaces {
			if portNum > maxPort {
				maxPort = portNum
			}
		}
		// Adding new port after the last no port
		for i := 1; i <= amount; i++ {
			newPortNum := maxPort + i
			v.Interfaces[newPortNum] = &core.L3Interface{
				BaseInterface: core.NewBaseInterface(v, newPortNum),
				MacAddress:    utils.GenerateMacAddress(),
				IpAddress:     "",
			}
		}
		return nil

	case *layer2.Switch:
		// Find the biggest no port
		maxPort := 0
		if v.Interfaces == nil {
			v.Interfaces = make(map[int]core.Interface)
		}
		for portNum := range v.Interfaces {
			if portNum > maxPort {
				maxPort = portNum
			}
		}

		if v.NumPorts > maxPort {
			maxPort = v.NumPorts
		}

		// Adding new port
		for i := 1; i <= amount; i++ {
			newPortNum := maxPort + i
			v.Interfaces[newPortNum] = core.NewBaseInterface(v, newPortNum)
		}
		
		// Update capacity
		v.NumPorts += amount
		
		return nil

	default:
		return errs.InvalidNodeType
	}
}

func (s *State) ShowDevice(deviceName string) (string, error) {
	node := s.GetNode(deviceName)
	if node == nil {
		return "", errs.ErrNodeNotFound
	}

	var sb strings.Builder
	var nodeType string
	var interfaces map[int]core.Interface

	switch v := node.(type) {
	case *layer2.Switch:
		nodeType = "SWITCH"
		interfaces = v.GetAllInterfaces()
	case *layer2.Host:
		nodeType = "HOST/PC"
		interfaces = v.Interfaces
	case *layer3.Router:
		nodeType = "ROUTER"
		interfaces = v.Interfaces
	}

	sb.WriteString(fmt.Sprintf("\nDetail Perangkat: [%s] %s\n", nodeType, deviceName))

	if interfaces != nil && len(interfaces) > 0 {
		var ports []int
		for portNum := range interfaces {
			ports = append(ports, portNum)
		}
		sort.Ints(ports)

		for i, portNum := range ports {
			iface := interfaces[portNum]
			status := "Disconnected"
			if iface.GetLink() != nil {
				status = "Connected"
			}

			branchChar := "├──"
			if i == len(ports)-1 {
				branchChar = "└──"
			}

			if l3, ok := iface.(*core.L3Interface); ok {
				sb.WriteString(fmt.Sprintf("  %s Port %d: %s [%s]\n", branchChar, portNum, l3.MacAddress, status))
			} else {
				sb.WriteString(fmt.Sprintf("  %s Port %d: - [%s]\n", branchChar, portNum, status))
			}
		}
	} else {
		sb.WriteString("  └── (Tidak ada antarmuka/port)\n")
	}

	return sb.String(), nil
}
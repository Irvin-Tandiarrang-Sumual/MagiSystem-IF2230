package app

import (
	"fmt"
	"magi/devices"
	"sort"
	"strings"
)

func (s *State) Route(deviceName string) string {
	node, exists := s.Nodes[deviceName]
	if !exists {
		return fmt.Sprintf("Device %s tidak ditemukan", deviceName)
	}

	router, ok := node.(*devices.Router)
	if !ok {
		return fmt.Sprintf("%s bukan router", deviceName)
	}

	if len(router.RoutingTable) == 0 {
		return fmt.Sprintf("Routing table %s kosong", deviceName)
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("%-20s %-18s %-12s %-10s\n", "Network Destination",
		"Next Hop", "Interface", "Type"))

	sb.WriteString(fmt.Sprintf("%-20s %-18s %-12s %-10s\n", "--------------------",
		"------------------", "------------", "----"))

	for _, entry := range router.RoutingTable {
		network := fmt.Sprintf("%s/%d", entry.DestNetwork, entry.PrefixLen)
		nextHop := "-" // connected route
		var routeType string
		if entry.NextHopIP == "" {
			routeType = "C" // Connected
		} else {
			routeType = "S" // Static
			nextHop = entry.NextHopIP
		}
		sb.WriteString(fmt.Sprintf("%-20s %-18s %-12d %-10s\n",
			network, nextHop, entry.OutInterface, routeType))
	}

	return strings.TrimSuffix(sb.String(), "\n")
}

// To show MAC Table
func (s *State) Mac(sw string) string {
	// Mapping terlebih dahulu
	node, exists := s.Nodes[sw]
	if !exists {
		return fmt.Sprintf("Switch %s tidak ditemukan", sw)
	}

	// Check if it is switch
	targetSwitch, ok := node.(*devices.Switch)
	if !ok {
		return fmt.Sprintf("%s bukan switch", sw)
	}

	macs := make([]string, 0, len(targetSwitch.MacTable))
	for mac := range targetSwitch.MacTable {
		macs = append(macs, mac)
	}
	sort.Strings(macs)

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("%-20s %-20s\n", "MAC Address",
		"Port"))

	sb.WriteString(fmt.Sprintf("%-20s %-20s\n", "------------------",
		"------------------"))
	// Ini gatau deh, gw based dari https://community.cisco.com/t5/networking-knowledge-base/network-tables-mac-routing-arp/ta-p/4184148
	for _, mac := range macs {
		sb.WriteString(fmt.Sprintf("%-20s %-10d\n", mac, targetSwitch.MacTable[mac]))
	}

	return strings.TrimSuffix(sb.String(), "\n")
}

func (s *State) Arp(deviceName string) string {
	node, exists := s.Nodes[deviceName]
	if !exists {
		return fmt.Sprintf("Device %s tidak ditemukan", deviceName)
	}

	switch device := node.(type) {
	case *devices.Host:
		entries := device.ARPSolver.GetTable()
		if len(entries) == 0 {
			return fmt.Sprintf("ARP cache %s kosong", deviceName)
		}

		ips := make([]string, 0, len(entries))
		for ip := range entries {
			ips = append(ips, ip)
		}
		sort.Strings(ips)

		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("%-20s %-20s %-10s\n", "Internet Address",
			"Physical Address", "Type"))
		sb.WriteString(fmt.Sprintf("%-20s %-20s %-10s\n", "------------------",
			"------------------", "--------"))
		for _, ip := range ips {
			sb.WriteString(fmt.Sprintf("%-20s %-20s\n", ip, entries[ip]))
		}
		return strings.TrimSuffix(sb.String(), "\n")

	case *devices.Router:
		arpTable := device.ARPSolver.GetTable()

		if len(arpTable) == 0 {
			return fmt.Sprintf("ARP cache %s kosong", deviceName)
		}

		ips := make([]string, 0, len(arpTable))
		for ip := range arpTable {
			ips = append(ips, ip)
		}
		sort.Strings(ips)

		var sb strings.Builder
		sb.WriteString(fmt.Sprintf("%-20s %-20s %-10s\n", "Internet Address",
			"Physical Address", "Type"))
		sb.WriteString(fmt.Sprintf("%-20s %-20s %-10s\n", "------------------",
			"------------------", "--------"))
		for _, ip := range ips {
			sb.WriteString(fmt.Sprintf("%-20s %-20s\n", ip, arpTable[ip]))
		}
		return strings.TrimSuffix(sb.String(), "\n")

	default:
		return fmt.Sprintf("%s bukan host atau router", deviceName)
	}
}

package app

import (
	"fmt"
	"magi/devices"
	"sort"
	"strings"
)

func (s *State) Route(route string) string {
	return "bakal ada ini tp gtw deklarasinya si tar aja la"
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

func (s *State) Arp(arp string) string {
	node, exists := s.Nodes[arp]
	if !exists {
		return fmt.Sprintf("Host %s tidak ditemukan。", arp)
	}

	host, ok := node.(*devices.Host)
	if !ok {
		return fmt.Sprintf("%s bukan host.", arp)
	}

	entries := host.ARPCache.GetEntries()
	if len(entries) == 0 {
		return "ARP cache kosong"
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
}

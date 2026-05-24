package app

import (
	"magi/core"
	"magi/layer7"
)

type State struct {
	Nodes      map[string]core.Node
	Links      []*core.Link
	DNSServers map[string]*layer7.DNSServer
	DHCPServers map[string]*layer7.DHCPServer
	HTTPServers map[string]*layer7.HTTPServer
}

// perlu make sure ketika buat "nama" baru jgn ada yg nabrak sm keyword
func NewEmptyState() *State {
	return &State{
		Nodes:      make(map[string]core.Node),
		Links:      make([]*core.Link, 0),
		DNSServers: make(map[string]*layer7.DNSServer),
		DHCPServers: make(map[string]*layer7.DHCPServer),
		HTTPServers: make(map[string]*layer7.HTTPServer),
	}
}

func (s *State) AddNewNode(n core.Node) bool {
	// cek udh ada atau engga
	_, exists := s.Nodes[n.GetName()]

	if exists {
		return false
	} else {
		s.Nodes[n.GetName()] = n
		return true
	}
}

func (s *State) GetNode(name string) core.Node {
	return s.Nodes[name]
}

func (s *State) AddNewLink(l *core.Link) bool {
	// perlu pengecekan
	s.Links = append(s.Links, l)
	return true
}

func (s *State) RemoveLink(linkToRemove *core.Link) {
	for i, link := range s.Links {
		if link == linkToRemove {
			s.Links = append(s.Links[:i], s.Links[i+1:]...)
			break
		}
	}
}

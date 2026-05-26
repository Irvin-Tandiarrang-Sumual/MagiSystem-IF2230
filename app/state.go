package app

import (
	"magi/core"
	"magi/devices"
	"magi/layer7"
)

type State struct {
	Nodes      map[string]core.Node
	Links      []*core.Link
	DNSServers map[string]*layer7.DNSServer
	DHCPServers map[string]*layer7.DHCPServer
	HTTPServers map[string]*layer7.HTTPServer
	RIPServers  map[string]*layer7.RIPServer
}

// perlu make sure ketika buat "nama" baru jgn ada yg nabrak sm keyword
func NewEmptyState() *State {
	return &State{
		Nodes:      make(map[string]core.Node),
		Links:      make([]*core.Link, 0),
		DNSServers: make(map[string]*layer7.DNSServer),
		DHCPServers: make(map[string]*layer7.DHCPServer),
		HTTPServers: make(map[string]*layer7.HTTPServer),
		RIPServers:  make(map[string]*layer7.RIPServer),
	}
}

func (s *State) AddNewNode(n core.Node) bool {
	// cek udh ada atau engga
	_, exists := s.Nodes[n.GetName()]

	if exists {
		return false
	} else {
		s.Nodes[n.GetName()] = n

		if n.GetType() == "router" {
			// Type assertion untuk memastikan node memenuhi interface RIPRouter
			if ripRouter, ok := n.(layer7.RIPRouter); ok {
				ripServer := layer7.NewRIPServer(ripRouter)
				
				// Nyalakan server (Bind ke UDP Port 520)
				err := ripServer.Start()
				if err == nil {
					s.RIPServers[n.GetName()] = ripServer
				}
			}
		}

		return true
	}
}

func (s *State) GetNode(name string) core.Node {
	return s.Nodes[name]
}

func (s *State) FindHTTPServerByIP(ip string) *layer7.HTTPServer {
	for nodeName, node := range s.Nodes {
		host, ok := node.(*devices.Host)
		if !ok {
			continue
		}
		if host.GetLocalIPv4() == ip {
			if srv, exists := s.HTTPServers[nodeName]; exists {
				return srv
			}
		}
	}
	return nil
}

func (s *State) ProcessHTTPServers() {
	for _, server := range s.HTTPServers {
		if server != nil {
			server.ProcessPending()
		}
	}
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

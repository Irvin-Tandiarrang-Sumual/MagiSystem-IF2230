package app

import "magi/core"

type State struct {
	Nodes map[string]core.Node
	Links []core.Link
}

// perlu make sure ketika buat "nama" baru jgn ada yg nabrak sm keyword
func NewEmptyState() *State {
	return &State{
		Nodes: make(map[string]core.Node),
		Links: make([]core.Link, 0),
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

func (s *State) AddNewLink(l core.Link) bool {
	// perlu pengecekan
	s.Links = append(s.Links, l)
	return true
}

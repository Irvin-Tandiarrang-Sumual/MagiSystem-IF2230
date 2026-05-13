package app

import "magi/core"

type State struct {
	Nodes map[string]core.Node
}

// perlu make sure ketika buat "nama" baru jgn ada yg nabrak sm keyword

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

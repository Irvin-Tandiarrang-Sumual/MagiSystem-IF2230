package app

import "magi/core"

type State struct {
	Nodes map[string]core.Node
}

// perlu make sure ketika buat "nama" baru jgn ada yg nabrak sm keyword

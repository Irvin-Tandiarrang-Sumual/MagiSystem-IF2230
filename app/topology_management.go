package app

import (
	"magi/core"
	"magi/errs"
	"magi/layer2"
	"magi/layer3"
	"strings"
)

func (s *State) Create(nodeType string, name string) error {
	/*
		nodeType : host | router | switch
		name	 : harus unik
	*/
	var n core.Node
	switch strings.ToLower(nodeType) {
	case "switch":
		n = layer2.NewSwitch(name)
	case "host":
		n = layer2.NewHost(name)
	case "router":
		n = layer3.NewRouter(name)
	default:
		return errs.InvalidNodeType
	}

	if s.AddNewNode(n) {
		return nil
	}
	return errs.NodeAlreadyExists
}

func (s *State) Link(device1 string, device2 string) string {
	return "let him link!"
}

func (s *State) Unlink(device1 string, device2 string) string {
	return "dont let him unlink :(!"
}

func (s *State) Topology() string {
	return "ini topopopopolololology"
}

func (s *State) Save(fileName string) string {
	return "aku mau save aku mau save"
}

func (s *State) Load(fileName string) string {
	return "aku mau save aku mau save"
}

func (s *State) Quit() string {
	return "yey quit"
}

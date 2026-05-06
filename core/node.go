package core

import "fmt"

type Node struct {
	Name       string
	Interfaces map[int]*Interface //  Memetakan port_number -> Interface object
}

func NewNode(name string) *Node {
	n := &Node{
		Name:       name,
		Interfaces: make(map[int]*Interface),
	}
	return n
}

func (n *Node) HandleReceive(rawBytes []byte) {
	fmt.Println("Wei ini isi apakah :///////////")
}

func (n *Node) GetInterfaceByPortNumber(portNumber int) *Interface {
	return n.Interfaces[portNumber]
}

func (n *Node) GetAllInterfaces() *map[int]*Interface {
	return &n.Interfaces
}

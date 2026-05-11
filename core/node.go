package core

/*
BaseNode bukan Node karena ada method yg ga di-implement
BaseNode perannya cuma ngebantu simpan data
*/
type Node interface {
	HandleReceive(rawBytes []byte)
	GetInterfaceByPortNumber(portNumber int) *Interface
	GetAllInterfaces() map[int]*Interface
	GetType() string
	GetName() string // Ngikut buat best practice aja
}

type BaseNode struct {
	Name       string
	Interfaces map[int]*Interface //  Memetakan port_number -> Interface object
}

func NewBaseNode(name string) *BaseNode {
	n := &BaseNode{
		Name:       name,
		Interfaces: make(map[int]*Interface),
	}
	return n
}

func (n *BaseNode) GetInterfaceByPortNumber(portNumber int) *Interface {
	return n.Interfaces[portNumber]
}

func (n *BaseNode) GetAllInterfaces() map[int]*Interface {
	return n.Interfaces
}

func (n *BaseNode) GetName() string {
	return n.Name
}

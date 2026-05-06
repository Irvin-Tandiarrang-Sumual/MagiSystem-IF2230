package core

type Interface struct {
	Node       *Node
	PortNumber int
	MacAddress string
	Link       *Link
}

func NewInterface(node *Node, portNumber int, macAddress string) *Interface {
	i := &Interface{
		Node:       node,
		PortNumber: portNumber,
		MacAddress: macAddress,
		Link:       nil,
	}
	return i
}
func (i *Interface) Send(rawBytes []byte) {
	if i.Link != nil {
		i.Link.Transmit(i, rawBytes)
	}
}

func (i *Interface) Receive(rawBytes []byte) {
	// Diteruskan ke Node induk untuk di-unpack dari Layer 1 ke Layer 2
	i.Node.HandleReceive(rawBytes)
}

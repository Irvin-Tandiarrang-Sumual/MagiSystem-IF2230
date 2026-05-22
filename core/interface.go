package core

// interface yg bakal dipake
type Interface interface {
	Send(rawBytes []byte)
	Receive(rawBytes []byte)
	GetPortNumber() int
	GetLink() *Link
	SetLink(link *Link)
	GetNode() Node
}

// kesamaan mrk
type BaseInterface struct {
	Node       Node
	PortNumber int
	Link       *Link
}

func NewBaseInterface(node Node, portNumber int) *BaseInterface {
	i := &BaseInterface{
		Node:       node,
		PortNumber: portNumber,
		Link:       nil,
	}
	return i
}
func (i *BaseInterface) Send(rawBytes []byte) {
	if i.Link != nil {
		i.Link.Transmit(i, rawBytes)
	}
}

func (i *BaseInterface) Receive(rawBytes []byte) {
	// Diteruskan ke Node induk untuk di-unpack dari Layer 1 ke Layer 2
	i.Node.HandleReceive(i, rawBytes)
}

// Getter setter
func (i *BaseInterface) GetLink() *Link {
	return i.Link
}

func (i *BaseInterface) SetLink(link *Link) {
	i.Link = link
}

func (i *BaseInterface) GetPortNumber() int {
	return i.PortNumber
}

func (i *BaseInterface) GetNode() Node {
	return i.Node
}

func (i *BaseInterface) SetNode(node Node) {
	i.Node = node
}

var _ Interface = (*BaseInterface)(nil)

// untuk switch
type L2Interface struct {
	*BaseInterface
}

var _ Interface = (*L2Interface)(nil)

// untuk host sm router
type L3Interface struct {
	*BaseInterface
	MacAddress string
	IpAddress  string
	VlanID     int  // VLAN untuk interface ini (untuk inter-vlan routing)
}

func (i *L3Interface) Receive(rawBytes []byte) {
	i.Node.HandleReceive(i, rawBytes)
}

var _ Interface = (*L3Interface)(nil)

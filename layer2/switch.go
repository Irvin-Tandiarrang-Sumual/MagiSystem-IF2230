package layer2

import "magi/core"

/*
NOTES: semua method yg ada di interface `Node` dan ga ada di `BaseNode`
harus di implement supaya dia bisa dianggap sebagai `Node`
*/
type Switch struct {
	*core.BaseNode // mastiin dia punya attribute sm method BaseNode
	MacTable      map[string]int
	VlanConfig    map[int]VlanConfig
	// lanjutin sendiri
	NumPorts int // perlu juga kali (di config si kepake dan artinya waktu mau save bakal perlu :/)
}

func NewSwitch(name string) *Switch {
	s := &Switch{
		BaseNode:   core.NewBaseNode(name),
		MacTable:   make(map[string]int),
		VlanConfig: make(map[int]VlanConfig),
	}
	return s
}

// wajib di-implement
func (s *Switch) HandleReceive(rawBytes []byte) {
	// 1. Parse EthernetFrame. 2. Update MAC Table. 3. Forward atau Flood
}

func (s *Switch) GetType() string {
	return "switch"
}

var _ core.Node = (*Switch)(nil)

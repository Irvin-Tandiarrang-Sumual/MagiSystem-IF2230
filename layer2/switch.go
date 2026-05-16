package layer2

import "magi/core"

/*
NOTES: semua method yg ada di interface `Node` dan ga ada di `BaseNode`
harus di implement supaya dia bisa dianggap sebagai `Node`
*/
type Switch struct {
	*core.BaseNode // mastiin dia punya attribute sm method BaseNode
	MacTable       map[string]int
	VlanConfig     map[int]VlanConfig
	// lanjutin sendiri
	NumPorts int // perlu juga kali (di config si kepake dan artinya waktu mau save bakal perlu :/)
}

func NewSwitch(name string) *Switch {
	// default number of ports when created via CLI
	defaultPorts := 24
	s := &Switch{
		BaseNode:   core.NewBaseNode(name),
		MacTable:   make(map[string]int),
		VlanConfig: make(map[int]VlanConfig),
		NumPorts:   defaultPorts,
	}

	// initialize interfaces
	for i := 1; i <= s.NumPorts; i++ {
		s.BaseNode.Interfaces[i] = &core.L2Interface{
			BaseInterface: core.NewBaseInterface(s, i),
		}
	}
	return s
}

// wajib di-implement
func (s *Switch) HandleReceive(iface core.Interface, rawBytes []byte) {
	// 1. Parse EthernetFrame. 2. Update MAC Table. 3. Forward atau Flood
	frame := &EthernetFrame{}
	frame.FromBytes(rawBytes)

	inPort := iface.GetPortNumber()

	srcMac := frame.SrcMac
	dstMac := frame.DstMac

	// Mac Learning, mapping mac -> port
	s.MacTable[srcMac] = inPort

	vlanID := frame.VlanId

	// If no VLAN, check if we can access it
	if vlanID == 0 {

		config := s.VlanConfig[inPort]

		// Automatically assume VLAN
		if config.Mode == AccessMode {
			vlanID = config.VlanID
		}
	}

	// Is there anything about dstMac?
	outPort, exist := s.MacTable[dstMac]

	// Yes -> Unicast
	if exist {
		// Skip input port
		if outPort == inPort {
			return
		}

		config, exist := s.VlanConfig[outPort]

		if exist {
			// Not VLAN
			if config.Mode == AccessMode && config.VlanID != vlanID {
				return
			}
		}

		for _, oface := range s.Interfaces {

			if oface.GetPortNumber() == outPort {

				oface.Send(frame.ToBytes())
				return
			}
		}

	} else { // No -> Flood
		// This is like BFS but for Switch flooding.
		for _, oface := range s.Interfaces {

			port := oface.GetPortNumber()

			if port == inPort {
				continue
			}

			config := s.VlanConfig[port]

			if config.Mode == AccessMode && config.VlanID != vlanID {
				continue
			}

			oface.Send(frame.ToBytes())
		}
	}
}

func (s *Switch) GetType() string {
	return "switch"
}

var _ core.Node = (*Switch)(nil)

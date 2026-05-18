package devices

import (
	"fmt"
	"magi/core"
	"magi/layer2"
)

const (
	AccessMode = "access"
	TrunkMode  = "trunk"
)

type VlanConfig struct {
	Mode   string
	VlanID int
}

/*
NOTES: semua method yg ada di interface `Node` dan ga ada di `BaseNode`
harus di implement supaya dia bisa dianggap sebagai `Node`
*/
type Switch struct {
	*core.BaseNode
	MacTable   map[string]int
	VlanConfig map[int]VlanConfig
	NumPorts   int
}

func NewSwitch(name string) *Switch {
	defaultPorts := 24
	s := &Switch{
		BaseNode:   core.NewBaseNode(name),
		MacTable:   make(map[string]int),
		VlanConfig: make(map[int]VlanConfig),
		NumPorts:   defaultPorts,
	}

	for i := 1; i <= s.NumPorts; i++ {
		s.BaseNode.Interfaces[i] = &core.L2Interface{
			BaseInterface: core.NewBaseInterface(s, i),
		}
	}
	return s
}

func (s *Switch) HandleReceive(iface core.Interface, rawBytes []byte) {
	fmt.Printf("[DEBUG] Switch %s: HandleReceive on port %d, type: %T\n", s.Name, iface.GetPortNumber(), iface)

	frame := &layer2.EthernetFrame{}
	frame.FromBytes(rawBytes)

	fmt.Printf("[DEBUG] Switch %s: Frame DstMac: %s, SrcMac: %s, EtherType: 0x%04X\n", s.Name, frame.DstMac, frame.SrcMac, frame.EtherType)

	inPort := iface.GetPortNumber()

	srcMac := frame.SrcMac
	dstMac := frame.DstMac

	s.MacTable[srcMac] = inPort

	vlanID := frame.VlanId

	if vlanID == 0 {
		config := s.VlanConfig[inPort]
		if config.Mode == AccessMode {
			vlanID = config.VlanID
			frame.VlanId = vlanID
		}
	}

	outPort, exist := s.MacTable[dstMac]

	if exist {
		if outPort == inPort {
			return
		}

		config, exist := s.VlanConfig[outPort]

		if exist {
			if config.Mode == AccessMode && config.VlanID != vlanID {
				return
			}
		}

		for _, oface := range s.Interfaces {
			if oface.GetPortNumber() == outPort {
				s.SendOnPort(oface, frame, vlanID)
				return
			}
		}
	} else {
		for _, oface := range s.Interfaces {
			port := oface.GetPortNumber()

			if port == inPort {
				continue
			}

			config := s.VlanConfig[port]

			if config.Mode == AccessMode && config.VlanID != vlanID {
				continue
			}

			s.SendOnPort(oface, frame, vlanID)
		}
	}
}

func (s *Switch) SendOnPort(oface core.Interface, frame *layer2.EthernetFrame, vlanID int) {
	port := oface.GetPortNumber()
	config, exists := s.VlanConfig[port]

	outFrame := &layer2.EthernetFrame{
		DstMac:    frame.DstMac,
		SrcMac:    frame.SrcMac,
		EtherType: frame.EtherType,
		VlanId:    vlanID,
		Payload:   frame.Payload,
	}

	if exists && config.Mode == AccessMode {
		outFrame.VlanId = 0
	} else {
		outFrame.VlanId = vlanID
	}

	oface.Send(outFrame.ToBytes())
}

func (s *Switch) GetType() string {
	return "switch"
}

var _ core.Node = (*Switch)(nil)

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

/*
NOTES: semua method yg ada di interface `Node` dan ga ada di `BaseNode`
harus di implement supaya dia bisa dianggap sebagai `Node`
*/
type Switch struct {
	*core.BaseNode
	MacTable   map[string]int  // key: "vlan_id:mac" → port
	VlanConfig map[int]layer2.VlanConfig
	NumPorts   int
}

func NewSwitch(name string) *Switch {
	defaultPorts := 24
	s := &Switch{
		BaseNode:   core.NewBaseNode(name),
		MacTable:   make(map[string]int),
		VlanConfig: make(map[int]layer2.VlanConfig),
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
	frame := &layer2.EthernetFrame{}
	frame.FromBytes(rawBytes)

	inPort := iface.GetPortNumber()

	srcMac := frame.SrcMac
	dstMac := frame.DstMac

	vlanID := frame.VlanId

	if vlanID == 0 {
		config := s.VlanConfig[inPort]
		if config.Mode == layer2.AccessMode {
			vlanID = config.VlanID
			frame.VlanId = vlanID
		}
	}

	// Learn MAC: key = "vlan_id:mac"
	macKey := fmt.Sprintf("%d:%s", vlanID, srcMac)
	s.MacTable[macKey] = inPort

	// Lookup MAC in same VLAN
	dstMacKey := fmt.Sprintf("%d:%s", vlanID, dstMac)
	outPort, exist := s.MacTable[dstMacKey]

	if exist {
		if outPort == inPort {
			return
		}

		// Forward to specific port
		for _, oface := range s.Interfaces {
			if oface.GetPortNumber() == outPort {
				s.SendOnPort(oface, frame, vlanID)
				return
			}
		}
	} else {
		// Flood: forward to all ports in same VLAN
		for _, oface := range s.Interfaces {
			port := oface.GetPortNumber()

			if port == inPort {
				continue
			}

			config := s.VlanConfig[port]

			if config.Mode == layer2.AccessMode && config.VlanID != vlanID {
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

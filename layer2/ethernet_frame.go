// NOTE: This file haven't been tested.

package layer2

import (
	"encoding/binary"
	"magi/core"
	"magi/utils"
)

/*
	For short, EthernetFrame is used for physical sending, converts from ARP to this.
	Header Ethernet II Frame: (NB: I am not sure whether or not we will use the extended ver.)
	- DA 6 bytes
	- SA 6 bytes
	- Type 2 bytes

	There are DSAP, SSAP, Ctrl, and FCS not implemented for this project.
*/

const (
	EtherTypeIPv4 = 0x0800
	EtherTypeARP  = 0x0806
)

const (
	EtherTypeVLAN = 0x8100
)

type EthernetFrame struct {
	DstMac    string
	SrcMac    string
	EtherType uint16 // 0x0800 (IPv4), 0x0806 (ARP)
	VlanId    int
	Payload   []byte
}

func (e *EthernetFrame) ToBytes() []byte {
	// TO DO Parse MAC
	dstMac, _ := utils.MacStringToBytes(e.DstMac)
	srcMac, _ := utils.MacStringToBytes(e.SrcMac)
	if e.VlanId != 0 {
		frame := make([]byte, 18+len(e.Payload))
		copy(frame[0:6], dstMac)
		copy(frame[6:12], srcMac)
		binary.BigEndian.PutUint16(frame[12:14], EtherTypeVLAN)
		binary.BigEndian.PutUint16(frame[14:16], uint16(e.VlanId&0x0fff))
		binary.BigEndian.PutUint16(frame[16:18], e.EtherType)
		copy(frame[18:], e.Payload)
		return frame
	}

	// Default (no VLAN)
	frame := make([]byte, 14+len(e.Payload))

	// Copy based on 14 bytes format header
	copy(frame[0:6], dstMac)
	copy(frame[6:12], srcMac)
	binary.BigEndian.PutUint16(frame[12:14], e.EtherType)
	copy(frame[14:], e.Payload)
	return frame
}

func (e *EthernetFrame) FromBytes(data []byte) error {
	// hm
	e.DstMac = utils.MacBytesToString(data[0:6])
	e.SrcMac = utils.MacBytesToString(data[6:12])

	t := binary.BigEndian.Uint16(data[12:14])
	if t == EtherTypeVLAN {
		tci := binary.BigEndian.Uint16(data[14:16])
		e.VlanId = int(tci & 0x0fff)
		e.EtherType = binary.BigEndian.Uint16(data[16:18])
		e.Payload = make([]byte, len(data[18:]))
		copy(e.Payload, data[18:])
	} else {
		e.VlanId = 0
		e.EtherType = t
		e.Payload = make([]byte, len(data[14:]))
		copy(e.Payload, data[14:])
	}

	return nil
}

var _ core.Packet = (*EthernetFrame)(nil)

package layer2

import (
	"encoding/binary"
	"fmt"
	"magi/core"
	"strconv"
	"strings"
)

/*
	For short, EthernetFrame is used for physical sending, converts from ARP to this.
	Header Ethernet II Frame: (NB: I am not sure whether or not we will use the extended ver.)
	- DA 6 bytes
	- SA 6 bytes
	- Type 2 bytes

	There are DSAP, SSAP, Ctrl, and FCS not implemented for this project.
*/

type EthernetFrame struct {
	DstMac    string
	SrcMac    string
	EtherType uint16 // 0x0800 (IPv4), 0x0806 (ARP)
	VlanId    int
	Payload   []byte
}

func (e *EthernetFrame) ToBytes() []byte {
	// TO DO Parse MAC
	dstMac, _ := MacStringToBytes(e.DstMac)
	srcMac, _ := MacStringToBytes(e.SrcMac)

	// make(a,b) : konstruktor array dengan b panjang
	frame := make([]byte, 14+len(e.Payload))

	// Copy based on 14 bytes format headar
	copy(frame[0:6], dstMac)
	copy(frame[6:12], srcMac)

	// EtherType
	binary.BigEndian.PutUint16(
		frame[12:14],
		e.EtherType,
	)

	// Payload
	copy(frame[14:], e.Payload)

	return frame
}

func (e *EthernetFrame) FromBytes(data []byte) error {
	// hm
	e.DstMac = MacBytesToString(data[0:6])
	e.SrcMac = MacBytesToString(data[6:12])

	e.EtherType = binary.BigEndian.Uint16(
		data[12:14],
	)

	e.Payload = make([]byte, len(data[14:]))
	copy(e.Payload, data[14:])

	return nil
}

var _ core.Packet = (*EthernetFrame)(nil)

// It should be safe to use strings and strconv
func MacStringToBytes(mac string) ([]byte, error) {
	// Change into arrays
	parts := strings.Split(mac, ":")

	if len(parts) != 6 {
		return nil, fmt.Errorf("This is not MAC")
	}

	// Initialize array
	macR := make([]byte, 6)
	for i, p := range parts {

		value, err := strconv.ParseUint(p, 16, 8)

		if err != nil {
			return nil, err
		}

		macR[i] = byte(value)
	}

	return macR, nil
}

func MacBytesToString(mac []byte) string {
	parts := make([]string, 6)

	for i, b := range mac {
		parts[i] = fmt.Sprintf("%02X", b)
	}

	return strings.Join(parts, ":")
}

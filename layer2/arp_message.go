// NOTE: This file haven't been tested.

package layer2

import (
	"encoding/binary"
	"fmt"
	"magi/core"
	"magi/utils"
)

/*
Structure Data for ARPMessage:
- Opcode: 2 bytes
- IPaddr: 4 bytes
- MAC: 6 bytes
*/

const (
	ARPRequest = 1
	ARPReply   = 2
)

type ARPMessage struct {
	opcode    uint16 // 1 : request, 2 : reply
	senderMac string
	senderIp  string

	targetMac string
	targetIp  string
}

func (a *ARPMessage) ToBytes() []byte {
	// Init array
	data := make([]byte, 22)
	binary.BigEndian.PutUint16(data[0:2], a.opcode)

	sMac, err1 := utils.MacStringToBytes(a.senderMac)
	tMac, err2 := utils.MacStringToBytes(a.targetMac)
	sIP, err3 := utils.IPv4StringToBytes(a.senderIp)
	tIP, err4 := utils.IPv4StringToBytes(a.targetIp)

	if err1 != nil {
		fmt.Print("senderMac not valid")
		return nil
	}

	if err2 != nil {
		fmt.Print("targetMac not valid")
		return nil
	}

	if err3 != nil {
		fmt.Print("senderIp not valid")
		return nil
	}

	if err4 != nil {
		fmt.Print("targetIp not valid")
		return nil
	}

	// Sender MAC
	copy(data[2:8], sMac)

	// Sender IP
	copy(data[8:12], sIP)

	// Target MAC
	copy(data[12:18], tMac)

	// Target IP
	copy(data[18:22], tIP)

	return data
}

func (a *ARPMessage) FromBytes(data []byte) error {
	// hm
	a.opcode = binary.BigEndian.Uint16(data[0:2])

	// Sender MAC
	a.senderMac = utils.MacBytesToString(data[2:8])

	// Sender IP
	a.senderIp = utils.IPv4BytesToString(data[8:12])

	// Target MAC
	a.targetMac = utils.MacBytesToString(data[12:18])

	// Target IP
	a.targetIp = utils.IPv4BytesToString(data[18:22])

	return nil
}

var _ core.Packet = (*ARPMessage)(nil)

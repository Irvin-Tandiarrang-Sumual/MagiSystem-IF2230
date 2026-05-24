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
	Opcode    uint16 // 1 : request, 2 : reply
	SenderMac string
	SenderIp  string

	TargetMac string
	TargetIp  string
}

func (a *ARPMessage) ToBytes() []byte {
	// Init array
	data := make([]byte, 22)
	binary.BigEndian.PutUint16(data[0:2], a.Opcode)

	sMac, err1 := utils.MacStringToBytes(a.SenderMac)
	tMac, err2 := utils.MacStringToBytes(a.TargetMac)
	sIP, err3 := utils.IPv4StringToBytes(a.SenderIp)
	tIP, err4 := utils.IPv4StringToBytes(a.TargetIp)

	if err1 != nil {
		fmt.Print("SenderMac not valid")
		return nil
	}

	if err2 != nil {
		fmt.Print("TargetMac not valid")
		return nil
	}

	if err3 != nil {
		fmt.Print("SenderIp not valid")
		return nil
	}

	if err4 != nil {
		fmt.Print("TargetIp not valid")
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
	if len(data) < 22 {
		return fmt.Errorf("[ARP] frame terlalu pendek")
	}

	a.Opcode = binary.BigEndian.Uint16(data[0:2])

	// Sender MAC
	a.SenderMac = utils.MacBytesToString(data[2:8])

	// Sender IP
	a.SenderIp = utils.IPv4BytesToString(data[8:12])

	// Target MAC
	a.TargetMac = utils.MacBytesToString(data[12:18])

	// Target IP
	a.TargetIp = utils.IPv4BytesToString(data[18:22])

	return nil
}

var _ core.Packet = (*ARPMessage)(nil)

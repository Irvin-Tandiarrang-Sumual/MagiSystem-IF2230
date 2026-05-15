package layer2

import "magi/core"

type ARPMessage struct {
	opcode    int // 1 : request, 2 : reply
	senderMac string
	senderIp  string
	targetMac string
	targetIp  string
}

func (a *ARPMessage) ToBytes() []byte {
	// implement
	return nil
}

func (a *ARPMessage) FromBytes(data []byte) error {
	// hm
	return nil
}

var _ core.Packet = (*ARPMessage)(nil)

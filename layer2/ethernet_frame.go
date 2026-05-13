package layer2

import "magi/core"

type EthernetFrame struct {
	DstMac    string
	SrcMac    string
	EtherType int // 0x0800 (IPv4), 0x0806 (ARP)
	VlanId    int
	Payload   []byte
}

func (e *EthernetFrame) ToBytes() []byte {
	// implement
	return nil
}

func (e *EthernetFrame) FromBytes(data []byte) error {
	// hm
	return nil
}

var _ core.Packet = (*EthernetFrame)(nil)

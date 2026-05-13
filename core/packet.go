package core

type RawPacket struct {
	Payload []byte
}

type Packet interface {
	ToBytes() []byte
	// Serialize objek menjadi byte mentah (header + payload)"""
	FromBytes(data []byte) error
	// Deserialize byte mentah menjadi instance objek paket
}

func (p *RawPacket) ToBytes() []byte {
	// implement nnt
	return p.Payload
}

func (p *RawPacket) FromBytes(data []byte) error {
	// hm
	p.Payload = make([]byte, len(data))
	copy(p.Payload, data)
	return nil
}

var _ Packet = (*RawPacket)(nil)

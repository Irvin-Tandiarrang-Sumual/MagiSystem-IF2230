package core

type PacketBaseClass struct {
	// header
	// payload
}

type Packet interface {
	ToBytes() []byte
	// Serialize objek menjadi byte mentah (header + payload)"""
	FromBytes(data []byte) error
	// Deserialize byte mentah menjadi instance objek paket
}

package layer3

import "encoding/binary"

type ICMPMessage struct {
	Type     uint8 // 8: Echo Req, 0: Echo Reply, 3: Unreachable, 11: Time Exceeded
	Code     uint8
	Checksum uint16
	Payload  []byte // consider masukin raw
}

func (m *ICMPMessage) ToBytes() []byte {
	data := make([]byte, 4+len(m.Payload))
	data[0] = m.Type
	data[1] = m.Code
	binary.BigEndian.PutUint16(data[2:4], m.Checksum)
	copy(data[4:], m.Payload)
	return data
}

func (m *ICMPMessage) FromBytes(data []byte) error {
	if len(data) < 4 {
		m.Type = 0
		m.Code = 0
		m.Checksum = 0
		m.Payload = nil
		return nil
	}

	m.Type = data[0]
	m.Code = data[1]
	m.Checksum = binary.BigEndian.Uint16(data[2:4])
	m.Payload = make([]byte, len(data[4:]))
	copy(m.Payload, data[4:])
	return nil
}

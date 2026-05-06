package layer2

import "magi/core"

/*
NOTES: semua method yg ada di interface `Node` dan ga ada di `BaseNode`
harus di implement supaya dia bisa dianggap sebagai `Node`
*/
type Switch struct {
	core.BaseNode // mastiin dia punya attribute sm method BaseNode
	MacTable      map[string]int
	// lanjutin sendiri
}

// wajib di-implement
func (s *Switch) HandleReceive(rawBytes []byte) {

}

func (s *Switch) GetType() string {
	return "switch"
}

package layer4

type TCPSocket struct {
	state      string //  "CLOSED"; // LISTEN, SYN_SENT, SYN_RCVD, ESTABLISHED, FIN_WAIT...
	localIP    string
	localPort  uint16
	remoteIP   string
	remotePort uint16

	seqNum      uint32
	expectedAck uint32

	receiveBuffer []uint8
}

func (e *TCPSocket) handleIncomingSegment(segment *TCPSegment) {
	// Implementasi logika State Machine yang masif berada di sini
	// Mengubah status socket berdasarkan kombinasi segment.flags dan state saat ini
}

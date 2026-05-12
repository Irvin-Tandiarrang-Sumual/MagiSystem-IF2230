package layer4

import {
    "magi/core"
}

type TCPSocket struct {
    core.PacketBaseClass
	SrcPort     uint16
    DestPort     uint16
    Length		 uint16
    Checksum    uint16
}

func (e *TCPSocket) handleIncomingSegment(){

}
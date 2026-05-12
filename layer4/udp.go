package layer4

import {
    "magi/core"
}

type UDPSegment struct {
    core.PacketBaseClass
	SrcPort     uint16
    DestPort     uint16
    Length		 uint16
    Checksum    uint16
}
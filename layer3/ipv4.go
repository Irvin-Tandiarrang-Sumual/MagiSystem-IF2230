package layer3

import {
    "magi/core"
}

type IPPacket struct {
    core.PacketBaseClass
    VersionIHL uint8
    TOS        uint8
    TotalLen   uint16
    TTL        uint8
    Protocol   uint8 // 1: ICMP, 6: TCP, 17: UDP
    Checksum   uint16
    SourceIP   string
    DestIP     string
}

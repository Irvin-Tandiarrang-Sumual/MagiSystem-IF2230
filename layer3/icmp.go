package layer3

type ICMPMessage struct {
    core.PacketBaseClass
    Type     uint8 // 8: Echo Req, 0: Echo Reply, 3: Unreachable, 11: Time Exceeded
    Code     uint8
    Checksum uint16
}

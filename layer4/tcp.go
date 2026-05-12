package layer4

import {
    "magi/core"
}

/*
The header follows a simplified TCP structure with:
    - Source and Destination Port (16 bits each)
    - Sequence Number (32 bits)
    - Acknowledgment Number (32 bits)
    - Data Offset (4 bits) and Reserved (4 bits)
    - Flags (8 bits)
    - Window Size (16 bits)
    - Checksum (16 bits)
    - Urgent Pointer (16 bits)
*/

type flag uint8

const (
    //Flag bit positions (Standard TCP)
    FIN_FLAG flag = 0b00000001  //No more data from sender
    SYN_FLAG flag = 0b00000010  //Synchronize sequence numbers
    RST_FLAG flag = 0b00000100  //Reset the connection
    PSH_FLAG flag = 0b00001000  //Push function
    ACK_FLAG flag = 0b00010000  //Acknowledgment field significant
    NAK_FLAG flag = 0b00100000  //Negative Acknowledgment flag (was URG_FLAG)
    ECE_FLAG flag = 0b01000000  //ECN-Echo
    CWR_FLAG flag = 0b10000000  //Congestion Window Reduced
)

type TCPSegment struct {
    core.PacketBaseClass
	SrcPort     uint16
    DestPort     uint16
    SeqNum      uint32
    AckNum      uint32
    Flags       flag // Bitmask: SYN, ACK, FIN, PSH, RST
    WindowSize  uint16
    Checksum    uint16
}
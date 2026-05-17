package core

import "time"

type Link struct {
	InterfaceA Interface
	InterfaceB Interface
	DelayMs    int
}

func NewLink(interfaceA Interface, interfaceB Interface, DelayMs int) *Link {
	link := &Link{
		InterfaceA: interfaceA,
		InterfaceB: interfaceB,
		DelayMs:    DelayMs,
	}
	interfaceA.SetLink(link)
	interfaceB.SetLink(link)
	return link
}

func (l *Link) Transmit(sender Interface, rawBytes []byte) {
	// Melempar byte secara langsung ke ujung antarmuka kabel satunya
	var receiver Interface
	if sender == l.InterfaceA {
		receiver = l.InterfaceB
	} else {
		receiver = l.InterfaceA
	}

	if l.DelayMs > 0 {
		time.Sleep(time.Duration(l.DelayMs) * time.Millisecond)
	}
	receiver.Receive(rawBytes)
}

func (l *Link) GetPeer(me Interface) Interface {
	if me == l.InterfaceA {
		return l.InterfaceB
	}
	return l.InterfaceA
}

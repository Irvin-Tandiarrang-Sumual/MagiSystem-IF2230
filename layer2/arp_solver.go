package layer2

// QueuedPacket menyimpan informasi paket yang menunggu proses ARP resolution selesai
type QueuedPacket struct {
	OutPort int
	VlanID  int
	Payload []byte
}

// Dapat digunakan oleh Host & Router
type ARPSolver struct {
	cache   map[string]string
	pending map[string][]QueuedPacket
}

func NewARPSolver() *ARPSolver {
	return &ARPSolver{
		cache:   make(map[string]string),
		pending: make(map[string][]QueuedPacket),
	}
}

// Mengecek apakah MAC Address sudah ada di cache
func (s *ARPSolver) Lookup(ip string) (string, bool) {
	mac, exists := s.cache[ip]
	return mac, exists
}

// Memasukkan data pemetaan IP ke MAC baru ke dalam cache
func (s *ARPSolver) Insert(ip, mac string) {
	s.cache[ip] = mac
}

// Menambahkan paket ke antrean. 
// Mengembalikan true jika antrean pertama (sehingga perangkat perlu mengirim ARP Request).
func (s *ARPSolver) QueuePacket(ip string, port int, vlanID int, payload []byte) bool {
	isFirst := len(s.pending[ip]) == 0
	s.pending[ip] = append(s.pending[ip], QueuedPacket{
		OutPort: port,
		VlanID:  vlanID,
		Payload: payload,
	})
	return isFirst
}

// Mengambil seluruh paket yang tertahan untuk IP tertentu lalu menghapusnya dari memori
func (s *ARPSolver) PopQueuedPackets(ip string) []QueuedPacket {
	packets := s.pending[ip]
	delete(s.pending, ip)
	return packets
}

// Merakit payload byte untuk pengiriman ARP Request
func GenerateARPRequest(senderMac, senderIp, targetIp string, vlanId int) []byte {
	arp := &ARPMessage{
		Opcode:    ARPRequest,
		SenderMac: senderMac,
		SenderIp:  senderIp,
		TargetMac: "00:00:00:00:00:00",
		TargetIp:  targetIp,
	}

	frame := &EthernetFrame{
		DstMac:    "ff:ff:ff:ff:ff:ff",
		SrcMac:    senderMac,
		EtherType: EtherTypeARP,
		VlanId:    vlanId,
		Payload:   arp.ToBytes(),
	}

	return frame.ToBytes()
}

// Merakit payload byte untuk pengiriman ARP Reply
func GenerateARPReply(localMac, localIp, targetMac, targetIp string, vlanId int) []byte {
	reply := &ARPMessage{
		Opcode:    ARPReply,
		SenderMac: localMac,
		SenderIp:  localIp,
		TargetMac: targetMac,
		TargetIp:  targetIp,
	}

	frame := &EthernetFrame{
		DstMac:    targetMac,
		SrcMac:    localMac,
		EtherType: EtherTypeARP,
		VlanId:    vlanId,
		Payload:   reply.ToBytes(),
	}

	return frame.ToBytes()
}

// Mengembalikan salinan/referensi dari tabel ARP saat ini
func (s *ARPSolver) GetTable() map[string]string {
	return s.cache
}
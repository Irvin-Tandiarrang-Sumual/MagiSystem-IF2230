package cli

import (
	"fmt"
	"magi/errs"
	"strconv"
)

func (c *CLI) HandleHelp(args []string) {
	fmt.Println("\n=================== MAGI SIMULATOR COMMANDS ===================")

	fmt.Println("\n[ Pengujian Jaringan & Aplikasi L7 ]")
	fmt.Println("  <host> ping <ip>                  : Mengirim ICMP Echo Request")
	fmt.Println("  <host> traceroute <ip>            : Melacak rute hop-by-hop")
	fmt.Println("  <host> tcp_connect <ip> <port>    : Melakukan TCP Handshake")
	fmt.Println("  <host> http_get <url>             : Meminta halaman web statis")
	fmt.Println("  <host> http_server start [file]   : Menjalankan web server")
	fmt.Println("  <host> dns_server start           : Menjalankan DNS server")
	fmt.Println("  <host> dhcp_server start          : Menjalankan DHCP server")
	fmt.Println("  <host> dns_resolve <ip> <domain>  : Melakukan query DNS ke server")
	fmt.Println("  <host> http_server stop           : Mematikan web server")
	fmt.Println("  <host> dhcp_discover              : Meminta alokasi IP otomatis")

	fmt.Println("\n[ Inspeksi Entitas ]")
	fmt.Println("  <router> route                    : Menampilkan Routing Table internal")
	fmt.Println("  <switch> mac                      : Menampilkan MAC Address Table internal")
	fmt.Println("  <host|router> arp                 : Menampilkan ARP Cache")
	fmt.Println("  <router> acl add <permit|deny> .. : Memasang aturan filter paket/firewall")
	fmt.Println("  <router> acl show                 : Melihat daftar aturan firewall aktif")
	fmt.Println("  <router> acl clear                : Menghapus semua aturan firewall")
	fmt.Println("  <router> rip_update               : Mem-broadcast tabel routing (RIPv2) ke tetangga")

	fmt.Println("\n[ Konfigurasi Jaringan & VLAN ]")
	fmt.Println("  ip_set <device> <port> <ip>       : Mengatur IP Address pada port tertentu")
	fmt.Println("  gateway_set <device> <gateway_ip> : Mengatur Default Gateway pada perangkat")
	fmt.Println("  vlan_set <switch> <port> <mode>   : Mengatur mode VLAN (access <id> | trunk | none)")

	fmt.Println("\n[ Manajemen Topologi Dinamis ]")
	fmt.Println("  create <host|router|switch> <name>: Membuat instance device baru")
	fmt.Println("  link <device1> <device2>          : Menyambungkan kabel antar perangkat")
	fmt.Println("  unlink <device1> <device2>        : Memutuskan sambungan kabel")
	fmt.Println("  topology                          : Mencetak layout topologi jaringan aktif")
	fmt.Println("  topology_view                     : Men-generate visualisasi HTML dari topologi aktif")
	fmt.Println("  save [filename]                   : Menyimpan status topologi ke file .json")
	fmt.Println("  load [filename]                   : Memuat file .json ke dalam simulasi")
	fmt.Println("  exit / quit                       : Menutup simulator")

	fmt.Println("\n[ Additional ]")
	fmt.Println("  help                              : Menampilkan daftar perintah ini")
	fmt.Println("  addnewinterface                   : Menambahkan interface ke sebuah node (kecuali host)")
	fmt.Println("  showdevice                        : Menampilkan detail sebuah device")
	fmt.Println("  web_start                         : Memulai server MAGI Web Dashboard (GUI)")

	fmt.Println("\n===============================================================")
}


/*
AddNewInterface <device> <jumlah interface tambahan>
Menambahkan interface ke sebuah node (kecuali host)
*/
func (c *CLI) HandleAddNewInterface(args []string) {
	if len(args) < 2 {
		errs.PrintUsageError("Penggunaan: AddNewInterface <device> <jumlah interface>")
		return
	}

	deviceName := args[0]
	amount, err := strconv.Atoi(args[1])
	if err != nil {
		errs.PrintUsageError("Jumlah interface harus berupa angka yang valid!")
		return
	}

	err = c.state.AddNewInterface(deviceName, amount)
	if err != nil {
		errs.PrintErrorf("%v", err)
	} else {
		fmt.Printf("[System] Berhasil menambahkan %d interface baru ke perangkat %s.\n", amount, deviceName)
	}
}

/*
ShowDevice <device>
Menampilkan detail sebuah device
*/
func (c *CLI) HandleShowDevice(args []string) {
	if len(args) < 1 {
		errs.PrintUsageError("Penggunaan: ShowDevice <device>")
		return
	}

	deviceName := args[0]

	result, err := c.state.ShowDevice(deviceName)
	if err != nil {
		errs.PrintErrorf("%v", err)
	} else {
		fmt.Print(result)
	}
}
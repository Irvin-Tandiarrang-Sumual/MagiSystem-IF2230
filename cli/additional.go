package cli

import "fmt"

func (c *CLI) HandleHelp(args []string) {
	fmt.Println("\n=================== MAGI SIMULATOR COMMANDS ===================")

	fmt.Println("\n[ Pengujian Jaringan & Aplikasi L7 ]")
	fmt.Println("  <host> ping <ip>                  : Mengirim ICMP Echo Request")
	fmt.Println("  <host> traceroute <ip>            : Melacak rute hop-by-hop")
	fmt.Println("  <host> tcp_connect <ip> <port>    : Melakukan TCP Handshake")
	fmt.Println("  <host> http_get <url>             : Meminta halaman web statis")
	fmt.Println("  <host> http_server start [file]   : Menjalankan web server")
	fmt.Println("  <host> http_server stop           : Mematikan web server")
	fmt.Println("  <host> dhcp_discover              : Meminta alokasi IP otomatis")

	fmt.Println("\n[ Inspeksi Entitas ]")
	fmt.Println("  <router> route                    : Menampilkan Routing Table internal")
	fmt.Println("  <switch> mac                      : Menampilkan MAC Address Table internal")
	fmt.Println("  <host|router> arp                 : Menampilkan ARP Cache")

	fmt.Println("\n[ Manajemen Topologi Dinamis ]")
	fmt.Println("  create <host|router|switch> <name>: Membuat instance device baru")
	fmt.Println("  link <device1> <device2>          : Menyambungkan kabel antar perangkat")
	fmt.Println("  unlink <device1> <device2>        : Memutuskan sambungan kabel")
	fmt.Println("  topology                          : Mencetak layout topologi jaringan aktif")
	fmt.Println("  save [filename]                   : Menyimpan status topologi ke file .json")
	fmt.Println("  load [filename]                   : Memuat file .json ke dalam simulasi")
	fmt.Println("  exit / quit                       : Menutup simulator")

	fmt.Println("\n[ Additional ]")
	fmt.Println("  help                              : Menampilkan daftar perintah ini")

	fmt.Println("\n===============================================================")
}

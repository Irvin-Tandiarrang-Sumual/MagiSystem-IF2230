package cli

import "fmt"

/*
create <host|router|switch> <name>
Membuat instance entitas device baru ke dalam arena simulasi.
*/
func (c *CLI) HandleCreate(args []string) {
}

/*
link <device1> <device2>
Menyambungkan kabel antara dua antarmuka perangkat.
*/
func (c *CLI) HandleLink(args []string) {
}

/*
unlink <device1> <device2>
Memutuskan sambungan kabel antara dua antarmuka perangkat.
*/
func (c *CLI) HandleUnlink(args []string) {
}

/*
topology
Mencetak deskripsi singkat layout topologi jaringan aktif ke layar terminal.
*/
func (c *CLI) HandleTopology(args []string) {
	// ga perlu args, cuma biar konsisten sajah :v
	fmt.Println(c.state.Topology())
}

/*
exit / quit
Menutup simulator.
*/
func (c *CLI) HandleQuit(args []string) {
	// ga perlu args, cuma biar konsisten sajah :v
}

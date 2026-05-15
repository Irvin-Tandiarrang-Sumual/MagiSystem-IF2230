package main

import (
	"magi/app"
	"magi/cli"
)

func main() {
	cli := cli.NewCLI(app.NewEmptyState())
	/*
		Adjust sisanya sesuai kebutuhan, kalo buat
		testing" aja jangan di commit ya :V
		nanti di akhir cuma manggil cli.run aja
	*/
	// contoh
	cli.HandleLoad([]string{"topology.json"})
}

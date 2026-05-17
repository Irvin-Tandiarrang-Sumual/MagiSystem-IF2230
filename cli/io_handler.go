package cli

import (
	"fmt"
)

/*
save [filename]
Menyimpan status topologi saat ini menjadi file berformat .json.
*/
func (c *CLI) HandleSave(args []string) {
	if len(args) < 1 {
		fmt.Println("[Error] Penggunaan: save <filename>")
		return
	}
	err := c.state.Save(args[0])
	if err != nil {
		fmt.Printf("[Error] Gagal menyimpan file: %v\n", err)
	} else {
		fmt.Printf("[System] Topologi berhasil disimpan ke %s\n", args[0])
	}
}

/*
load [filename]
Memuat file .json ke dalam simulasi.
*/
func (c *CLI) HandleLoad(args []string) {
	if len(args) < 1 {
		fmt.Println("[Error] Penggunaan: load <filename>")
		return
	}
	if err := c.state.Load(args[0]); err != nil {
		fmt.Printf("[Error] Gagal memuat file: %v\n", err)
		return
	}
	fmt.Printf("[System] Topologi berhasil dimuat dari %s\n", args[0])
}

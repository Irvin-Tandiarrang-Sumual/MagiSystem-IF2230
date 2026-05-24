package cli

import (
	"fmt"
	"magi/errs"
	"strings"
)

/*
save [filename]
Menyimpan status topologi saat ini menjadi file berformat .json.
*/
func (c *CLI) HandleSave(args []string) {
	if len(args) < 1 {
		errs.PrintUsageError("Penggunaan: save <filename>")
		return
	}
	err := c.state.Save(args[0])
	if err != nil {
		errs.PrintErrorf("Gagal menyimpan file: %v", err)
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
		errs.PrintUsageError("Penggunaan: load <filename>")
		return
	}

	filename := args[0]

	if !strings.HasPrefix(filename, "topology/") {
		filename = "topology/" + filename
	}

	if err := c.state.Load(filename); err != nil {
		errs.PrintErrorf("Gagal memuat file: %v", err)
		return
	}

	fmt.Printf("[System] Topologi berhasil dimuat dari %s\n", args[0])
}

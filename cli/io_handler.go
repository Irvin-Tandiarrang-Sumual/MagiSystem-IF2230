package cli

/*
save [filename]
Menyimpan status topologi saat ini menjadi file berformat .json.
*/
func (c *CLI) HandleSave(args []string) {
}

/*
load [filename]
Memuat file .json ke dalam simulasi.
*/
func (c *CLI) HandleLoad(args []string) {
	c.state.Load(args[0])
}

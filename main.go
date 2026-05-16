package main

import (
	"magi/app"
	"magi/cli"
)

func main() {
	cli := cli.NewCLI(app.NewEmptyState())
	cli.Run()
}

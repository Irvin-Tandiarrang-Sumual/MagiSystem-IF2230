package cli

import (
	"bufio"
	"fmt"
	"magi/app"
	"os"
	"strings"
)

type CLI struct {
	state *app.State
}

func NewCLI(state *app.State) *CLI {
	return &CLI{
		state: state,
	}
}

// signature
type CommandHandler func(args []string)

// run entry point yg dipanggil
func (c *CLI) Run() {
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("Welcome to Magi CLI. Type 'help' to see all command. Type 'quit' or 'exit' to quit.")

	for {
		fmt.Print("magi> ")

		if !scanner.Scan() {
			break
		}

		line := scanner.Text()
		trimmedLine := strings.ToLower(strings.TrimSpace(line))

		if trimmedLine == "" {
			continue
		}

		if trimmedLine == "exit" || trimmedLine == "quit" {
			fmt.Println("Goodbye!")
			break
		}

		c.ExecuteCommand(trimmedLine)
	}
}

// mapping command X bakal ngaktifin yg mana
func (c *CLI) GetCommands() map[string]CommandHandler {
	return map[string]CommandHandler{
		// pengujian jaringan & aplikasi l7
		"ping":          c.HandlePing,
		"traceroute":    c.HandleTraceRoute,
		"tcp_connect":   c.HandleTcpConnect,
		"http_get":      c.HandleHttpGet,
		"http_server":   c.HandleHttpServer,
		"dhcp_discover": c.HandleDhcpDiscover,
		// inspeksi entitas
		"route": c.HandleRoute,
		"mac":   c.HandleMac,
		"arp":   c.HandleArp,
		// manajemen topologi dinamis
		"create":   c.HandleCreate,
		"link":     c.HandleLink,
		"unlink":   c.HandleUnlink,
		"topology": c.HandleTopology,
		"save":     c.HandleSave,
		"load":     c.HandleLoad,
		// additional
		// help
		"help": c.HandleHelp,
	}
}

// execute command
func (c *CLI) ExecuteCommand(line string) {
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return
	}

	cmd := fields[0]
	handlerMap := c.GetCommands()
	if handler, ok := handlerMap[cmd]; ok {
		handler(fields[1:])
	} else {
		fmt.Printf("[Error] Unknown command: %s\n", cmd)
	}
}

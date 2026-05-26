package cli

import (
	"bufio"
	"fmt"
	"magi/errs"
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
		trimmedLine := strings.TrimSpace(line)

		if trimmedLine == "" {
			continue
		}

		if strings.EqualFold(trimmedLine, "exit") || strings.EqualFold(trimmedLine, "quit") {
			fmt.Println("Goodbye!")
			break
		}

		c.ExecuteCommand(trimmedLine)
		c.state.ProcessHTTPServers()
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
		"dns_server":    c.HandleDnsServer,
		"dhcp_server":   c.HandleDhcpServer,
		"dns_resolve":   c.HandleDnsResolve,
		"dhcp_discover": c.HandleDhcpDiscover,
		// inspeksi entitas
		"route":      c.HandleRoute,
		"mac":        c.HandleMac,
		"arp":        c.HandleArp,
		"acl":        c.HandleAcl,
		"rip_update": c.HandleRipUpdate,
		// manajemen topologi dinamis
		"create":   c.HandleCreate,
		"link":     c.HandleLink,
		"unlink":   c.HandleUnlink,
		"topology": c.HandleTopology,
		"topology_view": c.HandleTopologyView,
		"save":     c.HandleSave,
		"load":     c.HandleLoad,
		// additional
		"addnewinterface": c.HandleAddNewInterface,
		"showdevice":      c.HandleShowDevice,
		"web_start":       c.HandleWebStart,
		// help
		"help": c.HandleHelp,
		// set ip
		"ip_set":      c.HandleSetIp,
		"gateway_set": c.HandleSetGateway,
		// vlan config
		"vlan_set": c.HandleVlanSet,
	}
}

// execute command
func (c *CLI) ExecuteCommand(line string) {
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return
	}

	handlerMap := c.GetCommands()

	cmd := strings.ToLower(fields[0])
	if handler, ok := handlerMap[cmd]; ok {
		handler(fields[1:])
		return
	}

	if len(fields) >= 2 {
		cmd = strings.ToLower(fields[1])
		if handler, ok := handlerMap[cmd]; ok {
			args := append([]string{fields[0]}, fields[2:]...)
			handler(args)
			return
		}
	}

	errs.PrintErrorf("Unknown command: %s", fields[0])
}

package cli

import (
	"fmt"
	"magi/errs"
	"magi/layer7"
	"strconv"
	"strings"
)

/*
<host> ping <ip>
E.g., H1 ping 192.168.1.11 (Mengirim ICMP Echo Request)
*/
func (c *CLI) HandlePing(args []string) {
	if len(args) < 2 {
		return
	}
	fmt.Printf("[System] %s\n", c.state.Ping(args[0], args[1]))
}

/*
<host> traceroute <ip>
E.g., H1 traceroute 10.0.0.11 (Melacak rute hop-by-hop)
*/
func (c *CLI) HandleTraceRoute(args []string) {
	if len(args) < 2 {
		return
	}
	fmt.Printf("[System] %s\n", c.state.TraceRoute(args[0], args[1]))
}

/*
<host> tcp_connect <ip> <port>
E.g., H1 tcp_connect 192.168.1.11 80
(Melakukan TCP Handshake)
*/
func (c *CLI) HandleTcpConnect(args []string) {
	if len(args) < 3 {
		errs.PrintUsageError("Penggunaan: <host> tcp_connect <ip> <port>")
		return
	}
	ip := args[1]
	port, err := strconv.Atoi(args[2])
	if err != nil {
		errs.PrintErrorf("Port tidak valid: %s", args[2])
		return
	}
	result, err := c.state.TcpConnect(args[0], ip, port)
	if err != nil {
		errs.PrintErrorf("%v", err)
		return
	}
	fmt.Printf("[System] %s\n", result)
}

/*
<host> http_get <url>
E.g., H1 http_get www.internet.com
(Meminta halaman web statis)
*/
func (c *CLI) HandleHttpGet(args []string) {
	if len(args) < 2 {
		errs.PrintUsageError("Penggunaan: <host> http_get <url|ip>")
		return
	}

	res := c.state.HttpGet(args[0], args[1])
	if strings.Contains(strings.ToLower(res), "gagal") || strings.Contains(strings.ToLower(res), "timeout") {
		errs.PrintErrorf("%s", res)
	} else {
		fmt.Printf("[System] HTTP GET Berhasil:\n%s\n", res)
	}
}

/*
<host> http_server start [file]
E.g., H1 http_server start index.html (Menjalankan web server)
*/

/*
<host> http_server stop
E.g., H1 http_server stop (Mematikan web server)
*/

func (c *CLI) HandleHttpServer(args []string) {
	if len(args) < 2 {
		errs.PrintUsageError("Penggunaan: <host> http_server start|stop")
		return
	}

	action := strings.ToLower(args[1])
	switch action {
	case "start":
		var file string
		if len(args) >= 3 {
			file = args[2]
		}
		fmt.Printf("[System] %s\n", c.state.HttpServerStart(args[0], file))
	case "stop":
		fmt.Printf("[System] %s\n", c.state.HttpServerStop(args[0]))
	default:
		errs.PrintUsageError("Penggunaan: <host> http_server start|stop")
	}
}

/*
<host> dns_server start
E.g., H1 dns_server start (Menjalankan DNS server sederhana)
*/
func (c *CLI) HandleDnsServer(args []string) {
	if len(args) < 2 {
		errs.PrintUsageError("Penggunaan: <host> dns_server start")
		return
	}

	if args[1] != "start" {
		errs.PrintUsageError("Penggunaan: <host> dns_server start")
		return
	}

	fmt.Printf("[System] %s\n", c.state.DnsServerStart(args[0]))
}

/*
<host> dns_resolve <server_ip> <domain>
E.g., H2 dns_resolve 192.168.1.10 www.magi.com (Meminta resolusi DNS)
*/
func (c *CLI) HandleDnsResolve(args []string) {
	if len(args) < 3 {
		errs.PrintUsageError("Penggunaan: <host> dns_resolve <server_ip> <domain>")
		return
	}

	fmt.Printf("[System] %s\n", c.state.DnsResolve(args[0], args[1], args[2]))
}

/*
<host> dhcp_discover
E.g., H3 dhcp_discover (Meminta alokasi IP otomatis)
*/
func (c *CLI) HandleDhcpDiscover(args []string) {
	if len(args) < 1 {
		errs.PrintUsageError("Penggunaan: <host> dhcp_discover")
		return
	}

	fmt.Printf("[System] %s\n", c.state.DhcpDiscover(args[0]))

}

/*
<host> dhcp_server start
E.g., H1 dhcp_server start (Menjalankan DHCP server sederhana)
*/
func (c *CLI) HandleDhcpServer(args []string) {
	if len(args) < 2 {
		errs.PrintUsageError("Penggunaan: <host> dhcp_server start")
		return
	}

	if args[1] != "start" {
		errs.PrintUsageError("Penggunaan: <host> dhcp_server start")
		return
	}

	fmt.Println(c.state.DhcpServerStart(args[0]))
}

/*
<router> rip_update
Memicu router untuk mem-broadcast tabel routing-nya ke tetangga via RIPv2.
*/
func (c *CLI) HandleRipUpdate(args []string) {
	if len(args) < 1 {
		errs.PrintUsageError("Penggunaan: <router> rip_update")
		return
	}

	// Nyalakan RIP Server pada semua router 
	for name, node := range c.state.Nodes {
		if node.GetType() == "router" {
			if _, exists := c.state.RIPServers[name]; !exists {
				// Type assertion ke interface-nya langsung
				if ripRouter, ok := node.(layer7.RIPRouter); ok {
					ripServer := layer7.NewRIPServer(ripRouter)
					_ = ripServer.Start()
					c.state.RIPServers[name] = ripServer
				}
			}
		}
	}

	routerName := args[0]
	
	ripServer, exists := c.state.RIPServers[routerName]
	if !exists {
		errs.PrintErrorf("RIP Server gagal diinisialisasi pada perangkat %s.", routerName)
		return
	}

	ripServer.Broadcast()
	fmt.Printf("[System] Trigger RIPv2 Broadcast berhasil dikirim dari %s\n", routerName)
}

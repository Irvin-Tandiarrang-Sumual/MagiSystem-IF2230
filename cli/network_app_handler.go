package cli

import "fmt"

/*
<host> ping <ip>
E.g., H1 ping 192.168.1.11 (Mengirim ICMP Echo Request)
*/
func (c *CLI) HandlePing(args []string) {
	if len(args) < 2 {
		return
	}
	fmt.Println(c.state.Ping(args[0], args[1]))
}

/*
<host> traceroute <ip>
E.g., H1 traceroute 10.0.0.11 (Melacak rute hop-by-hop)
*/
func (c *CLI) HandleTraceRoute(args []string) {
	if len(args) < 2 {
		return
	}
	fmt.Println(c.state.TraceRoute(args[0], args[1]))
}

/*
<host> tcp_connect <ip> <port>
E.g., H1 tcp_connect 192.168.1.11 80
(Melakukan TCP Handshake)
*/
func (c *CLI) HandleTcpConnect(args []string) {

}

/*
<host> http_get <url>
E.g., H1 http_get www.internet.com
(Meminta halaman web statis)
*/
func (c *CLI) HandleHttpGet(args []string) {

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
	// punya 2 mode, start sm si stop

}

/*
<host> dhcp_discover
E.g., H3 dhcp_discover (Meminta alokasi IP otomatis)
*/
func (c *CLI) HandleDhcpDiscover(args []string) {

}

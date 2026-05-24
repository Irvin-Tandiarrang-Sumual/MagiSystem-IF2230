package layer7

import (
	"fmt"
	"magi/devices"
	"strings"
	"time"
	"os"
)

type HTTPServer struct {
	host    *devices.Host
	socket  *MagiSocket
	running bool
	stop    chan struct{}
}

func NewHTTPServer(host *devices.Host) (*HTTPServer, error) {
	sock := NewMagiSocket(host, AF_INET, SOCK_STREAM)
	bindIP := host.GetLocalIPv4()
	if err := sock.Bind(bindIP, 80); err != nil {
		return nil, err
	}
	if err := sock.Listen(5); err != nil {
		return nil, err
	}

	server := &HTTPServer{host: host, socket: sock, stop: make(chan struct{})}
	return server, nil
}

func (s *HTTPServer) Start() {
	if s.running {
		return
	}
	s.running = true
	go func() {
		for s.running {
			conn, err := s.socket.Accept()
			if err != nil {
				select {
				case <-s.stop:
					return
				default:
					time.Sleep(10 * time.Millisecond)
					continue
				}
			}

			go s.handleConnection(conn)
		}
	}()
}

func (s *HTTPServer) Stop() {
	if !s.running {
		return
	}
	s.running = false
	close(s.stop)
	_ = s.socket.Close()
}

func (s *HTTPServer) handleConnection(conn *MagiSocket) {
	defer conn.Close()

	// wait for request data (retry a bit)
	var data []byte
	var err error
	start := time.Now()
	for time.Since(start) < 3*time.Second {
		data, err = conn.Recv(65535)
		fmt.Printf("[HTTPServer] recv attempt err=%v len=%d\n", err, len(data))
		if err == nil && len(data) > 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err != nil || len(data) == 0 {
		rip, rport := conn.tcp.GetRemoteAddr()
		fmt.Printf("[HTTPServer] no request data from %s:%d\n", rip, rport)
		return
	}
	fmt.Printf("[HTTPServer] received request len=%d\n", len(data))
	req := string(data)
	if strings.Contains(req, "GET / HTTP/1.1") || strings.HasPrefix(req, "GET / ") {
		fileData, err := os.ReadFile("www/index.html")
		
		var body string
		if err != nil {
			// Jika file tidak ditemukan, kirim error 404
			body = "<html><body><h1>404 Not Found</h1><p>File index.html tidak ditemukan di directory.</p></body></html>"
		} else {
			// Jika ditemukan, jadikan isi file tersebut sebagai body
			body = string(fileData)
		}

		headers := fmt.Sprintf("HTTP/1.1 200 OK\r\nContent-Length: %d\r\nContent-Type: text/html\r\nConnection: close\r\n\r\n", len(body))
		resp := []byte(headers + body)
		rip, rport := conn.tcp.GetRemoteAddr()
		fmt.Printf("[HTTPServer] sending response to %s:%d (len=%d)\n", rip, rport, len(resp))
		_ = conn.Send(resp)
		return
	}
}

// Simple HTTP client helper
func HttpGet(host *devices.Host, ip string, path string) (string, error) {
	sock := NewMagiSocket(host, AF_INET, SOCK_STREAM)
	if err := sock.Connect(ip, 80); err != nil {
		return "", err
	}

	// wait for connection established (up to ~5s)
	connected := false
	for i := 0; i < 500; i++ {
		if sock.tcp != nil && sock.tcp.IsConnected() {
			connected = true
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !connected {
		return "", fmt.Errorf("TCP handshake timeout")
	}

	requestPath := "/"
	if path != "" {
		requestPath = path
	}

	req := fmt.Sprintf("GET %s HTTP/1.1\r\nHost: %s\r\nConnection: close\r\n\r\n", requestPath, ip)
	if err := sock.Send([]byte(req)); err != nil {
		return "", err
	}
	fmt.Printf("[HttpGet] request sent to %s len=%d\n", ip, len(req))

	var b strings.Builder
	// Try reading response for up to 3 seconds
	start := time.Now()
	for time.Since(start) < 3*time.Second {
		payload, err := sock.Recv(65535)
		if err != nil {
			time.Sleep(10 * time.Millisecond)
			continue
		}
		if len(payload) == 0 {
			break
		}
		b.Write(payload)
		// if payload smaller than buffer, likely end of response
		if len(payload) < 65535 {
			break
		}
	}
	_ = sock.Close()
	return b.String(), nil
}

package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
)

var webServerStartOnce sync.Once
var webServerAlreadyStarted bool

// Untuk graf Vis.js di Frontend
type VisNode struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Shape string `json:"shape"`
	Color string `json:"color"`
	Image string `json:"image,omitempty"`
	Title string `json:"title,omitempty"`
}

type VisEdge struct {
	From  string `json:"from"`
	To    string `json:"to"`
	Label string `json:"label"`
}

type TopologyData struct {
	Nodes []VisNode `json:"nodes"`
	Edges []VisEdge `json:"edges"`
}

// Untuk Request/Response Terminal Web
type CommandRequest struct {
	Command string `json:"command"`
}

type CommandResponse struct {
	Output string `json:"output"`
}

// Mencegat output terminal (stdout) ke dalam string
func (c *CLI) executeAndCapture(cmd string) string {
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w
	c.ExecuteCommand(cmd)
	w.Close()
	os.Stdout = oldStdout
	var buf bytes.Buffer
	_, _ = io.Copy(&buf, r)
	return strings.TrimSpace(buf.String())
}

/*
Web API Handlers
*/
func (c *CLI) apiTopologyHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	data := TopologyData{
		Nodes: []VisNode{},
		Edges: []VisEdge{},
	}

	// Parsing Nodes
	for name, node := range c.state.Nodes {
		if node == nil {
			continue
		}
		
		nodeType := strings.ToLower(node.GetType())
		shape := "image"
		imagePath := "assets/host.png"

		if nodeType == "router" {
			imagePath = "assets/router.png"
		} else if strings.Contains(nodeType, "switch") {
			imagePath = "assets/switch.png"
		} else if nodeType == "host" {
			imagePath = "assets/host.png"
		}

		title := fmt.Sprintf("Device: %s", name)
		type IPv4Provider interface { GetLocalIPv4() string }
		if provider, ok := node.(IPv4Provider); ok {
			ip := provider.GetLocalIPv4()
			if ip != "" && ip != "0.0.0.0" {
				title = ip // Simpan IP secara eksplisit
			}
		}

		data.Nodes = append(data.Nodes, VisNode{
			ID:    name,
			Label: fmt.Sprintf("%s\n(%s)", name, node.GetType()),
			Shape: shape,
			Image: imagePath, 
			Title: title,
		})
	}

	// Parsing Edges
	for _, link := range c.state.Links {
		// Memastikan kabel dan kedua interface-nya ada
		if link == nil || link.InterfaceA == nil || link.InterfaceB == nil {
			continue
		}

		nodeA := link.InterfaceA.GetNode()
		nodeB := link.InterfaceB.GetNode()

		// Pastikan device di ujung lain ada
		if nodeA == nil || nodeB == nil {
			continue
		}

		data.Edges = append(data.Edges, VisEdge{
			From:  nodeA.GetName(),
			To:    nodeB.GetName(),
			Label: fmt.Sprintf("%dms", link.DelayMs),
		})
	}

	json.NewEncoder(w).Encode(data)
}

func (c *CLI) apiCommandHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req CommandRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	output := c.executeAndCapture(req.Command)
	json.NewEncoder(w).Encode(CommandResponse{Output: output})
}

/*
HandleWebStart
Menjalankan Web Server di background
*/
func (c *CLI) HandleWebStart(args []string) {
	port := "8080"
	if len(args) > 0 {
		port = args[0]
	}

	webServerStartOnce.Do(func() {
		mux := http.NewServeMux()
		mux.HandleFunc("/api/topology", c.apiTopologyHandler)
		mux.HandleFunc("/api/command", c.apiCommandHandler)

		// Routing untuk menampilkan file HTML statis
		mux.Handle("/", http.FileServer(http.Dir("./web")))

		fmt.Printf("[System] Memulai MAGI Web Dashboard di http://localhost:%s\n", port)

		// Jalankan server di goroutine agar tidak memblokir CLI terminal
		go func() {
			err := http.ListenAndServe(":"+port, mux)
			if err != nil {
				fmt.Printf("\n[Error] Web Server berhenti: %v\nmagi> ", err)
			}
		}()
		webServerAlreadyStarted = true
	})
}
package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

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
HandleWebStart
Menampilkan status bahwa dashboard web dinonaktifkan
*/
func (c *CLI) HandleWebStart(args []string) {
	_ = args
	fmt.Println("[System] Web Dashboard dinonaktifkan: implementasi ini tidak menggunakan net/http atau goroutine")
}
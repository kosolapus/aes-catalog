// Mock MCP HTTP server for local federation smoke tests (strict Accept header).
// Usage: go run scripts/mock-mcp-http.go [addr]
package main

import (
	"encoding/json"
	"flag"
	"io"
	"log"
	"net/http"
	"strings"
)

const sessionID = "mock-mcp-session"

func main() {
	addr := flag.String("addr", ":9999", "listen address")
	flag.Parse()

	http.HandleFunc("/mcp", func(w http.ResponseWriter, r *http.Request) {
		accept := r.Header.Get("Accept")
		if !strings.Contains(accept, "application/json") || !strings.Contains(accept, "text/event-stream") {
			http.Error(w, "Not Acceptable: Client must accept both application/json and text/event-stream", http.StatusNotAcceptable)
			return
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		var req struct {
			Method string `json:"method"`
		}
		if err := json.Unmarshal(body, &req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch req.Method {
		case "initialize":
			w.Header().Set("Mcp-Session-Id", sessionID)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"jsonrpc": "2.0", "id": 1,
				"result": map[string]any{"protocolVersion": "2024-11-05"},
			})
		case "tools/list":
			if r.Header.Get("Mcp-Session-Id") != sessionID {
				http.Error(w, "wrong session", http.StatusUnauthorized)
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"jsonrpc": "2.0", "id": 1,
				"result": map[string]any{
					"tools": []map[string]any{{
						"name": "echo", "description": "echo tool",
						"inputSchema": map[string]any{"type": "object"},
					}},
				},
			})
		default:
			http.Error(w, "unknown method", http.StatusBadRequest)
		}
	})

	log.Printf("mock MCP HTTP listening on %s (/mcp)", *addr)
	log.Fatal(http.ListenAndServe(*addr, nil)) // #nosec G114 -- local test helper only
}

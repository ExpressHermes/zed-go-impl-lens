// Command go-impl-lens is a minimal LSP server used for the v0 feasibility
// spike. It advertises a code lens provider and a single executeCommand, and
// returns a hard-coded "Test Lens" for every file opened. Its purpose is to
// verify the secondary-LSP-emits-code-lens-into-Zed loop end-to-end before any
// real implementation logic is written.
//
// Real v1 logic (AST scan, type analysis, caching) lives elsewhere; this
// binary is intentionally tiny and hand-rolls the JSON-RPC framing so the
// spike has no moving parts beyond stdlib.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
	"strings"
)

type message struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func readMessage(r *bufio.Reader) ([]byte, error) {
	contentLength := -1
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return nil, err
		}
		line = strings.TrimRight(line, "\r\n")
		if line == "" {
			break
		}
		if v, ok := strings.CutPrefix(line, "Content-Length: "); ok {
			n, err := strconv.Atoi(v)
			if err != nil {
				return nil, fmt.Errorf("bad Content-Length: %w", err)
			}
			contentLength = n
		}
	}
	if contentLength < 0 {
		return nil, fmt.Errorf("missing Content-Length header")
	}
	buf := make([]byte, contentLength)
	if _, err := io.ReadFull(r, buf); err != nil {
		return nil, err
	}
	return buf, nil
}

func writeMessage(w io.Writer, body []byte) error {
	_, err := fmt.Fprintf(w, "Content-Length: %d\r\n\r\n%s", len(body), body)
	return err
}

func main() {
	log.SetOutput(os.Stderr)
	log.SetFlags(log.Ltime | log.Lmicroseconds)
	log.Println("go-impl-lens v0-spike: starting")

	in := bufio.NewReader(os.Stdin)
	for {
		body, err := readMessage(in)
		if err != nil {
			if err == io.EOF {
				log.Println("stdin closed, exiting")
				return
			}
			log.Printf("read error: %v", err)
			return
		}
		var msg message
		if err := json.Unmarshal(body, &msg); err != nil {
			log.Printf("parse error: %v (body=%s)", err, body)
			continue
		}
		log.Printf(">>> method=%q id=%s", msg.Method, string(msg.ID))
		handle(msg)
	}
}

func handle(msg message) {
	switch msg.Method {
	case "initialize":
		respond(msg.ID, map[string]any{
			"capabilities": map[string]any{
				"codeLensProvider": map[string]any{
					"resolveProvider": false,
				},
				"executeCommandProvider": map[string]any{
					"commands": []string{"go-impl-lens.showImplementations"},
				},
			},
			"serverInfo": map[string]string{
				"name":    "go-impl-lens",
				"version": "0.0.1-v0-spike",
			},
		})

	case "initialized", "textDocument/didOpen", "textDocument/didChange",
		"textDocument/didClose", "textDocument/didSave", "$/cancelRequest":
		// Notifications we don't act on. No response.

	case "textDocument/codeLens":
		var p struct {
			TextDocument struct {
				URI string `json:"uri"`
			} `json:"textDocument"`
		}
		_ = json.Unmarshal(msg.Params, &p)
		log.Printf("    codeLens for uri=%s", p.TextDocument.URI)

		// VS Code-style: use `editor.action.showReferences` with all the
		// target locations baked into the arguments. The client recognizes
		// this command and renders a picker locally — no round-trip to the
		// server. This is how `vtsls` surfaces its "N references" lens in
		// Zed (per docs/RESEARCH.md §3).
		//
		// Arguments shape (VS Code convention):
		//   [ uri:string, position:Position, locations:Location[] ]
		fakeLocations := []map[string]any{{
			"uri": p.TextDocument.URI,
			"range": map[string]any{
				"start": map[string]int{"line": 10, "character": 0},
				"end":   map[string]int{"line": 10, "character": 1},
			},
		}}
		respond(msg.ID, []map[string]any{{
			"range": map[string]any{
				"start": map[string]int{"line": 0, "character": 0},
				"end":   map[string]int{"line": 0, "character": 1},
			},
			"command": map[string]any{
				"title":   "Test Lens (showReferences)",
				"command": "editor.action.showReferences",
				"arguments": []any{
					p.TextDocument.URI,
					map[string]int{"line": 0, "character": 0},
					fakeLocations,
				},
			},
		}})

	case "workspace/executeCommand":
		// Kept as a fallback path / diagnostic. With the
		// `editor.action.showReferences` lens approach, Zed should handle
		// the click client-side and never call back here. If we DO see this
		// hit, something is routing through executeCommand and we should
		// know about it. Just ack with null.
		log.Printf("    executeCommand fallback params=%s", string(msg.Params))
		respond(msg.ID, nil)

	case "shutdown":
		respond(msg.ID, nil)

	case "exit":
		log.Println("exit received, goodbye")
		os.Exit(0)

	default:
		// Unknown request → method-not-found per JSON-RPC. Unknown
		// notifications (no id) are silently ignored.
		if len(msg.ID) > 0 {
			respondError(msg.ID, -32601, "method not found: "+msg.Method)
		}
	}
}

func respond(id json.RawMessage, result any) {
	if len(id) == 0 {
		return
	}
	out := message{JSONRPC: "2.0", ID: id}
	r, err := json.Marshal(result)
	if err != nil {
		log.Printf("marshal result error: %v", err)
		return
	}
	out.Result = r
	body, err := json.Marshal(out)
	if err != nil {
		log.Printf("marshal envelope error: %v", err)
		return
	}
	log.Printf("<<< id=%s bytes=%d", string(id), len(body))
	if err := writeMessage(os.Stdout, body); err != nil {
		log.Printf("write error: %v", err)
	}
}

func respondError(id json.RawMessage, code int, msgText string) {
	out := message{
		JSONRPC: "2.0",
		ID:      id,
		Error:   &rpcError{Code: code, Message: msgText},
	}
	body, _ := json.Marshal(out)
	log.Printf("<<< id=%s error=%q", string(id), msgText)
	_ = writeMessage(os.Stdout, body)
}

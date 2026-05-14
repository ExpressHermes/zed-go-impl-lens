// Command go-impl-lens is an LSP server that emits "N implementations" code
// lenses above Go interface declarations. It runs alongside gopls in Zed —
// gopls handles every other Go LSP feature, we only contribute code lenses.
//
// Architecture:
//   - textDocument/codeLens does a cheap AST-only scan (pkg/scan) and emits
//     one unresolved lens per interface, with `data` carrying the URI and
//     interface name.
//   - codeLens/resolve lazily loads the user's module via go/packages
//     (pkg/workspace), runs types.Implements (pkg/impls), caches the result
//     (pkg/cache), and returns a resolved lens whose command is
//     `editor.action.showReferences` with the locations baked into the args.
//     Zed handles the click client-side — no server round-trip on click.
//   - workspace/didChangeWatchedFiles invalidates the workspace cache so the
//     next resolve sees fresh package data.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"

	"golang.org/x/tools/go/packages"

	"github.com/ExpressHermes/zed-go-impl-lens/lsp/pkg/cache"
	"github.com/ExpressHermes/zed-go-impl-lens/lsp/pkg/impls"
	"github.com/ExpressHermes/zed-go-impl-lens/lsp/pkg/scan"
	"github.com/ExpressHermes/zed-go-impl-lens/lsp/pkg/workspace"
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

type position struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

type lspRange struct {
	Start position `json:"start"`
	End   position `json:"end"`
}

type location struct {
	URI   string   `json:"uri"`
	Range lspRange `json:"range"`
}

type codeLens struct {
	Range   lspRange       `json:"range"`
	Command *lspCommand    `json:"command,omitempty"`
	Data    *codeLensData  `json:"data,omitempty"`
}

type lspCommand struct {
	Title     string `json:"title"`
	Command   string `json:"command"`
	Arguments []any  `json:"arguments,omitempty"`
}

type codeLensData struct {
	URI       string `json:"uri"`
	IfaceName string `json:"ifaceName"`
	// Method is empty for an interface-level lens; non-empty for a per-method
	// lens, in which case resolve dispatches to impls.FindMethod instead of
	// impls.Find.
	Method string `json:"method,omitempty"`
}

type implCacheKey struct {
	URI       string
	IfaceName string
	Method    string
}

// server holds the LSP session state. It's a single instance for the lifetime
// of the process — Zed launches one binary per workspace.
type server struct {
	mu   sync.Mutex
	root string
	ws   *workspace.Workspace
	c    *cache.Cache[implCacheKey, *impls.Result]
	docs map[string][]byte // uri -> latest content from didOpen/didChange
}

func newServer() *server {
	return &server{
		c:    cache.New[implCacheKey, *impls.Result](),
		docs: make(map[string][]byte),
	}
}

func (s *server) setRoot(root string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if root == "" || s.ws != nil {
		return
	}
	s.root = root
	s.ws = workspace.New(root)
}

func (s *server) workspace() *workspace.Workspace {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.ws
}

func (s *server) putDoc(uri string, text []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.docs[uri] = text
}

func (s *server) getDoc(uri string) ([]byte, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, ok := s.docs[uri]
	return b, ok
}

func (s *server) dropDoc(uri string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.docs, uri)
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
	log.Println("go-impl-lens: starting")

	srv := newServer()
	in := bufio.NewReader(os.Stdin)
	out := bufio.NewWriter(os.Stdout)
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
		srv.handle(out, msg)
		_ = out.Flush()
	}
}

func (s *server) handle(w io.Writer, msg message) {
	switch msg.Method {
	case "initialize":
		s.handleInitialize(w, msg)

	case "initialized", "$/cancelRequest":
		// no-op notifications

	case "textDocument/didOpen":
		var p struct {
			TextDocument struct {
				URI  string `json:"uri"`
				Text string `json:"text"`
			} `json:"textDocument"`
		}
		_ = json.Unmarshal(msg.Params, &p)
		s.putDoc(p.TextDocument.URI, []byte(p.TextDocument.Text))

	case "textDocument/didChange":
		var p struct {
			TextDocument struct {
				URI string `json:"uri"`
			} `json:"textDocument"`
			ContentChanges []struct {
				Text string `json:"text"`
			} `json:"contentChanges"`
		}
		if err := json.Unmarshal(msg.Params, &p); err == nil && len(p.ContentChanges) > 0 {
			// We don't advertise incremental sync, so the client should send
			// full document text in a single change event.
			last := p.ContentChanges[len(p.ContentChanges)-1].Text
			s.putDoc(p.TextDocument.URI, []byte(last))
		}

	case "textDocument/didClose":
		var p struct {
			TextDocument struct {
				URI string `json:"uri"`
			} `json:"textDocument"`
		}
		_ = json.Unmarshal(msg.Params, &p)
		s.dropDoc(p.TextDocument.URI)

	case "textDocument/didSave":
		// Saved files may have moved interfaces around — invalidate so a
		// fresh codeLens/resolve re-runs type analysis. Cheap: just bumps
		// a counter.
		if ws := s.workspace(); ws != nil {
			ws.Invalidate()
		}

	case "workspace/didChangeWatchedFiles":
		if ws := s.workspace(); ws != nil {
			ws.Invalidate()
		}

	case "textDocument/codeLens":
		s.handleCodeLens(w, msg)

	case "codeLens/resolve":
		s.handleCodeLensResolve(w, msg)

	case "shutdown":
		respond(w, msg.ID, nil)

	case "exit":
		log.Println("exit received, goodbye")
		os.Exit(0)

	default:
		if len(msg.ID) > 0 {
			respondError(w, msg.ID, -32601, "method not found: "+msg.Method)
		}
	}
}

func (s *server) handleInitialize(w io.Writer, msg message) {
	var p struct {
		RootURI          string `json:"rootUri"`
		RootPath         string `json:"rootPath"`
		WorkspaceFolders []struct {
			URI string `json:"uri"`
		} `json:"workspaceFolders"`
	}
	_ = json.Unmarshal(msg.Params, &p)

	root := ""
	switch {
	case len(p.WorkspaceFolders) > 0:
		root = uriToPath(p.WorkspaceFolders[0].URI)
	case p.RootURI != "":
		root = uriToPath(p.RootURI)
	case p.RootPath != "":
		root = p.RootPath
	}
	if root != "" {
		log.Printf("    workspace root: %s", root)
		s.setRoot(root)
	} else {
		log.Println("    no workspace root in initialize params")
	}

	respond(w, msg.ID, map[string]any{
		"capabilities": map[string]any{
			"textDocumentSync": 1, // full sync
			"codeLensProvider": map[string]any{
				"resolveProvider": true,
			},
		},
		"serverInfo": map[string]string{
			"name":    "go-impl-lens",
			"version": "0.1.0",
		},
	})
}

func (s *server) handleCodeLens(w io.Writer, msg message) {
	var p struct {
		TextDocument struct {
			URI string `json:"uri"`
		} `json:"textDocument"`
	}
	_ = json.Unmarshal(msg.Params, &p)
	uri := p.TextDocument.URI

	src, ok := s.getDoc(uri)
	if !ok {
		// Fall back to reading from disk for files the client never sent a
		// didOpen for (e.g. quick peek scenarios).
		path := uriToPath(uri)
		b, err := os.ReadFile(path)
		if err != nil {
			log.Printf("    codeLens: no doc cached, disk read failed: %v", err)
			respond(w, msg.ID, []codeLens{})
			return
		}
		src = b
	}

	ifaces, err := scan.File(uriToPath(uri), src)
	if err != nil {
		log.Printf("    codeLens: scan error (returning empty): %v", err)
		respond(w, msg.ID, []codeLens{})
		return
	}

	lenses := make([]codeLens, 0, len(ifaces))
	for _, iface := range ifaces {
		lenses = append(lenses, codeLens{
			Range: lspRange{
				Start: position{Line: iface.NameRange.Start.Line, Character: iface.NameRange.Start.Character},
				End:   position{Line: iface.NameRange.End.Line, Character: iface.NameRange.End.Character},
			},
			Data: &codeLensData{URI: uri, IfaceName: iface.Name},
		})
		for _, m := range iface.Methods {
			lenses = append(lenses, codeLens{
				Range: lspRange{
					Start: position{Line: m.NameRange.Start.Line, Character: m.NameRange.Start.Character},
					End:   position{Line: m.NameRange.End.Line, Character: m.NameRange.End.Character},
				},
				Data: &codeLensData{URI: uri, IfaceName: iface.Name, Method: m.Name},
			})
		}
	}
	log.Printf("    codeLens: %d unresolved lenses for %s", len(lenses), uri)
	respond(w, msg.ID, lenses)
}

func (s *server) handleCodeLensResolve(w io.Writer, msg message) {
	var lens codeLens
	if err := json.Unmarshal(msg.Params, &lens); err != nil {
		log.Printf("    resolve: bad params: %v", err)
		respondError(w, msg.ID, -32602, "invalid lens params")
		return
	}
	if lens.Data == nil {
		log.Println("    resolve: missing data")
		respondError(w, msg.ID, -32602, "lens missing data")
		return
	}
	ws := s.workspace()
	if ws == nil {
		log.Println("    resolve: no workspace root configured")
		// Still return the lens with a passive title so the editor isn't
		// stuck waiting; just no clickable command.
		lens.Command = &lspCommand{Title: "no workspace", Command: ""}
		respond(w, msg.ID, lens)
		return
	}

	key := implCacheKey{URI: lens.Data.URI, IfaceName: lens.Data.IfaceName, Method: lens.Data.Method}
	currentVersion := ws.Version()
	result, hit := s.c.Get(key, currentVersion)
	if !hit {
		pkgs, err := ws.Load(context.Background())
		if err != nil {
			log.Printf("    resolve: workspace.Load: %v", err)
			lens.Command = &lspCommand{Title: "load error", Command: ""}
			respond(w, msg.ID, lens)
			return
		}
		// Re-read currentVersion after Load — it bumped if a reload happened.
		currentVersion = ws.Version()
		filePath := uriToPath(lens.Data.URI)
		pkgPath, ok := pkgPathContaining(pkgs, filePath)
		if !ok {
			log.Printf("    resolve: file %s not in any loaded package", filePath)
			lens.Command = &lspCommand{Title: "package not loaded", Command: ""}
			respond(w, msg.ID, lens)
			return
		}
		if lens.Data.Method != "" {
			result, err = impls.FindMethod(pkgs, pkgPath, lens.Data.IfaceName, lens.Data.Method)
		} else {
			result, err = impls.Find(pkgs, pkgPath, lens.Data.IfaceName)
		}
		if err != nil {
			log.Printf("    resolve: impls lookup: %v", err)
			lens.Command = &lspCommand{Title: "lookup failed", Command: ""}
			respond(w, msg.ID, lens)
			return
		}
		s.c.Put(key, currentVersion, result)
	}

	title := implTitle(len(result.Locations))
	args := []any{
		lens.Data.URI,
		lens.Range.Start,
		implsToLocations(result.Locations),
	}
	lens.Command = &lspCommand{
		Title:     title,
		Command:   "editor.action.showReferences",
		Arguments: args,
	}
	respond(w, msg.ID, lens)
}

func implTitle(n int) string {
	switch n {
	case 0:
		return "no implementations"
	case 1:
		return "1 implementation"
	default:
		return fmt.Sprintf("%d implementations", n)
	}
}

func implsToLocations(ls []impls.Location) []location {
	out := make([]location, 0, len(ls))
	for _, l := range ls {
		out = append(out, location{
			URI: l.URI,
			Range: lspRange{
				Start: position{Line: l.Range.Start.Line, Character: l.Range.Start.Character},
				End:   position{Line: l.Range.End.Line, Character: l.Range.End.Character},
			},
		})
	}
	return out
}

// pkgPathContaining returns the import path of the package whose source files
// include filePath. Matches against CompiledGoFiles which includes generated
// files; that's fine since user-authored files are always in there too.
func pkgPathContaining(pkgs []*packages.Package, filePath string) (string, bool) {
	abs, err := filepath.Abs(filePath)
	if err != nil {
		abs = filePath
	}
	for _, p := range pkgs {
		if slices.Contains(p.GoFiles, abs) || slices.Contains(p.CompiledGoFiles, abs) {
			return p.PkgPath, true
		}
	}
	return "", false
}

func uriToPath(uri string) string {
	u, err := url.Parse(uri)
	if err != nil || u.Scheme != "file" {
		return uri
	}
	return u.Path
}

func respond(w io.Writer, id json.RawMessage, result any) {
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
	if err := writeMessage(w, body); err != nil {
		log.Printf("write error: %v", err)
	}
}

func respondError(w io.Writer, id json.RawMessage, code int, msgText string) {
	out := message{
		JSONRPC: "2.0",
		ID:      id,
		Error:   &rpcError{Code: code, Message: msgText},
	}
	body, _ := json.Marshal(out)
	log.Printf("<<< id=%s error=%q", string(id), msgText)
	_ = writeMessage(w, body)
}

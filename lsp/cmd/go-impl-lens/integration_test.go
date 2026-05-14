package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

var binPath string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "go-impl-lens-itest-*")
	if err != nil {
		fmt.Fprintf(os.Stderr, "mktemp: %v\n", err)
		os.Exit(2)
	}
	binPath = filepath.Join(dir, "go-impl-lens")
	out, err := exec.Command("go", "build", "-o", binPath, ".").CombinedOutput()
	if err != nil {
		fmt.Fprintf(os.Stderr, "build failed: %v\n%s\n", err, out)
		os.Exit(2)
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

type lspConn struct {
	t       *testing.T
	cmd     *exec.Cmd
	stdin   io.WriteCloser
	stdout  *bufio.Reader
	stderr  *bytes.Buffer
}

func startServer(t *testing.T) *lspConn {
	t.Helper()
	cmd := exec.Command(binPath)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatalf("stdin pipe: %v", err)
	}
	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatalf("stdout pipe: %v", err)
	}
	var stderrBuf bytes.Buffer
	cmd.Stderr = &stderrBuf
	if err := cmd.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	return &lspConn{
		t:      t,
		cmd:    cmd,
		stdin:  stdin,
		stdout: bufio.NewReader(stdoutPipe),
		stderr: &stderrBuf,
	}
}

func (c *lspConn) close() {
	_ = c.stdin.Close()
	done := make(chan error, 1)
	go func() { done <- c.cmd.Wait() }()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		_ = c.cmd.Process.Kill()
		<-done
	}
}

func (c *lspConn) send(id any, method string, params any) {
	c.t.Helper()
	body := map[string]any{"jsonrpc": "2.0", "method": method}
	if id != nil {
		body["id"] = id
	}
	if params != nil {
		body["params"] = params
	}
	b, err := json.Marshal(body)
	if err != nil {
		c.t.Fatalf("marshal: %v", err)
	}
	if _, err := fmt.Fprintf(c.stdin, "Content-Length: %d\r\n\r\n%s", len(b), b); err != nil {
		c.t.Fatalf("write: %v", err)
	}
}

func (c *lspConn) recv() map[string]any {
	c.t.Helper()
	contentLength := -1
	for {
		line, err := c.stdout.ReadString('\n')
		if err != nil {
			c.t.Fatalf("read header: %v (stderr=%s)", err, c.stderr.String())
		}
		line = strings.TrimRight(line, "\r\n")
		if line == "" {
			break
		}
		if v, ok := strings.CutPrefix(line, "Content-Length: "); ok {
			n, err := strconv.Atoi(v)
			if err != nil {
				c.t.Fatalf("bad content-length: %v", err)
			}
			contentLength = n
		}
	}
	if contentLength < 0 {
		c.t.Fatalf("missing content-length")
	}
	buf := make([]byte, contentLength)
	if _, err := io.ReadFull(c.stdout, buf); err != nil {
		c.t.Fatalf("read body: %v", err)
	}
	var m map[string]any
	if err := json.Unmarshal(buf, &m); err != nil {
		c.t.Fatalf("unmarshal: %v (body=%s)", err, buf)
	}
	return m
}

func TestE2E_InitializeCodeLensResolve(t *testing.T) {
	rootAbs, err := filepath.Abs(filepath.Join("..", "..", "..", "fixtures", "workspace", "basic"))
	if err != nil {
		t.Fatalf("abs root: %v", err)
	}
	ifacePath := filepath.Join(rootAbs, "iface.go")
	ifaceURI := "file://" + ifacePath
	src, err := os.ReadFile(ifacePath)
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}

	c := startServer(t)
	defer c.close()

	// initialize
	c.send(1, "initialize", map[string]any{"rootUri": "file://" + rootAbs})
	resp := c.recv()
	if resp["id"].(float64) != 1 {
		t.Fatalf("initialize: got id %v, want 1", resp["id"])
	}
	caps, ok := resp["result"].(map[string]any)["capabilities"].(map[string]any)
	if !ok {
		t.Fatalf("initialize: no capabilities in result: %+v", resp)
	}
	clp, ok := caps["codeLensProvider"].(map[string]any)
	if !ok {
		t.Fatalf("initialize: no codeLensProvider: %+v", caps)
	}
	if rp, _ := clp["resolveProvider"].(bool); !rp {
		t.Errorf("initialize: resolveProvider=false, want true")
	}
	if _, hasExec := caps["executeCommandProvider"]; hasExec {
		t.Errorf("initialize: executeCommandProvider should NOT be advertised")
	}

	c.send(nil, "initialized", map[string]any{})

	// didOpen
	c.send(nil, "textDocument/didOpen", map[string]any{
		"textDocument": map[string]any{
			"uri":        ifaceURI,
			"languageId": "go",
			"version":    1,
			"text":       string(src),
		},
	})

	// codeLens
	c.send(2, "textDocument/codeLens", map[string]any{
		"textDocument": map[string]any{"uri": ifaceURI},
	})
	resp = c.recv()
	lenses, ok := resp["result"].([]any)
	if !ok {
		t.Fatalf("codeLens: result not array: %+v", resp)
	}
	// Greeter has 1 method, so expect 2 lenses: interface-level + method-level.
	if len(lenses) != 2 {
		t.Fatalf("codeLens: got %d lenses, want 2 (iface + 1 method): %+v", len(lenses), lenses)
	}
	lens := lenses[0].(map[string]any)
	if _, hasCmd := lens["command"]; hasCmd {
		t.Errorf("unresolved lens should not have command yet")
	}
	data, ok := lens["data"].(map[string]any)
	if !ok {
		t.Fatalf("lens missing data: %+v", lens)
	}
	if data["ifaceName"] != "Greeter" {
		t.Errorf("ifaceName=%v, want Greeter", data["ifaceName"])
	}
	if m, _ := data["method"].(string); m != "" {
		t.Errorf("interface-level lens has method=%q, want empty", m)
	}
	methodLens := lenses[1].(map[string]any)
	methodData, ok := methodLens["data"].(map[string]any)
	if !ok {
		t.Fatalf("method lens missing data: %+v", methodLens)
	}
	if methodData["method"] != "Greet" {
		t.Errorf("method-level lens method=%v, want Greet", methodData["method"])
	}

	// codeLens/resolve
	c.send(3, "codeLens/resolve", lens)
	resp = c.recv()
	resolved, ok := resp["result"].(map[string]any)
	if !ok {
		t.Fatalf("resolve: result not object: %+v", resp)
	}
	cmd, ok := resolved["command"].(map[string]any)
	if !ok {
		t.Fatalf("resolve: no command: %+v", resolved)
	}
	if cmd["command"] != "editor.action.showReferences" {
		t.Errorf("command.command=%v, want editor.action.showReferences", cmd["command"])
	}
	title, _ := cmd["title"].(string)
	if title != "2 implementations" {
		t.Errorf("title=%q, want \"2 implementations\"", title)
	}
	args, _ := cmd["arguments"].([]any)
	if len(args) != 3 {
		t.Fatalf("arguments len=%d, want 3", len(args))
	}
	locs, ok := args[2].([]any)
	if !ok {
		t.Fatalf("arguments[2] not array: %T", args[2])
	}
	if len(locs) != 2 {
		t.Errorf("locations len=%d, want 2 (EnglishGreeter + LoudGreeter)", len(locs))
	}

	// codeLens/resolve for the method-level lens
	c.send(4, "codeLens/resolve", methodLens)
	resp = c.recv()
	resolvedMethod, ok := resp["result"].(map[string]any)
	if !ok {
		t.Fatalf("method resolve: result not object: %+v", resp)
	}
	mcmd, ok := resolvedMethod["command"].(map[string]any)
	if !ok {
		t.Fatalf("method resolve: no command: %+v", resolvedMethod)
	}
	if mcmd["command"] != "editor.action.showReferences" {
		t.Errorf("method command=%v, want editor.action.showReferences", mcmd["command"])
	}
	if mt, _ := mcmd["title"].(string); mt != "2 implementations" {
		t.Errorf("method title=%q, want \"2 implementations\"", mt)
	}
	margs, _ := mcmd["arguments"].([]any)
	if len(margs) != 3 {
		t.Fatalf("method arguments len=%d, want 3", len(margs))
	}
	mlocs, ok := margs[2].([]any)
	if !ok {
		t.Fatalf("method arguments[2] not array: %T", margs[2])
	}
	if len(mlocs) != 2 {
		t.Errorf("method locations len=%d, want 2 (EnglishGreeter.Greet + LoudGreeter.Greet)", len(mlocs))
	}

	// shutdown / exit
	c.send(5, "shutdown", nil)
	c.recv()
	c.send(nil, "exit", nil)
}

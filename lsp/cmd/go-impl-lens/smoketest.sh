#!/usr/bin/env bash
# Smoke test the v0 LSP via stdio. Sends initialize, codeLens, and
# executeCommand in sequence and prints the framed responses + stderr log.
# Used for local sanity-checking; not part of CI.
set -euo pipefail
cd "$(dirname "$0")/../../.."

BIN=./lsp/bin/go-impl-lens
[ -x "$BIN" ] || { echo "build first: (cd lsp && go build -o bin/go-impl-lens ./cmd/go-impl-lens)"; exit 1; }

frame() {
  local body="$1"
  printf 'Content-Length: %d\r\n\r\n%s' "${#body}" "$body"
}

{
  frame '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}'
  frame '{"jsonrpc":"2.0","method":"initialized","params":{}}'
  frame '{"jsonrpc":"2.0","id":2,"method":"textDocument/codeLens","params":{"textDocument":{"uri":"file:///tmp/foo.go"}}}'
  frame '{"jsonrpc":"2.0","id":3,"method":"workspace/executeCommand","params":{"command":"go-impl-lens.showImplementations","arguments":[{"file":"file:///tmp/foo.go","line":0,"col":0}]}}'
  frame '{"jsonrpc":"2.0","id":4,"method":"shutdown","params":null}'
  frame '{"jsonrpc":"2.0","method":"exit","params":null}'
} | "$BIN"

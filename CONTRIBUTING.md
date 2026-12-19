# Contributing

The Go language server lives in `lsp/`, the Zed extension in `extension/`,
and the test fixtures in `fixtures/`. Use Go 1.25 or later and a stable
Rust toolchain installed via rustup.

From the repository root, run the same checks as CI.

```sh
(cd lsp && go vet ./... && go test -race ./...)
rustup target add wasm32-wasip2
bash extension/build.sh --locked
```

To test server changes in Zed, build the binary with
`(cd lsp && go build -o bin/go-impl-lens ./cmd/go-impl-lens)` and put the
absolute path to `lsp/bin` on Zed's `PATH`. Follow the
[dev extension setup](README.md#install) and open `fixtures/workspace/basic`
as its own project. Changes to Rust or the extension manifest can be tested by
rebuilding the dev extension in Zed.

When filing an issue, include your Zed and Go versions, OS and architecture,
and a small example that reproduces the problem. For lens issues, include the
expected count or destination and the count or destination you saw.

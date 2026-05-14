# zed-go-impl-lens

A Zed extension that surfaces an inline `"N implementations"` code lens above
every Go interface declaration **and every method inside it**. One click →
jump if `N=1`, references panel if `N>1`.

Inspired by GoLand's green gutter arrow on interface names.

## Status

v1 code-complete. Pre-release. The LSP, extension shell, and release
workflow are all in place; the only thing blocking `v0.1.0` is sweeping
the `github.com/example/...` placeholder to a real GitHub repo and
cutting the tag. See `PROGRESS.md`.

## Architecture

```
Zed editor (settings: "code_lens": "on")
  ├─ gopls           ← primary Go LSP, unchanged
  └─ go-impl-lens    ← this project (secondary LSP)
        advertises: codeLensProvider (with resolveProvider)
        everything else: routed to gopls by Zed
```

The lens uses VS Code's `editor.action.showReferences` command with the
implementation locations baked into the arguments, so clicks are handled
client-side — no server round-trip.

- `lsp/` — Go LSP server (Go module, `go test ./...`)
- `extension/` — Rust Zed extension shell (downloads + launches the binary)
- `fixtures/` — test Go projects
- `docs/` — design docs (`PLAN.md`, `CONTEXT.md`, `RESEARCH.md`,
  `SPIKE-RESULTS.md`, `NEXT-STEPS.md`)
- `.github/workflows/release.yml` — cross-platform release pipeline

## Requirements

- Zed with `"code_lens": "on"` in user settings (disabled by default).
- A working `gopls` install (this extension complements, doesn't replace it).

## Local development

```sh
# Build & test the LSP
cd lsp
go test ./...
go build -o bin/go-impl-lens ./cmd/go-impl-lens

# Build the extension wasm (target wasm32-wasip2 — Zed's current ABI)
cd ../extension
bash build.sh

# Install as a dev extension in Zed
# command palette → "zed: install dev extension" → point at extension/
```

If `go-impl-lens` is on `$PATH` inside the worktree, the extension uses
that binary directly — useful for iterating on the LSP without cutting
a release.

## How a release happens

1. Tag-push `vX.Y.Z` triggers `.github/workflows/release.yml`.
2. The workflow cross-builds the LSP for darwin/{amd64,arm64},
   linux/{amd64,arm64}, windows/amd64; computes SHA256 sidecars;
   publishes everything as GitHub Release assets.
3. The extension fetches the matching asset from the latest GitHub
   Release on first activation, caches it under the extension work dir,
   and re-uses it on subsequent launches.

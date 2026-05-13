# zed-go-impl-lens

A Zed extension that surfaces an inline `"N implementations"` code lens above
every Go interface declaration. One click → jump if `N=1`, picker if `N>1`.

Inspired by GoLand's green gutter arrow on interface names.

## Status

Pre-v0. Currently scaffolding the feasibility spike. See `docs/PLAN.md` and
`docs/NEXT-STEPS.md`.

## Architecture

```
Zed editor (settings: "code_lens": "on")
  ├─ gopls           ← primary Go LSP, unchanged
  └─ go-impl-lens    ← this project (secondary LSP)
        advertises: codeLensProvider + executeCommand
        everything else: routed to gopls by Zed
```

- `lsp/` — Go LSP server (the brains)
- `extension/` — Rust Zed extension shell (downloads + launches the binary)
- `fixtures/` — test Go projects
- `docs/` — design docs (`PLAN.md`, `CONTEXT.md`, `RESEARCH.md`, `NEXT-STEPS.md`)

## Requirements (for users, once shipped)

- Zed with `"code_lens": "on"` in user settings (disabled by default).
- A working `gopls` install (this extension complements, doesn't replace it).

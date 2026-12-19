# Go Implementations Code Lens for Zed

See how many types implement a Go interface, then click the count to navigate to
them. The extension shows a Code Lens above the interface and each method declared
in it. An interface lens opens type declarations. A method lens opens concrete
method declarations. A single result jumps directly, and multiple results open
Zed's references view.

## Install

The extension is available as a dev extension. The language server binaries are
published on [GitHub Releases](https://github.com/ExpressHermes/zed-go-impl-lens/releases).

1. Install a current version of [Zed](https://zed.dev/download), the
   [Go toolchain](https://go.dev/doc/install), and [Rust via rustup](https://rustup.rs/).
2. Clone this repository. In Zed, run `zed: install dev extension` from the
   command palette and select the repository's `extension/` directory.
3. Merge these settings into your Zed settings. Keep any servers you've already
   explicitly enabled for Go.

   ```json
   {
     "code_lens": "on",
     "languages": {
       "Go": {
         "language_servers": ["go-impl-lens", "..."]
       }
     }
   }
   ```

4. Open a Go module directory in Zed, then open a file containing an interface.
   For a quick check, open [fixtures/workspace/basic](fixtures/workspace/basic)
   as the project and look for `2 implementations` above both `Greeter` and
   `Greet` in `iface.go`.

The extension runs alongside `gopls`, which continues to provide completions,
diagnostics, formatting, and other Go tooling. The extension looks for
`go-impl-lens` on the worktree's `PATH` first and otherwise downloads a binary
from GitHub Releases. Linux and macOS binaries are available for x86-64 and
ARM64. The Windows x86-64 asset is experimental.

## Troubleshooting

- **No lenses.** Check that `code_lens` is enabled, `go-impl-lens` is listed for Go,
  and the Go toolchain is on Zed's `PATH`. Run `editor: restart language server`
  after changing your setup.
- **Package not loaded.** Open the Go module directory as the project. The
  server loads packages with `go list` from the workspace root. It resolves
  implementation counts from files on disk, so save changes before checking a
  count.
- **Startup or download errors.** Run `zed: open log` and look for
  `go-impl-lens`. For server output, use `dev: open language server logs`.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for build and test commands. Report bugs
and request features through [GitHub Issues](https://github.com/ExpressHermes/zed-go-impl-lens/issues).

[MIT License](LICENSE).

// Zed extension shell for `go-impl-lens`. For the v0 feasibility spike this
// is intentionally as small as it can be: register the extension, hand Zed
// the path to a locally-built `go-impl-lens` binary, and let the Go LSP do
// the rest.
//
// The path is hard-coded for the spike. The v1 / release version will
// download a pinned binary from a GitHub Release and verify its checksum,
// mirroring how the `rust-analyzer` Zed extension distributes its server.

use zed_extension_api as zed;

// Absolute path to the locally built LSP binary. Replace with a
// download-and-cache flow before publishing to the Zed extension registry.
const LSP_BINARY: &str =
    "/Users/shivamyadav/sc-playground/claude-pg/zed-go-to-implementation-count/zed-go-impl-lens/lsp/bin/go-impl-lens";

struct GoImplLensExtension;

impl zed::Extension for GoImplLensExtension {
    fn new() -> Self {
        Self
    }

    fn language_server_command(
        &mut self,
        _language_server_id: &zed::LanguageServerId,
        _worktree: &zed::Worktree,
    ) -> zed::Result<zed::Command> {
        Ok(zed::Command {
            command: LSP_BINARY.to_string(),
            args: vec![],
            env: vec![],
        })
    }
}

zed::register_extension!(GoImplLensExtension);

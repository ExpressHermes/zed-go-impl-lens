// Zed extension shell for `go-impl-lens`.
//
// Resolution order for the LSP binary, mirroring how `rust-analyzer`'s Zed
// extension distributes its server:
//
//   1. If `go-impl-lens` is on the worktree's $PATH, use that. This lets
//      developers iterate locally with `go build -o bin/go-impl-lens ...`
//      and a PATH entry, no release roundtrip.
//   2. If we've already downloaded a binary this session, reuse it.
//   3. Otherwise fetch the latest GitHub release, download the asset for
//      the current OS+arch into the extension work dir, mark it executable,
//      and cache the path.

use std::fs;

use zed_extension_api::{self as zed, Result};

// TODO: sweep github.com/example/... → real GitHub user/repo before
// tagging v0.1.0. The release workflow uploads assets to this repo's
// Releases, so this string must match.
const REPO: &str = "example/zed-go-impl-lens";
const BIN_NAME: &str = "go-impl-lens";

struct GoImplLensExtension {
    cached_binary_path: Option<String>,
}

impl zed::Extension for GoImplLensExtension {
    fn new() -> Self {
        Self {
            cached_binary_path: None,
        }
    }

    fn language_server_command(
        &mut self,
        language_server_id: &zed::LanguageServerId,
        worktree: &zed::Worktree,
    ) -> Result<zed::Command> {
        let path = self.binary_path(language_server_id, worktree)?;
        Ok(zed::Command {
            command: path,
            args: vec![],
            env: Default::default(),
        })
    }
}

impl GoImplLensExtension {
    fn binary_path(
        &mut self,
        language_server_id: &zed::LanguageServerId,
        worktree: &zed::Worktree,
    ) -> Result<String> {
        if let Some(path) = worktree.which(BIN_NAME) {
            return Ok(path);
        }
        if let Some(path) = &self.cached_binary_path {
            if fs::metadata(path).map(|m| m.is_file()).unwrap_or(false) {
                return Ok(path.clone());
            }
        }

        zed::set_language_server_installation_status(
            language_server_id,
            &zed::LanguageServerInstallationStatus::CheckingForUpdate,
        );
        let release = zed::latest_github_release(
            REPO,
            zed::GithubReleaseOptions {
                require_assets: true,
                pre_release: false,
            },
        )?;

        let asset_name = asset_name_for_current_platform()?;
        let asset = release
            .assets
            .iter()
            .find(|a| a.name == asset_name)
            .ok_or_else(|| {
                format!(
                    "no asset named {asset_name} in release {} of {REPO}",
                    release.version
                )
            })?;

        let version_dir = format!("{BIN_NAME}-{}", release.version);
        let binary_path = format!("{version_dir}/{asset_name}");

        if !fs::metadata(&binary_path).map(|m| m.is_file()).unwrap_or(false) {
            zed::set_language_server_installation_status(
                language_server_id,
                &zed::LanguageServerInstallationStatus::Downloading,
            );
            zed::download_file(
                &asset.download_url,
                &binary_path,
                zed::DownloadedFileType::Uncompressed,
            )
            .map_err(|e| format!("downloading {}: {e}", asset.download_url))?;
            zed::make_file_executable(&binary_path)?;

            // Best-effort cleanup of older version dirs so the work dir
            // doesn't grow without bound.
            if let Ok(entries) = fs::read_dir(".") {
                for entry in entries.flatten() {
                    let name = entry.file_name();
                    let name = name.to_string_lossy();
                    if name.starts_with(&format!("{BIN_NAME}-")) && name != version_dir {
                        let _ = fs::remove_dir_all(entry.path());
                    }
                }
            }
        }

        self.cached_binary_path = Some(binary_path.clone());
        Ok(binary_path)
    }
}

fn asset_name_for_current_platform() -> Result<String> {
    let (os, arch) = zed::current_platform();
    let os_str = match os {
        zed::Os::Mac => "darwin",
        zed::Os::Linux => "linux",
        zed::Os::Windows => "windows",
    };
    let arch_str = match arch {
        zed::Architecture::Aarch64 => "arm64",
        zed::Architecture::X8664 => "amd64",
        zed::Architecture::X86 => return Err("unsupported architecture: x86".into()),
    };
    let ext = match os {
        zed::Os::Windows => ".exe",
        _ => "",
    };
    Ok(format!("{BIN_NAME}-{os_str}-{arch_str}{ext}"))
}

zed::register_extension!(GoImplLensExtension);

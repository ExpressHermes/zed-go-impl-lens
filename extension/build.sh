#!/usr/bin/env bash
# Build the Zed extension as wasm32-wasip1.
#
# On this machine `cargo` resolves to a Homebrew-installed Rust which has no
# wasm std bundled, while the rustup-managed `stable` toolchain does. We force
# both RUSTC and CARGO to point at the rustup toolchain so the build picks up
# the right sysroot. If you ever drop Homebrew rust, this script can be
# replaced with a plain `cargo build --release --target wasm32-wasip1`.
set -euo pipefail
cd "$(dirname "$0")"

RUSTUP_BIN="$HOME/.rustup/toolchains/stable-aarch64-apple-darwin/bin"
export RUSTC="$RUSTUP_BIN/rustc"
export CARGO="$RUSTUP_BIN/cargo"
export PATH="$HOME/.cargo/bin:$RUSTUP_BIN:$PATH"

exec rustup run stable cargo build --release --target wasm32-wasip1 "$@"

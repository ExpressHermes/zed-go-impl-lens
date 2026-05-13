#!/usr/bin/env bash
# Build the Zed extension as wasm32-wasip2 (Zed's current target ABI).
# Run this manually when you want to confirm the extension still compiles;
# Zed itself rebuilds the extension when you `zed: install dev extension`.
set -euo pipefail
cd "$(dirname "$0")"
exec cargo build --release --target wasm32-wasip2 "$@"

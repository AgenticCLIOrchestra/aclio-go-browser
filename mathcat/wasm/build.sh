#!/bin/sh
# Builds mathcat.wasm, which the mathcat package embeds, from MathCAT (the
# crate in Cargo.toml, at the version NVDA bundles). Needs Rust with the
# wasm32-wasip1 target (rustup target add wasm32-wasip1) and a C compiler
# for the build scripts.
set -eu
cd "$(dirname "$0")"
cargo build --locked --release --target wasm32-wasip1
install -m 644 target/wasm32-wasip1/release/mathcat_wasm.wasm ../mathcat.wasm

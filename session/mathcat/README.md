# MathCAT, as NVDA bundles it

`mathcat.wasm` is [MathCAT](https://github.com/NSoiffer/MathCAT) ("Math Capable Assistive Technology", Neil Soiffer's
Rust rule engine for speaking and navigating MathML) built for WebAssembly (`wasm32-wasip1`): the
[`mathcat` crate](https://crates.io/crates/mathcat) version 0.7.5 with its `include-zip` feature, so its YAML rule files
(`Rules/`: every language's speech styles, ClearSpeak's among them, its navigation rules and every braille code) are
zipped into the module. 0.7.5 is the MathCAT of NVDA's `include/nvda-mathcat` submodule (nvaccess/nvda-mathcat at
`808cbe3e`, whose assets are MathCATForPython 0.7.5's `Rules.zip` and `libmathcat_py`, built on `mathcat = "=0.7.5"`),
the copy NVDA calls through `libmathcat_py` in `source/mathPres/MathCAT/MathCAT.py`.

The module exports a C ABI over MathCAT's interface (`wasm/src/lib.rs`): the calls NVDA makes (`SetRulesDir`,
`SetPreference`, `GetPreference`, `SetMathML`, `GetSpokenText`, `DoNavigateCommand`) and `GetVersion`. `mathcat.go` runs
it with [wazero](https://github.com/tetratelabs/wazero) (pure Go, no cgo).

To build it again (the build is reproducible: the same `sha256` as the file here,
`2a62fc8e99e9fd2042b9db76f88bbb7ed2c414e038c5f50ac26a0fa3818637e2`, with Rust 1.100.1):

```sh
rustup target add wasm32-wasip1
cd session/mathcat/wasm
cargo build --release --locked --target wasm32-wasip1   # needs a host C linker (cc) for build scripts
cp target/wasm32-wasip1/release/mathcat_wasm.wasm ../mathcat.wasm
```

It is MathCAT's code and rules, not NVDA's text, under MathCAT's MIT License ([LICENSE](LICENSE)), kept apart from the
code that speaks with it (`session/math.go`). The module also holds the Rust standard library and MathCAT's dependency
crates (`wasm/Cargo.lock`), each under its own licence: most MIT or Apache-2.0, some also Zlib, 0BSD or the
Unlicense, and `option-ext` (through `dirs`) MPL-2.0; `cargo tree --target wasm32-wasip1 -e normal --format '{p} {l}'`
lists them.

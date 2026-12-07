# MathCAT, NVDA's math speech

`mathcat.wasm` is [MathCAT](https://github.com/NSoiffer/MathCAT) ("Math Capable Assistive Technology", by Neil Soiffer,
MIT licensed: [LICENSE](LICENSE)), the rule engine NVDA bundles as its default math speech and interaction provider
(`source/mathPres/MathCAT`), built for WebAssembly so that `session/mathcat.go` runs it in
[wazero](https://wazero.io), a pure-Go runtime, without cgo.

- **Version.** MathCAT 0.7.2, the version NVDA's bundled `libmathcat_py` reports: the [`mathcat` crate
  0.7.2](https://crates.io/crates/mathcat/0.7.2) (MathCAT's commit `cb6747be`, "bump version # to release"). NVDA gets
  MathCAT through its `include/nvda-mathcat` submodule, [nvaccess/nvda-mathcat](https://github.com/nvaccess/nvda-mathcat)
  at commit `808cbe3e` ("Add .gitignore"), which repackages MathCATForPython's release assets.
- **Rules.** MathCAT's `Rules` directory (its speech rules for each language and speech style, the Intent rules, the
  braille codes, `prefs.yaml`) is compiled into `mathcat.wasm` (MathCAT's `include-zip` feature: its build script zips
  the crate's `Rules`, and on WebAssembly MathCAT reads them from that zip). The crate's `Rules` are NVDA's
  `include/nvda-mathcat/assets/Rules` file for file (the same 149 files, the same text but for nvda-mathcat's CRLF line
  ends); MathCAT's `zz` test language and a `.ignore` file are left out of the zip by MathCAT's build script.
- **Interface.** `wasm/` is the crate that builds it: `src/lib.rs` exports MathCAT's calls NVDA makes (`SetRulesDir`,
  `SetPreference`, `GetPreference`, `SetMathML`, `GetSpokenText`, `DoNavigateCommand`, `GetNavigationMathMLId`,
  `GetNavigationMathML`, `GetVersion`) as plain WebAssembly functions (`mc_alloc`, `mc_call`, `mc_result_ptr`, …).
  `Cargo.lock` pins every dependency.

To rebuild it (Rust with the `wasm32-wasip1` target; MathCAT's build script also needs a C toolchain for the host):

```sh
cd session/mathcat/wasm
cargo build --locked --release --target wasm32-wasip1
cp target/wasm32-wasip1/release/mathcat_wasm.wasm ../mathcat.wasm
```

It was built with rustc 1.100.1.

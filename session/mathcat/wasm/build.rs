// No build step of its own: this build script only makes Cargo resolve the
// [build-dependencies] zip with deflate (see Cargo.toml), which MathCAT's
// build.rs needs to zip its rules for a wasm target.
fn main() {}

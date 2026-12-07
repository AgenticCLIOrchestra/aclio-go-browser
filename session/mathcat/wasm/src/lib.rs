//! MathCAT's interface (the calls NVDA's libmathcat_py makes) as plain
//! WebAssembly exports, so aclio-go-browser runs MathCAT in a pure-Go
//! WebAssembly runtime instead of through cgo.
//!
//! The host writes UTF-8 arguments into memory from `mc_alloc`, calls
//! `mc_call` with an operation number and up to two arguments, then reads
//! the result (the returned string, or the error message when `mc_call`
//! returned 1) at `mc_result_ptr` for `mc_result_len` bytes.

use std::cell::RefCell;

thread_local! {
    static RESULT: RefCell<Vec<u8>> = RefCell::new(Vec::new());
}

#[no_mangle]
pub extern "C" fn mc_alloc(len: usize) -> *mut u8 {
    let mut buf = Vec::<u8>::with_capacity(len.max(1));
    let ptr = buf.as_mut_ptr();
    std::mem::forget(buf);
    ptr
}

/// # Safety
/// `ptr` and `len` must come from `mc_alloc`.
#[no_mangle]
pub unsafe extern "C" fn mc_free(ptr: *mut u8, len: usize) {
    drop(Vec::from_raw_parts(ptr, 0, len.max(1)));
}

#[no_mangle]
pub extern "C" fn mc_result_ptr() -> *const u8 {
    RESULT.with(|r| r.borrow().as_ptr())
}

#[no_mangle]
pub extern "C" fn mc_result_len() -> usize {
    RESULT.with(|r| r.borrow().len())
}

unsafe fn arg(ptr: *const u8, len: usize) -> String {
    if len == 0 {
        return String::new();
    }
    String::from_utf8_lossy(std::slice::from_raw_parts(ptr, len)).into_owned()
}

/// Operations, each the libmathcat call of the same name.
const GET_VERSION: u32 = 0;
const SET_RULES_DIR: u32 = 1;
const SET_PREFERENCE: u32 = 2;
const GET_PREFERENCE: u32 = 3;
const SET_MATHML: u32 = 4;
const GET_SPOKEN_TEXT: u32 = 5;
const DO_NAVIGATE_COMMAND: u32 = 6;
const GET_NAVIGATION_MATHML_ID: u32 = 7;
const GET_NAVIGATION_MATHML: u32 = 8;

/// # Safety
/// The pointers must address `len` bytes of the module's memory.
#[no_mangle]
pub unsafe extern "C" fn mc_call(op: u32, a_ptr: *const u8, a_len: usize, b_ptr: *const u8, b_len: usize) -> u32 {
    let a = arg(a_ptr, a_len);
    let b = arg(b_ptr, b_len);
    let result: Result<String, String> = match op {
        GET_VERSION => Ok(libmathcat::get_version()),
        SET_RULES_DIR => libmathcat::set_rules_dir(a).map(|_| String::new()).map_err(|e| libmathcat::errors_to_string(&e)),
        SET_PREFERENCE => libmathcat::set_preference(a, b).map(|_| String::new()).map_err(|e| libmathcat::errors_to_string(&e)),
        GET_PREFERENCE => libmathcat::get_preference(a).map_err(|e| libmathcat::errors_to_string(&e)),
        SET_MATHML => libmathcat::set_mathml(a).map_err(|e| libmathcat::errors_to_string(&e)),
        GET_SPOKEN_TEXT => libmathcat::get_spoken_text().map_err(|e| libmathcat::errors_to_string(&e)),
        DO_NAVIGATE_COMMAND => libmathcat::do_navigate_command(a).map_err(|e| libmathcat::errors_to_string(&e)),
        GET_NAVIGATION_MATHML_ID => libmathcat::get_navigation_mathml_id()
            .map(|(id, offset)| format!("{id} {offset}"))
            .map_err(|e| libmathcat::errors_to_string(&e)),
        GET_NAVIGATION_MATHML => libmathcat::get_navigation_mathml()
            .map(|(mathml, _offset)| mathml)
            .map_err(|e| libmathcat::errors_to_string(&e)),
        _ => Err(format!("unknown operation {op}")),
    };
    let (status, bytes) = match result {
        Ok(s) => (0, s.into_bytes()),
        Err(e) => (1, e.into_bytes()),
    };
    RESULT.with(|r| *r.borrow_mut() = bytes);
    status
}

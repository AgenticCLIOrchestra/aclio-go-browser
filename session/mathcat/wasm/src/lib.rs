//! A C ABI over MathCAT's interface (libmathcat::interface) for a
//! wasm32-wasip1 build, the calls NVDA's MathCAT.py makes through
//! libmathcat_py: SetRulesDir, SetPreference, GetPreference, SetMathML,
//! GetSpokenText and DoNavigateCommand.
//!
//! Strings go in through memory from `mc_alloc` (UTF-8, pointer and length)
//! and come out in a result buffer read with `mc_result_ptr` and
//! `mc_result_len`. Each call returns 0 on success, with its result in the
//! buffer, or 1 on an error, with MathCAT's error message in it.

use std::cell::RefCell;

thread_local! {
    static RESULT: RefCell<Vec<u8>> = const { RefCell::new(Vec::new()) };
}

fn set_result(s: String) {
    RESULT.with(|r| *r.borrow_mut() = s.into_bytes());
}

fn finish(r: libmathcat::errors::Result<String>) -> i32 {
    match r {
        Ok(s) => {
            set_result(s);
            0
        }
        Err(e) => {
            set_result(libmathcat::errors_to_string(&e));
            1
        }
    }
}

unsafe fn arg(ptr: *const u8, len: usize) -> String {
    if len == 0 {
        return String::new();
    }
    String::from_utf8_lossy(std::slice::from_raw_parts(ptr, len)).into_owned()
}

#[no_mangle]
pub extern "C" fn mc_alloc(len: usize) -> *mut u8 {
    let mut v = Vec::<u8>::with_capacity(len.max(1));
    let p = v.as_mut_ptr();
    std::mem::forget(v);
    p
}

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

#[no_mangle]
pub extern "C" fn mc_get_version() -> i32 {
    finish(Ok(libmathcat::get_version()))
}

#[no_mangle]
pub unsafe extern "C" fn mc_set_rules_dir(ptr: *const u8, len: usize) -> i32 {
    finish(libmathcat::set_rules_dir(arg(ptr, len)).map(|_| String::new()))
}

#[no_mangle]
pub unsafe extern "C" fn mc_set_preference(np: *const u8, nl: usize, vp: *const u8, vl: usize) -> i32 {
    finish(libmathcat::set_preference(arg(np, nl), arg(vp, vl)).map(|_| String::new()))
}

#[no_mangle]
pub unsafe extern "C" fn mc_get_preference(ptr: *const u8, len: usize) -> i32 {
    finish(libmathcat::get_preference(arg(ptr, len)))
}

#[no_mangle]
pub unsafe extern "C" fn mc_set_mathml(ptr: *const u8, len: usize) -> i32 {
    finish(libmathcat::set_mathml(arg(ptr, len)))
}

#[no_mangle]
pub extern "C" fn mc_get_spoken_text() -> i32 {
    finish(libmathcat::get_spoken_text())
}

#[no_mangle]
pub unsafe extern "C" fn mc_do_navigate_command(ptr: *const u8, len: usize) -> i32 {
    finish(libmathcat::do_navigate_command(arg(ptr, len)))
}

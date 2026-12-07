//! MathCAT's interface (libmathcat's), as NVDA's libmathcat_py exposes it,
//! for a WASI host: each call takes UTF-8 strings the host wrote into memory
//! it got from `mc_alloc`, and leaves its result (or MathCAT's error
//! message) for the host to read at `mc_result_ptr` / `mc_result_len`. A
//! call returns 0 on success and 1 on error.

use std::cell::RefCell;

use libmathcat::interface;

thread_local! {
    static RESULT: RefCell<Vec<u8>> = const { RefCell::new(Vec::new()) };
}

fn arg(ptr: *const u8, len: usize) -> String {
    if len == 0 {
        return String::new();
    }
    // SAFETY: the host wrote len bytes at ptr, memory it got from mc_alloc.
    let bytes = unsafe { std::slice::from_raw_parts(ptr, len) };
    String::from_utf8_lossy(bytes).into_owned()
}

fn set_result(s: String) {
    RESULT.with(|r| *r.borrow_mut() = s.into_bytes());
}

macro_rules! finish {
    ($e:expr) => {
        match $e {
            Ok(s) => {
                set_result(s);
                0
            }
            Err(e) => {
                set_result(interface::errors_to_string(&e));
                1
            }
        }
    };
}

#[no_mangle]
pub extern "C" fn mc_alloc(len: usize) -> *mut u8 {
    let mut v = Vec::<u8>::with_capacity(len.max(1));
    let p = v.as_mut_ptr();
    std::mem::forget(v);
    p
}

/// # Safety
/// ptr and len must be what mc_alloc returned and was given.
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
    set_result(interface::get_version());
    0
}

#[no_mangle]
pub extern "C" fn mc_set_rules_dir(ptr: *const u8, len: usize) -> i32 {
    finish!(interface::set_rules_dir(arg(ptr, len)).map(|_| String::new()))
}

#[no_mangle]
pub extern "C" fn mc_set_preference(name: *const u8, name_len: usize, value: *const u8, value_len: usize) -> i32 {
    finish!(interface::set_preference(arg(name, name_len), arg(value, value_len)).map(|_| String::new()))
}

#[no_mangle]
pub extern "C" fn mc_get_preference(ptr: *const u8, len: usize) -> i32 {
    finish!(interface::get_preference(arg(ptr, len)))
}

#[no_mangle]
pub extern "C" fn mc_set_mathml(ptr: *const u8, len: usize) -> i32 {
    finish!(interface::set_mathml(arg(ptr, len)))
}

#[no_mangle]
pub extern "C" fn mc_get_spoken_text() -> i32 {
    finish!(interface::get_spoken_text())
}

#[no_mangle]
pub extern "C" fn mc_do_navigate_command(ptr: *const u8, len: usize) -> i32 {
    finish!(interface::do_navigate_command(arg(ptr, len)))
}

#[no_mangle]
pub extern "C" fn mc_get_navigation_mathml() -> i32 {
    finish!(interface::get_navigation_mathml().map(|(s, _)| s))
}

#[no_mangle]
pub extern "C" fn mc_get_navigation_mathml_id() -> i32 {
    finish!(interface::get_navigation_mathml_id().map(|(s, _)| s))
}

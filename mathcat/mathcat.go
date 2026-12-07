// Package mathcat runs MathCAT, the Rust library NVDA bundles for math
// (nvda-mathcat's libmathcat_py, MathCAT 0.7.2 in NVDA's
// include/nvda-mathcat), with its own rules: speech for MathML (ClearSpeak,
// SimpleSpeak, …) and its navigation commands. It is MathCAT itself, built
// for WASI with its rules zipped into it (mathcat.wasm, from the crate in
// wasm/; rebuild it with wasm/build.sh), run by wazero, so it needs no cgo.
//
// An Engine is one instance of libmathcat, with its global state: the
// preferences, the MathML set and the navigation position. Its methods are
// libmathcat's calls, as NVDA's mathPres.MathCAT makes them.
package mathcat

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"sync"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
)

//go:embed mathcat.wasm
var wasm []byte

// rulesDir is the rules directory inside the module (MathCAT's include-zip
// file system).
const rulesDir = "Rules"

var (
	compileOnce sync.Once
	runtime     wazero.Runtime
	compiled    wazero.CompiledModule
	compileErr  error
)

// compile compiles the module once per process; instances share it.
func compile() error {
	compileOnce.Do(func() {
		ctx := context.Background()
		runtime = wazero.NewRuntime(ctx)
		if _, err := wasi_snapshot_preview1.Instantiate(ctx, runtime); err != nil {
			compileErr = err
			return
		}
		compiled, compileErr = runtime.CompileModule(ctx, wasm)
	})
	return compileErr
}

// Error is an error MathCAT returned (its message, as errors_to_string
// words it).
type Error struct {
	Call    string
	Message string
}

func (e *Error) Error() string { return "mathcat: " + e.Call + ": " + e.Message }

// Engine is one MathCAT instance. It is safe for concurrent use: calls are
// serialised, as libmathcat's are.
type Engine struct {
	mu  sync.Mutex
	mod api.Module
	// prefs are the preferences set so far, in order, replayed on a new
	// instance after a Rust panic (a trap) ended the last one.
	prefs [][2]string
}

// New starts a MathCAT instance and sets its rules directory, as
// mathPres.MathCAT's constructor does first (SetRulesDir).
func New() (*Engine, error) {
	e := &Engine{}
	if err := e.start(); err != nil {
		return nil, err
	}
	return e, nil
}

func (e *Engine) start() error {
	if err := compile(); err != nil {
		return fmt.Errorf("mathcat: compiling the module: %w", err)
	}
	ctx := context.Background()
	mod, err := runtime.InstantiateModule(ctx, compiled, wazero.NewModuleConfig().WithName("").WithStartFunctions("_initialize"))
	if err != nil {
		return fmt.Errorf("mathcat: starting the module: %w", err)
	}
	e.mod = mod
	if _, err := e.call("SetRulesDir", "mc_set_rules_dir", rulesDir); err != nil {
		e.Close()
		return err
	}
	for _, p := range e.prefs {
		if _, err := e.call("SetPreference", "mc_set_preference", p[0], p[1]); err != nil {
			e.Close()
			return err
		}
	}
	return nil
}

// Close ends the instance.
func (e *Engine) Close() {
	if e.mod != nil {
		_ = e.mod.Close(context.Background())
		e.mod = nil
	}
}

// call calls the module's function fn with string arguments args, each as
// a pointer and a length, and returns its result string.
func (e *Engine) call(name, fn string, args ...string) (string, error) {
	if e.mod == nil {
		if err := e.start(); err != nil {
			return "", err
		}
	}
	ctx := context.Background()
	mem := e.mod.Memory()
	alloc, free := e.mod.ExportedFunction("mc_alloc"), e.mod.ExportedFunction("mc_free")
	params := make([]uint64, 0, 2*len(args))
	var allocated [][2]uint64
	defer func() {
		if e.mod == nil {
			return
		}
		for _, a := range allocated {
			_, _ = free.Call(ctx, a[0], a[1])
		}
	}()
	for _, a := range args {
		n := uint64(len(a))
		res, err := alloc.Call(ctx, n)
		if err != nil {
			e.trapped()
			return "", fmt.Errorf("mathcat: %s: %w", name, err)
		}
		p := res[0]
		allocated = append(allocated, [2]uint64{p, n})
		if !mem.WriteString(uint32(p), a) {
			return "", fmt.Errorf("mathcat: %s: writing an argument out of memory", name)
		}
		params = append(params, p, n)
	}
	res, err := e.mod.ExportedFunction(fn).Call(ctx, params...)
	if err != nil {
		// A Rust panic: the instance is no longer usable.
		e.trapped()
		return "", fmt.Errorf("mathcat: %s: %w", name, err)
	}
	out, err := e.result()
	if err != nil {
		return "", fmt.Errorf("mathcat: %s: %w", name, err)
	}
	if res[0] != 0 {
		return "", &Error{Call: name, Message: out}
	}
	return out, nil
}

func (e *Engine) trapped() {
	e.Close()
}

// result is the last call's result string.
func (e *Engine) result() (string, error) {
	ctx := context.Background()
	p, err := e.mod.ExportedFunction("mc_result_ptr").Call(ctx)
	if err != nil {
		return "", err
	}
	n, err := e.mod.ExportedFunction("mc_result_len").Call(ctx)
	if err != nil {
		return "", err
	}
	b, ok := e.mod.Memory().Read(uint32(p[0]), uint32(n[0]))
	if !ok {
		return "", errors.New("reading the result out of memory")
	}
	return string(b), nil
}

func (e *Engine) locked(name, fn string, args ...string) (string, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.call(name, fn, args...)
}

// Version is MathCAT's version (GetVersion).
func (e *Engine) Version() (string, error) {
	return e.locked("GetVersion", "mc_get_version")
}

// SetPreference sets a preference (SetPreference): names and values are
// case-sensitive, as MathCAT's.
func (e *Engine) SetPreference(name, value string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if _, err := e.call("SetPreference", "mc_set_preference", name, value); err != nil {
		return err
	}
	for i, p := range e.prefs {
		if p[0] == name {
			e.prefs = append(e.prefs[:i], e.prefs[i+1:]...)
			break
		}
	}
	e.prefs = append(e.prefs, [2]string{name, value})
	return nil
}

// GetPreference is a preference's value (GetPreference).
func (e *Engine) GetPreference(name string) (string, error) {
	return e.locked("GetPreference", "mc_get_preference", name)
}

// SetMathML sets the MathML that speech and navigation are of (SetMathML),
// and returns it canonicalised, with ids.
func (e *Engine) SetMathML(mathml string) (string, error) {
	return e.locked("SetMathML", "mc_set_mathml", mathml)
}

// GetSpokenText is the MathML's speech under the preferences
// (GetSpokenText): SSML when the TTS preference is "SSML".
func (e *Engine) GetSpokenText() (string, error) {
	return e.locked("GetSpokenText", "mc_get_spoken_text")
}

// DoNavigateCommand runs a navigation command ("ZoomIn", "MoveNext", …)
// and returns its speech (DoNavigateCommand).
func (e *Engine) DoNavigateCommand(command string) (string, error) {
	return e.locked("DoNavigateCommand", "mc_do_navigate_command", command)
}

// GetNavigationMathML is the MathML at the navigation position
// (GetNavigationMathML, without its offset).
func (e *Engine) GetNavigationMathML() (string, error) {
	return e.locked("GetNavigationMathML", "mc_get_navigation_mathml")
}

// GetNavigationMathMLID is the id of the node at the navigation position
// (GetNavigationMathMLId, without its offset).
func (e *Engine) GetNavigationMathMLID() (string, error) {
	return e.locked("GetNavigationMathMLId", "mc_get_navigation_mathml_id")
}

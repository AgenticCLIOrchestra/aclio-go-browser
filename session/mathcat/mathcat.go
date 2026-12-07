// Package mathcat runs MathCAT, the Rust rule engine NVDA bundles to speak
// and navigate math (NVDA's mathPres.MathCAT, through libmathcat_py), from
// its WebAssembly build: MathCAT 0.7.5, the version NVDA's nvda-mathcat
// assets are, its rules (Rules/, every language and braille code) zipped
// into the module. See README.md for where it comes from and how to build
// it again; MathCAT is under the MIT License (LICENSE), not NVDA's GPL.
//
// An Engine is one MathCAT, with its own preferences, MathML and navigation
// state, as libmathcat_py is one in NVDA. Its methods are libmathcat_py's
// calls, and are safe for concurrent use (they take turns, as MathCAT keeps
// one state).
package mathcat

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"sync"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
)

//go:embed mathcat.wasm
var module []byte

// The module is compiled once per process, each Engine an instance of it.
var (
	compileOnce sync.Once
	wasmRuntime wazero.Runtime
	compiled    wazero.CompiledModule
	compileErr  error
)

func compile() error {
	compileOnce.Do(func() {
		ctx := context.Background()
		wasmRuntime = wazero.NewRuntime(ctx)
		if _, compileErr = wasi_snapshot_preview1.Instantiate(ctx, wasmRuntime); compileErr != nil {
			return
		}
		compiled, compileErr = wasmRuntime.CompileModule(ctx, module)
	})
	return compileErr
}

// Error is an error MathCAT returned (its error chain, as text).
type Error struct{ Message string }

func (e *Error) Error() string { return "mathcat: " + e.Message }

// Engine is one MathCAT.
type Engine struct {
	mu  sync.Mutex
	mod api.Module
	// prefs are the preferences set, in order, set again on a fresh
	// instance after MathCAT panicked (a trap leaves its instance unusable).
	prefs [][2]string
}

// New starts a MathCAT with its rules (SetRulesDir, the first call NVDA
// makes) and its own default preferences.
func New() (*Engine, error) {
	e := &Engine{}
	if err := e.start(); err != nil {
		return nil, err
	}
	return e, nil
}

func (e *Engine) start() error {
	if err := compile(); err != nil {
		return err
	}
	ctx := context.Background()
	mod, err := wasmRuntime.InstantiateModule(ctx, compiled, wazero.NewModuleConfig().
		WithName("").WithStartFunctions("_initialize").WithStdout(io.Discard).WithStderr(io.Discard))
	if err != nil {
		return err
	}
	e.mod = mod
	// The rules are the module's own (its zipped Rules directory).
	if _, err := e.call("mc_set_rules_dir", "Rules"); err != nil {
		return err
	}
	for _, p := range e.prefs {
		_, _ = e.call("mc_set_preference", p[0], p[1])
	}
	return nil
}

// Close frees the engine.
func (e *Engine) Close() {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.mod != nil {
		_ = e.mod.Close(context.Background())
		e.mod = nil
	}
}

// call calls the module's function name with string arguments and returns
// its result; a MathCAT error is an *Error. A trap (a Rust panic) starts a
// fresh instance for the next call and returns an error.
func (e *Engine) call(name string, args ...string) (string, error) {
	if e.mod == nil {
		return "", errors.New("mathcat: engine closed")
	}
	ctx := context.Background()
	mem := e.mod.Memory()
	alloc, free := e.mod.ExportedFunction("mc_alloc"), e.mod.ExportedFunction("mc_free")
	params := make([]uint64, 0, 2*len(args))
	for _, a := range args {
		r, err := alloc.Call(ctx, uint64(len(a)))
		if err != nil {
			return "", e.trapped(err)
		}
		if !mem.Write(uint32(r[0]), []byte(a)) {
			return "", errors.New("mathcat: out of memory")
		}
		params = append(params, r[0], uint64(len(a)))
	}
	res, err := e.mod.ExportedFunction(name).Call(ctx, params...)
	if err != nil {
		return "", e.trapped(err)
	}
	for i := 0; i < len(params); i += 2 {
		_, _ = free.Call(ctx, params[i], params[i+1])
	}
	p, err := e.mod.ExportedFunction("mc_result_ptr").Call(ctx)
	if err != nil {
		return "", e.trapped(err)
	}
	l, err := e.mod.ExportedFunction("mc_result_len").Call(ctx)
	if err != nil {
		return "", e.trapped(err)
	}
	b, ok := mem.Read(uint32(p[0]), uint32(l[0]))
	if !ok {
		return "", errors.New("mathcat: result out of range")
	}
	out := string(b)
	if res[0] != 0 {
		return "", &Error{Message: out}
	}
	return out, nil
}

// trapped handles a trap: the instance is dropped and a fresh one started.
func (e *Engine) trapped(err error) error {
	_ = e.mod.Close(context.Background())
	e.mod = nil
	if serr := e.start(); serr != nil {
		return fmt.Errorf("mathcat: %w (restarting: %v)", err, serr)
	}
	return fmt.Errorf("mathcat: %w", err)
}

func (e *Engine) locked(name string, args ...string) (string, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.call(name, args...)
}

// Version is MathCAT's version (GetVersion).
func (e *Engine) Version() (string, error) { return e.locked("mc_get_version") }

// SetPreference sets one of MathCAT's preferences (SetPreference): "TTS",
// "Language", "SpeechStyle", "Verbosity", ….
func (e *Engine) SetPreference(name, value string) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if _, err := e.call("mc_set_preference", name, value); err != nil {
		return err
	}
	e.prefs = append(e.prefs, [2]string{name, value})
	return nil
}

// Preference is one of MathCAT's preferences (GetPreference).
func (e *Engine) Preference(name string) (string, error) {
	return e.locked("mc_get_preference", name)
}

// SetMathML sets the MathML MathCAT speaks and navigates (SetMathML), its
// navigation starting over, and returns it canonicalized.
func (e *Engine) SetMathML(mathml string) (string, error) {
	return e.locked("mc_set_mathml", mathml)
}

// SpokenText is MathCAT's speech for its MathML (GetSpokenText), in the
// markup its TTS preference names (NVDA's is SSML).
func (e *Engine) SpokenText() (string, error) { return e.locked("mc_get_spoken_text") }

// NavigateCommand moves MathCAT's navigation by command ("ZoomIn",
// "MoveNext", …; DoNavigateCommand) and returns what it speaks.
func (e *Engine) NavigateCommand(command string) (string, error) {
	return e.locked("mc_do_navigate_command", command)
}

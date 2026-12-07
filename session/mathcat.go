package session

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
)

// MathCAT, NVDA's default math speech provider (mathPres.MathCAT, registered
// for speech, braille and interaction by mathPres.initialize), run as
// NVDA runs it: MathCAT 0.7.2 (NVDA's include/nvda-mathcat), its Rules
// compiled in, built for WebAssembly and run by wazero, a pure-Go runtime
// (see mathcat/README.md). Each engine is one MathCAT, with its own MathML
// and navigation state: NVDA has a single one, set up as MathCAT.__init__
// does (SetRulesDir, TTS SSML, then the user's preferences, NVDA's
// defaults here: mathcatPrefs).

//go:embed mathcat/mathcat.wasm
var mathcatWasm []byte

// mathcatOp are mathcat.wasm's operations (mc_call's), each the libmathcat
// call of the same name.
type mathcatOp uint32

const (
	mcGetVersion mathcatOp = iota
	mcSetRulesDir
	mcSetPreference
	mcGetPreference
	mcSetMathML
	mcGetSpokenText
	mcDoNavigateCommand
	mcGetNavigationMathMLID
	mcGetNavigationMathML
)

// mathcatPrefs are NVDA's default math preferences (config.configSpec's
// [math], MathCATUserPreferences.defaults), set in that order by
// applyUserPreferences: its Speech, Navigation and Braille preferences but
// BrailleCode (the braille code NVDA works out for its braille table, which
// the simulation has no braille for). The language is NVDA's fixed "en"
// (speech.language's default; localization.getLanguageToUse also falls back
// to it from "Auto"), not NVDA's interface language, and its speech style
// ClearSpeak, which English has (getConfigForSpeechStyle).
var mathcatPrefs = [][2]string{
	{"Impairment", "Blindness"},
	{"Language", "en"},
	{"Verbosity", "Medium"},
	{"MathRate", "100"},
	{"PauseFactor", "100"},
	{"SpeechSound", "None"},
	{"SpeechStyle", "ClearSpeak"},
	{"SubjectArea", "General"},
	{"Chemistry", "SpellOut"},
	{"NavMode", "Enhanced"},
	{"ResetNavMode", "false"},
	{"Overview", "false"},
	{"ResetOverview", "true"},
	{"NavVerbosity", "Medium"},
	{"AutoZoomOut", "true"},
	{"CopyAs", "MathML"},
	{"BrailleNavHighlight", "EndPoints"},
}

// mathcatLanguage is the language NVDA speaks math in
// (localization.getLanguageToUse: the Language preference).
const mathcatLanguage = "en"

// mathcatCompiled is mathcat.wasm compiled, once per process.
var mathcatCompiled struct {
	once sync.Once
	rt   wazero.Runtime
	mod  wazero.CompiledModule
	err  error
}

func compileMathCAT() (wazero.Runtime, wazero.CompiledModule, error) {
	c := &mathcatCompiled
	c.once.Do(func() {
		ctx := context.Background()
		c.rt = wazero.NewRuntime(ctx)
		if _, err := wasi_snapshot_preview1.Instantiate(ctx, c.rt); err != nil {
			c.err = err
			return
		}
		c.mod, c.err = c.rt.CompileModule(ctx, mathcatWasm)
	})
	return c.rt, c.mod, c.err
}

// mathcat is one MathCAT. Its calls are serialized.
type mathcat struct {
	mu  sync.Mutex
	mod api.Module
}

// newMathCAT starts a MathCAT as NVDA's MathCAT.__init__ does: the rules
// (compiled in), SSML speech, NVDA's preferences.
func newMathCAT() (*mathcat, error) {
	rt, compiled, err := compileMathCAT()
	if err != nil {
		return nil, fmt.Errorf("mathcat: %w", err)
	}
	// No name, so any number of instances can run; no file system: the
	// rules are in the module.
	mod, err := rt.InstantiateModule(context.Background(), compiled, wazero.NewModuleConfig().WithName("").WithStartFunctions("_initialize"))
	if err != nil {
		return nil, fmt.Errorf("mathcat: %w", err)
	}
	e := &mathcat{mod: mod}
	if _, err := e.call(mcSetRulesDir, "Rules", ""); err != nil {
		e.close()
		return nil, err
	}
	if _, err := e.call(mcSetPreference, "TTS", "SSML"); err != nil {
		e.close()
		return nil, err
	}
	for _, p := range mathcatPrefs {
		if _, err := e.call(mcSetPreference, p[0], p[1]); err != nil {
			e.close()
			return nil, err
		}
	}
	return e, nil
}

func (e *mathcat) close() {
	if e.mod != nil {
		_ = e.mod.Close(context.Background())
		e.mod = nil
	}
}

// errMathCATDead is a call on a MathCAT that trapped (a Rust panic): it
// can't be used again.
var errMathCATDead = errors.New("mathcat: the engine stopped")

// call runs op with arguments a and b: its result, or MathCAT's error.
func (e *mathcat) call(op mathcatOp, a, b string) (string, error) {
	if e.mod == nil {
		return "", errMathCATDead
	}
	ctx := context.Background()
	mem := e.mod.Memory()
	put := func(s string) (uint64, uint64, error) {
		if s == "" {
			return 0, 0, nil
		}
		r, err := e.mod.ExportedFunction("mc_alloc").Call(ctx, uint64(len(s)))
		if err != nil {
			return 0, 0, err
		}
		if !mem.Write(uint32(r[0]), []byte(s)) {
			return 0, 0, errors.New("mathcat: argument out of memory")
		}
		return r[0], uint64(len(s)), nil
	}
	free := func(p, n uint64) {
		if n > 0 {
			_, _ = e.mod.ExportedFunction("mc_free").Call(ctx, p, n)
		}
	}
	trapped := func(err error) (string, error) {
		e.close()
		return "", fmt.Errorf("mathcat: %w", err)
	}
	ap, al, err := put(a)
	if err != nil {
		return trapped(err)
	}
	bp, bl, err := put(b)
	if err != nil {
		return trapped(err)
	}
	status, err := e.mod.ExportedFunction("mc_call").Call(ctx, uint64(op), ap, al, bp, bl)
	if err != nil {
		return trapped(err)
	}
	free(ap, al)
	free(bp, bl)
	p, err := e.mod.ExportedFunction("mc_result_ptr").Call(ctx)
	if err != nil {
		return trapped(err)
	}
	n, err := e.mod.ExportedFunction("mc_result_len").Call(ctx)
	if err != nil {
		return trapped(err)
	}
	out, ok := mem.Read(uint32(p[0]), uint32(n[0]))
	if !ok {
		return trapped(errors.New("result out of memory"))
	}
	if status[0] != 0 {
		return "", fmt.Errorf("mathcat: %s", strings.TrimSpace(string(out)))
	}
	return string(out), nil
}

// mathcatCaps are NVDA's capital letter settings MathCAT is given before
// speaking (getSpeechForMathMl): CapitalLetters_Beep (beepForCapitals),
// CapitalLetters_UseWord (sayCapForCapitals) and CapitalLetters_Pitch
// (capPitchChange, NVDA's default 30: the synthesizer, OneCore, takes
// pitch commands).
type mathcatCaps struct{ beep, word bool }

func capsOf(set *preset.NVDASettings) mathcatCaps {
	s := preset.NVDADefaults()
	if set != nil {
		s = *set
	}
	return mathcatCaps{beep: s.BeepForCapitals, word: s.SayCapForCapitals}
}

func (e *mathcat) setCaps(c mathcatCaps) error {
	for _, p := range [][2]string{{"CapitalLetters_Beep", fmt.Sprint(c.beep)}, {"CapitalLetters_UseWord", fmt.Sprint(c.word)}, {"CapitalLetters_Pitch", "30"}} {
		if _, err := e.call(mcSetPreference, p[0], p[1]); err != nil {
			return err
		}
	}
	return nil
}

// speech is MathCAT's getSpeechForMathMl: the language set, then the
// MathML (invalid MathML says "Invalid math formatting found" and speaks
// empty math instead), then the capital letter settings, then the spoken
// text, as NVDA's speech (convertSSMLTextForNVDA). loc is NVDA's
// interface language, for its own messages.
func (e *mathcat) speech(loc *nvdalocale.Locale, mathml string, caps mathcatCaps) ([]string, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	var out []string
	if _, err := e.call(mcSetPreference, "Language", mathcatLanguage); err != nil {
		return nil, err
	}
	if _, err := e.call(mcSetMathML, mathml, ""); err != nil {
		if e.mod == nil {
			return nil, err
		}
		out = append(out, nvdalocale.T(loc, "math", "Invalid math formatting found"))
		if _, err := e.call(mcSetMathML, "<math></math>", ""); err != nil {
			return nil, err
		}
	}
	if err := e.setCaps(caps); err != nil {
		return nil, err
	}
	text, err := e.call(mcGetSpokenText, "", "")
	if err != nil {
		if e.mod == nil {
			return nil, err
		}
		return append(out, nvdalocale.T(loc, "math", "Error in speaking math.")), nil
	}
	return append(out, ssmlForNVDA(text)...), nil
}

// mathSpeechEngine is the MathCAT that speaks math wherever NVDA reads it
// (browse mode, quick navigation, focus, say all): the MathML and the
// capital letter settings are set before each speech, so one serves every
// session. Its speech is kept by MathML and settings.
var mathSpeechEngine struct {
	mu    sync.Mutex
	e     *mathcat
	cache map[mathSpeechKey][]string
}

type mathSpeechKey struct {
	mathml string
	caps   mathcatCaps
	loc    *nvdalocale.Locale
}

// mathSpeech is what NVDA says for mathml (getSpeechForMathMl) under
// settings set, in NVDA's interface language loc; nil when MathCAT can't
// run.
func mathSpeech(loc *nvdalocale.Locale, set *preset.NVDASettings, mathml string) []string {
	s := &mathSpeechEngine
	s.mu.Lock()
	defer s.mu.Unlock()
	key := mathSpeechKey{mathml: mathml, caps: capsOf(set), loc: loc}
	if out, ok := s.cache[key]; ok {
		return out
	}
	if s.e == nil || s.e.mod == nil {
		e, err := newMathCAT()
		if err != nil {
			return nil
		}
		s.e = e
	}
	out, err := s.e.speech(loc, mathml, key.caps)
	if err != nil {
		return []string{nvdalocale.T(loc, "math", "Error in speaking math.")}
	}
	if s.cache == nil || len(s.cache) > 1000 {
		s.cache = map[mathSpeechKey][]string{}
	}
	s.cache[key] = out
	return out
}

// reMathCATSpeech is convertSSMLTextForNVDA's RE_MATHML_SPEECH: MathCAT's
// SSML, piece by piece.
var reMathCATSpeech = regexp.MustCompile(`<break time='(\d+)ms'/> ?` +
	`|<say-as interpret-as='characters'>([^<]+)</say-as> ?` +
	`|<phoneme alphabet='ipa' ph='([^']+)'>([^ <]+)</phoneme> ?` +
	`|<prosody(?: pitch='(\d+)%')?(?: volume='(\d+)%')?(?: rate='(\d+)%')?> ?` +
	`|(</prosody>) ?` +
	`|<audio src='(beep.mp4)'>.*?</audio> ?` +
	`|<[^>]+> ?` +
	`|([^<]+)`)

// ssmlForNVDA is MathCAT's SSML speech as NVDA speaks it
// (convertSSMLTextForNVDA), for its synthesizer (OneCore, which takes
// character mode, pitch, rate, volume, break and phoneme commands): the
// text, each piece in turn, its tags dropped (pauses and prosody aren't
// recorded); a character MathCAT has spelled (say-as characters) spoken in
// character mode, as itself; a phoneme as its text; MathCAT's beep (a
// capital, with CapitalLetters_Beep) NVDA's 2000 Hz beep, its capital beep.
// The whole is in MathCAT's language ("en"), which isn't NVDA's ("en-US"),
// so a language change goes before it and back after it. Text between
// beeps is one item, its white space collapsed.
func ssmlForNVDA(text string) []string {
	out := []string{langItem(mathcatLanguage)}
	var words []string
	flush := func() {
		if len(words) > 0 {
			out = append(out, strings.Join(words, " "))
			words = nil
		}
	}
	for _, m := range reMathCATSpeech.FindAllStringSubmatch(text, -1) {
		switch {
		case m[2] != "": // a character
			words = append(words, strings.Fields(m[2])...)
		case m[4] != "": // a phoneme's text
			words = append(words, m[4])
		case m[9] != "": // the beep
			flush()
			out = append(out, "(sound: capital beep)")
		case m[10] != "": // text
			words = append(words, strings.Fields(m[10])...)
		}
	}
	flush()
	return append(out, langItem(""))
}

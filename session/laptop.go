package session

import (
	"strings"
	"sync"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// The simulated NVDA's laptop keyboard layout (NVDA's keyboardLayout
// setting): its commands bound for keyboards with no numpad. NVDA's sources
// bind each such command twice, kb(desktop) or kb (both layouts) and
// kb(laptop); in the laptop layout, a key is read as the command's desktop
// key (so the rest of the simulation stays in desktop terms), and a
// desktop-only key does nothing.

// nvdaLaptopKeys maps each of globalCommands' laptop keys to the key the same
// command has in the desktop layout, in NVDA's gesture notation.
var nvdaLaptopKeys = map[string]string{
	"NVDA+shift+z":                  "NVDA+shift+s",            // sleep mode
	"NVDA+l":                        "NVDA+upArrow",            // report current line
	"NVDA+shift+s":                  "NVDA+shift+upArrow",      // report current selection
	"NVDA+a":                        "NVDA+downArrow",          // say all
	"NVDA+shift+end":                "NVDA+end",                // report status line
	"NVDA+[":                        "numpadDivide",            // left mouse click
	"NVDA+]":                        "numpadMultiply",          // right mouse click
	"NVDA+control+[":                "shift+numpadDivide",      // lock the left mouse button
	"NVDA+control+]":                "shift+numpadMultiply",    // lock the right mouse button
	"NVDA+shift+m":                  "NVDA+numpadDivide",       // mouse to navigator object
	"NVDA+shift+n":                  "NVDA+numpadMultiply",     // navigator object to mouse
	"NVDA+shift+control+upArrow":    "NVDA+control+upArrow",    // synth settings ring
	"NVDA+shift+control+pageUp":     "NVDA+control+pageUp",     // synth settings ring
	"NVDA+control+shift+downArrow":  "NVDA+control+downArrow",  // synth settings ring
	"NVDA+control+shift+pageDown":   "NVDA+control+pageDown",   // synth settings ring
	"NVDA+shift+control+rightArrow": "NVDA+control+rightArrow", // synth settings ring
	"NVDA+shift+control+leftArrow":  "NVDA+control+leftArrow",  // synth settings ring
	"NVDA+pageUp":                   "NVDA+numpad7",            // next review mode
	"NVDA+pageDown":                 "NVDA+numpad1",            // previous review mode
	"NVDA+shift+o":                  "NVDA+numpad5",            // current navigator object
	"NVDA+shift+delete":             "NVDA+shift+numpadDelete",
	"NVDA+delete":                   "NVDA+numpadDelete",
	"NVDA+backspace":                "NVDA+numpadMinus",       // navigator object to focus
	"NVDA+shift+backspace":          "NVDA+shift+numpadMinus", // focus to navigator object
	"NVDA+shift+upArrow":            "NVDA+numpad8",           // parent object
	"NVDA+shift+rightArrow":         "NVDA+numpad6",           // next object
	"NVDA+shift+leftArrow":          "NVDA+numpad4",           // previous object
	"NVDA+shift+downArrow":          "NVDA+numpad2",           // first child object
	"shift+NVDA+]":                  "NVDA+numpad3",           // next object in flow
	"shift+NVDA+[":                  "NVDA+numpad9",           // previous object in flow
	"NVDA+enter":                    "NVDA+numpadEnter",       // activate
	"NVDA+control+home":             "shift+numpad7",          // review top line
	"NVDA+upArrow":                  "numpad7",                // review previous line
	"NVDA+shift+.":                  "numpad8",                // review current line
	"NVDA+downArrow":                "numpad9",                // review next line
	"NVDA+shift+pageUp":             "NVDA+pageUp",            // review previous page
	"NVDA+shift+pageDown":           "NVDA+pageDown",          // review next page
	"NVDA+control+end":              "shift+numpad9",          // review bottom line
	"NVDA+control+leftArrow":        "numpad4",                // review previous word
	"NVDA+control+.":                "numpad5",                // review current word
	"NVDA+control+rightArrow":       "numpad6",                // review next word
	"NVDA+home":                     "shift+numpad1",          // review start of line
	"NVDA+leftArrow":                "numpad1",                // review previous character
	"NVDA+.":                        "numpad2",                // review current character
	"NVDA+rightArrow":               "numpad3",                // review next character
	"NVDA+end":                      "shift+numpad3",          // review end of line
	"NVDA+shift+a":                  "numpadPlus",             // review say all
	"NVDA+control+shift+.":          "shift+numpad2",          // report the focus's shortcut key
}

// nvdaDesktopOnlyKeys are globalCommands' kb(desktop) keys: in the laptop
// layout, those that aren't laptop keys too do nothing.
var nvdaDesktopOnlyKeys = []string{
	"NVDA+shift+s", "NVDA+upArrow", "NVDA+shift+upArrow", "NVDA+downArrow", "NVDA+end",
	"NVDA+control+upArrow", "NVDA+control+pageUp", "NVDA+control+downArrow", "NVDA+control+pageDown",
	"NVDA+control+rightArrow", "NVDA+control+leftArrow", "NVDA+control+f2",
}

var laptopIndex = sync.OnceValues(func() (map[string]key, map[string]bool) {
	keys := make(map[string]key, len(nvdaLaptopKeys))
	for laptop, desktop := range nvdaLaptopKeys {
		d := parseKey(desktop)
		d.base = playwrightKeyName(d.base)
		keys[gestureID(parseKey(laptop))] = d
	}
	only := map[string]bool{}
	for _, d := range nvdaDesktopOnlyKeys {
		if _, rebound := keys[gestureID(parseKey(d))]; !rebound {
			only[gestureID(parseKey(d))] = true
		}
	}
	return keys, only
})

// playwrightKeyName is Playwright's name for NVDA's key name (upArrow is
// ArrowUp, numpadPlus NumpadAdd, f9 F9), as the rest of the simulation
// compares keys by.
func playwrightKeyName(nvda string) string {
	lower := strings.ToLower(nvda)
	if p, ok := map[string]string{
		"uparrow": "ArrowUp", "downarrow": "ArrowDown", "leftarrow": "ArrowLeft", "rightarrow": "ArrowRight",
		"pageup": "PageUp", "pagedown": "PageDown", "home": "Home", "end": "End", "enter": "Enter",
		"backspace": "Backspace", "delete": "Delete", "space": "Space", "tab": "Tab", "escape": "Escape",
		"numpadplus": "NumpadAdd", "numpadminus": "NumpadSubtract", "numpaddelete": "NumpadDecimal",
		"numpadenter": "NumpadEnter", "numpaddivide": "NumpadDivide", "numpadmultiply": "NumpadMultiply",
	}[lower]; ok {
		return p
	}
	switch {
	case strings.HasPrefix(lower, "numpad") && len(lower) == 7:
		return "Numpad" + lower[6:]
	case len(lower) >= 2 && lower[0] == 'f' && lower[1] >= '0' && lower[1] <= '9':
		return "F" + lower[1:]
	}
	return nvda
}

// layoutKey is k as the simulation reads it in layout: in the laptop layout,
// a laptop key becomes its command's desktop key, and unbound is set for a
// desktop-only key, which does nothing there.
func layoutKey(layout preset.NVDAKeyboardLayout, k key) (key, bool) {
	if layout != preset.NVDAKeyboardLaptop {
		return k, false
	}
	keys, only := laptopIndex()
	id := gestureID(k)
	if d, ok := keys[id]; ok {
		return d, false
	}
	return k, only[id]
}

// SetNVDAKeyboardLayout sets b's simulated NVDA's keyboard layout (the zero
// value: desktop). Run and Loop set the preset's (Preset.NVDAKeyboardLayout).
func SetNVDAKeyboardLayout(b *Browser, layout preset.NVDAKeyboardLayout) {
	st := nvdaOf(b)
	if a := b.announcer; a != nil {
		a.mu.Lock()
		defer a.mu.Unlock()
	}
	st.layout = layout
	savedConfig(st).layout = layout // NVDA's saved one too (see nvdaconfig.go)
}

// SetNVDALocale sets the language b's simulated NVDA speaks in (nil: NVDA's
// own English), as NVDA's language setting.
func SetNVDALocale(b *Browser, l *nvdalocale.Locale) {
	st := nvdaOf(b)
	if a := b.announcer; a != nil {
		a.mu.Lock()
		defer a.mu.Unlock()
	}
	st.locale = l
	loadJieba(st, true) // a Chinese language loads cppjieba at start
}

// SetNVDATextLocales sets the locales b's simulated NVDA reads text in
// another language with, by NVDA's language code ("de"): their symbols
// (see preset.Preset.NVDATextLocales). nil: English's for every language.
func SetNVDATextLocales(b *Browser, m map[string]*nvdalocale.Locale) {
	st := nvdaOf(b)
	if a := b.announcer; a != nil {
		a.mu.Lock()
		defer a.mu.Unlock()
	}
	st.textLocales = m
}

// SetNVDASettings sets b's simulated NVDA's verbosity settings, and NVDA's saved
// configuration (which NVDA+Control+R goes back to, see nvdaconfig.go), as the
// preset does at start (Run and Loop); nil puts back NVDA's defaults
// (preset.NVDADefaults). NVDA's settings dialog only applies, see settingspanel.go.
// NVDA's MathCAT gets its math settings anew (applyMathSettings). The
// settings are the normal configuration; their Profiles become NVDA's
// configuration profiles (see profiles.go), Chrome's trigger entered.
func SetNVDASettings(b *Browser, s *preset.NVDASettings) {
	st := nvdaOf(b)
	if a := b.announcer; a != nil {
		a.mu.Lock()
		defer a.mu.Unlock()
	}
	if s == nil {
		st.settings = preset.NVDADefaults()
	} else {
		st.settings = *s
	}
	var profiles []preset.NVDAProfile
	if s != nil {
		profiles = s.Profiles
	}
	st.settings.Profiles = nil // the session keeps them (see profiles.go)
	savedConfig(st).settings = st.settings
	initProfiles(st, profiles)
	applyMathSettings(st)
	loadJieba(st, true) // textUtils._wordSeg.initialize() at start
}

// NVDASettings are b's simulated NVDA's verbosity settings now, the changes of
// the keys that toggle or cycle them (NVDA+2 to NVDA+7, NVDA+M, NVDA+P,
// NVDA+U, NVDA+V) included, as the active configuration profiles have them
// (see profiles.go).
func NVDASettings(b *Browser) preset.NVDASettings {
	if b == nil || b.nvda == nil {
		return preset.NVDADefaults()
	}
	return b.nvda.settings
}

// NVDALocale is the language b's simulated NVDA speaks in, nil for NVDA's
// own English.
func NVDALocale(b *Browser) *nvdalocale.Locale {
	if b == nil || b.nvda == nil {
		return nil
	}
	return b.nvda.locale
}

// NVDAKeyboardLayout is b's simulated NVDA's keyboard layout.
func NVDAKeyboardLayout(b *Browser) preset.NVDAKeyboardLayout {
	if b == nil || b.nvda == nil || b.nvda.layout == "" {
		return preset.NVDAKeyboardDesktop
	}
	return b.nvda.layout
}

package session

import (
	"regexp"
	"runtime"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/mathcat"
	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// Math as NVDA speaks it: through MathCAT, the rule engine NVDA bundles and
// registers as its math speech and interaction provider (mathPres.initialize,
// mathPres/MathCAT), run here as MathCAT itself (the mathcat package, its
// own rules). NVDA hands it the math's MathML (ia2Web.Math's mathMl, see
// mathMLOf) and speaks what it returns (getSpeechForMathMl):
//
//   - while reading, where a math control field starts or is open
//     (speech's _extendSpeechSequence_addMathForTextInfo): after the field's
//     own speech, which by line and in say all leaves out its role
//     ("math" only by quick navigation and focus);
//   - for a math object, focused or the navigator object (getObjectSpeech),
//     after the rest of its speech.
//
// NVDA's buffer renders no children of math (gecko_ia2 sets renderChildren
// false for ROLE_SYSTEM_EQUATION), so math is one field there, its text
// MathCAT's speech (see the vbuf walker); VoiceOver's buffer is unchanged.
//
// MathCAT runs with NVDA's math settings (config's [math] section, the Math
// settings panel: preset.NVDAMathSettings), given to it as NVDA's
// applyUserPreferences does, as MathCAT starts and again as the Math panel
// is saved (or a preset sets them: SetNVDASettings). By default: Blindness,
// English ("en", NVDA's default math language, whatever NVDA's own language
// is), Medium verbosity, ClearSpeak (getConfigForSpeechStyle: English has
// it), no sounds, SpellOut chemistry, Enhanced navigation with Medium
// navigation verbosity, and TTS SSML, which convertSSMLTextForNVDA turns
// into speech. NVDA+Control+R puts NVDA's configuration back, but not
// MathCAT's preferences, as in NVDA (nothing applies them then).

// mathEngine is st's MathCAT, started with NVDA's math settings the first
// time it is needed (MathCAT.__init__: TTS SSML, then
// applyUserPreferences). A preference MathCAT refuses is left as MathCAT
// has it, as NVDA logs and goes on.
func mathEngine(st *nvdaState) (*mathcat.Engine, error) {
	if st.mathcat != nil {
		return st.mathcat, nil
	}
	e, err := mathcat.New()
	if err != nil {
		return nil, err
	}
	_ = e.SetPreference("TTS", "SSML")
	setMathPrefs(e, nvdaSettingsOf(st))
	st.mathcat = e
	runtime.AddCleanup(st, func(e *mathcat.Engine) { e.Close() }, e)
	return e, nil
}

// setMathPrefs gives e NVDA's math settings set (applyUserPreferences).
func setMathPrefs(e *mathcat.Engine, set preset.NVDASettings) {
	for _, p := range preset.NVDAMathPrefs(set) {
		_ = e.SetPreference(p[0], p[1])
	}
}

// applyMathSettings gives st's MathCAT, when it has started, NVDA's math
// settings as they are now (MathCATUserPreferences.fromNVDAConfig().apply(),
// as the Math panel's onSave does), and drops the math speech NVDA's
// buffers keep (see mathSpeechFor), now spoken under them.
func applyMathSettings(st *nvdaState) {
	st.mathGen++
	if st.mathcat != nil {
		setMathPrefs(st.mathcat, nvdaSettingsOf(st))
	}
}

// mathLanguageOf is the language MathCAT speaks in (getLanguageToUse: its
// Language preference, "Auto" taken as English). NVDA compares it with its
// default language (speechLanguageOf), see mathSSMLSpeech.
func mathLanguageOf(e *mathcat.Engine) string {
	l, err := e.GetPreference("Language")
	if err != nil || strings.EqualFold(l, "auto") {
		return "en"
	}
	return l
}

// mathSpeech is NVDA's speech for mathml (MathCAT.getSpeechForMathMl), in
// st's NVDA, or nil when MathCAT can't run. Invalid MathML is reported
// first ("Invalid math formatting found"), as a message of its own, and
// spoken as empty math.
func mathSpeech(a *announcer, mathml string) []string {
	st := a.nvda
	e, err := mathEngine(st)
	if err != nil {
		return nil
	}
	// The language before the MathML, which MathCAT canonicalises by it
	// (its decimal separator).
	lang := mathLanguageOf(e)
	if err := e.SetPreference("Language", lang); err == nil {
		_, err = e.SetMathML(mathml)
	}
	if err != nil {
		messageNVDA(a, nvdalocale.T(localeOf(a), "math", "Invalid math formatting found"))
		_, _ = e.SetMathML("<math></math>")
	}
	// Capital letters as NVDA's synthesizer settings say them (OneCore's:
	// its pitch change, 30 by default, a PitchCommand it supports).
	set := nvdaSettingsOf(st)
	_ = e.SetPreference("CapitalLetters_Beep", boolPref(set.BeepForCapitals))
	_ = e.SetPreference("CapitalLetters_UseWord", boolPref(set.SayCapForCapitals))
	_ = e.SetPreference("CapitalLetters_Pitch", "30")
	ssml, err := e.GetSpokenText()
	if err != nil {
		messageNVDA(a, nvdalocale.T(localeOf(a), "math", "Error in speaking math."))
		return nil
	}
	out := mathSSMLSpeech(ssml, lang, speechLanguageOf(st))
	if sound, err := e.GetPreference("SpeechSound"); err == nil && sound != "None" {
		// BeepCommand(800, 25) before, BeepCommand(600, 15) after.
		out = append(append([]string{"(sound: math start beep)"}, out...), "(sound: math end beep)")
	}
	return out
}

func boolPref(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

// mathSSML is MathCAT/speech.py's RE_MATHML_SPEECH: the SSML pieces
// MathCAT's speech is made of.
var mathSSML = regexp.MustCompile(`<break time='(\d+)ms'/> ?` +
	`|<say-as interpret-as='characters'>([^<]+)</say-as> ?` +
	`|<phoneme alphabet='ipa' ph='([^']+)'>([^ <]+)</phoneme> ?` +
	`|<prosody(?: pitch='(\d+)%')?(?: volume='(\d+)%')?(?: rate='(\d+)%')?> ?` +
	`|(</prosody>) ?` +
	`|<audio src='(beep.mp4)'>.*?</audio> ?` +
	`|<[^>]+> ?` +
	`|([^<]+)`)

// mathSSMLSpeech is MathCAT's SSML speech in language lang as NVDA speaks
// it (convertSSMLTextForNVDA), for the synthesizer, OneCore, which supports
// breaks, prosody, phonemes and character mode: each run of text an item
// of its own; a character said as one (CharacterModeCommand), its own item;
// a phoneme its text; MathCAT's capital beep (BeepCommand(2000, 50)) a
// sound. Breaks and prosody aren't heard as words. The language changes to
// MathCAT's when it differs from NVDA's default language, nvdaLang
// (toXmlLang(getCurrentLanguage()), see speechLanguageOf: OneCore's en-US
// differs from MathCAT's "en", so always by default), and back after.
func mathSSMLSpeech(ssml, lang, nvdaLang string) []string {
	nvdaLang = strings.ReplaceAll(nvdaLang, "_", "-") // toXmlLang
	var out []string
	if lang != nvdaLang {
		out = append(out, langItem(normalizeLang(lang)))
	}
	for _, m := range mathSSML.FindAllStringSubmatch(ssml, -1) {
		switch {
		case m[2] != "":
			out = append(out, m[2])
		case m[4] != "":
			out = append(out, m[4])
		case m[9] != "":
			out = append(out, "(sound: capital beep)")
		case m[10] != "":
			if t := strings.Join(strings.Fields(m[10]), " "); t != "" {
				out = append(out, t)
			}
		}
	}
	if !strings.EqualFold(lang, nvdaLang) {
		out = append(out, langItem(""))
	}
	return out
}

// mathMLOfJS is the MathML NVDA gets for an element it sees as math
// (ia2Web.Math._get_mathMl), or, for none (LookupError), {img}: whether the
// element is an <img>, which mathFocus reads for MathGraphic. For a native
// <math>, Chromium's IA2 "math" attribute, its inner HTML, comments
// stripped; else its data-mathml attribute; else, for a <math>, its inner
// HTML; else the MathML of its single <math> child. Go wraps the inner HTML
// in a <math> with the element's language (mathMLOf).
const mathMLOfJS = `function () {
  const of = (el) => {
    if (el.nodeType !== 1) return null;
    const math = el.localName === 'math';
    if (math && el.innerHTML) return { inner: el.innerHTML.replace(/<!--[\s\S]*?-->/g, '') };
    const attr = el.getAttribute('data-mathml');
    if (attr) return { data: attr };
    if (math) return { inner: el.innerHTML };
    const kids = Array.from(el.children).filter((c) => c.localName === 'math');
    return kids.length === 1 ? of(kids[0]) : null;
  };
  const r = of(this);
  if (!r) return { img: this.nodeType === 1 && this.localName === 'img' };
  const l = this.closest('[lang],[xml\\:lang]');
  r.lang = l ? (l.getAttribute('lang') || l.getAttribute('xml:lang') || '') : '';
  return r;
}`

// mathLangAttr is mathPres's RE_MATH_LANG: a <math> tag's xml:lang.
var mathLangAttr = regexp.MustCompile(`<math.*? xml:lang=["']([^"']+)["'].*?>`)

// mathTagEnd is mathPres's RE_MATH_APPEND: where a <math> tag ends.
var mathTagEnd = regexp.MustCompile(`(<math[^>]*)>`)

// mathMLOf is the MathML of math node n of buf, as NVDA gets it, and false
// when it has none. The element's language (NVDA's object's, from
// Chromium's) goes on the <math>: as xml:lang on one NVDA builds, or into a
// data-mathml that has none (insertLanguageIntoMath).
func mathMLOf(a *announcer, buf *vbuf, n int) (string, bool) {
	if n < 0 || n >= len(buf.nodes) {
		return "", false
	}
	lang := buf.nodes[n].lang
	return mathMLOfBackend(a, buf.nodes[n].ax.BackendNodeID, &lang)
}

// mathMLOfBackend is mathMLOf for the DOM node of backend id, without a
// buffer: lang is the language to use, nil for that of the nearest lang
// attribute above the node.
func mathMLOfBackend(a *announcer, id int, lang *string) (string, bool) {
	ml, ok, _ := mathMLAndImg(a, id, lang)
	return ml, ok
}

// mathMLAndImg is mathMLOfBackend, also telling whether the node is an
// <img> (read in the same call, which returns {img} when there is no
// MathML).
func mathMLAndImg(a *announcer, id int, lang *string) (ml string, ok, img bool) {
	if id == 0 {
		return "", false, false
	}
	var got *struct {
		Inner *string `json:"inner"`
		Data  *string `json:"data"`
		Lang  string  `json:"lang"`
		Img   bool    `json:"img"`
	}
	defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": reportGroup}) //nolint:errcheck // best-effort cleanup
	obj, err := resolveBackend(a.cdp, id, reportGroup)
	if err != nil || obj == "" {
		return "", false, false
	}
	if err := callOn(a, obj, mathMLOfJS, &got); err != nil || got == nil {
		return "", false, false
	}
	if got.Inner == nil && got.Data == nil {
		return "", false, got.Img
	}
	var lg string
	if lang != nil {
		lg = *lang
	} else if strings.TrimSpace(got.Lang) != "" {
		lg = normalizeLang(got.Lang)
	}
	ml, ok = mathMLWithLang(got.Inner, got.Data, lg)
	return ml, ok, got.Img
}

// mathMLWithLang is the MathML of an inner HTML or data-mathml, with lang on
// its <math> (insertLanguageIntoMath).
func mathMLWithLang(inner, data *string, lang string) (string, bool) {
	switch {
	case data != nil:
		ml := *data
		// The first <math> tag only (count=1).
		if loc := mathTagEnd.FindStringSubmatchIndex(ml); lang != "" && loc != nil && !mathLangAttr.MatchString(ml) {
			ml = ml[:loc[3]] + ` xml:lang="` + lang + `"` + ml[loc[3]:]
		}
		return ml, true
	case inner != nil:
		attrs := ""
		if lang != "" {
			attrs = ` xml:lang="` + lang + `"`
		}
		return "<math" + attrs + ">" + *inner + "</math>", true
	}
	return "", false
}

// mathSpeechFor gives buf, NVDA's buffer of a's page, MathCAT's speech for
// its math (see vbuf.math), each fetched and spoken the first time it is
// read, and again once NVDA's math settings are applied anew
// (applyMathSettings).
func mathSpeechFor(a *announcer, buf *vbuf) {
	cache := map[int][]string{}
	gen := mathGenOf(a)
	buf.mathSpeech = func(n int) []string {
		if g := mathGenOf(a); g != gen {
			cache, gen = map[int][]string{}, g
		}
		if said, ok := cache[n]; ok {
			return said
		}
		var said []string
		if ml, ok := mathMLOf(a, buf, n); ok {
			said = mathSpeech(a, ml)
		}
		cache[n] = said
		return said
	}
}

// math is MathCAT's speech for node n of b when it is math with MathML
// (nil otherwise, or in a buffer that doesn't speak it: VoiceOver's), not
// an <img>, a graphic field in NVDA's buffer.
func (b *vbuf) math(n int) []string {
	if b.mathSpeech == nil || b.voiceOver || !mathField(b, n) {
		return nil
	}
	return b.mathSpeech(n)
}

// mathFocus gives fe, focused (or the object NVDA speaks as such), MathCAT's
// speech when it is math with MathML, which NVDA's object speech ends with
// (getObjectSpeech); role="math" on an <img> with none is a graphic to NVDA
// (MathGraphic).
func mathFocus(a *announcer, fe *preset.FocusedElement) {
	if fe == nil || fe.MathSpeech != nil || a.cdp == nil || a.nvda == nil {
		return
	}
	id := nvdaNodeID(fe)
	if id == 0 || (derefString(fe.Role) != "math" && fe.ChromeRole != "MathMLMath") {
		return
	}
	ml, ok, img := mathMLAndImg(a, id, nil)
	if ok {
		fe.MathSpeech = withoutLangItems(mathSpeech(a, ml))
		return
	}
	// With no MathML, role="math" on an <img> is a graphic to NVDA
	// (ia2Web.Math._get_role, #16007).
	if derefString(fe.Role) == "math" && fe.ChromeRole != "MathMLMath" {
		fe.MathGraphic = img
	}
}

// withoutLangItems is items without their language changes, for speech
// that takes text alone (a focused object's): MathCAT's English is the
// synthesizer's language.
func withoutLangItems(items []string) []string {
	out := make([]string, 0, len(items))
	for _, t := range items {
		if !strings.HasPrefix(t, langMark) {
			out = append(out, t)
		}
	}
	return out
}

// mathGenOf is how many times a's NVDA has applied its math settings anew
// (applyMathSettings).
func mathGenOf(a *announcer) int {
	if a == nil || a.nvda == nil {
		return 0
	}
	return a.nvda.mathGen
}

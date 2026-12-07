package session

import (
	"regexp"
	"strings"
	"sync"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
	"github.com/agenticcliorchestra/aclio-go-browser/session/mathcat"
	"github.com/mxschmitt/playwright-go"
)

// Math, as NVDA speaks and navigates it through MathCAT, the Rust rule
// engine it bundles as its math speech, braille and interaction provider
// (mathPres.MathCAT, through libmathcat_py; run here from its WebAssembly
// build, see mathcat/README.md).
//
// Math is what NVDA gets as Role.MATH from Chromium (ROLE_SYSTEM_EQUATION,
// ax_platform_node_win.cc): a <math> element (Chromium's MathMLMath role,
// as the DevTools protocol names it) or an element with role="math". Its
// MathML (ia2Web.Math's mathMl) is always there for a <math>: "<math>", the
// element's inner HTML (Chromium's IA2 "math" attribute) without comments,
// "</math>" (Chromium gives no IA2 locale, so no xml:lang); for a
// role="math" element only from a data-mathml attribute or a single <math>
// child, else NVDA finds no MathML (LookupError).
//
// NVDA's Chrome buffer renders no children of math (gecko_ia2's
// renderChildren is false for ROLE_SYSTEM_EQUATION): it is a marker of its
// own, a block (Chromium's display "math" isn't inline), and its speech is
// MathCAT's for its MathML (speech's _extendSpeechSequence_addMathForTextInfo):
// "x", "squared plus 1" for x²+1, where Chromium's text is "x2+1". The
// role, "math", isn't said by line, by character or word or in say all
// (CARET and SAYALL), but is on a quick navigation key or a focus change in
// browse mode, as on focus, NVDA+Tab and object navigation, which speak the
// object (getObjectSpeech's Role.MATH case: its role, then its speech).
//
// MathCAT runs with NVDA's default math settings (MathCATUserPreferences'
// defaults, applied by applyUserPreferences): TTS SSML, ClearSpeak
// (getConfigForSpeechStyle's pick for English), Medium verbosity, Blindness,
// and the language "en" (math.speech.language's default, whatever NVDA's
// own language), its speech converted as convertSSMLTextForNVDA does for
// NVDA's synthesizer, OneCore (character mode, phonemes and pitch
// supported). VoiceOver doesn't use any of this: its reading of math is its
// own (see voiceover.go).

// isMathNode reports whether buf's node n is math: a <math> element or
// role="math".
func isMathNode(buf *vbuf, n int) bool {
	if n < 0 || n >= len(buf.nodes) {
		return false
	}
	return isMathAX(buf.nodes[n].ax)
}

// isMathAX reports whether accessibility node ax is math.
func isMathAX(ax cdpAXNode) bool {
	if ax.Ignored || ax.Role == nil {
		return false
	}
	return ax.Role.Type == "internalRole" && ax.Role.Value == "MathMLMath" || ax.Role.Type == "role" && ax.Role.Value == "math"
}

// mathMLJS is the MathML of an element NVDA sees as math, as NVDA gets it
// (ia2Web.Math._get_mathMl), "" for none: a native <math>'s inner HTML
// (Chromium's IA2 "math" attribute) without comments, in a <math>; else a
// data-mathml attribute as it is, or the MathML of exactly one native
// <math> child.
const mathMLJS = `function () {
  if (this.nodeType !== 1) return '';
  const native = (m) => '<math>' + m.innerHTML.replace(/<!--[\s\S]*?-->/g, '') + '</math>';
  if (this.localName === 'math') return native(this);
  const attr = this.getAttribute('data-mathml');
  if (attr) return attr;
  const maths = Array.from(this.children).filter((c) => c.localName === 'math');
  return maths.length === 1 ? native(maths[0]) : '';
}`

// mathMLOf is buf's node n's MathML, "" for none.
func mathMLOf(a *announcer, buf *vbuf, n int) (string, error) {
	var ml string
	err := callOnNode(a, buf, n, mathMLJS, &ml)
	return ml, err
}

// vbufMath is a math node of NVDA's buffer: its MathML ("" for none) and
// MathCAT's speech for it.
type vbufMath struct {
	mathml string
	speech mathSpeech
}

// nvdaMathOf is the math of nodes, by backendDOMNodeId, as NVDA's buffer
// has it, under NVDA's settings set (nil: its defaults): each math node's
// MathML, from the page (s), and its speech.
func nvdaMathOf(s playwright.CDPSession, set *preset.NVDASettings) func([]cdpAXNode) map[int]*vbufMath {
	return func(nodes []cdpAXNode) map[int]*vbufMath {
		out := map[int]*vbufMath{}
		for _, n := range nodes {
			if !isMathAX(n) || n.BackendNodeID == 0 {
				continue
			}
			m := &vbufMath{}
			out[n.BackendNodeID] = m
			if obj, err := resolveBackend(s, n.BackendNodeID, reportGroup); err == nil && obj != "" {
				var res struct {
					Result struct {
						Value string `json:"value"`
					} `json:"result"`
				}
				if cdpSend(s, "Runtime.callFunctionOn", map[string]any{"objectId": obj, "functionDeclaration": mathMLJS, "returnByValue": true}, &res) == nil {
					m.mathml = res.Result.Value
				}
			}
			if m.mathml != "" {
				m.speech = speakMathML(set, m.mathml)
			}
		}
		if len(out) > 0 {
			s.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": reportGroup}) //nolint:errcheck // best-effort cleanup
		}
		return out
	}
}

// bufMath is buf's node n as math of NVDA's buffer, nil when it isn't.
func bufMath(buf *vbuf, n int) *vbufMath {
	if buf.dom.math == nil || n < 0 || n >= len(buf.nodes) {
		return nil
	}
	return buf.dom.math[buf.nodes[n].ax.BackendNodeID]
}

// bufMathSpeech is what NVDA says for buf's node n's MathML after the
// node's field speech (in loc), nothing when it isn't math with MathML.
func bufMathSpeech(loc *nvdalocale.Locale, buf *vbuf, n int) []string {
	if m := bufMath(buf, n); m != nil && m.mathml != "" {
		return m.speech.items(loc, true)
	}
	return nil
}

// mathSpeech is MathCAT's speech for some MathML, as NVDA's
// getSpeechForMathMl gives it: the messages it says along the way
// (ui.message, by their catalogue ids in the "math" context) and the
// speech's text.
type mathSpeech struct {
	messages []string
	text     []string
}

// items is s as speech items, in loc: its messages, then its text in
// MathCAT's language, "en", where NVDA's own is its synthesizer's, en_US
// (convertSSMLTextForNVDA's LangChangeCommand, as language marks when
// marks is set: see language.go).
func (s mathSpeech) items(loc *nvdalocale.Locale, marks bool) []string {
	out := make([]string, 0, len(s.messages)+len(s.text)+2)
	for _, m := range s.messages {
		out = append(out, nvdalocale.T(loc, "math", m))
	}
	if len(s.text) == 0 {
		return out
	}
	if marks {
		out = append(out, langItem(mathLanguage))
	}
	out = append(out, s.text...)
	if marks {
		out = append(out, langItem(""))
	}
	return out
}

// mathLanguage is MathCAT's language under NVDA's defaults
// (math.speech.language, "en"; getLanguageToUse).
const mathLanguage = "en"

// mathPrefs are NVDA's default math preferences, as applyUserPreferences
// sets them (MathCATUserPreferences.defaults, from config's [math] spec, in
// its order), and the braille code setEffectiveBrailleCode picks for
// English.
var mathPrefs = [][2]string{
	{"Impairment", "Blindness"}, {"Language", mathLanguage}, {"Verbosity", "Medium"}, {"MathRate", "100"},
	{"PauseFactor", "100"}, {"SpeechSound", "None"}, {"SpeechStyle", "ClearSpeak"}, {"SubjectArea", "General"},
	{"Chemistry", "SpellOut"},
	{"NavMode", "Enhanced"}, {"ResetNavMode", "false"}, {"Overview", "false"}, {"ResetOverview", "true"},
	{"NavVerbosity", "Medium"}, {"AutoZoomOut", "true"}, {"CopyAs", "MathML"},
	{"BrailleNavHighlight", "EndPoints"}, {"BrailleCode", "UEB"},
}

// newMathEngine starts a MathCAT as NVDA's MathCAT provider does: its rules,
// TTS SSML, then NVDA's preferences (each one MathCAT refuses left out, as
// NVDA logs and goes on).
func newMathEngine() (*mathcat.Engine, error) {
	e, err := mathcat.New()
	if err != nil {
		return nil, err
	}
	if err := e.SetPreference("TTS", "SSML"); err != nil {
		e.Close()
		return nil, err
	}
	for _, p := range mathPrefs {
		_ = e.SetPreference(p[0], p[1])
	}
	return e, nil
}

// The MathCAT NVDA's speech uses (its speech provider's), started on first
// use, and its speech by MathML and capital letter settings.
var mathSpeaker struct {
	once  sync.Once
	mu    sync.Mutex
	e     *mathcat.Engine
	err   error
	cache map[mathSpeechKey]mathSpeech
}

type mathSpeechKey struct {
	mathml        string
	beep, useWord bool
}

// mathCapPitch is NVDA's capPitchChange for OneCore (its default, 30),
// which MathCAT gets as CapitalLetters_Pitch, OneCore taking pitch changes.
const mathCapPitch = "30"

// speakMathML is NVDA's speech for mathml under its settings set (nil:
// its defaults), MathCAT's getSpeechForMathMl: the language set, then the
// MathML (invalid MathML says "Invalid math formatting found" and speaks
// an empty <math>), the capital letter preferences from the synthesizer's
// settings, then the spoken text, converted for the synthesizer (an error
// says "Error in speaking math." and nothing else). SpeechSound is "None",
// so no beeps go around it.
func speakMathML(set *preset.NVDASettings, mathml string) mathSpeech {
	s := preset.NVDADefaults()
	if set != nil {
		s = *set
	}
	key := mathSpeechKey{mathml: mathml, beep: s.BeepForCapitals, useWord: s.SayCapForCapitals}
	ms := &mathSpeaker
	ms.once.Do(func() { ms.e, ms.err = newMathEngine() })
	if ms.err != nil {
		return mathSpeech{messages: []string{"Error in speaking math."}}
	}
	ms.mu.Lock()
	defer ms.mu.Unlock()
	if sp, ok := ms.cache[key]; ok {
		return sp
	}
	var sp mathSpeech
	e := ms.e
	_ = e.SetPreference("Language", mathLanguage)
	if _, err := e.SetMathML(mathml); err != nil {
		sp.messages = append(sp.messages, "Invalid math formatting found")
		_, _ = e.SetMathML("<math></math>")
	}
	_ = e.SetPreference("CapitalLetters_Beep", boolPref(key.beep))
	_ = e.SetPreference("CapitalLetters_UseWord", boolPref(key.useWord))
	_ = e.SetPreference("CapitalLetters_Pitch", mathCapPitch)
	if ssml, err := e.SpokenText(); err != nil {
		sp.messages = append(sp.messages, "Error in speaking math.")
	} else {
		sp.text = mathSSMLText(ssml)
	}
	if ms.cache == nil {
		ms.cache = map[mathSpeechKey]mathSpeech{}
	}
	ms.cache[key] = sp
	return sp
}

func boolPref(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

// reMathSpeech is convertSSMLTextForNVDA's RE_MATHML_SPEECH: the pieces of
// MathCAT's SSML.
var reMathSpeech = regexp.MustCompile(`<break time='(?P<break>\d+)ms'/> ?` +
	`|<say-as interpret-as='characters'>(?P<char>[^<]+)</say-as> ?` +
	`|<phoneme alphabet='ipa' ph='(?P<ipa>[^']+)'>(?P<phonemeText>[^ <]+)</phoneme> ?` +
	`|<prosody(?: pitch='(?P<pitch>\d+)%')?(?: volume='(?P<volume>\d+)%')?(?: rate='(?P<rate>\d+)%')?> ?` +
	`|(?P<prosodyReset></prosody>) ?` +
	`|<audio src='(?P<beep>beep.mp4)'>.*?</audio> ?` +
	`|<[^>]+> ?` +
	`|(?P<content>[^<]+)`)

// mathSSMLText is MathCAT's SSML as the text NVDA speaks, its speech items
// (convertSSMLTextForNVDA for OneCore): each run of text an item, a
// character read in character mode (OneCore takes CharacterModeCommand) its
// own, a phoneme its text, a beep (MathCAT's for a capital letter, NVDA's
// BeepCommand(2000, 50), its capital beep) "(sound: capital beep)"; breaks
// and prosody (pitch, volume, rate) aren't text. As Python's lastgroup, a
// match is the last of its named groups that took part.
func mathSSMLText(ssml string) []string {
	var out []string
	add := func(s string) {
		if s = strings.Join(strings.Fields(s), " "); s != "" {
			out = append(out, s)
		}
	}
	names := reMathSpeech.SubexpNames()
	for _, m := range reMathSpeech.FindAllStringSubmatchIndex(ssml, -1) {
		last := ""
		for g := len(names) - 1; g > 0; g-- {
			if names[g] != "" && m[2*g] >= 0 {
				last = names[g]
				break
			}
		}
		group := func(name string) string {
			g := reMathSpeech.SubexpIndex(name)
			return ssml[m[2*g]:m[2*g+1]]
		}
		switch last {
		case "char":
			add(group("char"))
		case "beep":
			out = append(out, "(sound: capital beep)")
		case "phonemeText":
			add(group("phonemeText"))
		case "content":
			add(ssml[m[0]:m[1]])
		}
	}
	return out
}

// focusMathSpeech gives fe, focused (or reported) math, NVDA's speech for
// its MathML (preset.FocusedElement's MathSpeech), as getObjectSpeech adds
// it; the messages MathCAT's provider says on the way are said first. It
// does nothing for anything else.
func focusMathSpeech(a *announcer, fe *preset.FocusedElement) {
	if fe == nil || fe.MathSpeech != nil || fe.NodeID == 0 || a.cdp == nil || a.nvda == nil {
		return
	}
	if fe.ChromeRole != "MathMLMath" && (fe.Role == nil || *fe.Role != "math") {
		return
	}
	defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": reportGroup}) //nolint:errcheck // best-effort cleanup
	obj, err := resolveBackend(a.cdp, fe.NodeID, reportGroup)
	if err != nil || obj == "" {
		return
	}
	var ml string
	if callOn(a, obj, mathMLJS, &ml) != nil || ml == "" {
		return
	}
	sp := speakMathML(settingsOf(a), ml)
	if len(sp.messages) > 0 {
		sayNVDA(a, mathSpeech{messages: sp.messages}.items(localeOf(a), false)...)
	}
	fe.MathSpeech = append([]string{}, sp.text...)
}

// mathAt is the math NVDA+Alt+M takes, or -1, and its MathML: the math
// around the review cursor's position, else the navigator object when it
// is math, each only if it has MathML.
func mathAt(a *announcer, st *nvdaState, buf *vbuf) (int, string, error) {
	if st.reviewStale {
		// Focus moved since: the review cursor goes to it (followFocus).
		st.reviewStale = false
		reviewAt(a, st, buf, navNode(a, st, buf))
	}
	for n := reviewNodeAt(a, st, buf); n >= 0; n = buf.nodes[n].parent {
		if !isMathNode(buf, n) {
			continue
		}
		if ml, err := mathMLOf(a, buf, n); err != nil || ml != "" {
			return n, ml, err
		}
	}
	if n := navNode(a, st, buf); isMathNode(buf, n) {
		if ml, err := mathMLOf(a, buf, n); err != nil || ml != "" {
			return n, ml, err
		}
	}
	return -1, "", nil
}

// mathInteraction is MathCAT's interaction with some math (MathCATInteraction,
// NVDA's focus while it lasts): its own MathCAT, navigating the math, and
// the address of the page it is on.
type mathInteraction struct {
	engine *mathcat.Engine
	url    string
}

// mathInteractionResult is the result of starting NVDA's math interaction.
const mathInteractionResult = "NVDA started its math interaction (MathCAT's navigation) with the math and read its first part: keys go to it until Escape leaves it (arrows move through the math, Shift+arrows read, Control+Shift+arrows describe, Enter says where it is, Space reads the current part, Home / End move to the start / end; see NVDA's math navigation commands). The key didn't reach the page."

// interactWithMath is NVDA+Alt+M (globalCommands' script_interactWithMath).
// With no math, NVDA says "Not math". With math, MathCAT's interaction
// starts (interactWithMathMl): its MathCAT takes the MathML (invalid
// MathML: "Invalid MathML found.", and nothing else), then the interaction
// object takes focus, said as an object of role math, without a name
// ("math"), and its first navigation, MathCAT's ZoomIn, is spoken
// (MathCATInteraction.reportFocus; an error: "Error in starting navigation
// of math.").
func interactWithMath(a *announcer, st *nvdaState) (string, error) {
	defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": reportGroup}) //nolint:errcheck // best-effort cleanup
	buf, err := vbufFor(a)
	if err != nil {
		return "", err
	}
	n, ml, err := mathAt(a, st, buf)
	if err != nil {
		return "", err
	}
	if n < 0 {
		sayNVDA(a, tr(a, "Not math"))
		return "NVDA found no math at its review cursor or navigator object, and said so; the key didn't reach the page.", nil
	}
	return startMathInteraction(a, st, ml)
}

// startMathInteraction starts MathCAT's interaction with mathml
// (mathPres.interactWithMathMl), as NVDA+Alt+M and activating math in
// browse mode do, and returns what to report back.
func startMathInteraction(a *announcer, st *nvdaState, ml string) (string, error) {
	e, err := newMathEngine()
	if err != nil {
		return "", err
	}
	if _, err := e.SetMathML(ml); err != nil {
		e.Close()
		sayNVDA(a, nvdalocale.T(localeOf(a), "math", "Invalid MathML found."))
		return "NVDA found math whose MathML MathCAT couldn't read, and said so: no math interaction started. The key didn't reach the page.", nil
	}
	closeMathInteraction(st)
	st.math = &mathInteraction{engine: e, url: a.page.URL()}
	role := "math"
	sayNVDA(a, preset.AnnounceNVDA(localeOf(a), settingsOf(a), &preset.FocusedElement{Role: &role}, nil)...)
	mathNavigate(a, st, "ZoomIn", "Error in starting navigation of math.")
	return mathInteractionResult, nil
}

// closeMathInteraction ends st's math interaction, if any, silently.
func closeMathInteraction(st *nvdaState) {
	if st != nil && st.math != nil {
		st.math.engine.Close()
		st.math = nil
	}
}

// mathNavigate runs MathCAT's navigation command cmd and speaks what it
// returns, converted for the synthesizer (MathCATInteraction's
// _doNavigateCommand); on an error, NVDA says failed (in the "math"
// context).
func mathNavigate(a *announcer, st *nvdaState, cmd, failed string) {
	ssml, err := st.math.engine.NavigateCommand(cmd)
	if err != nil {
		sayNVDA(a, nvdalocale.T(localeOf(a), "math", failed))
		return
	}
	sayNVDA(a, mathSpeech{text: mathSSMLText(ssml)}.items(localeOf(a), true)...)
}

// mathNavCommand is one of MathCAT's navigation commands as NVDA binds it
// (navCommands.NavCommand): its gestures, MathCAT's command and its input
// help description (in the "math" context), and whether it speaks in
// on-demand speech mode.
type mathNavCommand struct {
	gestures []string
	command  string
	doc      string
	onDemand bool
}

// mathNavCommands are NVDA's MathCAT navigation commands
// (navCommands._buildNavCommands), with the placemarker digits.
var mathNavCommands = func() []mathNavCommand {
	cmds := []mathNavCommand{
		{[]string{"ArrowLeft"}, "MovePrevious", "Move to previous item in math", false},
		{[]string{"ArrowRight"}, "MoveNext", "Move to next item in math", false},
		{[]string{"ArrowUp"}, "ZoomOut", "Zoom out in math", false},
		{[]string{"ArrowDown"}, "ZoomIn", "Zoom in in math", false},
		{[]string{"Control+ArrowLeft", "Control+Alt+ArrowLeft"}, "MoveCellPrevious", "Move to previous table cell or digit in math", false},
		{[]string{"Control+ArrowRight", "Control+Alt+ArrowRight"}, "MoveCellNext", "Move to next table cell or digit in math", false},
		{[]string{"Control+ArrowUp", "Control+Alt+ArrowUp"}, "MoveCellUp", "Move to cell or digit above in math", false},
		{[]string{"Control+ArrowDown", "Control+Alt+ArrowDown"}, "MoveCellDown", "Move to cell or digit below in math", false},
		{[]string{"Shift+ArrowLeft"}, "ReadPrevious", "Read previous item in math", true},
		{[]string{"Shift+ArrowRight"}, "ReadNext", "Read next item in math", true},
		{[]string{"Shift+ArrowUp"}, "ToggleZoomLockUp", "Change math navigation mode to larger", false},
		{[]string{"Shift+ArrowDown"}, "ToggleZoomLockDown", "Change math navigation mode to smaller", false},
		{[]string{"Control+Shift+ArrowLeft"}, "DescribePrevious", "Describe previous item in math", true},
		{[]string{"Control+Shift+ArrowRight"}, "DescribeNext", "Describe next item in math", true},
		{[]string{"Control+Shift+ArrowUp"}, "ZoomOutAll", "Zoom out all the way in math", false},
		{[]string{"Control+Shift+ArrowDown"}, "ZoomInAll", "Zoom in all the way in math", false},
		{[]string{"Enter"}, "WhereAmI", "Report current position in math", true},
		{[]string{"Control+Enter"}, "WhereAmIAll", "Report global position in math", true},
		{[]string{"Space"}, "ReadCurrent", "Read current item in math", true},
		{[]string{"Control+Space"}, "ReadCellCurrent", "Read current table cell in math", true},
		{[]string{"Shift+Space"}, "ToggleSpeakMode", "Toggle math speech mode between read and describe", false},
		{[]string{"Control+Shift+Space"}, "DescribeCurrent", "Describe current item in math", true},
		{[]string{"Home"}, "MoveStart", "Move to start of math expression", false},
		{[]string{"Control+Home"}, "MoveLineStart", "Move to start of line in math", false},
		{[]string{"Shift+Home"}, "MoveColumnStart", "Move to start of column in math", false},
		{[]string{"End"}, "MoveEnd", "Move to end of math expression", false},
		{[]string{"Control+End"}, "MoveLineEnd", "Move to end of line in math", false},
		{[]string{"Shift+End"}, "MoveColumnEnd", "Move to end of column in math", false},
		{[]string{"Backspace"}, "MoveLastLocation", "Move back to last position in math", false},
	}
	for n := range 10 {
		d := string(rune('0' + n))
		cmds = append(cmds,
			mathNavCommand{[]string{d}, "MoveTo" + d, "Jump to placemarker {n} in math", false},
			mathNavCommand{[]string{"Control+" + d}, "SetPlacemarker" + d, "Set placemarker {n} in math", false},
			mathNavCommand{[]string{"Shift+" + d}, "Read" + d, "Read placemarker {n} in math", true},
			mathNavCommand{[]string{"Control+Shift+" + d}, "Describe" + d, "Describe placemarker {n} in math", true},
		)
	}
	return cmds
}()

// mathNavCommandOf is the navigation command bound to k, false for none.
func mathNavCommandOf(k key) (mathNavCommand, bool) {
	id := gestureID(k)
	for _, c := range mathNavCommands {
		for _, g := range c.gestures {
			if gestureID(parseKey(g)) == id {
				return c, true
			}
		}
	}
	return mathNavCommand{}, false
}

// mathCommandDoc is the input help description of k during math
// interaction (its navigation commands', or "Exit math interaction" for
// Escape), in loc; "" for a key it doesn't bind.
func mathCommandDoc(loc *nvdalocale.Locale, k key) string {
	if k.plain() && k.base == "Escape" {
		return nvdalocale.T(loc, "", "Exit math interaction")
	}
	c, ok := mathNavCommandOf(k)
	if !ok {
		return ""
	}
	doc := nvdalocale.T(loc, "math", c.doc)
	if strings.Contains(c.doc, "{n}") {
		// The placemarker's number: 0 is the tenth.
		n := strings.TrimPrefix(c.command, strings.TrimRight(c.command, "0123456789"))
		if n == "0" {
			n = "10"
		}
		doc = strings.ReplaceAll(doc, "{n}", n)
	}
	return doc
}

// mathKey handles key k while NVDA interacts with math (NVDA's focus is the
// interaction object, whose gestures come first): MathCAT's navigation
// commands move and speak, Escape leaves (script_exit: focus goes back to
// the object NVDA had before, silent in browse mode, where NVDA ignores a
// focus event from outside the document on its last focus; in focus mode
// that object's focus is spoken again). Other keys aren't simulated there.
func mathKey(a *announcer, st *nvdaState, k key) string {
	if k.plain() && k.base == "Escape" {
		closeMathInteraction(st)
		mode := modeOf(st)
		if mode == action.NVDAModeReview {
			mode = st.before
		}
		if mode == action.NVDAModeFocus && a.last != nil {
			sayNVDA(a, preset.AnnounceNVDA(localeOf(a), settingsOf(a), a.last, nil)...)
		}
		return "NVDA left its math interaction, back where it was; the key didn't reach the page."
	}
	c, ok := mathNavCommandOf(k)
	if !ok {
		return "NVDA's math interaction has the keys: that key isn't one of its commands (or isn't simulated there), and it didn't reach the page. Escape leaves the math."
	}
	nav := func() { mathNavigate(a, st, c.command, "Error in navigating math") }
	if c.onDemand {
		onDemand(st, nav)
	} else {
		nav()
	}
	return "NVDA's math interaction ran MathCAT's " + c.command + " command and said what it returned; the key didn't reach the page."
}

// activateMath is Enter or Space in browse mode on math
// (browseMode._activatePosition's Role.MATH case): instead of being
// clicked, math with MathML starts NVDA's math interaction, and math
// without does nothing. It reports false, doing nothing, when the reading
// cursor isn't on math.
func activateMath(a *announcer, st *nvdaState, buf *vbuf) (string, bool, error) {
	s, ok := segAt(buf, st.line, st.offset)
	if !ok || bufMath(buf, s.node) == nil {
		return "", false, nil
	}
	defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": reportGroup}) //nolint:errcheck // best-effort cleanup
	ml, err := mathMLOf(a, buf, s.node)
	if err != nil {
		return "", true, err
	}
	if ml == "" {
		return "NVDA activated math that has no MathML: nothing happened (NVDA doesn't click math), and the key didn't reach the page.", true, nil
	}
	msg, err := startMathInteraction(a, st, ml)
	return msg, true, err
}

// mathGlobal reports whether k is one of NVDA's global commands the
// simulation runs while its math interaction has the keys: those that work
// in its message windows (windowGlobal) and input help (NVDA+1).
func mathGlobal(k key) bool {
	return windowGlobal(k) || gestureID(k) == gestureID(parseKey("NVDA+1"))
}

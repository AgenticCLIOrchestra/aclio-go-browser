package session

import (
	"encoding/json"
	"regexp"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
	"github.com/mxschmitt/playwright-go"
)

// NVDA's math, as MathCAT (mathcat.go) presents it.
//
// Math is what NVDA gets as Role.MATH from Chromium (ROLE_SYSTEM_EQUATION,
// ax_platform_node_win.cc): a <math> element (Chromium's MathMLMath role,
// as the DevTools protocol names it) or an element with role="math". NVDA's
// buffer (gecko_ia2) doesn't render its contents: it is a marker holding a
// space, and wherever NVDA speaks it (by line, by character or word, in
// say all, on quick navigation, on focus: speech.getObjectSpeech's and
// _extendSpeechSequence_addMathForTextInfo's Role.MATH branches) MathCAT
// speaks its MathML (getSpeechForMathMl). The role word "math" is said on
// quick navigation and focus, not by line or in say all
// (getPropertiesSpeech).
//
// Its MathML is ia2Web.Math's mathMl: for a <math>, Chromium's IA2 "math"
// attribute (kMathContent, the element's inner HTML;
// browser_accessibility_com_win.cc), its comments stripped, in a <math>
// tag carrying the element's language; for a role="math" element, its
// data-mathml attribute (given the element's language when it has none),
// else that of its one <math> child. With none NVDA finds no MathML
// (LookupError): it says nothing for the math, and NVDA+Alt+M says "Not
// math".
//
// Interaction: NVDA+Alt+M (globalCommands' script_interactWithMath, in
// every mode) takes the MathML at the review position
// (mathPres.getMathMlFromTextInfo: a math control field around the review
// cursor's character), else the navigator object's when its role is math;
// Enter or Space on math in browse mode (browseMode._activatePosition)
// takes the math at the cursor, never clicking it. Either starts MathCAT's
// interaction (MathCATInteraction): focus moves to a math object of NVDA's
// ("math"), MathCAT zooms in (DoNavigateCommand("ZoomIn"), spoken), and
// the keys of NAV_COMMANDS go to MathCAT's navigation, which says where it
// moved to; Control+C copies the math there, Escape (script_exit) gives
// focus back to where it was. See mathNavKey.

// isMathNode reports whether buf's node n is math: a <math> element or
// role="math".
func isMathNode(buf *vbuf, n int) bool {
	if n < 0 || n >= len(buf.nodes) {
		return false
	}
	ax := buf.nodes[n].ax
	if ax.Ignored || ax.Role == nil {
		return false
	}
	return ax.Role.Type == "internalRole" && ax.Role.Value == "MathMLMath" || ax.Role.Type == "role" && ax.Role.Value == "math"
}

// mathSource is where a math element's MathML comes from: a <math>'s
// inner HTML (native), or a data-mathml attribute.
type mathSource struct {
	native bool
	inner  string // the <math>'s inner HTML, comments stripped
	data   string // the data-mathml attribute
}

// mathSourceJS is a math element's mathSource (ia2Web.Math._get_mathMl),
// null when NVDA finds no MathML.
const mathSourceJS = `function () {
  if (this.nodeType !== 1) return null;
  const inner = (el) => ({native: true, inner: el.innerHTML.replace(/<!--[\s\S]*?-->/g, '')});
  if (this.localName === 'math') return inner(this);
  const data = this.getAttribute('data-mathml');
  if (data) return {native: false, data};
  const kids = Array.from(this.children).filter((c) => c.localName === 'math');
  return kids.length === 1 ? inner(kids[0]) : null;
}`

// mathGroup is the object group of the math elements mathSourcesOf
// resolves.
const mathGroup = "aclio-math"

// mathSourcesOf is the MathML source of each math element among nodes that
// has one, by backendDOMNodeId.
func mathSourcesOf(s playwright.CDPSession, nodes []cdpAXNode) map[int]mathSource {
	out := map[int]mathSource{}
	defer s.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": mathGroup}) //nolint:errcheck // best-effort cleanup
	for _, n := range nodes {
		if n.Ignored || n.Role == nil || n.BackendNodeID == 0 {
			continue
		}
		if !(n.Role.Type == "internalRole" && n.Role.Value == "MathMLMath" || n.Role.Type == "role" && n.Role.Value == "math") {
			continue
		}
		if _, done := out[n.BackendNodeID]; done {
			continue
		}
		obj, err := resolveBackend(s, n.BackendNodeID, mathGroup)
		if err != nil || obj == "" {
			continue
		}
		var res struct {
			Result struct {
				Value json.RawMessage `json:"value"`
			} `json:"result"`
		}
		if cdpSend(s, "Runtime.callFunctionOn", map[string]any{"objectId": obj, "functionDeclaration": mathSourceJS, "returnByValue": true}, &res) != nil {
			continue
		}
		var src *struct {
			Native bool   `json:"native"`
			Inner  string `json:"inner"`
			Data   string `json:"data"`
		}
		if json.Unmarshal(res.Result.Value, &src) != nil || src == nil {
			continue
		}
		out[n.BackendNodeID] = mathSource{native: src.Native, inner: src.Inner, data: src.Data}
	}
	return out
}

// reMathLang and reMathTag are mathPres' RE_MATH_LANG and RE_MATH_APPEND.
var (
	reMathLang = regexp.MustCompile(`<math.*? xml:lang=["']([^"']+)["'].*?>`)
	reMathTag  = regexp.MustCompile(`(<math[^>]*)>`)
)

// mathMLOf is the MathML NVDA gets for buf's math node n, with whether
// there is any: the element's language (NVDA's IA2 language, "en_US") on
// its <math> tag.
func mathMLOf(buf *vbuf, n int) (string, bool) {
	if n < 0 || n >= len(buf.nodes) || buf.dom.mathml == nil {
		return "", false
	}
	src, ok := buf.dom.mathml[buf.nodes[n].ax.BackendNodeID]
	if !ok {
		return "", false
	}
	return mathMLFrom(src, buf.nodes[n].lang), true
}

// mathMLFrom is the MathML NVDA gets from src, for an element in language
// lang.
func mathMLFrom(src mathSource, lang string) string {
	if src.native {
		attr := ""
		if lang != "" {
			attr = ` xml:lang="` + lang + `"`
		}
		return "<math" + attr + ">" + src.inner + "</math>"
	}
	// insertLanguageIntoMath, when the MathML has no language of its own.
	if lang != "" && !reMathLang.MatchString(src.data) {
		done := false
		return reMathTag.ReplaceAllStringFunc(src.data, func(m string) string {
			if done {
				return m
			}
			done = true
			return reMathTag.ReplaceAllString(m, `$1 xml:lang="`+lang+`">`)
		})
	}
	return src.data
}

// focusMathSpeech is what NVDA says after a focused math element's role
// (speech.getObjectSpeech's Role.MATH branch): MathCAT's speech of its
// MathML, nil for anything else or math without MathML.
func focusMathSpeech(a *announcer, fe *preset.FocusedElement) []string {
	if fe == nil || fe.NodeID == 0 || a.cdp == nil || !(fe.Role != nil && *fe.Role == "math" || fe.Role == nil && fe.ChromeRole == "MathMLMath") {
		return nil
	}
	defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": mathGroup}) //nolint:errcheck // best-effort cleanup
	obj, err := resolveBackend(a.cdp, fe.NodeID, mathGroup)
	if err != nil || obj == "" {
		return nil
	}
	var src *struct {
		Native bool   `json:"native"`
		Inner  string `json:"inner"`
		Data   string `json:"data"`
	}
	if callOn(a, obj, mathSourceJS, &src) != nil || src == nil {
		return nil
	}
	var lang string
	_ = callOn(a, obj, `function () { const l = this.closest('[lang]'); return l ? l.getAttribute('lang') : ''; }`, &lang)
	mathml := mathMLFrom(mathSource{native: src.Native, inner: src.Inner, data: src.Data}, normalizeLang(lang))
	return mathSpeech(localeOf(a), settingsOf(a), mathml)
}

// mathFieldSpeech is MathCAT's speech for buf's node n, said after its
// field when NVDA's buffer has it as math, and for each math inside it
// when n is a field read as one piece (a heading, a link), whose text
// leaves the math out; nil for anything else and for math without MathML.
func mathFieldSpeech(loc *nvdalocale.Locale, buf *vbuf, n int) []string {
	if buf.dom.mathml == nil || n < 0 || n >= len(buf.nodes) || (!buf.nodes[n].math && buf.nodes[n].cat != preset.BrowseSingleLine) {
		return nil
	}

	var out []string
	var walk func(int)
	walk = func(i int) {
		if buf.nodes[i].math {
			if mathml, ok := mathMLOf(buf, i); ok {
				out = append(out, mathSpeech(loc, buf.settings, mathml)...)
			}
			return
		}
		for _, c := range buf.nodes[i].children {
			walk(c)
		}
	}
	walk(n)
	return out
}

// mathAt is the math NVDA+Alt+M takes, or -1: the math around the review
// cursor's position, else the navigator object when it is math, each only
// if it has MathML.
func mathAt(a *announcer, st *nvdaState, buf *vbuf) int {
	if st.reviewStale {
		// Focus moved since: the review cursor goes to it (followFocus).
		st.reviewStale = false
		reviewAt(a, st, buf, navNode(a, st, buf))
	}
	for n := reviewNodeAt(a, st, buf); n >= 0; n = buf.nodes[n].parent {
		if !isMathNode(buf, n) {
			continue
		}
		if _, ok := mathMLOf(buf, n); ok {
			return n
		}
	}
	if n := navNode(a, st, buf); isMathNode(buf, n) {
		if _, ok := mathMLOf(buf, n); ok {
			return n
		}
	}
	return -1
}

// interactWithMath is NVDA+Alt+M.
func interactWithMath(a *announcer, st *nvdaState) (string, error) {
	buf, err := vbufFor(a)
	if err != nil {
		return "", err
	}
	n := mathAt(a, st, buf)
	if n < 0 {
		sayNVDA(a, tr(a, "Not math"))
		return "NVDA found no math at its review cursor or navigator object, and said so; the key didn't reach the page.", nil
	}
	mathml, _ := mathMLOf(buf, n)
	return startMathNav(a, buf, mathml), nil
}

// activateMath is Enter or Space in browse mode with the cursor on math n
// (browseMode._activatePosition): MathCAT's interaction with its MathML;
// math without MathML does nothing. Neither clicks it.
func activateMath(a *announcer, buf *vbuf, n int) string {
	mathml, ok := mathMLOf(buf, n)
	if !ok {
		return "NVDA found no MathML for the math at its cursor: nothing happened, and the key didn't reach the page."
	}
	return startMathNav(a, buf, mathml)
}

// mathNav is MathCAT's interaction with math (MathCATInteraction), while
// it has NVDA's focus: its MathCAT, holding the math and the navigation
// position, and the MathML it started with.
type mathNav struct {
	e      *mathcat
	mathml string
}

// mathNavResult is what a key that started math interaction reports.
const mathNavResult = "NVDA started MathCAT's interaction with the math (MathCAT's navigation has the keys: arrows move, Space reads, Enter says where, Home and End go to the start and end, Control+C copies, Escape leaves); the key didn't reach the page."

// startMathNav is MathCATInteraction: MathCAT is given the math
// (SetMathML; invalid MathML says "Invalid MathML found." and goes no
// further), NVDA's math object takes focus, said as such ("math"), and
// MathCAT zooms in, which is spoken. The session's MathCAT is started the
// first time.
func startMathNav(a *announcer, buf *vbuf, mathml string) string {
	st := a.nvda
	loc := localeOf(a)
	if st.mathcat == nil || st.mathcat.mod == nil {
		e, err := newMathCAT()
		if err != nil {
			sayNVDA(a, nvdalocale.T(loc, "math", "Error in starting navigation of math."))
			return "NVDA couldn't start MathCAT (" + err.Error() + "): nothing happened, and the key didn't reach the page."
		}
		st.mathcat = e
	}
	e := st.mathcat
	e.mu.Lock()
	defer e.mu.Unlock()
	if _, err := e.call(mcSetMathML, mathml, ""); err != nil {
		sayNVDA(a, nvdalocale.T(loc, "math", "Invalid MathML found."))
		_, _ = e.call(mcSetMathML, "<math></math>", "")
		return "MathCAT found the MathML invalid: NVDA said so and didn't start its interaction; the key didn't reach the page."
	}
	_ = e.setCaps(capsOf(buf.settings))
	st.math = &mathNav{e: e, mathml: mathml}
	sayNVDA(a, tr(a, "math"))
	text, err := e.call(mcDoNavigateCommand, "ZoomIn", "")
	if err != nil {
		sayNVDA(a, nvdalocale.T(loc, "math", "Error in starting navigation of math."))
	} else {
		sayNVDA(a, ssmlForNVDA(text)...)
	}
	return mathNavResult
}

// mathNavCommands are MathCAT's navigation commands NVDA binds
// (navCommands.NAV_COMMANDS), by gesture.
var mathNavCommands = func() map[string]string {
	m := map[string]string{
		"leftArrow": "MovePrevious", "rightArrow": "MoveNext", "upArrow": "ZoomOut", "downArrow": "ZoomIn",
		"control+leftArrow": "MoveCellPrevious", "control+alt+leftArrow": "MoveCellPrevious",
		"control+rightArrow": "MoveCellNext", "control+alt+rightArrow": "MoveCellNext",
		"control+upArrow": "MoveCellUp", "control+alt+upArrow": "MoveCellUp",
		"control+downArrow": "MoveCellDown", "control+alt+downArrow": "MoveCellDown",
		"shift+leftArrow": "ReadPrevious", "shift+rightArrow": "ReadNext",
		"shift+upArrow": "ToggleZoomLockUp", "shift+downArrow": "ToggleZoomLockDown",
		"control+shift+leftArrow": "DescribePrevious", "control+shift+rightArrow": "DescribeNext",
		"control+shift+upArrow": "ZoomOutAll", "control+shift+downArrow": "ZoomInAll",
		"enter": "WhereAmI", "control+enter": "WhereAmIAll",
		"space": "ReadCurrent", "control+space": "ReadCellCurrent",
		"shift+space": "ToggleSpeakMode", "control+shift+space": "DescribeCurrent",
		"home": "MoveStart", "control+home": "MoveLineStart", "shift+home": "MoveColumnStart",
		"end": "MoveEnd", "control+end": "MoveLineEnd", "shift+end": "MoveColumnEnd",
		"backspace": "MoveLastLocation",
	}
	for _, d := range "0123456789" {
		n := string(d)
		m[n] = "MoveTo" + n
		m["control+"+n] = "SetPlacemarker" + n
		m["shift+"+n] = "Read" + n
		m["control+shift+"+n] = "Describe" + n
	}
	out := map[string]string{}
	for g, cmd := range m {
		out[gestureID(parseKey(g))] = cmd
	}
	return out
}()

// mathNavKey handles k while MathCAT's interaction has NVDA's focus, and
// reports whether it did (false: the key isn't the interaction's, and goes
// on as any key would with focus on NVDA's math object). A navigation
// command goes to MathCAT (DoNavigateCommand), its speech said; Control+C
// copies the math at the navigation position; Escape leaves.
func mathNavKey(a *announcer, k key) (bool, string) {
	st := a.nvda
	m := st.math
	loc := localeOf(a)
	id := gestureID(k)
	if id == gestureID(parseKey("Escape")) {
		endMathNav(a, true)
		return true, "NVDA left MathCAT's interaction, its focus back where it was; the key didn't reach the page."
	}
	if id == gestureID(parseKey("Control+c")) {
		return true, copyMath(a, m)
	}
	cmd, ok := mathNavCommands[id]
	if !ok {
		return false, ""
	}
	m.e.mu.Lock()
	text, err := m.e.call(mcDoNavigateCommand, cmd, "")
	m.e.mu.Unlock()
	if err != nil {
		sayNVDA(a, nvdalocale.T(loc, "math", "Error in navigating math"))
		return true, "MathCAT couldn't carry out " + cmd + ", and NVDA said so; the key didn't reach the page."
	}
	sayNVDA(a, ssmlForNVDA(text)...)
	return true, "MathCAT's navigation carried out " + cmd + " and NVDA spoke where it is; the key didn't reach the page."
}

// reMathDataAttr is MathCATInteraction's _hasDataAttr, reMathXMLNS its
// _mathTagHasNameSpace.
var (
	reMathDataAttr = regexp.MustCompile(` data-[^=]+=(?:'[^']*'|"[^"]*")`)
	reMathXMLNS    = regexp.MustCompile(`^<math .*?xmlns.+?>`)
)

// copyMath is Control+C in the interaction (script_rawdataToClip, with
// CopyAs MathML): the MathML at the navigation position (the whole math as
// it came at the top), its data- attributes stripped, MathML's namespace
// added, put on the clipboard; NVDA says "copy as mathml".
func copyMath(a *announcer, m *mathNav) string {
	m.e.mu.Lock()
	mathml, err := m.e.call(mcGetNavigationMathML, "", "")
	m.e.mu.Unlock()
	if err != nil {
		sayNVDA(a, "unable to copy math")
		return "MathCAT couldn't give the MathML to copy, and NVDA said so; the key didn't reach the page."
	}
	if !strings.HasPrefix(strings.TrimLeft(mathml, " \t\r\n"), "<math") {
		mathml = "<math>\n" + mathml + "</math>"
	} else {
		mathml = m.mathml
	}
	mathml = reMathDataAttr.ReplaceAllString(mathml, "")
	if !reMathXMLNS.MatchString(mathml) {
		mathml = strings.Replace(mathml, "math", "math xmlns='http://www.w3.org/1998/Math/MathML'", 1)
	}
	if !writeClipboard(a, mathml) {
		return "NVDA couldn't put the MathML on the clipboard; the key didn't reach the page."
	}
	sayNVDA(a, nvdalocale.T(localeOf(a), "math", "copy as ")+"mathml")
	return "NVDA copied the math at MathCAT's navigation position to the clipboard, as MathML; the key didn't reach the page."
}

// endMathNav ends MathCAT's interaction. With escape (script_exit), focus
// goes back to the object it was on (eventHandler gainFocus on the
// interaction's parent): in browse mode the document says itself when it
// was the focus ("<title> document"; event_treeInterceptor_gainFocus,
// entering the document from NVDA's math object), then the line at the
// cursor is read; in focus mode the focused element (or the document) is
// spoken. Otherwise (focus moved, another page, another mode) it just ends.
func endMathNav(a *announcer, escape bool) {
	st := a.nvda
	if st == nil || st.math == nil {
		return
	}
	st.math = nil
	if !escape || a.cdp == nil {
		return
	}
	loc := localeOf(a)
	if modeOf(st) == action.NVDAModeFocus && a.last != nil {
		sayNVDA(a, preset.AnnounceNVDA(loc, settingsOf(a), a.last, nil)...)
		return
	}
	buf, err := vbufFor(a)
	if err != nil {
		return
	}
	if a.last == nil {
		var title string
		_ = evalValue(a, `document.title`, &title)
		sayNVDA(a, strings.TrimSpace(title), nvdalocale.T(loc, "", "document"))
	}
	if modeOf(st) != action.NVDAModeFocus && st.line >= 0 && st.line < len(buf.lines) {
		items, stack := speakSegs(loc, buf, buf.lines[st.line].segs, nodesOf(buf, st.stack), preset.BrowseCaret, &st.cell)
		sayNVDA(a, items...)
		st.stack = backendIDs(buf, stack)
	}
}

// mathNavTakes reports whether MathCAT's interaction keeps key k from the
// page (see mathNavKey).
func mathNavTakes(k key) bool {
	id := gestureID(k)
	_, ok := mathNavCommands[id]
	return ok || id == gestureID(parseKey("Escape")) || id == gestureID(parseKey("Control+c"))
}

// mathNavDocs are the input help of MathCAT's navigation commands
// (navCommands' descriptions, in context "math"); a placemarker command's
// takes its number (0 being placemarker 10).
var mathNavDocs = map[string]string{
	"MovePrevious": "Move to previous item in math", "MoveNext": "Move to next item in math",
	"ZoomOut": "Zoom out in math", "ZoomIn": "Zoom in in math",
	"MoveCellPrevious": "Move to previous table cell or digit in math", "MoveCellNext": "Move to next table cell or digit in math",
	"MoveCellUp": "Move to cell or digit above in math", "MoveCellDown": "Move to cell or digit below in math",
	"ReadPrevious": "Read previous item in math", "ReadNext": "Read next item in math",
	"ToggleZoomLockUp": "Change math navigation mode to larger", "ToggleZoomLockDown": "Change math navigation mode to smaller",
	"DescribePrevious": "Describe previous item in math", "DescribeNext": "Describe next item in math",
	"ZoomOutAll": "Zoom out all the way in math", "ZoomInAll": "Zoom in all the way in math",
	"WhereAmI": "Report current position in math", "WhereAmIAll": "Report global position in math",
	"ReadCurrent": "Read current item in math", "ReadCellCurrent": "Read current table cell in math",
	"ToggleSpeakMode": "Toggle math speech mode between read and describe", "DescribeCurrent": "Describe current item in math",
	"MoveStart": "Move to start of math expression", "MoveLineStart": "Move to start of line in math",
	"MoveColumnStart": "Move to start of column in math", "MoveEnd": "Move to end of math expression",
	"MoveLineEnd": "Move to end of line in math", "MoveColumnEnd": "Move to end of column in math",
	"MoveLastLocation": "Move back to last position in math",
	"MoveTo":           "Jump to placemarker {n} in math", "SetPlacemarker": "Set placemarker {n} in math",
	"Read": "Read placemarker {n} in math", "Describe": "Describe placemarker {n} in math",
}

// mathNavDoc is input help's description of k while MathCAT's interaction
// has the focus, in loc: its navigation command's, Control+C's ("Copy
// navigation focus to clipboard") or Escape's ("Exit math interaction");
// "" for any other key.
func mathNavDoc(loc *nvdalocale.Locale, k key) string {
	id := gestureID(k)
	switch id {
	case gestureID(parseKey("Escape")):
		return nvdalocale.T(loc, "", "Exit math interaction")
	case gestureID(parseKey("Control+c")):
		return nvdalocale.T(loc, "", "Copy navigation focus to clipboard")
	}
	cmd, ok := mathNavCommands[id]
	if !ok {
		return ""
	}
	if doc, ok := mathNavDocs[cmd]; ok {
		return nvdalocale.T(loc, "math", doc)
	}
	// A placemarker command: its name, then its digit.
	name, digit := cmd[:len(cmd)-1], cmd[len(cmd)-1:]
	if digit == "0" {
		digit = "10"
	}
	return strings.ReplaceAll(nvdalocale.T(loc, "math", mathNavDocs[name]), "{n}", digit)
}

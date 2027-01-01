package session

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA+Alt+M, NVDA's math interaction command (globalCommands'
// script_interactWithMath), in every mode: it takes the MathML at the
// review position (mathPres.getMathMlFromTextInfo: a math control field
// around the review cursor's character), else the navigator object's when
// its role is math. With neither, NVDA says "Not math". With math, it
// starts MathCAT's interaction (mathPres.interactWithMathMl, MathCAT's
// _startMathInteraction): MathCAT gets the MathML, and NVDA's focus moves
// to a math object of its own (MathCATInteraction), which says its role,
// "math", then MathCAT's speech for zooming in (reportFocus' ZoomIn).
//
// While it has focus its keys are MathCAT's navigation commands
// (navCommands.py: arrows, Home, End, Enter, Space, Backspace and digits,
// with their modifiers), each spoken as MathCAT says it; Control+C copies
// the math at the navigation position, as MathML by default (NVDA's Copy
// math as setting; script_rawdataToClip, "copy as mathml"; see copyMath);
// Escape leaves (script_exit, "Exit math interaction"), giving focus back
// to the object that had it, which the browse mode document announces as
// it does focus coming back to it from outside
// (event_treeInterceptor_gainFocus: "<title> document" when the document
// itself has focus, then the line at the cursor). With no browse mode
// document around the math object, other keys reach the page as in focus
// mode, NVDA's global commands working as anywhere; focus moving ends it.
//
// Math is what NVDA gets as Role.MATH from Chromium (ROLE_SYSTEM_EQUATION,
// ax_platform_node_win.cc): a <math> element (Chromium's MathMLMath role,
// as the DevTools protocol names it) or an element with role="math". Its
// MathML (ia2Web.Math's mathMl) is always there for a <math>; for a
// role="math" element only from a data-mathml attribute or a single <math>
// child, else NVDA finds no MathML (LookupError) and says "Not math".
//
// role="math" on an <img> (Chromium's IA2 tag attribute "img") is a
// graphic to NVDA (#16007: publishers setting role=math on images with alt
// text): always in its buffer (gecko_ia2), so the review cursor finds no
// math there; as an object (ia2Web.Math._get_role) when it has no MathML,
// else math still, which NVDA+Alt+M takes as the navigator object.

// isMathNode reports whether buf's node n is math as an object: a <math>
// element or role="math", on an <img> too (see imgMath).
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

// imgMath reports whether node n of buf is math on an <img> in NVDA's
// buffer, where it is a graphic (gecko_ia2: ROLE_SYSTEM_EQUATION with the
// tag img is ROLE_SYSTEM_GRAPHIC), with MathML or not. VoiceOver's buffer
// has none.
func imgMath(buf *vbuf, n int) bool {
	return !buf.voiceOver && isMathNode(buf, n) && tagOf(buf, n) == "img"
}

// mathField reports whether node n of buf is math in its buffer: math, but
// not an <img> in NVDA's (imgMath).
func mathField(buf *vbuf, n int) bool {
	return isMathNode(buf, n) && !imgMath(buf, n)
}

// collapsedMath reports whether node n of buf is math NVDA's buffer has as
// one field, its children not rendered: any math (with MathML or not) in
// NVDA's buffer but an <img>, a graphic there; none in VoiceOver's.
func collapsedMath(buf *vbuf, n int) bool {
	return !buf.voiceOver && mathField(buf, n)
}

// hasMathMLJS reports whether an element NVDA sees as math has MathML
// (ia2Web.Math._get_mathMl): a native <math> always; else a data-mathml
// attribute, or exactly one native <math> child.
const hasMathMLJS = `function () {
  if (this.nodeType !== 1) return false;
  if (this.localName === 'math') return true;
  if (this.getAttribute('data-mathml')) return true;
  return Array.from(this.children).filter((c) => c.localName === 'math').length === 1;
}`

// mathAt is the math NVDA+Alt+M takes, or -1: the math around the review
// cursor's position, else the navigator object when it is math, each only
// if it has MathML.
func mathAt(a *announcer, st *nvdaState, buf *vbuf) (int, error) {
	if st.reviewStale {
		// Focus moved since: the review cursor goes to it (followFocus).
		st.reviewStale = false
		reviewAt(a, st, buf, navNode(a, st, buf))
	}
	hasMathML := func(n int) (bool, error) {
		var ok bool
		err := callOnNode(a, buf, n, hasMathMLJS, &ok)
		return ok, err
	}
	for n := reviewNodeAt(a, st, buf); n >= 0; n = buf.nodes[n].parent {
		// A math field: an <img>'s is a graphic field in NVDA's buffer.
		if !mathField(buf, n) {
			continue
		}
		if ok, err := hasMathML(n); err != nil || ok {
			return n, err
		}
	}
	// The navigator object: an <img> is math as an object only with MathML
	// (ia2Web.Math._get_role), which hasMathML asks for anyway.
	if n := navNode(a, st, buf); isMathNode(buf, n) {
		if ok, err := hasMathML(n); err != nil || ok {
			return n, err
		}
	}
	return -1, nil
}

// interactWithMath is NVDA+Alt+M.
func interactWithMath(a *announcer, st *nvdaState) (string, error) {
	defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": reportGroup}) //nolint:errcheck // best-effort cleanup
	if st.math != nil {
		// NVDA's focus and navigator object are its math object, which has
		// no MathML of its own (NVDAObject's mathMl: NotImplementedError).
		messageNVDA(a, tr(a, "Not math"))
		return "NVDA found no math at its review cursor or navigator object (its own math object, which it is interacting with), and said so; the key didn't reach the page.", nil
	}
	buf, err := vbufFor(a)
	if err != nil {
		return "", err
	}
	n, err := mathAt(a, st, buf)
	if err != nil {
		return "", err
	}
	if n < 0 {
		messageNVDA(a, tr(a, "Not math"))
		return "NVDA found no math at its review cursor or navigator object, and said so; the key didn't reach the page.", nil
	}
	ml, ok := mathMLOf(a, buf, n)
	if !ok {
		messageNVDA(a, tr(a, "Not math"))
		return "NVDA found no math at its review cursor or navigator object, and said so; the key didn't reach the page.", nil
	}
	result, err := startMathInteraction(a, st, ml)
	if err != nil {
		return "", err
	}
	return result + " The key didn't reach the page.", nil
}

// startMathInteraction is mathPres.interactWithMathMl with the MathML ml
// (MathCAT's _startMathInteraction), as NVDA+Alt+M and browse mode's
// activation of math (_activatePosition) call it: MathCAT gets the MathML
// (NVDA saying "Invalid MathML found." when it refuses it), NVDA's focus
// moves to its math object, which says "math", then MathCAT's speech for
// zooming in. It returns what happened, for the agent.
func startMathInteraction(a *announcer, st *nvdaState, ml string) (string, error) {
	e, err := mathEngine(st)
	if err != nil {
		return "", err
	}
	if _, err := e.SetMathML(ml); err != nil {
		messageNVDA(a, nvdalocale.T(localeOf(a), "math", "Invalid MathML found."))
		_, _ = e.SetMathML("<math></math>")
		return "NVDA found the math's MathML invalid (MathCAT refused it), said so, and didn't start interacting with it.", nil
	}
	st.math = &mathInteraction{mathml: ml}
	// The math object's focus: its role (no name), then MathCAT zooming in.
	sayNVDA(a, tr(a, "math"))
	if said, err := e.DoNavigateCommand("ZoomIn"); err != nil {
		messageNVDA(a, nvdalocale.T(localeOf(a), "math", "Error in starting navigation of math."))
	} else {
		sayNVDA(a, mathSSMLSpeech(said, mathLanguageOf(e), speechLanguageOf(a.nvda))...)
	}
	return "NVDA started interacting with the math (MathCAT's navigation): arrows move through it (Left / Right to the previous / next item, Down zooms in, Up out), Home / End to its start / end, Enter says where you are, Space reads the current item, Control+C copies it (as NVDA's Copy math as setting says, MathML by default), and Escape leaves.", nil
}

// mathInteraction is NVDA's math interaction (MathCATInteraction) while it
// is on.
type mathInteraction struct {
	// mathml is the MathML it started with (initMathML), copied whole when
	// the navigation position is the whole math.
	mathml string
}

// mathNavCommand is one of MathCAT's navigation commands as NVDA binds it
// (navCommands.py's NavCommand): MathCAT's command and its input help
// description, said on demand too when speakOnDemand.
type mathNavCommand struct {
	command, doc  string
	speakOnDemand bool
}

// mathNavCommands are NVDA's MathCAT navigation commands by gesture
// (gestureID's form of navCommands.py's, "kb:control+alt+leftArrow" being
// "ctrl+alt+leftarrow"), with descriptions in NVDA's "math" context.
var mathNavCommands = func() map[string]mathNavCommand {
	m := map[string]mathNavCommand{}
	add := func(gestures []string, command, doc string, onDemand bool) {
		for _, g := range gestures {
			m[g] = mathNavCommand{command: command, doc: doc, speakOnDemand: onDemand}
		}
	}
	add([]string{"leftarrow"}, "MovePrevious", "Move to previous item in math", false)
	add([]string{"rightarrow"}, "MoveNext", "Move to next item in math", false)
	add([]string{"uparrow"}, "ZoomOut", "Zoom out in math", false)
	add([]string{"downarrow"}, "ZoomIn", "Zoom in in math", false)
	add([]string{"ctrl+leftarrow", "ctrl+alt+leftarrow"}, "MoveCellPrevious", "Move to previous table cell or digit in math", false)
	add([]string{"ctrl+rightarrow", "ctrl+alt+rightarrow"}, "MoveCellNext", "Move to next table cell or digit in math", false)
	add([]string{"ctrl+uparrow", "ctrl+alt+uparrow"}, "MoveCellUp", "Move to cell or digit above in math", false)
	add([]string{"ctrl+downarrow", "ctrl+alt+downarrow"}, "MoveCellDown", "Move to cell or digit below in math", false)
	add([]string{"shift+leftarrow"}, "ReadPrevious", "Read previous item in math", true)
	add([]string{"shift+rightarrow"}, "ReadNext", "Read next item in math", true)
	add([]string{"shift+uparrow"}, "ToggleZoomLockUp", "Change math navigation mode to larger", false)
	add([]string{"shift+downarrow"}, "ToggleZoomLockDown", "Change math navigation mode to smaller", false)
	add([]string{"ctrl+shift+leftarrow"}, "DescribePrevious", "Describe previous item in math", true)
	add([]string{"ctrl+shift+rightarrow"}, "DescribeNext", "Describe next item in math", true)
	add([]string{"ctrl+shift+uparrow"}, "ZoomOutAll", "Zoom out all the way in math", false)
	add([]string{"ctrl+shift+downarrow"}, "ZoomInAll", "Zoom in all the way in math", false)
	add([]string{"enter"}, "WhereAmI", "Report current position in math", true)
	add([]string{"ctrl+enter"}, "WhereAmIAll", "Report global position in math", true)
	add([]string{"space"}, "ReadCurrent", "Read current item in math", true)
	add([]string{"ctrl+space"}, "ReadCellCurrent", "Read current table cell in math", true)
	add([]string{"shift+space"}, "ToggleSpeakMode", "Toggle math speech mode between read and describe", false)
	add([]string{"ctrl+shift+space"}, "DescribeCurrent", "Describe current item in math", true)
	add([]string{"home"}, "MoveStart", "Move to start of math expression", false)
	add([]string{"ctrl+home"}, "MoveLineStart", "Move to start of line in math", false)
	add([]string{"shift+home"}, "MoveColumnStart", "Move to start of column in math", false)
	add([]string{"end"}, "MoveEnd", "Move to end of math expression", false)
	add([]string{"ctrl+end"}, "MoveLineEnd", "Move to end of line in math", false)
	add([]string{"shift+end"}, "MoveColumnEnd", "Move to end of column in math", false)
	add([]string{"backspace"}, "MoveLastLocation", "Move back to last position in math", false)
	// Placemarkers, the 0 key's numbered 10 in its description.
	for d := range 10 {
		n := strconv.Itoa(d)
		if d == 0 {
			n = "10"
		}
		k := strconv.Itoa(d)
		add([]string{k}, "MoveTo"+k, "Jump to placemarker {n} in math\x00"+n, false)
		add([]string{"ctrl+" + k}, "SetPlacemarker"+k, "Set placemarker {n} in math\x00"+n, false)
		add([]string{"shift+" + k}, "Read"+k, "Read placemarker {n} in math\x00"+n, true)
		add([]string{"ctrl+shift+" + k}, "Describe"+k, "Describe placemarker {n} in math\x00"+n, true)
	}
	return m
}()

// mathCommandDoc is input help's description, in loc, of k while NVDA
// interacts with math: a navigation command's, Escape's and Control+C's;
// false for any other key.
func mathCommandDoc(loc *nvdalocale.Locale, k key) (string, bool) {
	switch g := gestureID(k); g {
	case "escape":
		return nvdalocale.T(loc, "", "Exit math interaction"), true
	case "ctrl+c":
		return nvdalocale.T(loc, "", "Copy navigation focus to clipboard"), true
	default:
		c, ok := mathNavCommands[g]
		if !ok {
			return "", false
		}
		doc, n, numbered := strings.Cut(c.doc, "\x00")
		doc = nvdalocale.T(loc, "math", doc)
		if numbered {
			doc = strings.ReplaceAll(doc, "{n}", n)
		}
		return doc, true
	}
}

// mathKey handles key k while NVDA interacts with math, and reports
// whether it did: MathCAT's navigation commands, Control+C, Escape and
// NVDA+Alt+M; any other key is left to NVDA's other commands and the page.
func mathKey(a *announcer, st *nvdaState, k key) (bool, string, error) {
	g := gestureID(k)
	switch g {
	case "escape":
		exitMath(a, st)
		return true, "NVDA left its math interaction (the key didn't reach the page): focus is back where it was, and keys work as before.", nil
	case "ctrl+c":
		return true, copyMath(a, st), nil
	case "nvda+alt+m":
		result, err := interactWithMath(a, st)
		return true, result, err
	}
	c, ok := mathNavCommands[g]
	if !ok {
		return false, "", nil
	}
	nav := func() { navigateMath(a, st, c.command) }
	if c.speakOnDemand {
		onDemand(st, nav)
	} else {
		nav()
	}
	return true, "NVDA ran MathCAT's " + c.command + " navigation command in the math it is interacting with (Escape leaves); the key didn't reach the page.", nil
}

// navigateMath runs MathCAT's navigation command and speaks what it says
// (MathCATInteraction._doNavigateCommand), or "Error in navigating math".
func navigateMath(a *announcer, st *nvdaState, command string) {
	e, err := mathEngine(st)
	var said string
	if err == nil {
		said, err = e.DoNavigateCommand(command)
	}
	if err != nil {
		messageNVDA(a, nvdalocale.T(localeOf(a), "math", "Error in navigating math"))
		return
	}
	sayNVDA(a, mathSSMLSpeech(said, mathLanguageOf(e), speechLanguageOf(a.nvda))...)
}

var (
	// startsWithMath is MathCATInteraction._startsWithMath, matched at the
	// start (re.match).
	startsWithMath = regexp.MustCompile(`^\s*?<math`)
	// mathTagHasNameSpace is _mathTagHasNameSpace, matched at the start.
	mathTagHasNameSpace = regexp.MustCompile(`^<math .*?xmlns.+?>`)
	// mathSyntheticTag is a tag of an element MathCAT gave an id, and
	// mathIDAttr that id.
	mathSyntheticTag = regexp.MustCompile(`<[^<>]*data-id-added=(?:"true"|'true')[^<>]*>`)
	mathIDAttr       = regexp.MustCompile(`\s+id=(?:"[^"]*"|'[^']*')`)
	// mathDataAttr is _hasDataAttr (` data-[^=]+=(['"]).*?\1`), each quote
	// apart: Go's regexp has no backreferences.
	mathDataAttr = regexp.MustCompile(` data-[^=]+=(?:"[^"]*"|'[^']*')`)
)

// copyMath is Control+C in math interaction (script_rawdataToClip, by
// NVDA's CopyAs preference), and returns what it did for the agent. MathML,
// the default: the MathML at the navigation position (the math NVDA
// started with when that is all of it) goes on the clipboard, its data-
// attributes dropped and MathML's namespace added. Speech: MathCAT's speech
// for that MathML, without SSML (TTS None), its spaces collapsed, the
// navigation's MathML set back after. LaTeX and ASCIIMath: NVDA copies
// MathCAT's braille in that code (GetNavigationBraille), which the
// simulation's MathCAT doesn't give: the clipboard is left as it is. NVDA
// says "copy as mathml" ("copy as speech", "copy as latex", "copy as
// ASCIIMath").
func copyMath(a *announcer, st *nvdaState) string {
	e, err := mathEngine(st)
	if err != nil {
		return "NVDA couldn't copy the math (MathCAT isn't running); the key didn't reach the page."
	}
	copyAs := "mathml" // used even if the CopyAs preference is invalid
	if p, err := e.GetPreference("CopyAs"); err == nil {
		copyAs = strings.ToLower(p)
	}
	// NVDA's message for a failure, pgettext("unable to copy math"), lacks
	// its message id and fails in turn: nothing is said.
	unable := func() string {
		return "NVDA couldn't copy the math (and said nothing); the key didn't reach the page."
	}
	var text, what string
	switch copyAs {
	case "asciimath", "latex":
		if copyAs == "asciimath" {
			copyAs = "ASCIIMath" // speaks better in at least some voices
		}
		messageNVDA(a, nvdalocale.T(localeOf(a), "math", "copy as ")+copyAs)
		return "NVDA copies the math at its navigation position as " + copyAs + " (MathCAT's braille in that code), which the simulation doesn't produce: the clipboard is unchanged. NVDA said so as it does; the key didn't reach the page."
	}
	ml, err := e.GetNavigationMathML()
	if err != nil {
		return unable()
	}
	if !startsWithMath.MatchString(ml) {
		ml = "<math>\n" + ml + "</math>"
	} else if st.math != nil && st.math.mathml != "" {
		ml = st.math.mathml
	}
	if copyAs == "speech" {
		saved := ""
		if st.math != nil {
			saved = st.math.mathml
		}
		if saved == "" {
			return unable()
		}
		tts, _ := e.GetPreference("TTS")
		_ = e.SetPreference("TTS", "None")
		_, err := e.SetMathML(ml)
		var said string
		if err == nil {
			said, err = e.GetSpokenText()
		}
		_ = e.SetPreference("TTS", tts)
		_, _ = e.SetMathML(saved)
		if err != nil {
			return unable()
		}
		text, what = strings.Join(strings.Fields(said), " "), "MathCAT's speech for it"
	} else {
		text, what = wrapMathMLForClipboard(ml), "MathML"
	}
	if text != "" {
		writeClipboard(a, text) // silently (_copyToClipAsMathML's notify is off)
	}
	messageNVDA(a, nvdalocale.T(localeOf(a), "math", "copy as ")+copyAs)
	return "NVDA copied the math at its navigation position to the clipboard, as " + what + "; the key didn't reach the page."
}

// wrapMathMLForClipboard is _wrapMathMLForClipBoard: the id of each element
// MathCAT marked data-id-added="true" goes (removeSyntheticIdsFromMathMl),
// then the data- attributes, and MathML's namespace is added.
func wrapMathMLForClipboard(ml string) string {
	ml = mathSyntheticTag.ReplaceAllStringFunc(ml, func(tag string) string {
		return mathIDAttr.ReplaceAllString(tag, "")
	})
	ml = mathDataAttr.ReplaceAllString(ml, "")
	if !mathTagHasNameSpace.MatchString(ml) {
		ml = strings.Replace(ml, "math", "math xmlns='http://www.w3.org/1998/Math/MathML'", 1)
	}
	return ml
}

// exitMath is Escape in math interaction (MathInteractionNVDAObject's
// script_exit): focus goes back to the object that had it. In browse mode
// the document announces focus coming back from outside
// (event_treeInterceptor_gainFocus): "<title> document" when the document
// itself has focus (the focus difference level doesn't reach past it),
// then the selection or the line at the cursor. In focus mode the focus is
// spoken again (gainFocus): the document's name and role, or the element.
func exitMath(a *announcer, st *nvdaState) {
	st.math = nil
	mode := modeOf(st)
	if mode == action.NVDAModeReview {
		mode = st.before
	}
	var title, where string
	_ = evalValue(a, `document.title`, &title)
	_ = evalValue(a, `(() => { const e = document.activeElement; return !e || e === document.body || e === document.documentElement ? 'document' : 'element'; })()`, &where)
	document := nvdalocale.T(localeOf(a), "", "document")
	if mode == action.NVDAModeBrowse {
		if where == "document" {
			sayNVDA(a, strings.TrimSpace(title), document)
		}
		sayDocCursor(a)
		return
	}
	if where == "document" || a.last == nil {
		sayNVDA(a, strings.TrimSpace(title), document)
		return
	}
	// The element, as focus landing on it again (its ancestors are focus
	// ancestors still).
	was := *a.last
	was.NodeID, was.NVDAFocus = -1, nil
	sayNVDA(a, preset.AnnounceNVDA(localeOf(a), settingsOf(a), a.last, &was)...)
}

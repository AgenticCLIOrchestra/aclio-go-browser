package session

// Text composed through an input method (an IME, as for Chinese, Japanese
// or Korean): the type action with Composition.
//
// The page: each composition step's string is Chrome's composition (CDP's
// Input.imeSetComposition, the caret at its end), so the page gets
// compositionstart, compositionupdate and input events with isComposing
// set; the result is committed with Input.insertText, which ends the
// composition (compositionend). A reading step's string is the input
// method's own reading window's (IMM's GCS_COMPREADSTR), which Chrome never
// sees: the page doesn't get it. No key events reach the page.
//
// NVDA: its speech for an input method doesn't come from Chromium (whose
// AXPlatformNodeWin::OnActiveComposition fires UIA's TextEditTextChanged)
// but from NVDAHelper's in-process IME hooks
// (nvdaControllerInternal_inputCompositionUpdate,
// nvdaControllerInternal_inputCandidateListUpdate), which NVDA handles in
// NVDAHelper/__init__.py and NVDAObjects/inputComposition.py. imeNVDA
// follows them:
//   - A composition update with focus on the field makes an InputComposition
//     the focus, silently (handleInputCompositionStart; its reportFocus does
//     nothing), and updates it (compositionUpdate): with Report changes to
//     the reading string / composition string off for that kind of string,
//     nothing more; otherwise, with speakTypedCharacters or speakTypedWords
//     not off, the characters the change inserted are spoken at symbol level
//     all (reportNewText, calculateInsertedChars on the strings stripped of
//     U+3000).
//   - With a candidate selected, an update is spoken only with Announce
//     selected candidate off, when the list is in front of the composition,
//     and ignored with it on otherwise.
//   - A candidate list (handleInputCandidateListUpdate) is read through with
//     Automatically report all available candidates, when its text changed
//     (ui.message of visibleCandidateItemsText: every candidate's name, ", "
//     after each, none for a list of one), then the selected candidate
//     gains focus, spoken with Announce selected candidate ("1 日本" and its
//     description, CandidateItem / behaviors.CandidateItem). The same
//     candidate again says nothing. Candidates are numbered from 1 (only the
//     Boshiami input method, LIUNT.IME, counts from 0; the simulated input
//     method is none in particular). A step without a list closes it, focus
//     going back to the composition silently.
//   - The commit (handleInputCompositionEnd) returns focus to the field
//     silently and speaks the result at symbol level all, leading U+3000 and
//     spaces stripped (the composition string, so stripped, for an empty
//     one), whatever the typing echo settings. It isn't echoed as typed
//     characters (typedCharacter), nor as a typed word.
//
// Each step and the commit is a key the input method gets, which NVDA's
// keyboard hook sees first: it cuts NVDA's speech off as a typed character
// does (speechInterruptForCharacters; which key commits, Enter, Space or a
// digit, isn't known, so it counts as a character, low confidence). NVDA
// says nothing asleep (nvdaHears), and its speech mode applies as to all
// its speech.
//
// VoiceOver: its feed is what it is for text inserted in the field
// (voBrailleInsert's): it hears the committed text arrive in the field, as
// its typing echo says, and none of the composition.

import (
	"errors"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/mxschmitt/playwright-go"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/engine"
	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// imeKey stands for the key each composition step and the commit is to
// NVDA's speech interruption: a typed character.
const imeKey = "a"

// composeText performs a type action with Composition on the focused
// element (the target already focused).
func composeText(b *Browser, d action.Typing) (*string, error) {
	if b.engine == engine.Firefox {
		return nil, errors.New("composing through an input method needs Chromium (CDP's Input.imeSetComposition); Firefox has none")
	}
	if voChromeMenuOpen(b) || voMenuOpen(b) || voTakesTyping(b) || chromeTakesKeys(b) {
		return nil, errors.New("composing through an input method is simulated only in the page's focused field: VoiceOver's menu or field, or Chrome's address bar, find bar or menu, has the keys")
	}
	if nvdaTakesKeys(b) {
		return nil, errors.New("NVDA has the keys (browse mode, one-key pass-through, input help, or one of its own windows), so the input method gets none: switch NVDA to focus mode (or focus the field) first")
	}
	page := b.active
	if !imeFocusEditable(page) {
		return nil, errors.New("focus isn't in a text field, so the input method has nowhere to compose")
	}
	cdp, err := page.Context().NewCDPSession(page)
	if err != nil {
		return nil, err
	}
	defer cdp.Detach() //nolint:errcheck
	gate := gateOf(b)
	send := func(method string, params map[string]any) error {
		return gateRun(gate, func() error {
			_, err := cdp.Send(method, params)
			return err
		})
	}
	stepToPage := func(s action.CompositionStep) error {
		if s.Reading {
			return nil // the input method's reading window, not the page's
		}
		n := len(utf16.Encode([]rune(s.Text)))
		return send("Input.imeSetComposition", map[string]any{"text": s.Text, "selectionStart": n, "selectionEnd": n})
	}
	commit := func() error { return send("Input.insertText", map[string]any{"text": d.Text}) }

	a := b.announcer
	if a == nil {
		for _, s := range d.Composition {
			if err := stepToPage(s); err != nil {
				return nil, err
			}
		}
		return nil, commit()
	}

	a.mu.Lock()
	hears := nvdaHears(a)
	fieldNode := focusNodeOf(a)
	seedAutoSelect(a)
	if a.nvda != nil {
		a.nvda.fieldKey = true
	}
	// VoiceOver hears the composition as one insertion (see
	// voBrailleInsert): a.mu stays held across it, so that what the page
	// queued meanwhile comes after its echo.
	vo := voiceOverStartIn(a, false, true)
	pageOp := func(f func() error) error {
		if vo != nil {
			return f()
		}
		a.mu.Unlock()
		defer a.mu.Lock()
		return f()
	}
	var nv *imeNVDA
	if hears {
		nv = &imeNVDA{}
	}
	fail := func(err error) (*string, error) {
		if a.nvda != nil {
			a.nvda.fieldKey = false
		}
		a.mu.Unlock()
		return nil, err
	}
	for _, s := range d.Composition {
		cutOffForKeyIn(a, imeKey)
		if err := pageOp(func() error { return stepToPage(s) }); err != nil {
			return fail(err)
		}
		if nv != nil {
			imeStep(a, nv, s)
		}
	}
	cutOffForKeyIn(a, imeKey)
	if err := pageOp(commit); err != nil {
		return fail(err)
	}
	if vo != nil {
		voiceOverEnd(a, vo, false, false)
	}
	if nv != nil {
		imeEnd(a, nv, d.Text)
	}
	if a.nvda != nil {
		textChanged(a)
	}
	a.mu.Unlock()
	processAnnouncements(a)
	a.mu.Lock()
	defer a.mu.Unlock()
	// As after a typed character (typeIn): the selection the field has now,
	// the review cursor and the braille display following its caret.
	if a.nvda != nil {
		a.nvda.fieldKey = false
	}
	detectSelectionChange(a)
	reviewFollowField(a)
	if a.last != nil && a.last.NodeID == fieldNode {
		nvdaBrailleCaret(a, nil)
	}
	return nil, nil
}

// imeEditableJS runs in each frame of the page. It returns null when the
// frame isn't the one holding focus (no document focus, or its active
// element is a frame whose own document holds it), else whether the focused
// element, through shadow roots, takes text: a text field, a textarea, or an
// editable element.
const imeEditableJS = `(() => {
  if (!document.hasFocus()) return null;
  let el = document.activeElement;
  while (el && el.shadowRoot && el.shadowRoot.activeElement) el = el.shadowRoot.activeElement;
  if (!el) return null;
  if (el.tagName === 'IFRAME' || el.tagName === 'FRAME') return null;
  if (el.isContentEditable) return true;
  if (el.disabled || el.readOnly) return false;
  if (el.tagName === 'TEXTAREA') return true;
  if (el.tagName !== 'INPUT') return false;
  return ['text', 'search', 'url', 'tel', 'email', 'password', 'number', ''].includes((el.getAttribute('type') || '').toLowerCase()) || el.type === 'text';
})()`

// imeFocusEditable reports whether the element holding focus, in whichever
// frame has it, takes text.
func imeFocusEditable(page playwright.Page) bool {
	for _, f := range page.Frames() {
		v, err := f.Evaluate(imeEditableJS)
		if err != nil {
			continue
		}
		if ok, isBool := v.(bool); isBool {
			return ok
		}
	}
	return false
}

// imeFocus is what NVDA's focus is while composing.
type imeFocus int

const (
	imeOnField       imeFocus = iota // the field itself
	imeOnComposition                 // an InputComposition
	imeOnCandidate                   // a CandidateItem
)

// imeCandidate is a CandidateItem: the list, the selected candidate's
// index, and whether its parent is the composition (the list in front of
// it) rather than the field.
type imeCandidate struct {
	strings    []string
	index      int
	parentComp bool
}

// imeNVDA is NVDA's state while an input method composes: its focus, the
// composition's strings (InputComposition's compositionString,
// readingString) and the selected candidate.
type imeNVDA struct {
	focus      imeFocus
	comp, read string
	hasComp    bool // an InputComposition exists
	cand       *imeCandidate
}

// imeStep is one composition step: its composition update, then its candidate
// list, or the list closing.
func imeStep(a *announcer, m *imeNVDA, s action.CompositionStep) {
	set := nvdaSettingsOf(a.nvda)
	if len(s.Candidates) == 0 && m.focus == imeOnCandidate {
		imeCloseCandidates(m)
	}
	imeUpdate(a, m, set, s)
	if len(s.Candidates) > 0 {
		imeCandidates(a, m, set, s.Candidates, s.Selected-1)
	}
}

// imeUpdate is nvdaControllerInternal_inputCompositionUpdate, then
// handleInputCompositionStart when focus isn't on the composition.
func imeUpdate(a *announcer, m *imeNVDA, set preset.NVDASettings, s action.CompositionStep) {
	switch {
	case m.focus == imeOnComposition:
		imeCompositionUpdate(a, m, set, s, true)
	case m.focus == imeOnCandidate && m.cand.parentComp:
		// Candidates in front of the composition.
		imeCompositionUpdate(a, m, set, s, !set.AnnounceSelectedCandidate)
	case m.focus == imeOnCandidate && set.AnnounceSelectedCandidate:
		// The input method keeps updating while its list is open.
	default:
		// A new InputComposition, focused silently.
		m.focus, m.cand, m.hasComp = imeOnComposition, nil, true
		m.comp, m.read = "", ""
		imeCompositionUpdate(a, m, set, s, true)
	}
}

// imeCompositionUpdate is InputComposition.compositionUpdate.
func imeCompositionUpdate(a *announcer, m *imeNVDA, set preset.NVDASettings, s action.CompositionStep, announce bool) {
	if s.Reading && !set.ReportReadingStringChanges || !s.Reading && !set.ReportCompositionStringChanges {
		return
	}
	if announce {
		old := m.comp
		if s.Reading {
			old = m.read
		}
		imeReportNewText(a, set, old, s.Text)
	}
	switch {
	case s.Reading:
		m.read = s.Text
	case s.Text != m.comp:
		m.read, m.comp = "", s.Text
	}
}

// imeReportNewText is InputComposition.reportNewText: the characters new
// inserted after old, spoken at symbol level all, when NVDA echoes typed
// characters or words anywhere.
func imeReportNewText(a *announcer, set preset.NVDASettings, old, new string) {
	if preset.NVDATypedCharactersOf(set) == preset.NVDAEchoOff && preset.NVDATypedWordsOf(set) == preset.NVDAEchoOff {
		return
	}
	if t := imeInsertedChars(strings.Trim(old, "\u3000"), strings.Trim(new, "\u3000")); t != "" {
		sayNVDASymbolsAll(a, t)
	}
}

// imeInsertedChars is NVDA's calculateInsertedChars: what newComp has that
// oldComp didn't, from the first character that differs to the last
// (counted from the end), at least as long as the strings' difference in
// length. Characters are code points, as Python's.
func imeInsertedChars(oldComp, newComp string) string {
	o, n := []rune(oldComp), []rune(newComp)
	minLen := min(len(o), len(n))
	diffStart, diffEnd := 0, len(n)
	for i := range minLen {
		if n[i] != o[i] {
			break
		}
		diffStart = i + 1
	}
	for i := minLen; i > 0; i-- {
		back := i - minLen - 1
		if n[len(n)+back] != o[len(o)+back] {
			break
		}
		diffEnd = len(n) + back
	}
	diffEnd = max(diffEnd, diffStart+(len(n)-len(o)))
	if diffStart >= diffEnd {
		return ""
	}
	return string(n[diffStart:min(diffEnd, len(n))])
}

// imeCandidates is handleInputCandidateListUpdate for list, index selected.
func imeCandidates(a *announcer, m *imeNVDA, set preset.NVDASettings, list []string, index int) {
	if index < 0 || index >= len(list) {
		if m.focus == imeOnCandidate {
			imeCloseCandidates(m)
		}
		return
	}
	msg, loc := localeOf(a), speechLocale(a)
	var old string
	var hadOld bool
	item := &imeCandidate{strings: list, index: index, parentComp: m.focus == imeOnComposition}
	if m.focus == imeOnCandidate {
		old, hadOld = imeVisibleCandidates(msg, loc, set, m.cand)
		item.parentComp = m.cand.parentComp
		if m.cand.index == item.index && imeCandidateName(msg, loc, set, m.cand) == imeCandidateName(msg, loc, set, item) {
			return
		}
	}
	if set.AutoReportAllCandidates {
		if text, ok := imeVisibleCandidates(msg, loc, set, item); ok && (!hadOld || text != old) {
			messageNVDA(a, text)
		}
	}
	m.focus, m.cand = imeOnCandidate, item
	// CandidateItem.reportFocus.
	if set.AnnounceSelectedCandidate {
		text := imeCandidateName(msg, loc, set, item)
		if desc := imeCandidateDescription(loc, set, item.strings[item.index]); desc != "" {
			text += ", " + desc
		}
		sayNVDA(a, text)
	}
}

// imeCloseCandidates is the candidate list closing: focus goes back to the
// selected candidate's parent, silently.
func imeCloseCandidates(m *imeNVDA) {
	if m.cand != nil && m.cand.parentComp {
		m.focus = imeOnComposition
	} else {
		m.focus = imeOnField
	}
	m.cand = nil
}

// imeEnd is handleInputCompositionEnd: focus back on the field, silently, and
// the result spoken.
func imeEnd(a *announcer, m *imeNVDA, result string) {
	if m.focus == imeOnCandidate {
		imeCloseCandidates(m)
	}
	cur := m.focus == imeOnComposition && m.hasComp
	m.focus = imeOnField
	result = strings.TrimLeft(result, "\u3000 ")
	if cur && result == "" {
		result = strings.TrimLeft(m.comp, "\u3000 ")
	}
	if result != "" {
		sayNVDASymbolsAll(a, result)
	}
}

// imeCharDescriptions is characterProcessing.getCharacterDescription for r
// in loc (nil for NVDA's own English).
func imeCharDescriptions(loc *nvdalocale.Locale, r rune) []string {
	if loc != nil {
		return nvdalocale.Describe(loc, string(r))
	}
	if d, ok := nvdaCharDescriptions[r]; ok {
		return []string{d}
	}
	return nil
}

// imeCandidateName is CandidateItem's name (getFormattedCandidateName):
// "{number} {candidate}", numbered from 1, each of the candidate's
// characters "{symbol} as in {description}" with
// alwaysIncludeShortCharacterDescriptionInCandidateName, by its first
// description in loc (one in parentheses bare, without them), joined by
// ", ". msg is NVDA's own language, for the messages.
func imeCandidateName(msg, loc *nvdalocale.Locale, set preset.NVDASettings, c *imeCandidate) string {
	candidate := c.strings[c.index]
	if set.AlwaysIncludeShortCharacterDescriptionInCandidateName {
		var described []string
		for _, r := range candidate {
			ds := imeCharDescriptions(loc, r)
			switch {
			case len(ds) == 0:
				described = append(described, string(r))
			case strings.HasPrefix(ds[0], "(") && strings.HasSuffix(ds[0], ")"):
				described = append(described, ds[0][1:len(ds[0])-1])
			default:
				described = append(described, nvdalocale.TNamed(msg, "", "{symbol} as in {description}",
					map[string]string{"symbol": string(r), "description": ds[0]}))
			}
		}
		candidate = strings.Join(described, ", ")
	}
	return nvdalocale.TNamed(msg, "", "{number} {candidate}",
		map[string]string{"number": strconv.Itoa(c.index + 1), "candidate": candidate})
}

// imeCandidateDescription is CandidateItem's description
// (getFormattedCandidateDescription): for a candidate of one character, its
// descriptions in loc joined by ", ", the first left out with
// alwaysIncludeShortCharacterDescriptionInCandidateName (the name has it);
// "" otherwise.
func imeCandidateDescription(loc *nvdalocale.Locale, set preset.NVDASettings, candidate string) string {
	rs := []rune(candidate)
	if len(rs) != 1 {
		return ""
	}
	ds := imeCharDescriptions(loc, rs[0])
	if set.AlwaysIncludeShortCharacterDescriptionInCandidateName && len(ds) > 0 {
		ds = ds[1:]
	}
	return strings.Join(ds, ", ")
}

// imeVisibleCandidates is visibleCandidateItemsText: every candidate's name
// with ", " after each; false for a list of one.
func imeVisibleCandidates(msg, loc *nvdalocale.Locale, set preset.NVDASettings, c *imeCandidate) (string, bool) {
	if len(c.strings) <= 1 {
		return "", false
	}
	var names []string
	for i := range c.strings {
		names = append(names, imeCandidateName(msg, loc, set, &imeCandidate{strings: c.strings, index: i}))
	}
	return strings.Join(names, ", ") + ", ", true
}

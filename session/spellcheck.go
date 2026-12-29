package session

import (
	_ "embed"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/mxschmitt/playwright-go"
)

// Chrome's own spell checker, as NVDA hears it on Windows. Chrome checks the
// text of editable fields as you type (on by default: Settings > Languages >
// Spell check), underlines the words it doesn't know, and Blink gives them
// to the accessibility tree as spelling document markers (MarkerType
// kSpelling). Chromium hands those to NVDA as the IA2 text attribute
// "invalid:spelling" ("spelling,grammar" where a grammar error is there too;
// browser_accessibility.cc's GetSpellingAndGrammarAttributes, which gathers
// a native text field's markers from its descendants onto the field, so an
// <input>'s and a <textarea>'s text has them too), and NVDA reads that as
// the invalid-spelling format field (IAccessible's normalizeIA2TextFormatField).
// So the error sound of alertForSpellingErrors as a word is typed
// (typingalerts.go), and "spelling error" reading the text, by caret or in
// browse mode, and in NVDA+F's report (textmarks.go), come from Chrome's
// checker as well as from the page's spelling-error highlights.
//
// Neither the page nor CDP can see Chrome's markers, and a headless or
// Linux Chrome may have no dictionary, so they are worked out here as Chrome
// would set them:
//
//   - the words: Hunspell's en_US dictionary (spelldict/, SCOWL's, a stand-in
//     for the Windows spell checker Chrome uses there by default, whose
//     words differ a little (Hunspell's en-US dictionary is only Chrome's
//     fallback for languages Windows has none for); Chrome checks in the
//     browser's languages, not the page's, so English whatever the page's
//     lang), checked as Hunspell does (a lower case word in any case, a
//     capitalised one capitalised or in capitals, the affix rules);
//     a word is a run of letters, with apostrophes inside it; one with a
//     digit, or with a letter of another script than Latin, isn't checked;
//   - the fields: what is editable with spell checking on, which is the
//     element's spellcheck attribute, inherited (HTMLElement.spellcheck:
//     the nearest spellcheck="true" or "false", on when none, Chrome's
//     default), in a <textarea>, a contenteditable (each text node by its
//     own parent's), or a text, search, URL, telephone or e-mail <input>;
//     never a password, a read-only or disabled field;
//   - the timing: Chrome checks a field once focus is in it, the whole of
//     its text when idle (IdleSpellCheckController's cold mode), and a
//     word as it is finished: the word the caret was left at the end of by
//     typing or deleting isn't checked until the caret leaves it (a space,
//     punctuation, an arrow). A <textarea>'s or contenteditable's markers
//     stay once it has had focus; an <input>'s go when it loses focus
//     (SpellChecker::IsSpellCheckingEnabledAt checks an <input> only while
//     focused, and DidEndEditingOnTextField removes its markers). The page
//     (announcerJS) keeps which fields have had focus and where the last
//     edit in each left the caret.
//
// VoiceOver hears the spelling markers too: on a Mac, Chromium puts them in
// the attributed string it hands VoiceOver as misspelled text
// (ax_platform_node_cocoa.mm, addTextAnnotationsIn:to:, sets
// NSAccessibilityMarkedMisspelledTextAttribute for MarkerType kSpelling as
// for a spelling-error highlight). So VO+T's "misspelled" and the "When
// encountering a misspelled word" setting (votext.go) have them, in the same
// fields and at the same times. The misspelled word find command
// (VO+Command+E) doesn't: Chrome gives its search key no predicate (voFind). Chromium hands VoiceOver no grammar marker.
//
// preset.Preset's BrowserSpellcheckOff turns the emulation off, for NVDA
// and VoiceOver alike, as turning Chrome's spell check off does.

//go:embed spelldict/en_US.dic
var spellDic string

//go:embed spelldict/en_US.aff
var spellAff string

// affixRule is one PFX or SFX line of a Hunspell affix file: strip is taken
// off the stem (where cond, matched on the stem, holds) and add put on.
type affixRule struct {
	strip, add string
	cond       *regexp.Regexp
	cross      bool // the class combines with the other side's (cross product)
}

// hunspell is a Hunspell dictionary: its stems with their flags, and its
// affix classes by flag.
type hunspell struct {
	stems    map[string]string
	pfx, sfx map[rune][]affixRule
	// onlyInCompound is the ONLYINCOMPOUND flag: a stem with it is no word
	// of its own (en_US's "1th").
	onlyInCompound rune
}

var (
	spellOnce sync.Once
	spellDict *hunspell
)

// englishDict is the en_US dictionary, read once on first use.
func englishDict() *hunspell {
	spellOnce.Do(func() { spellDict = parseHunspell(spellDic, spellAff) })
	return spellDict
}

// parseHunspell reads a Hunspell .dic and .aff (single-character flags, as
// en_US has them).
func parseHunspell(dic, aff string) *hunspell {
	h := &hunspell{stems: map[string]string{}, pfx: map[rune][]affixRule{}, sfx: map[rune][]affixRule{}}
	cross := map[string]bool{}
	for _, line := range strings.Split(aff, "\n") {
		f := strings.Fields(line)
		if len(f) == 0 || strings.HasPrefix(f[0], "#") {
			continue
		}
		switch f[0] {
		case "ONLYINCOMPOUND":
			if len(f) > 1 {
				h.onlyInCompound, _ = utf8.DecodeRuneInString(f[1])
			}
		case "PFX", "SFX":
			if len(f) == 4 {
				if _, err := strconv.Atoi(f[3]); err == nil {
					cross[f[0]+f[1]] = f[2] == "Y"
					continue
				}
			}
			if len(f) < 4 {
				continue
			}
			flag, _ := utf8.DecodeRuneInString(f[1])
			r := affixRule{strip: f[2], add: f[3], cross: cross[f[0]+f[1]]}
			if r.strip == "0" {
				r.strip = ""
			}
			if r.add == "0" {
				r.add = ""
			}
			cond := "."
			if len(f) > 4 {
				cond = f[4]
			}
			if f[0] == "PFX" {
				r.cond = regexp.MustCompile("^" + cond)
				h.pfx[flag] = append(h.pfx[flag], r)
			} else {
				r.cond = regexp.MustCompile(cond + "$")
				h.sfx[flag] = append(h.sfx[flag], r)
			}
		}
	}
	for i, line := range strings.Split(dic, "\n") {
		line = strings.TrimSpace(line)
		if i == 0 || line == "" {
			continue // the first line is the count
		}
		word, flags, _ := strings.Cut(line, "/")
		h.stems[word] += flags
	}
	return h
}

// has reports whether stem is in the dictionary with flag (0: as a word of
// its own).
func (h *hunspell) has(stem string, flag rune) bool {
	flags, ok := h.stems[stem]
	if !ok {
		return false
	}
	if flag == 0 {
		return h.onlyInCompound == 0 || !strings.ContainsRune(flags, h.onlyInCompound)
	}
	return strings.ContainsRune(flags, flag)
}

// bySuffix reports whether word is a stem with one of its suffixes, a stem
// that also has prefix flag pflag (when not 0) and a suffix that combines.
func (h *hunspell) bySuffix(word string, pflag rune) bool {
	for flag, rules := range h.sfx {
		for _, r := range rules {
			if (pflag != 0 && !r.cross) || !strings.HasSuffix(word, r.add) || len(word) == len(r.add) {
				continue
			}
			stem := word[:len(word)-len(r.add)] + r.strip
			if r.cond.MatchString(stem) && h.has(stem, flag) && (pflag == 0 || h.has(stem, pflag)) {
				return true
			}
		}
	}
	return false
}

// known reports whether word, as written, is a word of the dictionary: a
// stem, a stem with a suffix, with a prefix, or with both.
func (h *hunspell) known(word string) bool {
	if h.has(word, 0) || h.bySuffix(word, 0) {
		return true
	}
	for flag, rules := range h.pfx {
		for _, r := range rules {
			if !strings.HasPrefix(word, r.add) || len(word) == len(r.add) {
				continue
			}
			stem := r.strip + word[len(r.add):]
			if !r.cond.MatchString(stem) {
				continue
			}
			if h.has(stem, flag) || (r.cross && h.bySuffix(stem, flag)) {
				return true
			}
		}
	}
	return false
}

// spelledRight reports whether Chrome's spell checker takes word as spelled
// right: as written, or (Hunspell's case rules) lower cased when it is
// capitalised or in capitals, or capitalised when in capitals. A typographic
// apostrophe is the straight one (the affix file's ICONV).
func spelledRight(word string) bool {
	spelledMu.Lock()
	v, ok := spelledMemo[word]
	spelledMu.Unlock()
	if ok {
		return v
	}
	v = spelledRightUncached(word)
	spelledMu.Lock()
	if len(spelledMemo) >= spelledMemoMax {
		clear(spelledMemo)
	}
	spelledMemo[word] = v
	spelledMu.Unlock()
	return v
}

// spelledMemo remembers spelledRight per word: a page has few distinct
// words, and known walks every affix rule for each.
// It is capped (emptied when full) so it can't grow without bound.
var (
	spelledMu   sync.Mutex
	spelledMemo = map[string]bool{}
)

const spelledMemoMax = 20000

func spelledRightUncached(word string) bool {
	h := englishDict()
	w := strings.ReplaceAll(word, "’", "'")
	if h.known(w) {
		return true
	}
	lower := strings.ToLower(w)
	if lower == w {
		return false
	}
	first, size := utf8.DecodeRuneInString(w)
	rest := w[size:]
	switch {
	case w == strings.ToUpper(w):
		r, n := utf8.DecodeRuneInString(lower)
		return h.known(lower) || h.known(string(unicode.ToUpper(r))+lower[n:])
	case unicode.IsUpper(first) && rest == strings.ToLower(rest):
		return h.known(lower)
	}
	return false
}

// isApostrophe reports whether r is an apostrophe a word may hold.
func isApostrophe(r rune) bool {
	return r == '\'' || r == '’'
}

// spellWords are the words of text Chrome checks, as rune ranges: runs of
// letters (and digits, which leave the word unchecked), apostrophes inside
// them, leaving out words with a digit or a letter not of the Latin script.
func spellWords(text []rune) [][2]int {
	var out [][2]int
	wordRune := func(r rune) bool { return unicode.IsLetter(r) || unicode.IsMark(r) || unicode.IsDigit(r) }
	for i := 0; i < len(text); {
		if !wordRune(text[i]) {
			i++
			continue
		}
		s := i
		for i < len(text) && (wordRune(text[i]) || (isApostrophe(text[i]) && i > s && i+1 < len(text) && wordRune(text[i+1]))) {
			i++
		}
		check := true
		for _, r := range text[s:i] {
			if unicode.IsDigit(r) || (unicode.IsLetter(r) && !unicode.Is(unicode.Latin, r)) {
				check = false
				break
			}
		}
		if check {
			out = append(out, [2]int{s, i})
		}
	}
	return out
}

// spellRuns are the spelling markers Chrome's checker puts over text (in
// runes): its misspelled words, but the one ending at typing, the rune
// offset where the last edit left the caret (-1 for none: the caret has
// left, or isn't in this text), which is still being typed.
func spellRuns(text []rune, typing int) []markRun {
	var out []markRun
	for _, w := range spellWords(text) {
		if w[1] == typing || spelledRight(string(text[w[0]:w[1]])) {
			continue
		}
		out = append(out, markRun{start: w[0], end: w[1], marks: textMarks{spelling: true}})
	}
	return out
}

// spellingAt reports whether rune offset i of text is under one of runs'
// spelling markers.
func spellingAt(runs []markRun, i int) bool {
	for _, r := range runs {
		if i >= r.start && i < r.end && r.marks.spelling {
			return true
		}
	}
	return false
}

// withSpelling is runs (a text's markers) with Chrome's spelling markers
// spell over the same text added: a character under a grammar marker then
// has neither for NVDA (Chromium's "spelling,grammar", which it doesn't read;
// chrome keeps it for VoiceOver, which hears each marker on its own), one
// that was marked is a spelling error.
func withSpelling(runs, spell []markRun) []markRun {
	if len(spell) == 0 {
		return runs
	}
	end := 0
	for _, r := range append(append([]markRun(nil), runs...), spell...) {
		end = max(end, r.end)
	}
	flags := make([]textMarks, end)
	for _, r := range runs {
		for i := max(r.start, 0); i < r.end; i++ {
			flags[i] = r.marks
		}
	}
	for _, r := range spell {
		for i := max(r.start, 0); i < r.end; i++ {
			if flags[i].grammar && !flags[i].spelling {
				flags[i] = textMarks{chrome: true}
			} else {
				flags[i] = textMarks{spelling: true}
			}
		}
	}
	var out []markRun
	for i := 0; i < end; {
		j := i
		for j < end && flags[j] == flags[i] {
			j++
		}
		if flags[i] != (textMarks{}) {
			out = append(out, markRun{start: i, end: j, marks: flags[i]})
		}
		i = j
	}
	return out
}

// SetBrowserSpellcheck turns b's emulation of Chrome's own spell checker on
// or off (preset.Preset's BrowserSpellcheckOff turns it off; on is Chrome's
// default): its markers in editable fields, which NVDA reports as spelling
// errors and VoiceOver as misspelled text (see above).
func SetBrowserSpellcheck(b *Browser, on bool) {
	st := nvdaOf(b)
	if a := b.announcer; a != nil {
		a.mu.Lock()
		defer a.mu.Unlock()
	}
	st.spellcheckOff = !on
}

// BrowserSpellcheck reports whether b emulates Chrome's spell checker.
func BrowserSpellcheck(b *Browser) bool {
	return b == nil || b.nvda == nil || !b.nvda.spellcheckOff
}

// browserSpellOn reports whether a's screen readers (NVDA and VoiceOver)
// hear Chrome's spell checker's markers.
func browserSpellOn(a *announcer) bool {
	return a != nil && a.nvda != nil && !a.nvda.spellcheckOff
}

// spellKey is where the page keeps what Chrome's checker needs to know
// (announcerJS): seen, the fields focus has been in, and edit, where the
// last edit in each left the caret.
const spellKey = `window[Symbol.for('aclio.spell')]`

// spellStateJS records, in every document, what spellKey keeps.
const spellStateJS = `(() => {
  const spell = { seen: new WeakSet(), edit: new WeakMap(), rev: 0, last: null, obs: null };
  Object.defineProperty(window, Symbol.for('aclio.spell'), { value: spell });
  try {
    spell.obs = new MutationObserver(() => { spell.rev++; });
    spell.obs.observe(document, { subtree: true, childList: true, characterData: true, attributes: true });
  } catch (err) {}
  document.addEventListener('focusin', (e) => { spell.rev++; if (e.target instanceof Element) spell.seen.add(e.target); }, true);
  document.addEventListener('focusout', () => { spell.rev++; }, true);
  document.addEventListener('input', (e) => {
    spell.rev++;
    const el = e.target;
    if (el instanceof HTMLInputElement || el instanceof HTMLTextAreaElement) {
      try { spell.edit.set(el, { at: el.selectionEnd }); } catch (err) {}
    } else if (el instanceof Element && el.isContentEditable) {
      const sel = el.ownerDocument.getSelection();
      if (sel && sel.focusNode) spell.edit.set(el, { node: sel.focusNode, at: sel.focusOffset });
    }
  }, true);
})();`

// spellFieldJS is a function of an element: whether Chrome's checker checks
// its text now (a contenteditable's text, each text node's parent's
// spellcheck aside), and where the last edit left its caret if it is still
// there (a UTF-16 offset in an <input>'s or <textarea>'s value, with the
// text node in a contenteditable), or null.
const spellFieldJS = `(el) => {
  const spell = ` + spellKey + `;
  const doc = el.ownerDocument;
  const res = { on: false, typing: null };
  if (el instanceof HTMLInputElement || el instanceof HTMLTextAreaElement) {
    if (el instanceof HTMLInputElement && !/^(text|search|url|tel|email)$/.test(el.type)) return res;
    if (el.readOnly || el.disabled || !el.spellcheck) return res;
    const focused = doc.activeElement === el;
    res.on = focused || (el instanceof HTMLTextAreaElement && !!spell && spell.seen.has(el));
    const ed = spell && spell.edit.get(el);
    if (focused && ed) {
      if (el.selectionStart === el.selectionEnd && el.selectionEnd === ed.at) res.typing = { at: ed.at };
      else spell.edit.delete(el);
    }
    return res;
  }
  if (!el.isContentEditable) return res;
  let host = el;
  while (host.parentElement && host.parentElement.isContentEditable) host = host.parentElement;
  res.on = doc.activeElement === host || (!!spell && spell.seen.has(host));
  const ed = spell && spell.edit.get(host);
  const sel = doc.getSelection();
  if (doc.activeElement === host && ed) {
    if (sel && sel.isCollapsed && sel.focusNode === ed.node && sel.focusOffset === ed.at) res.typing = { node: ed.node, at: ed.at };
    else spell.edit.delete(host);
  }
  return res;
}`

// spellCandidatesJS finds the text Chrome's checker has checked in the
// document: each checked contenteditable's text nodes whose parent has
// spell checking on (kept in globalThis.__aclioSpellNodes, for textMarksJS)
// and each checked <textarea> or <input> (in globalThis.__aclioSpellFields,
// for their backend ids), with their text and where the last edit left the
// caret in it (a UTF-16 offset, -1 for none).
const spellCandidatesJS = `function (known) {
  const check = ` + spellFieldJS + `;
  const nodes = [], texts = [], fields = [], values = [];
  // same: nothing the contenteditables' markers depend on changed since the
  // last call (the document's mutations, focus, edits, the typing point of each checked editor and the
  // highlights), so the caller's result of it (known) still holds.
  let same = false;
  const spell = ` + spellKey + `;
  const hosts = [], typed = [];
  for (const host of document.querySelectorAll('[contenteditable]')) {
    if (!host.isContentEditable || (host.parentElement && host.parentElement.isContentEditable)) continue;
    const st = check(host);
    if (!st.on) continue;
    hosts.push([host, st]);
    typed.push(host, st.typing && st.typing.node, st.typing && st.typing.at);
  }
  if (spell && spell.obs) {
    if (spell.obs.takeRecords().length) spell.rev++;
    const hs = [];
    try { for (const [k, h] of CSS.highlights) { hs.push(k, h.type); for (const r of h) hs.push(r); } } catch (e) {}
    const cur = [spell.rev, document.activeElement, ...typed, ...hs];
    const last = spell.last;
    same = !!known && !!last && last.length === cur.length && cur.every((x, i) => x === last[i]);
    spell.last = cur;
  }
  for (const el of document.querySelectorAll('textarea, input')) {
    const st = check(el);
    if (!st.on) continue;
    fields.push(el);
    values.push({ text: el.value, typing: st.typing ? st.typing.at : -1 });
  }
  if (!same) for (const [host, st] of hosts) {
    const w = document.createTreeWalker(host, NodeFilter.SHOW_TEXT);
    for (let n = w.nextNode(); n; n = w.nextNode()) {
      const p = n.parentElement;
      if (!p || !p.isContentEditable || !p.spellcheck || !n.data.trim()) continue;
      nodes.push(n);
      texts.push({ text: n.data, typing: st.typing && st.typing.node === n ? st.typing.at : -1 });
    }
  }
  globalThis.__aclioSpellNodes = nodes;
  globalThis.__aclioSpellFields = fields;
  return { texts, values, same };
}`

// spellText is a text spellCandidatesJS found, typing its UTF-16 offset.
type spellText struct {
	Text   string `json:"text"`
	Typing int    `json:"typing"`
}

// spellTextRuns are Chrome's markers over t, in runes.
func spellTextRuns(t spellText) []markRun {
	if t.Typing < 0 {
		return cachedSpellRuns(t.Text)
	}
	return spellRuns([]rune(t.Text), runeOffset(t.Text, t.Typing))
}

// spellRunsCache keeps the runs of texts with no word being typed, by text
// (as marksCache does for highlights), emptied when full.
var (
	spellRunsMu    sync.Mutex
	spellRunsCache = map[string][]markRun{}
)

const spellRunsMax = 5000

func cachedSpellRuns(text string) []markRun {
	spellRunsMu.Lock()
	runs, ok := spellRunsCache[text]
	spellRunsMu.Unlock()
	if ok {
		return runs
	}
	runs = spellRuns([]rune(text), -1)
	spellRunsMu.Lock()
	if len(spellRunsCache) >= spellRunsMax {
		clear(spellRunsCache)
	}
	spellRunsCache[text] = runs
	spellRunsMu.Unlock()
	return runs
}

// spellMarksCache is the last marks browserSpellMarks made per CDP session,
// reused while the page reports that nothing they depend on changed.
var spellMarksCache struct {
	sync.Mutex
	by map[playwright.CDPSession]map[int]markedText
}

// browserSpellMarks are the page's text markers (textMarksOf) with Chrome's
// spelling markers over the text of the contenteditables it has checked,
// and Chrome's markers over each checked <textarea>'s or <input>'s value
// by the field's backendDOMNodeId (its text is in its user agent shadow
// tree, out of the page's reach: vbufFromNodesFor puts them on the field's
// StaticText).
func browserSpellMarks(s playwright.CDPSession) (map[int]markedText, map[int]markedText) {
	spellMarksCache.Lock()
	prev, known := spellMarksCache.by[s]
	spellMarksCache.Unlock()
	var res struct {
		Result struct {
			Value struct {
				Texts  []spellText `json:"texts"`
				Values []spellText `json:"values"`
				Same   bool        `json:"same"`
			} `json:"value"`
		} `json:"result"`
	}
	if cdpSend(s, "Runtime.evaluate", map[string]any{
		"expression":    "(" + spellCandidatesJS + ")(" + strconv.FormatBool(known) + ")",
		"returnByValue": true,
	}, &res) != nil {
		spellMarksCache.Lock()
		delete(spellMarksCache.by, s)
		spellMarksCache.Unlock()
		return textMarksOf(s), nil
	}
	defer s.Send("Runtime.evaluate", map[string]any{"expression": "delete globalThis.__aclioSpellNodes; delete globalThis.__aclioSpellFields"}) //nolint:errcheck // best-effort cleanup
	var marks map[int]markedText
	if res.Result.Value.Same && known {
		marks = prev
	} else {
		var ranges [][3]int
		for i, t := range res.Result.Value.Texts {
			text := []rune(t.Text)
			for _, r := range spellTextRuns(t) {
				ranges = append(ranges, [3]int{i, utf16Offset(text, r.start), utf16Offset(text, r.end)})
			}
		}
		marks = textMarksWith(s, ranges)
		spellMarksCache.Lock()
		if spellMarksCache.by == nil {
			spellMarksCache.by = map[playwright.CDPSession]map[int]markedText{}
		}
		spellMarksCache.by[s] = marks
		spellMarksCache.Unlock()
	}
	var fields map[int]markedText
	if values := res.Result.Value.Values; len(values) > 0 {
		ids := spellFieldIDs(s)
		for i, v := range values {
			id, ok := ids[i]
			runs := spellTextRuns(v)
			if !ok || len(runs) == 0 {
				continue
			}
			if fields == nil {
				fields = map[int]markedText{}
			}
			fields[id] = markedText{text: v.Text, runs: runs}
		}
	}
	return marks, fields
}

// spellFieldIDsCache is the last backend ids per CDP session of the fields
// __aclioSpellFields held, reused while it holds the same connected elements.
var spellFieldIDsCache struct {
	sync.Mutex
	by map[playwright.CDPSession]map[int]int
}

func spellFieldIDs(s playwright.CDPSession) map[int]int {
	var same struct {
		Result struct {
			Value bool `json:"value"`
		} `json:"result"`
	}
	_ = cdpSend(s, "Runtime.evaluate", map[string]any{
		"expression": `(function () {
  const p = globalThis.__aclioSpellFieldsPrev, n = globalThis.__aclioSpellFields;
  globalThis.__aclioSpellFieldsPrev = n;
  return !!p && p.length === n.length && n.every((x, i) => x === p[i] && x.isConnected);
})()`,
		"returnByValue": true,
	}, &same)
	spellFieldIDsCache.Lock()
	ids, ok := spellFieldIDsCache.by[s]
	spellFieldIDsCache.Unlock()
	if ok && same.Result.Value {
		return ids
	}
	ids = backendIDsOf(s, "globalThis.__aclioSpellFields", "aclio-spellfields")
	spellFieldIDsCache.Lock()
	if spellFieldIDsCache.by == nil {
		spellFieldIDsCache.by = map[playwright.CDPSession]map[int]int{}
	}
	spellFieldIDsCache.by[s] = ids
	spellFieldIDsCache.Unlock()
	return ids
}

// fieldSpelling puts Chrome's markers over the text of the checked fields
// (by backendDOMNodeId) on the StaticText inside each, aligned as
// alignMarks does.
func fieldSpelling(b *vbuf, fields map[int]markedText) {
	if len(fields) == 0 {
		return
	}
	for i := range b.nodes {
		n := &b.nodes[i]
		if n.internal != "StaticText" || n.ax.Name == nil {
			continue
		}
		for p := n.parent; p >= 0; p = b.nodes[p].parent {
			if mt, ok := fields[b.nodes[p].ax.BackendNodeID]; ok {
				n.marks = withSpelling(n.marks, alignMarks(mt, strings.TrimSpace(n.ax.Name.Value)))
				break
			}
		}
	}
}

// fieldSpellRuns are Chrome's markers over field c's text (none when it
// doesn't check it, or a's screen readers don't hear them).
func fieldSpellRuns(a *announcer, c fieldCaret) []markRun {
	if !browserSpellOn(a) || !c.Spell || c.Protected || c.Rich {
		return nil
	}
	typing := -1
	if c.Typing >= 0 {
		typing = runeOffset(c.Text, c.Typing)
	}
	return spellRuns([]rune(c.Text), typing)
}

// misspelledBefore reports whether Chrome's checker marks the last
// character of before, the text up to the character just typed (after
// starts with it), which NVDA took as ending a word: the character is in a
// misspelled word that ends before the caret. A typed digit, which NVDA
// takes as ending a word, is part of Chrome's (then a word with a digit, at
// the caret, so not marked).
func misspelledBefore(before, after string) bool {
	b := []rune(before)
	if len(b) == 0 {
		return false
	}
	text := append(b, []rune(after)...)
	for _, w := range spellWords(text) {
		if w[0] < len(b) && w[1] >= len(b) {
			return w[1] == len(b) && !spelledRight(string(text[w[0]:w[1]]))
		}
	}
	return false
}

// caretSpelling reports whether Chrome's spell checker has a spelling
// marker on the character at the caret, for NVDA+F (browse: the browse mode
// cursor's, in the virtual buffer; otherwise the focused field's caret).
func caretSpelling(a *announcer, browse bool) bool {
	if !browserSpellOn(a) {
		return false
	}
	if browse {
		buf, err := vbufFor(a)
		if err != nil {
			return false
		}
		f, ok := segFormatAt(buf, a.nvda.line, a.nvda.offset)
		return ok && f.SpellingError
	}
	c := caretOf(a)
	if !c.OK {
		return false
	}
	if c.Rich {
		buf, err := buildVbuf(a.cdp, settingsOf(a), contentLangsOf(a), true, nvdaImages(a))
		if err != nil {
			return false
		}
		l, off, ok := richCaret(a, buf)
		if !ok {
			return false
		}
		f, ok := segFormatAt(buf, l, off)
		return ok && f.SpellingError
	}
	return spellingAt(fieldSpellRuns(a, c), caretEnd(c))
}

package session

import (
	"encoding/json"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
	"github.com/mxschmitt/playwright-go"
)

// Text markers as NVDA reads them while reading (speech's
// getFormatFieldSpeech): Chromium gives a run of text the "invalid"
// attribute ("spelling", "grammar") or "mark" from its document markers,
// which NVDA reads as invalid-spelling, invalid-grammar and marked format
// fields. Here they come from the page's CSS Custom Highlight API ranges, of
// type spelling-error, grammar-error, or another (a mark), and from
// Chrome's own spell checker (VoiceOver hears those too, as misspelled
// text), which the page can't see and is
// emulated (spellcheck.go): its spelling markers in the editable fields it
// has checked, a <textarea>'s and an <input>'s included. NVDA compares each
// run's markers with those where its speech last ended (its
// formatFieldAttributesCache, kept with the document like the containers):
// entering a spelling or grammar error it says "spelling error" / "grammar
// error", leaving one "out of spelling error" only moving by character or
// word (extraDetail); entering marked text "marked", leaving it "not marked".
// With reportSpellingErrors2's sound flag (NVDASettings.SpellingErrorReport
// sound or speechAndSound), entering an error plays NVDA's error sound
// (waves\textError.wav, a WaveFileCommand), recorded as textErrorSound,
// "(sound: text error)", as typing alerts record it: before "spelling
// error", or instead of it without the speech flag. "out of …" is said with
// either flag (_shouldReportOutOfError).

// textMarks are the markers over a run of text.
type textMarks struct {
	spelling, grammar, marked bool
	// chrome is set where Chrome's spell checker marks text a page grammar
	// highlight also covers: NVDA reads neither (marksAt drops it), but
	// VoiceOver's Chromium hands it each document marker on its own, so it
	// says misspelled (voSpellingRuns).
	chrome bool
}

// markRun is a run of a text node's text, in runes, with its markers.
type markRun struct {
	start, end int
	marks      textMarks
}

// textMarksJS finds the page's highlight ranges over each text node, as
// runs of its text with its whitespace collapsed as rendered: a character
// under a spelling-error highlight is a spelling error, under a
// grammar-error one a grammar error (under both, neither: Chromium's
// "spelling,grammar", which NVDA doesn't read), under another marked when
// it is neither. spell are Chrome's spelling markers (spellcheck.go), as
// [index in globalThis.__aclioSpellNodes, start, end] in UTF-16 units, taken
// as spelling-error highlights. It keeps the text nodes in
// globalThis.__aclioMarkNodes, in the order of its result, for their
// backend ids.
const textMarksJS = `function (spell) {
  const out = [], nodes = [];
  let hs = [];
  try { hs = [...CSS.highlights.values()]; } catch (e) { if (!spell || !spell.length) return out; }
  const flags = new Map();
  const spellNodes = globalThis.__aclioSpellNodes || [];
  for (const [i, s, e] of spell || []) {
    const n = spellNodes[i];
    if (!n) continue;
    if (!flags.has(n)) flags.set(n, new Uint8Array(n.data.length));
    const f = flags.get(n);
    for (let k = s; k < e && k < f.length; k++) f[k] |= 9; // 8: Chrome's own marker (VoiceOver hears it under a grammar one)
  }
  for (const h of hs) {
    const bit = h.type === 'spelling-error' ? 1 : h.type === 'grammar-error' ? 2 : 4;
    for (const r of h) {
      let range;
      try { range = document.createRange(); range.setStart(r.startContainer, r.startOffset); range.setEnd(r.endContainer, r.endOffset); } catch (e) { continue; }
      const root = range.commonAncestorContainer;
      const texts = [];
      if (root.nodeType === 3) texts.push(root);
      else {
        const w = document.createTreeWalker(root, NodeFilter.SHOW_TEXT);
        for (let n = w.nextNode(); n; n = w.nextNode()) if (range.intersectsNode(n)) texts.push(n);
      }
      for (const n of texts) {
        const s = n === range.startContainer ? range.startOffset : 0;
        const e = n === range.endContainer ? range.endOffset : n.data.length;
        if (!flags.has(n)) flags.set(n, new Uint8Array(n.data.length));
        const f = flags.get(n);
        for (let i = s; i < e && i < f.length; i++) f[i] |= bit;
      }
    }
  }
  for (const [n, f] of flags) {
    const ws = n.parentElement ? getComputedStyle(n.parentElement).whiteSpace : '';
    const keep = /pre|break-spaces/.test(ws);
    let text = '', fl = [];
    const chars = [...n.data];
    let at = 0, space = false;
    for (const ch of chars) {
      const v = f[at] || 0;
      at += ch.length;
      if (!keep && /\s/.test(ch)) {
        if (space) continue;
        space = true;
        text += ' '; fl.push(v);
        continue;
      }
      space = false;
      text += ch; fl.push(v);
    }
    const runs = [];
    for (let i = 0; i < fl.length;) {
      let j = i;
      while (j < fl.length && fl[j] === fl[i]) j++;
      if (fl[i]) runs.push([i, j, fl[i]]);
      i = j;
    }
    if (runs.length) { nodes.push(n); out.push({ text, runs }); }
  }
  globalThis.__aclioMarkNodes = nodes;
  return out;
}`

// markedText is a text node's text (whitespace collapsed) and its marker
// runs over it.
type markedText struct {
	text string
	runs []markRun
}

// marksCache is the last textMarksOf result per CDP session, reused while
// the page's marked text nodes and their markers are the same (the nodes
// are compared in the page, so a replaced node never matches).
var marksCache struct {
	sync.Mutex
	by map[playwright.CDPSession]marksCached
}

type marksCached struct {
	value any
	out   map[int]markedText
}

// textMarksOf is the page's marked text nodes by backendDOMNodeId (none
// when the page has no highlights, or on any failure). The page's marked
// nodes are walked in one call; their backend ids are looked up only when
// they or their markers changed since the last call.
func textMarksOf(s playwright.CDPSession) map[int]markedText {
	return textMarksWith(s, nil)
}

// textMarksWith is textMarksOf with Chrome's spelling markers spell (see
// textMarksJS) over the text nodes spellCandidatesJS kept.
func textMarksWith(s playwright.CDPSession, spell [][3]int) map[int]markedText {
	var res struct {
		Result struct {
			Value []struct {
				Text string  `json:"text"`
				Runs [][]int `json:"runs"`
			} `json:"value"`
		} `json:"result"`
	}
	arg := "null"
	if len(spell) > 0 {
		b, _ := json.Marshal(spell)
		arg = string(b)
	}
	if err := cdpSend(s, "Runtime.evaluate", map[string]any{
		"expression":    "(" + textMarksJS + ")(" + arg + ")",
		"returnByValue": true,
	}, &res); err != nil || len(res.Result.Value) == 0 {
		marksCache.Lock()
		delete(marksCache.by, s)
		marksCache.Unlock()
		return nil
	}
	const group = "aclio-textmarks"
	var same struct {
		Result struct {
			Value bool `json:"value"`
		} `json:"result"`
	}
	_ = cdpSend(s, "Runtime.evaluate", map[string]any{
		"expression": `(function () {
  const p = globalThis.__aclioMarkPrev, n = globalThis.__aclioMarkNodes;
  globalThis.__aclioMarkPrev = n;
  return !!p && p.length === n.length && n.every((x, i) => x === p[i] && x.isConnected);
})()`,
		"returnByValue": true,
	}, &same)
	marksCache.Lock()
	cached, ok := marksCache.by[s]
	marksCache.Unlock()
	if ok && same.Result.Value && reflect.DeepEqual(cached.value, res.Result.Value) {
		return cached.out
	}
	defer s.Send("Runtime.evaluate", map[string]any{"expression": "delete globalThis.__aclioMarkNodes"}) //nolint:errcheck // best-effort cleanup
	ids := backendIDsOf(s, "globalThis.__aclioMarkNodes", group)
	out := map[int]markedText{}
	for i, v := range res.Result.Value {
		backendID, found := ids[i]
		if !found {
			continue
		}
		mt := markedText{text: v.Text}
		for _, r := range v.Runs {
			if len(r) != 3 {
				continue
			}
			m := textMarks{spelling: r[2]&1 != 0, grammar: r[2]&2 != 0, marked: r[2]&4 != 0}
			if m.spelling && m.grammar {
				// "spelling,grammar": NVDA reads neither; VoiceOver still
				// hears Chrome's own spelling marker (bit 8) in it.
				m = textMarks{chrome: r[2]&8 != 0}
			} else if m.spelling || m.grammar {
				m.marked = false
			}
			if m != (textMarks{}) {
				mt.runs = append(mt.runs, markRun{start: r[0], end: r[1], marks: m})
			}
		}
		out[backendID] = mt
	}
	if len(out) == len(res.Result.Value) {
		marksCache.Lock()
		if marksCache.by == nil {
			marksCache.by = map[playwright.CDPSession]marksCached{}
		}
		marksCache.by[s] = marksCached{value: res.Result.Value, out: out}
		marksCache.Unlock()
	}
	return out
}

// backendIDsOf is the backendDOMNodeId of each node of the page's array
// expr, by index, its references held in object group group (released
// here).
func backendIDsOf(s playwright.CDPSession, expr, group string) map[int]int {
	defer s.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": group}) //nolint:errcheck // best-effort cleanup
	var props struct {
		Result []struct {
			Name  string `json:"name"`
			Value struct {
				ObjectID string `json:"objectId"`
			} `json:"value"`
		} `json:"result"`
	}
	var arr struct {
		Result struct {
			ObjectID string `json:"objectId"`
		} `json:"result"`
	}
	out := map[int]int{}
	if cdpSend(s, "Runtime.evaluate", map[string]any{"expression": expr, "objectGroup": group}, &arr) != nil || arr.Result.ObjectID == "" ||
		cdpSend(s, "Runtime.getProperties", map[string]any{"objectId": arr.Result.ObjectID, "ownProperties": true}, &props) != nil {
		return out
	}
	for _, p := range props.Result {
		i, err := strconv.Atoi(p.Name)
		if err != nil || p.Value.ObjectID == "" {
			continue
		}
		var node struct {
			Node struct {
				BackendNodeID int `json:"backendNodeId"`
			} `json:"node"`
		}
		if cdpSend(s, "DOM.describeNode", map[string]any{"objectId": p.Value.ObjectID}, &node) == nil && node.Node.BackendNodeID != 0 {
			out[i] = node.Node.BackendNodeID
		}
	}
	return out
}

// alignMarks puts a text node's marker runs over text, the text Chromium
// gives its StaticText (trimmed): its runs move by where text starts in
// the node's text, and are clipped to it. Text not found there (a CSS
// text-transform, say) gets none.
func alignMarks(mt markedText, text string) []markRun {
	i := strings.Index(mt.text, text)
	if i < 0 || len(mt.runs) == 0 {
		return nil
	}
	off := utf8.RuneCountInString(mt.text[:i])
	n := utf8.RuneCountInString(text)
	var out []markRun
	for _, r := range mt.runs {
		s, e := max(r.start-off, 0), min(r.end-off, n)
		if s < e {
			out = append(out, markRun{start: s, end: e, marks: r.marks})
		}
	}
	return out
}

// marksAt is the markers at rune offset i of node n's text.
func marksAt(buf *vbuf, n, i int) textMarks {
	for _, r := range buf.nodes[n].marks {
		if i >= r.start && i < r.end {
			m := r.marks
			m.chrome = false // NVDA reads neither marker there
			return m
		}
	}
	return textMarks{}
}

// formatCache is NVDA's format field cache for a document: the format
// where its speech last ended, once anything was read (seen). paraIndent
// is set for focused text (a rich text editor's), whose formatting has the
// paragraph's indentation; the virtual buffer's hasn't.
type formatCache struct {
	last       preset.TextFormat
	seen       bool
	paraIndent bool
}

// nodeFormatAt is the format of rune offset i of node n's text: the node's
// formatting (see textformat.go; none unless a setting reports it) with
// its markers there.
func nodeFormatAt(buf *vbuf, n, i int) preset.TextFormat {
	var f preset.TextFormat
	if p := buf.nodes[n].format; p != nil {
		f = *p
	}
	m := marksAt(buf, n, i)
	f.Marked, f.SpellingError, f.GrammarError = m.marked, m.spelling, m.grammar
	return f
}

// formatSpeech is what NVDA says (in loc) reading text formatted f after
// the speech cached in fc, which moves on to f.
func formatSpeech(loc *nvdalocale.Locale, buf *vbuf, fc *formatCache, f preset.TextFormat, extraDetail bool) []string {
	if !fc.paraIndent {
		f.FirstLineIndentMM = 0
	}
	var old *preset.TextFormat
	if fc.seen {
		old = &fc.last
	}
	out := preset.NVDAFormatChange(loc, buf.settings, old, f, extraDetail)
	fc.last, fc.seen = f, true
	return out
}

// formatPieces splits text segment s where its format changes: each
// piece's text and format.
func formatPieces(buf *vbuf, s vbufSeg) ([]string, []preset.TextFormat) {
	runes := []rune(s.text)
	if len(buf.nodes[s.node].marks) == 0 {
		return []string{s.text}, []preset.TextFormat{nodeFormatAt(buf, s.node, s.at)}
	}
	var texts []string
	var formats []preset.TextFormat
	start := 0
	for i := 1; i <= len(runes); i++ {
		if i == len(runes) || marksAt(buf, s.node, s.at+i) != marksAt(buf, s.node, s.at+start) {
			texts = append(texts, string(runes[start:i]))
			formats = append(formats, nodeFormatAt(buf, s.node, s.at+start))
			start = i
		}
	}
	return texts, formats
}

// segFormatAt is the format at rune offset off of line l, and whether
// there is text there (not a field, nor past the text).
func segFormatAt(buf *vbuf, l, off int) (preset.TextFormat, bool) {
	if l < 0 || l >= len(buf.lines) {
		return preset.TextFormat{}, false
	}
	pos := 0
	for _, s := range buf.lines[l].segs {
		if s.text == "" {
			continue
		}
		n := utf8.RuneCountInString(s.text)
		if off >= pos && off < pos+n {
			if s.field {
				return preset.TextFormat{}, false
			}
			return nodeFormatAt(buf, s.node, s.at+off-pos), true
		}
		pos += n + 1
	}
	return preset.TextFormat{}, false
}

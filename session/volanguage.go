package session

import (
	"fmt"
	"slices"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
	"github.com/agenticcliorchestra/aclio-go-browser/voiceoverlocale"
)

// VoiceOver Utility's Speech > Voices > "Detect Languages"
// (https://support.apple.com/guide/voiceover/cpvouspvoices/mac): "When
// VoiceOver recognizes the language of the text that it's reading, it
// automatically switches to a voice for that language." Chromium gives
// VoiceOver each element's language as AXLanguage
// (browser_accessibility_cocoa.mm's language, AXNode::GetLanguage), which is
// Blink's AXObject::Language: the element's lang attribute, inherited (not
// xml:lang), for the root <html lang>, the content-language, the first
// accept language. Apple states no default; it is
// taken to be on, as it commonly is (low-medium confidence; the preset's
// VoiceOverDetectLanguagesOff, SetVoiceOverDetectLanguages, turns it off).
//
// The text's language is found as for NVDA (nodeLang), except that only lang
// counts, not xml:lang: the nearest lang, else its document's own language (doclang.go: its
// content-language meta, its Content-Language header, the browser's accept
// language). Languages compare by their root ("fr" for "fr-CA"), against
// VoiceOver's own, Preset.VoiceOverLocale's ("en" with none, "pt" for
// "pt-BR", "zh" for both "zh-CN" and "zh-TW", so neither marks the other's
// text; Chromium's "iw" and "no" are "he" and "nb" too, voSameVoice). The emulation follows AXLanguage
// alone: French text with no lang is read in VoiceOver's voice, with no
// marker. That is an assumption (low confidence): Apple says "recognizes the
// language of the text", which may also mean recognizing it from the text
// itself, so a missing marker isn't proof of how a real VoiceOver behaves.
// VoiceOver's own wording (role
// words, hints, counts, its reports) stays in its own language.
//
// Apple prints no words for the switch: you hear another voice. The feed
// marks it, before the text, as "(voice: French)" (voWords' voiceChange,
// the language's English name), and "(voice: English)" as VoiceOver
// switches back to its own (English; the locale's language for a VoiceOver
// in another, "(voice: German)" for "de", where English text is marked
// instead). The marker is low confidence. Like the
// "(sound: …)" items it isn't speech: VO+Z doesn't repeat it, VO+Shift+C
// doesn't copy it (rememberVoiceOverSpeech), VoiceOver's punctuation leaves
// it as it is (speakVoiceOverSymbols), cutting VoiceOver off doesn't cut it
// (voCuttable), and a muted VoiceOver (votrackpad.go) has none, saying
// nothing to switch voices for. "Mute sound effects" keeps it: a voice
// isn't a sound effect. It is VoiceOver's item alone: NVDA's language
// switching (language.go) is apart from it.
//
// Where VoiceOver reads the page's text, the text is marked with its
// language: the VoiceOver cursor's items (moving, VO+A, VO+B, VO+Shift+W,
// the mouse, the trackpad; voSayItem), VO+L / VO+P / VO+S / VO+W
// (voCommandInLang), focus speech's name and value (voFocusLangs) and live
// regions (voLiveLangs).

// voVoicePrefix starts each of VoiceOver's voice changes in its feed.
var voVoicePrefix, _, _ = strings.Cut(voWords["voiceChange"], "%s")

// voVoiceMarker reports whether it is one of VoiceOver's voice changes
// ("(voice: French)"), which isn't speech.
func voVoiceMarker(it preset.Announcement) bool {
	return it.VoiceOver && !it.NVDA && strings.HasPrefix(it.Text, voVoicePrefix)
}

// SetVoiceOverDetectLanguages turns VoiceOver Utility's Speech > Voices >
// "Detect Languages" on or off for b (preset.Preset's
// VoiceOverDetectLanguagesOff; on by default). Off, VoiceOver reads all text
// in its own voice, and its feed has no voice changes.
func SetVoiceOverDetectLanguages(b *Browser, on bool) {
	if a := b.announcer; a != nil {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.voDetectLangsOff = !on
		if a.vo != nil {
			a.vo.voice = "" // its own voice, as it starts again
		}
	}
	b.voiceOverDetectLangsOff = !on
}

// voDetectsLanguages reports whether a's VoiceOver switches voices for the
// text's language.
func voDetectsLanguages(a *announcer) bool {
	return a != nil && !a.voDetectLangsOff
}

// SetVoiceOverLocale sets the language b's simulated VoiceOver speaks in (nil:
// English), as the Mac's system language: Chrome's words for it, and
// VoiceOver's own voice. Set it before StartAnnouncing for what is announced
// as that starts.
func SetVoiceOverLocale(b *Browser, l *voiceoverlocale.Locale) {
	if a := b.announcer; a != nil {
		a.mu.Lock()
		defer a.mu.Unlock()
		a.voLocale = l
		if a.vo != nil {
			a.vo.voice = "" // its own voice, the new language's
		}
	}
	b.voiceOverLocale = l
}

// VoiceOverLocale is the language b's simulated VoiceOver speaks in, nil for
// English.
func VoiceOverLocale(b *Browser) *voiceoverlocale.Locale {
	if b == nil {
		return nil
	}
	return b.voiceOverLocale
}

// voLocaleOf is the locale a's VoiceOver speaks in, nil for English or no a.
func voLocaleOf(a *announcer) *voiceoverlocale.Locale {
	if a == nil {
		return nil
	}
	return a.voLocale
}

// voOwnVoice is the language root of VoiceOver's own voice, its locale's:
// "en" with none, "pt" for "pt-BR", "zh" for "zh-CN" and "zh-TW".
func voOwnVoice(a *announcer) string {
	return langRoot(voiceoverlocale.Code(voLocaleOf(a)))
}

// voLangAliases are the languages Chromium's locales name otherwise than a
// page's lang does.
var voLangAliases = map[string]string{"he": "iw", "nb": "no", "tl": "fil"}

// voSameVoice reports whether language roots a and b are one language's.
func voSameVoice(a, b string) bool {
	canon := func(r string) string {
		if c, ok := voLangAliases[r]; ok {
			return c
		}
		return r
	}
	return canon(a) == canon(b)
}

// voVoiceOf is the voice a's VoiceOver reads item it in: "" for its own
// (its wording, or text in its language or of no known language), else the
// text language's root.
func voVoiceOf(a *announcer, it preset.Announcement) string {
	code := langRoot(it.VoiceOverLang)
	if code == "" || voSameVoice(code, voOwnVoice(a)) {
		return ""
	}
	return code
}

// voVoiceChange is the marker of a's VoiceOver switching to the voice of
// language root code ("" for its own): "(voice: French)".
func voVoiceChange(a *announcer, code string) string {
	if code == "" {
		code = voOwnVoice(a)
	}
	return fmt.Sprintf(voWords["voiceChange"], languageName(nil, code))
}

// voDetectLanguages puts VoiceOver's voice changes in items, an utterance
// it says: before each of its items whose voice (voVoiceOf) isn't the one
// it speaks in now, the change to it. Its sounds and pitch changes
// (voPitchMarker) change nothing. With
// Detect Languages off, items stay as they are.
func voDetectLanguages(a *announcer, items []preset.Announcement) []preset.Announcement {
	if !voDetectsLanguages(a) || a.vo == nil {
		return items
	}
	var out []preset.Announcement // nil until a change is put in
	for i, it := range items {
		if it.VoiceOver && !strings.HasPrefix(it.Text, "(sound: ") && !voNonSpeechMarker(it) {
			if v := voVoiceOf(a, it); v != a.vo.voice {
				if out == nil {
					out = append(make([]preset.Announcement, 0, len(items)+2), items[:i]...)
				}
				change := preset.Announcement{Text: voVoiceChange(a, v), VoiceOver: true, Own: true}
				if k := len(out) - 1; k >= 0 && voPitchMarker(out[k]) {
					// Ahead of the pitch change, which stays just before
					// the text it is for.
					out = append(out[:k], change, out[k])
				} else {
					out = append(out, change)
				}
				a.vo.voice = v
			}
		}
		if out != nil {
			out = append(out, it)
		}
	}
	if out == nil {
		return items
	}
	return out
}

// voPageMark starts a run of the page's text in VoiceOver's items, for
// sayVO: voPageMark+"fr" in French, voPageMark alone in no known language.
// It is a language change (langMark) to anything else that reads them.
const voPageMark = langMark + "\x00page:"

// voMarksText reports whether a's VoiceOver marks the page's text in what
// it reads (voInLang): for Detect Languages, or for its pronunciation
// substitutions (vopronunciation.go).
func voMarksText(a *announcer) bool {
	return voDetectsLanguages(a) || a != nil && voPronounces(a.voText)
}

// voInLang marks the runs of items that text reports as the page's text,
// in language code ("" for none known): voPageMark+code before, langItem("")
// after, for sayVO; the others are VoiceOver's own.
func voInLang(code string, items []string, text func(string) bool) []string {
	out := make([]string, 0, len(items)+2)
	in := false
	for _, it := range items {
		if t := text(it); t != in {
			if t {
				out = append(out, voPageMark+code)
			} else {
				out = append(out, langItem(""))
			}
			in = t
		}
		out = append(out, it)
	}
	if in {
		out = append(out, langItem(""))
	}
	return out
}

// voLangJS finds an element's or text node's language: its nearest lang
// (not xml:lang, which Blink's accessibility ignores) through shadow roots, else (lang "") its document's facts,
// as pageDOMOf reads them: its last content-language meta's first
// language, its URL, the browser's first accept language.
const voLangJS = `function () {
  const up = (n) => n.parentElement || (n.parentNode && n.parentNode.host) || null;
  for (let e = this.nodeType === 1 ? this : up(this); e; e = up(e)) {
    const v = ((e.getAttribute('lang') || '') + '').trim();
    if (v) return { lang: v };
  }
  const doc = this.ownerDocument || document;
  let meta = '';
  doc.querySelectorAll('meta[http-equiv]').forEach((m) => {
    if ((m.getAttribute('http-equiv') || '').trim().toLowerCase() !== 'content-language') return;
    const first = (m.getAttribute('content') || '').split(',')[0].trim();
    if (first) meta = first;
  });
  return { lang: '', meta, url: doc.URL, accept: (navigator.languages && navigator.languages[0]) || '' };
}`

// voLangGroup is the object group voBackendLang reads a node's language in.
const voLangGroup = "aclio-voiceover-lang"

// voBackendLang is the language of the node with backendDOMNodeId id, as
// nodeLang has it ("fr", "de_CH"), "" when it can't be read.
func voBackendLang(a *announcer, id int) string {
	if a == nil || a.cdp == nil || id == 0 {
		return ""
	}
	var out struct {
		Lang   string `json:"lang"`
		Meta   string `json:"meta"`
		URL    string `json:"url"`
		Accept string `json:"accept"`
	}
	// An object group of its own: VoiceOver's (voGroupName) may hold
	// objects its caller still uses.
	obj, err := resolveBackend(a.cdp, id, voLangGroup)
	if err != nil || obj == "" {
		return ""
	}
	defer a.cdp.Send("Runtime.releaseObjectGroup", map[string]any{"objectGroup": voLangGroup}) //nolint:errcheck // best-effort cleanup
	if callOn(a, obj, voLangJS, &out) != nil {
		return ""
	}
	if out.Lang != "" {
		return normalizeLang(out.Lang)
	}
	return docLanguage(out.Meta, contentLangsOf(a)(out.URL), out.Accept)
}

// voTreeLang is the language of t's node n (the nearest node with a DOM
// node of its own), "" with Detect Languages off or when unknown.
func voTreeLang(a *announcer, t *voTree, n int) string {
	if !voDetectsLanguages(a) {
		return ""
	}
	for n >= 0 && n < len(t.nodes) && t.nodes[n].backend == 0 {
		n = t.nodes[n].parent
	}
	if n < 0 || n >= len(t.nodes) {
		return ""
	}
	id := t.nodes[n].backend
	if l, ok := t.langs[id]; ok {
		return l
	}
	l := voBackendLang(a, id)
	if t.langs == nil {
		t.langs = map[int]string{}
	}
	t.langs[id] = l
	return l
}

// voItemInLang marks, in items, what the VoiceOver cursor says of t's node
// n, its text (its name, its text, a run of text) with n's language, for
// sayVO; its role words and states stay VoiceOver's own.
func voItemInLang(a *announcer, t *voTree, n int, items []string) []string {
	if !voMarksText(a) || n < 0 || n >= len(t.nodes) {
		return items
	}
	texts := map[string]bool{}
	for _, s := range []string{collapseSpace(t.nodes[n].name), voTreeText(t, n)} {
		if s != "" {
			texts[s] = true
		}
	}
	if t.nodes[n].role == "StaticText" && !voNbspRun(t.nodes[n].name) {
		// A run of no-break spaces' "space" is VoiceOver's own word
		// (voSpaceText), not the page's text in its language.
		if s := strings.TrimSpace(voStaticText(t, n)); s != "" {
			texts[s] = true
		}
	}
	isText := func(s string) bool { return texts[strings.TrimSpace(s)] }
	if !slices.ContainsFunc(items, isText) {
		return items
	}
	return voInLang(voTreeLang(a, t, n), items, isText)
}

// voSayItem says items, what the VoiceOver cursor says of t's node n
// (voSpeak), its text in n's language.
func voSayItem(a *announcer, t *voTree, n int, items []string) {
	sayVO(a, voItemInLang(a, t, n, items)...)
	voBrailleItem(a, t, n, items) // and shows it on the braille display, when on (vobraille.go)
}

// voCommandInLang marks, in items, what VO+L, VO+P, VO+S or VO+W (cmd "l",
// "p", "s", "w"; repeats the presses before) read at t's node n, the text
// in n's language: the line, paragraph or sentence, the word (spelled, its
// letters are VoiceOver's character names, in its own language, as VO+C's
// are). Its tones and its "misspelled" stay as they are.
func voCommandInLang(a *announcer, t *voTree, n int, cmd string, repeats int, items []string) []string {
	if !voMarksText(a) {
		return items
	}
	var isText func(string) bool
	switch cmd {
	case "l", "p", "s":
		isText = func(s string) bool { return !strings.HasPrefix(s, "(sound: ") && !strings.HasPrefix(s, voPitchItemMark) }
	case "w":
		if repeats%3 != 0 {
			return items
		}
		w := voFirstWord(voItemText(t, n))
		isText = func(s string) bool { return s == w }
	default:
		return items
	}
	if !slices.ContainsFunc(items, isText) {
		return items
	}
	return voInLang(voTreeLang(a, t, n), items, isText)
}

// voFocusLangs marks, in said (focus speech for fe), VoiceOver's items that
// are fe's name or value, or its active descendant's, with that element's
// language, and as the page's text (preset.Announcement's VoiceOverText).
func voFocusLangs(a *announcer, fe *preset.FocusedElement, said []preset.Announcement) {
	if !voMarksText(a) || fe == nil {
		return
	}
	detect := voDetectsLanguages(a)
	mark := func(id int, texts ...*string) {
		want := map[string]bool{}
		for _, p := range texts {
			if p != nil {
				if s := strings.TrimSpace(*p); s != "" {
					want[s] = true
				}
			}
		}
		if len(want) == 0 {
			return
		}
		lang, read := "", !detect || id == 0
		for i, it := range said {
			if !it.VoiceOver || it.VoiceOverLang != "" || !want[strings.TrimSpace(it.Text)] {
				continue
			}
			said[i].VoiceOverText = true
			if !read {
				lang, read = voBackendLang(a, id), true
			}
			said[i].VoiceOverLang = lang
		}
	}
	if ad := fe.ActiveDescendant; ad != nil {
		mark(ad.NodeID, ad.Name, ad.Value)
	}
	mark(fe.NodeID, fe.Name, fe.Value)
}

// liveLangOf is the nearest lang (not xml:lang) of batch b's node id, from
// the attributes the batch has, normalised; "" for none.
func liveLangOf(b liveBatch, id int) string {
	for seen := 0; id != 0 && seen < len(b.Nodes)+1; seen++ {
		n, ok := b.Nodes[id]
		if !ok {
			return ""
		}
		if n.Type == 1 {
			if v := strings.TrimSpace(n.Attrs["lang"]); v != "" {
				return normalizeLang(v)
			}
		}
		id = n.Parent
	}
	return ""
}

// voLiveLangs gives VoiceOver's items in said, a live region batch b's
// speech, its document's own language where no lang covers them
// (liveSpoken's Lang), for Detect Languages, and marks them as the page's
// text (preset.Announcement's VoiceOverText).
func voLiveLangs(a *announcer, b liveBatch, said []preset.Announcement) {
	if !voMarksText(a) {
		return
	}
	doc := ""
	for i, it := range said {
		if !it.VoiceOver {
			continue
		}
		said[i].VoiceOverText = true
		if it.VoiceOverLang != "" || !voDetectsLanguages(a) {
			continue
		}
		if doc == "" {
			doc = docLanguage(b.DocLang.Meta, contentLangsOf(a)(b.DocLang.URL), b.DocLang.Accept)
		}
		said[i].VoiceOverLang = doc
	}
}

// voPageItems marks, in items (what VoiceOver says of buffer node n), the
// ones that are n's name or text as the page's text, in n's language, as
// voItemInLang does for the tree.
//
// Only substitutions mark them here: VoiceOver's jumps (voMoveTo) said no
// language before, so Detect Languages alone leaves them as they were.
func voPageItems(a *announcer, buf *vbuf, n int, items ...string) []string {
	if a == nil || !voPronounces(a.voText) {
		return items
	}
	texts := map[string]bool{}
	add := func(s string) {
		if s = strings.TrimSpace(s); s != "" {
			texts[s] = true
		}
	}
	add(voNodeText(buf, n))
	add(buf.nodes[n].field.Name)
	add(buf.nodes[n].field.Content)
	isText := func(s string) bool { return texts[strings.TrimSpace(s)] }
	if !slices.ContainsFunc(items, isText) {
		return items
	}
	lang := ""
	if voDetectsLanguages(a) {
		lang = voBackendLang(a, buf.nodes[n].ax.BackendNodeID)
	}
	return voInLang(lang, items, isText)
}

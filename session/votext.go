package session

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// The rest of VoiceOver Utility's Verbosity > Text settings
// (https://support.apple.com/guide/voiceover/cpvouverbtext/mac), which the
// preset sets (preset.Preset's VoiceOverRepeatedPunctuation,
// VoiceOverRepeatedSpaces, VoiceOverIndentation, VoiceOverMovingCursor,
// VoiceOverMisspelled, VoiceOverNumbers) and the Verbosity rotor (VO+V)
// changes. Apple describes each but states neither its default nor the
// words VoiceOver says: each default keeps what was simulated before (low
// confidence), and the words are in voWords (low confidence).
//
//   - Repeated punctuation ("always, with a count, or a specific number of
//     times"), Repeated spaces ("as a count or sound effect, or … not")
//     and "Read numbers as" (Words or Digits) act on all VoiceOver reads
//     but its own wording, as its punctuation level does
//     (speakVoiceOverSymbols): With a Count says a run of two or more of
//     the same mark as "3 exclamation points", A Specific Number of Times
//     no more than voRepeatTimes of them (VoiceOver Utility's chosen
//     number isn't simulated); Speak Count says a run of two or more
//     spaces inside text as "4 spaces", Play Tone plays voSpacesTone there;
//     Digits says "123" as "1 2 3".
//   - Line Indentation ("the number of spaces and tabs, or … the level of
//     indentation (spoken or sounded)"): before the line the caret arrives
//     on in a field (or VoiceOver reads there by line), its leading white
//     space as "4 spaces" / "1 tab", "indent level 1" (a tab or
//     voIndentSpaces spaces a level: Customize Level isn't simulated), or
//     a tone for the level.
//   - "When moving the cursor": Speak Text to the Right of the Cursor says,
//     after an arrow in a field, the character to the right of the caret
//     (after a move past more than one character, a word move or Home /
//     End, the word there) instead of the text the caret passed; a line
//     move still says the line arrived on.
//   - "When encountering a misspelled word": Speak Attributes says
//     "misspelled" before a misspelled word VoiceOver reads (VO+arrows,
//     VO+A, VO+L / P / S / W) or the caret passes in a field;
//     Play Tone plays voMisspelledTone there; Change Pitch ("Lower the
//     pitch") puts the pitch marker "(lower pitch)" there, an item of its
//     own (voMisspelledPitch); Do Nothing adds nothing. A misspelled word is
//     text under a spelling marker, as VO+T's "misspelled" has it
//     (textmarks.go): Chromium hands VoiceOver the marker in its attributed
//     string (ax_platform_node_cocoa.mm): the page's own spelling-error
//     highlights, and Chrome's own spell checker's markers (spellcheck.go:
//     the same fields and timing as NVDA's, none with
//     preset.Preset's BrowserSpellcheckOff), in a <textarea>'s or
//     <input>'s text too (VO+L / P / S / W and the caret's echo there).
//     Chromium hands VoiceOver no grammar marker.
//
// NVDA's echo, symbol level and settings don't change.

// Sounds VoiceOver plays for the settings (the names are low confidence,
// like VoiceOver's other sounds).
const (
	voMisspelledTone = "(sound: misspelled tone)"
	voSpacesTone     = "(sound: spaces tone)"
	voIndentTone     = "(sound: indent level %d)"
)

// voRepeatTimes is how many marks of a run "a specific number of times"
// says; voIndentSpaces is the number of spaces an indentation level is
// (VoiceOver Utility lets the user choose both; low confidence).
const (
	voRepeatTimes  = 3
	voIndentSpaces = 4
)

// The pitch markers (voverbosity.go's voPitchMarks) stand in VoiceOver's
// text as these private-use runes, which the page's own text doesn't contain
// ("(lower pitch)" written on a page is just text); voSplitTones turns each
// into its marker, an item of its own.
const (
	voLinkPitchMark       = "\uE0A1"
	voMisspelledPitchMark = "\uE0A2"
)

// voTones are the sounds, and the pitch marks, that stand in VoiceOver's text
// for a setting: each is said as an item of its own (voSplitTones).
var voTones = []string{voLinkTone, voMisspelledTone, voSpacesTone, voLinkPitchMark, voMisspelledPitchMark}

// voToneItem is tone as the item it is said as: a pitch mark is its marker
// (voLinkPitch, voMisspelledPitch), a sound itself.
func voToneItem(tone string) string {
	switch tone {
	case voLinkPitchMark:
		return voPitchItem(voLinkPitch)
	case voMisspelledPitchMark:
		return voPitchItem(voMisspelledPitch)
	}
	return tone
}

// voSplitTones is s as items: each sound or pitch marker of voTones one of
// its own, the text around it as it is (trimmed when there is a sound).
func voSplitTones(s string) []string {
	out := voSplitMarks(s)
	for i, p := range out {
		out[i] = voToneItem(p)
	}
	return out
}

// voSplitMarks is voSplitTones with the pitch marks left as they stand in
// the text.
func voSplitMarks(s string) []string {
	out := []string{s}
	for _, tone := range voTones {
		var next []string
		for _, part := range out {
			if part == tone || !strings.Contains(part, tone) {
				next = append(next, part)
				continue
			}
			for i, p := range strings.Split(part, tone) {
				if i > 0 {
					next = append(next, tone)
				}
				if p = strings.TrimSpace(p); p != "" {
					next = append(next, p)
				}
			}
		}
		out = next
	}
	return out
}

// voCountOf is n of a thing VoiceOver counts: "1 space", "4 spaces" (the
// voWords keys one and many).
func voCountOf(n int, one, many string) string {
	w := voWords[many]
	if n == 1 {
		w = voWords[one]
	}
	return strconv.Itoa(n) + " " + w
}

// voSpaceRune reports whether r is a space that repeated spaces count.
func voSpaceRune(r rune) bool { return r == ' ' || r == ' ' }

// voPlural is a symbol's name for more than one of it ("exclamation
// points"); a name that is no noun ("plus", "less than") stays as it is.
func voPlural(name string) string {
	last := name[strings.LastIndexByte(name, ' ')+1:]
	switch {
	case last == "plus" || last == "equals" || last == "at" || last == "than" || last == "percent" || last == "minus":
		return name
	case strings.HasSuffix(name, "sis"):
		return strings.TrimSuffix(name, "sis") + "ses" // ellipsis
	case strings.HasSuffix(name, "sh") || strings.HasSuffix(name, "s") || strings.HasSuffix(name, "x"):
		return name + "es"
	}
	return name + "s"
}

// voOwnNumbers match the counts VoiceOver words itself, which "Read numbers
// as" leaves whole (they aren't text being read): "3 of 12", "12 items",
// "heading level 2", "row 3 column 4", and the counts of spaces and tabs.
var voOwnNumbers = regexp.MustCompile(`\b\d+ of \d+\b|\b(?:level|row|column) \d+\b|\b\d+ (?:items?|spaces?|tabs?)\b`)

// voDigits is text with each number of two or more digits said digit by
// digit ("1 2 3"), as "Read numbers as: Digits" has it, except VoiceOver's
// own counts (voOwnNumbers).
func voDigits(text string) string {
	spread := func(s string) string {
		rs := []rune(s)
		var out strings.Builder
		for i, r := range rs {
			out.WriteRune(r)
			if unicode.IsDigit(r) && i+1 < len(rs) && unicode.IsDigit(rs[i+1]) {
				out.WriteByte(' ')
			}
		}
		return out.String()
	}
	var out strings.Builder
	last := 0
	for _, m := range voOwnNumbers.FindAllStringIndex(text, -1) {
		out.WriteString(spread(text[last:m[0]]))
		out.WriteString(text[m[0]:m[1]])
		last = m[1]
	}
	out.WriteString(spread(text[last:]))
	return out.String()
}

// voRepeatedPunct is text with each run of two or more of the same mark
// VoiceOver names (voSymbols) as "Repeated punctuation" has it: With a
// Count its count and name, set off by spaces ("3 exclamation points"); A
// Specific Number of Times no more than voRepeatTimes of it; Always (the
// default) as written.
func voRepeatedPunct(lang preset.Language, text string, set preset.VoiceOverRepeatedPunctuation) string {
	if set == "" || set == preset.VoiceOverRepeatedPunctuationAlways {
		return text
	}
	rs := []rune(text)
	var out []rune
	for i := 0; i < len(rs); {
		j := i + 1
		for j < len(rs) && rs[j] == rs[i] {
			j++
		}
		name, ok := voSymbolName(lang, rs[i])
		switch {
		case !ok || j-i < 2:
			out = append(out, rs[i:j]...)
		case set == preset.VoiceOverRepeatedPunctuationTimes:
			out = append(out, rs[i:i+min(j-i, voRepeatTimes)]...)
		default:
			if len(out) > 0 && !unicode.IsSpace(out[len(out)-1]) {
				out = append(out, ' ')
			}
			out = append(out, []rune(strconv.Itoa(j-i)+" "+voPlural(name))...)
			if j < len(rs) && !unicode.IsSpace(rs[j]) {
				out = append(out, ' ')
			}
		}
		i = j
	}
	return string(out)
}

// voRepeatedSpaces is text with each run of two or more spaces inside it
// (text on both sides, so not a line's indentation) as "Repeated spaces"
// has it: Speak Count says "4 spaces" there, Play Tone voSpacesTone; Do
// Nothing (the default) leaves it as written.
func voRepeatedSpaces(text string, set preset.VoiceOverRepeatedSpaces) string {
	if set != preset.VoiceOverRepeatedSpacesCount && set != preset.VoiceOverRepeatedSpacesPlayTone {
		return text
	}
	rs := []rune(text)
	var out strings.Builder
	for i := 0; i < len(rs); {
		j := i
		for j < len(rs) && voSpaceRune(rs[j]) {
			j++
		}
		if j-i < 2 || i == 0 || j == len(rs) || unicode.IsSpace(rs[i-1]) || unicode.IsSpace(rs[j]) {
			out.WriteRune(rs[i])
			i++
			continue
		}
		out.WriteByte(' ')
		if set == preset.VoiceOverRepeatedSpacesCount {
			out.WriteString(voCountOf(j-i, "space", "spaces"))
		} else {
			out.WriteString(voSpacesTone)
		}
		out.WriteByte(' ')
		i = j
	}
	return out.String()
}

// voiceOverSpeech is text as VoiceOver speaks it in lang under s, as items:
// for the page's text (page) its pronunciation substitutions first
// (voPronounce), then its numbers (voDigits), repeated punctuation and
// spaces, then its punctuation level (voiceOverSymbols), each sound one item
// of its own (voSplitTones).
func voiceOverSpeech(lang preset.Language, text string, s voTextSettings, page bool) []string {
	var out []string
	for _, part := range voSplitMarks(text) {
		if slices.Contains(voTones, part) {
			out = append(out, voToneItem(part))
			continue
		}
		if page {
			part = voPronounce(part, s.pronunciations)
		}
		if s.numbers == preset.VoiceOverNumbersDigits {
			part = voDigits(part)
		}
		part = voRepeatedSpaces(voRepeatedPunct(lang, part, s.repeatedPunct), s.repeatedSpaces)
		pieces := voSplitTones(part)
		for _, p := range pieces {
			if p == voSpacesTone {
				out = append(out, p)
				continue
			}
			if p = voiceOverSymbols(lang, p, s.punctuation, s.punctGroups); len(pieces) > 1 {
				p = strings.TrimSpace(p)
			}
			out = append(out, p)
		}
	}
	return out
}

// voIndentation is what VoiceOver says, under s's "Line Indentation",
// before line for its leading white space: "1 tab 4 spaces" (Speak Spaces
// and Tabs), "indent level 2" (Speak Level: a tab or voIndentSpaces spaces
// a level), its tone (Play Level Tone); nothing for Do Nothing (the
// default), a line without any or a level of 0.
func voIndentation(s voTextSettings, line string) []string {
	if s.indentation == "" || s.indentation == preset.VoiceOverIndentationDoNothing {
		return nil
	}
	tabs, spaces := 0, 0
	rest := strings.TrimLeftFunc(line, func(r rune) bool {
		switch {
		case r == '\t':
			tabs++
		case voSpaceRune(r):
			spaces++
		default:
			return false
		}
		return true
	})
	if rest == "" || tabs+spaces == 0 {
		return nil // a blank line has no indentation
	}
	if s.indentation == preset.VoiceOverIndentationSpacesAndTabs {
		var parts []string
		if tabs > 0 {
			parts = append(parts, voCountOf(tabs, "tab", "tabs"))
		}
		if spaces > 0 {
			parts = append(parts, voCountOf(spaces, "space", "spaces"))
		}
		return []string{strings.Join(parts, " ")}
	}
	level := tabs + spaces/voIndentSpaces
	if level == 0 {
		return nil
	}
	if s.indentation == preset.VoiceOverIndentationLevelTone {
		return []string{strings.Replace(voIndentTone, "%d", strconv.Itoa(level), 1)}
	}
	return []string{voWords["indentLevel"] + " " + strconv.Itoa(level)}
}

// voRightOfCaret is what VoiceOver says after the caret moved to at in text
// with "When moving the cursor" at Speak Text to the Right of the Cursor:
// the character right of it when the caret passed one (passed), else the
// word starting there on its line (the character there when no word
// follows); nothing at the end of the text.
func voRightOfCaret(v voSpeech, text []rune, at, passed int, misspelled []markRun) []string {
	if at < 0 || at >= len(text) {
		return nil
	}
	if passed == 1 {
		return voMarkedText(v, text, at, at+1, misspelled)
	}
	end := at
	for end < len(text) && text[end] != '\n' {
		end++
	}
	line := string(text[at:end])
	w := voFirstWord(line)
	if w == "" {
		return voMarkedText(v, text, at, at+1, misspelled)
	}
	lo := at + utf8.RuneCountInString(line[:strings.Index(line, w)])
	return voMarkedText(v, text, lo, lo+utf8.RuneCountInString(w), misspelled)
}

// voMisspelledMark is what VoiceOver says before a misspelled word under
// s's "When encountering a misspelled word": "misspelled" (Speak
// Attributes), its tone (Play Tone), the pitch marker voMisspelledPitch,
// "(lower pitch)" (Change Pitch: "Lower the pitch"), else nothing.
func voMisspelledMark(s voTextSettings) string {
	switch s.misspelled {
	case preset.VoiceOverMisspelledSpeak:
		return voWords["misspelled"]
	case preset.VoiceOverMisspelledPlayTone:
		return voMisspelledTone
	case preset.VoiceOverMisspelledChangePitch:
		return voMisspelledPitchMark
	}
	return ""
}

// voSpellingRuns are the spelling error runs of runs (not grammar, nor
// marked text), Chrome's spelling markers under a grammar marker included
// (Chromium gives VoiceOver each document marker on its own).
func voSpellingRuns(runs []markRun) []markRun {
	var out []markRun
	for _, r := range runs {
		if r.marks.chrome {
			out = append(out, markRun{start: r.start, end: r.end, marks: textMarks{spelling: true}})
		} else if r.marks.spelling && !r.marks.grammar {
			out = append(out, r)
		}
	}
	return out
}

// voMarkMisspelled is text with mark (voMisspelledMark) before each
// misspelled run of it (runs in runes), at the start of its word.
func voMarkMisspelled(text string, runs []markRun, mark string) string {
	if mark == "" || len(runs) == 0 {
		return text
	}
	rs := []rune(text)
	at := map[int]bool{}
	for _, r := range runs {
		s := min(max(r.start, 0), len(rs))
		if s >= min(r.end, len(rs)) {
			continue
		}
		for s > 0 && voiceOverWordRune(rs[s-1]) {
			s--
		}
		at[s] = true
	}
	var out strings.Builder
	for i, r := range rs {
		if at[i] {
			if i > 0 && !unicode.IsSpace(rs[i-1]) {
				out.WriteByte(' ')
			}
			out.WriteString(mark + " ")
		}
		out.WriteRune(r)
	}
	return out.String()
}

// voClipRuns are runs within [lo, hi), moved to start at lo.
func voClipRuns(runs []markRun, lo, hi int) []markRun {
	var out []markRun
	for _, r := range runs {
		if s, e := max(r.start, lo), min(r.end, hi); s < e {
			out = append(out, markRun{start: s - lo, end: e - lo, marks: r.marks})
		}
	}
	return out
}

// voCollapseMarked is text with its white space collapsed (collapseSpace),
// with runs (its spelling runs, in runes) moved onto it.
func voCollapseMarked(text []rune, runs []markRun) (string, []markRun) {
	var out []rune
	var marked []bool
	space := false
	for i, r := range text {
		if unicode.IsSpace(r) {
			space = len(out) > 0
			continue
		}
		if space {
			out, marked = append(out, ' '), append(marked, false)
			space = false
		}
		out, marked = append(out, r), append(marked, spellingAt(runs, i))
	}
	var moved []markRun
	for i := 0; i < len(out); {
		j := i
		for j < len(out) && marked[j] == marked[i] {
			j++
		}
		if marked[i] {
			moved = append(moved, markRun{start: i, end: j, marks: textMarks{spelling: true}})
		}
		i = j
	}
	return string(out), moved
}

// voMarkedText is text[lo:hi] passed or read as voiceOverText says it,
// "misspelled" (or its tone) before a misspelled word in it when v says so
// (misspelled: text's spelling runs).
func voMarkedText(v voSpeech, text []rune, lo, hi int, misspelled []markRun) []string {
	lo, hi = min(max(lo, 0), len(text)), min(max(hi, 0), len(text))
	runs := voClipRuns(misspelled, lo, hi)
	mark := voMisspelledMark(v.text)
	if mark == "" || len(runs) == 0 {
		return voiceOverText(v, text[lo:hi])
	}
	if hi-lo == 1 {
		return append([]string{mark}, voiceOverText(v, text[lo:hi])...)
	}
	s := strings.TrimSpace(voMarkMisspelled(string(text[lo:hi]), runs, mark))
	return voSplitTones(s)
}

// voLineSpelling are the spelling error runs over lineText(buf.lines[l]),
// in runes, from its text segments' nodes' markers.
func voLineSpelling(buf *vbuf, l int) []markRun {
	var out []markRun
	pos := 0
	first := true
	for _, sg := range buf.lines[l].segs {
		if sg.text == "" {
			continue
		}
		if !first {
			pos++ // the space lineText joins them with
		}
		first = false
		n := utf8.RuneCountInString(sg.text)
		if !sg.field && sg.node >= 0 && sg.node < len(buf.nodes) {
			for _, r := range voSpellingRuns(buf.nodes[sg.node].marks) {
				if s, e := max(r.start-sg.at, 0), min(r.end-sg.at, n); s < e {
					out = append(out, markRun{start: pos + s, end: pos + e, marks: r.marks})
				}
			}
		}
		pos += n
	}
	return out
}

// voNoteMisspelled fills t's misspelled runs from the page's spelling
// markers, with Chrome's spell checker's over the contenteditables it has
// checked (browserSpellOn), when a's VoiceOver says anything for a
// misspelled word.
func voNoteMisspelled(a *announcer, t *voTree) {
	t.misspelledMark = voMisspelledMark(a.voText)
	if t.misspelledMark == "" || a.cdp == nil {
		return
	}
	var marks map[int]markedText
	if browserSpellOn(a) {
		marks, _ = browserSpellMarks(a.cdp)
	} else {
		marks = textMarksOf(a.cdp)
	}
	if len(marks) == 0 {
		return
	}
	t.misspelled = map[int][]markRun{}
	for i, nd := range t.nodes {
		if nd.role != "StaticText" || nd.backend == 0 {
			continue
		}
		if mt, ok := marks[nd.backend]; ok {
			if runs := voSpellingRuns(alignMarks(mt, collapseSpace(nd.name))); len(runs) > 0 {
				t.misspelled[i] = runs
			}
		}
	}
}

// voNbspRun reports whether s, a static text's name, is a run of no-break
// spaces (U+00A0) alone, other white space allowed around them: VoiceOver
// with Chrome stops on it as an item of its own and says "space"
// (voSpaceText). NHS.UK Frontend issue #2270
// (https://github.com/nhsuk/nhsuk-frontend/issues/2270, 21 Dec 2026):
// VoiceOver with Chrome on macOS "now announces 'space' for CSS ::before
// and ::after inserted non-breaking spaces" (`content: "\00a0"`), heard as
// "Heading level 2 [space] … Immediate action required: [space]", an
// `&nbsp;` in the HTML the same, because Chromium exposes them "as
// standalone static text nodes" where WebKit merges or ignores them (so
// Safari says nothing). Empty alt text (`content: "\00a0" / ""`) takes the
// text node away, so it isn't a stop. A single report naming no versions:
// medium-low confidence. A run of ordinary collapsible white space isn't
// one (Chromium leaves it out of the tree anyway). Only the VoiceOver
// cursor's text stops change: a heading's, link's or control's name, as
// Chromium computes it, still collapses the run (collapseSpace), and NVDA,
// reading its own buffer, is unchanged.
func voNbspRun(s string) bool {
	return strings.ContainsRune(s, '\u00a0') && strings.TrimSpace(s) == ""
}

// voSpaceText is a static text's name s as the VoiceOver cursor says it:
// white space collapsed (collapseSpace), a run of no-break spaces alone
// "space" (voNbspRun; voWords, which a locale can override). It is
// VoiceOver's only: collapseSpace, which NVDA and the snapshot use, is
// left as it is.
func voSpaceText(s string) string {
	if voNbspRun(s) {
		return voWords["space"]
	}
	return collapseSpace(s)
}

// voStaticText is static text n's text (white space collapsed, a run of
// no-break spaces alone "space": voSpaceText), with "misspelled" (or its
// tone) before each misspelled word when VoiceOver says so
// (voNoteMisspelled).
func voStaticText(t *voTree, n int) string {
	s := voSpaceText(t.nodes[n].name)
	return voMarkMisspelled(s, t.misspelled[n], t.misspelledMark)
}

// voMarkedSub is sub, a part of static text n's text, marked as
// voStaticText marks it.
func voMarkedSub(t *voTree, n int, sub string) string {
	runs := t.misspelled[n]
	if len(runs) == 0 {
		return sub
	}
	return voMarkMisspelled(sub, alignMarks(markedText{text: collapseSpace(t.nodes[n].name), runs: runs}, sub), t.misspelledMark)
}

// voFirstWordMisspelled is what VoiceOver says before w, the first word of
// item n VO-W reads, when it is misspelled (voMisspelledMark): w is looked
// for in the item's first static text (voTextNode).
func voFirstWordMisspelled(t *voTree, n int, w string) string {
	s := voTextNode(t, n)
	if s < 0 || len(t.misspelled[s]) == 0 {
		return ""
	}
	text := collapseSpace(t.nodes[s].name)
	i := strings.Index(text, w)
	if i < 0 {
		return ""
	}
	lo := utf8.RuneCountInString(text[:i])
	if len(voClipRuns(t.misspelled[s], lo, lo+utf8.RuneCountInString(w))) == 0 {
		return ""
	}
	return t.misspelledMark
}

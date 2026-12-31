package session

import (
	"fmt"
	"slices"
	"strings"
	"unicode"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// VoiceOver's Text Checker, its Find Next / Previous Text Issue commands
// and the rotor's Misspelled list in a text field VoiceOver interacts with,
// as Apple's "Find spelling and text formatting issues"
// (https://support.apple.com/guide/voiceover/vo14098/mac) describes them:
//
//   - "The rotor lists every misspelled word. Press VO-U, then press the
//     Left Arrow or Right Arrow key until you hear 'Misspelled.'" The rotor's
//     text units (vocontrol.go's voTextRotorUnits) end with Misspelled: the
//     field's misspelled words, by Chrome's spelling marker (the detection
//     VO-T and VO-Command-E use, voChromeMisspelled; voFieldText.misspelled
//     over the field's text). VO-Command-Down / Up and arrow-key Quick Nav's
//     Down / Up move VoiceOver's position to the next or previous one and say
//     it, the boundary sound past either end; VO-U's rotor menus list them
//     as "Misspelled menu".
//   - "Press Right Option-D (the default) to launch the Text Checker", with
//     Option-key commands on (vocommands.go's voOptionKeyCommand; a User
//     command set's assignment of the key wins). Interacting with a text
//     field, its menus open: "Use Left/Right Arrow to switch between the
//     Misspelled, Whitespace, and Capitalization menus", "Up/Down Arrow to
//     move through the issues in each menu", "Press Return to jump to an
//     issue and fix it". Return or Space moves the caret and VoiceOver's
//     position to the issue and says it as VO-W would; Escape or Fn-Tab
//     closes without moving. The issues are found afresh each time it opens,
//     so fixed ones "drop off the menus". Anywhere else VoiceOver plays its
//     not-found sound and says nothing.
//   - "You can also assign the Find Next Text Issue and Find Previous Text
//     Issue commands": keyless commands (preset.VoiceOverFindNextTextIssue
//     Command), which move VoiceOver's position to the next or previous issue
//     of any kind and say it, the not-found sound with none.
//
// Apple prints no spoken words for any of this: how an issue is said
// (voWords' textIssue…) is low confidence. NVDA hears none of it: these are
// VoiceOver's keys and menus.

// voTextIssue is one issue the Text Checker finds in a text field's text:
// its span [at, end) in runes and how it is said.
type voTextIssue struct {
	at, end int
	said    string
}

// voTextCheckerKinds are the Text Checker's menus, in Apple's order, by
// their voWords keys.
var voTextCheckerKinds = []string{"textCheckerMisspelled", "textCheckerWhitespace", "textCheckerCapitalization"}

// voTextMisspelled are the misspelled words of ft: its spelling runs
// (voSpellingRuns), each said as the word.
func voTextMisspelled(ft voFieldText) []voTextIssue {
	var out []voTextIssue
	for _, r := range voSpellingRuns(ft.misspelled) {
		at, end := min(max(r.start, 0), len(ft.text)), min(max(r.end, 0), len(ft.text))
		if at >= end {
			continue
		}
		out = append(out, voTextIssue{at: at, end: end, said: string(ft.text[at:end])})
	}
	return out
}

// voTextSpace reports whether r is white space within a line.
func voTextSpace(r rune) bool {
	return r != '\n' && r != '\r' && unicode.IsSpace(r)
}

// voTextWhitespace are text's white space issues: a run of spaces at the
// end of a line or of the text ("trailing space"), else a run of two or
// more ("double space"), else a space before , . ; : ! or ? ("space before
// <mark>"). A line of nothing but spaces has none.
func voTextWhitespace(text []rune) []voTextIssue {
	var out []voTextIssue
	for i := 0; i < len(text); {
		if !voTextSpace(text[i]) {
			i++
			continue
		}
		j := i
		for j < len(text) && voTextSpace(text[j]) {
			j++
		}
		lineStart := i == 0 || text[i-1] == '\n' || text[i-1] == '\r'
		lineEnd := j == len(text) || text[j] == '\n' || text[j] == '\r'
		switch {
		case lineStart && lineEnd:
		case lineEnd:
			out = append(out, voTextIssue{at: i, end: j, said: voWords["textIssueTrailingSpace"]})
		case j-i >= 2 && !lineStart:
			out = append(out, voTextIssue{at: i, end: j, said: voWords["textIssueDoubleSpace"]})
		case !lineStart && strings.ContainsRune(",.;:!?", text[j]):
			out = append(out, voTextIssue{at: i, end: j, said: fmt.Sprintf(voWords["textIssueSpaceBefore"], string(text[j]))})
		}
		i = j
	}
	return out
}

// voTextCapitalization are text's sentences starting with a lowercase
// letter: at the start of the text, or after . ! or ? and white space; the
// issue is the sentence's first word ("capitalization: the").
func voTextCapitalization(text []rune) []voTextIssue {
	var out []voTextIssue
	start := true // at the start of the text, before any but white space
	for i := 0; i < len(text); i++ {
		r := text[i]
		if unicode.IsSpace(r) {
			continue
		}
		if start || i > 0 && unicode.IsSpace(text[i-1]) && voSentenceEnd(text, i-1) {
			if unicode.IsLower(r) {
				j := i
				for j < len(text) && voiceOverWordRune(text[j]) {
					j++
				}
				if j == i {
					j = i + 1
				}
				out = append(out, voTextIssue{at: i, end: j, said: fmt.Sprintf(voWords["textIssueCapitalization"], string(text[i:j]))})
			}
		}
		start = false
	}
	return out
}

// voSentenceEnd reports whether the white space ending at rune offset i of
// text follows . ! or ?.
func voSentenceEnd(text []rune, i int) bool {
	for i >= 0 && unicode.IsSpace(text[i]) {
		i--
	}
	return i >= 0 && strings.ContainsRune(".!?", text[i])
}

// voTextIssuesOf are ft's issues for each of voTextCheckerKinds.
func voTextIssuesOf(ft voFieldText) [][]voTextIssue {
	return [][]voTextIssue{voTextMisspelled(ft), voTextWhitespace(ft.text), voTextCapitalization(ft.text)}
}

// voTextIssueItems are issues as a menu's items.
func voTextIssueItems(issues []voTextIssue) []voItem {
	var out []voItem
	for _, is := range issues {
		out = append(out, voItem{node: -1, text: is.said, name: is.said, span: [2]int{is.at, is.end}, textIssue: true})
	}
	return out
}

// voTextField is the text field VoiceOver interacts with and its text
// (voInteractedTextField, voFieldTextOf), and whether it has one whose
// text it reads: not a password field.
func voTextField(a *announcer) (*voTree, int, voFieldText, bool) {
	t, el, ok := voInteractedTextField(a)
	if !ok {
		return nil, -1, voFieldText{}, false
	}
	ft := voFieldTextOf(a, t, el, &voCursorOf(a).text)
	if !ft.ok || ft.protected {
		return nil, -1, voFieldText{}, false
	}
	return t, el, ft, true
}

// voTextRotorMisspelledList is the rotor menus' (VO-U's) Misspelled list
// while VoiceOver interacts with a text field, and whether it does.
func voTextRotorMisspelledList(a *announcer) (voList, bool) {
	if !slices.Contains(voTextRotorNames(a), voWords["rotorMisspelled"]) {
		return voList{}, false
	}
	l := voList{name: voWords["rotorMisspelled"]}
	if _, _, ft, ok := voTextField(a); ok {
		l.items = voTextIssueItems(voTextMisspelled(ft))
	}
	return l, true
}

// voTextMisspelledStep is VO-Command-Down / Up (or arrow-key Quick Nav's
// Down / Up) with the rotor on Misspelled: VoiceOver's position p in ft
// moves to the next (down) or previous misspelled word, which it says; past
// either end the boundary sound plays and p stays.
func voTextMisspelledStep(a *announcer, ft voFieldText, p *voTextPos, down bool) string {
	dir := map[bool]string{true: "next", false: "previous"}[down]
	if !ft.ok {
		return "VoiceOver couldn't read the text field: nothing was said."
	}
	if ft.protected {
		return "The text field is a password field: VoiceOver doesn't reveal its text, and nothing was said."
	}
	is, ok := voNextTextIssue(voTextMisspelled(ft), *p, down)
	if !ok {
		sayVO(a, voSoundBoundary)
		return "There is no " + dir + " misspelled word in the text field: " + voSoundPhrase(a, "VoiceOver plays its boundary sound", "VoiceOver says nothing") + ", and its position stayed."
	}
	p.read, p.at, p.end, p.line = true, is.at, is.end, false
	sayVO(a, voiceOverWordText(voSpeechOf(a), ft.text[is.at:is.end])...)
	return "VoiceOver read the " + dir + " misspelled word of the text field by the rotor's Misspelled list (its own position in the text; the caret didn't move)."
}

// voNextTextIssue is the issue of issues after (forward) or before
// VoiceOver's position p (the start of the text before it read any), as
// voGranularityNext steps through units, and whether there is one.
func voNextTextIssue(issues []voTextIssue, p voTextPos, forward bool) (voTextIssue, bool) {
	spans := make([][2]int, len(issues))
	for i, is := range issues {
		spans[i] = [2]int{is.at, is.end}
	}
	i := voGranularityNext(spans, p, 0, forward)
	if i < 0 {
		return voTextIssue{}, false
	}
	return issues[i], true
}

// voAllTextIssues are ft's issues of every kind in the text's order, one
// for each span (a misspelled word that starts a sentence once, as
// misspelled).
func voAllTextIssues(ft voFieldText) []voTextIssue {
	var all []voTextIssue
	for _, l := range voTextIssuesOf(ft) {
		for _, is := range l {
			if !slices.ContainsFunc(all, func(x voTextIssue) bool { return x.at == is.at && x.end == is.end }) {
				all = append(all, is)
			}
		}
	}
	slices.SortStableFunc(all, func(x, y voTextIssue) int {
		if x.at != y.at {
			return x.at - y.at
		}
		return x.end - y.end
	})
	return all
}

// voOpenTextChecker is Right Option-D (or the Commands menu's "Start the
// Text Checker"): interacting with a text field, VoiceOver's Text Checker
// opens on its Misspelled menu, saying "Misspelled menu" and the first
// issue ("No items in", "Misspelled menu" with none), as the rotor menus;
// anywhere else VoiceOver plays its not-found sound and says nothing.
func voOpenTextChecker(a *announcer) string {
	_, _, ft, ok := voTextField(a)
	if !ok {
		sayVO(a, voSoundNotFound)
		return "VoiceOver isn't interacting with a text field whose text it reads (VO+Shift+ArrowDown interacts with one): the Text Checker didn't open, and " + voSoundPhrase(a, "VoiceOver played its not-found sound", "VoiceOver said nothing") + ". " + voHandled
	}
	var lists []voList
	for i, issues := range voTextIssuesOf(ft) {
		lists = append(lists, voList{name: voWords[voTextCheckerKinds[i]], items: voTextIssueItems(issues)})
	}
	m := &voMenu{checker: true, url: a.page.URL(), lists: lists}
	a.vo.menu = m
	voFilter(m)
	sayVO(a, voMenuSpeech(a, m)...)
	return fmt.Sprintf("VoiceOver opened its Text Checker on the text field, on its %s menu (%s; Whitespace has %d, Capitalization %d): ArrowLeft / ArrowRight switch menus, ArrowUp / ArrowDown move through the issues, typing filters them, Return or Space jumps to the issue (the caret moves there), Escape closes. Keys go to it, not the page or NVDA. %s",
		m.lists[m.list].name, voCount(m), len(lists[1].items), len(lists[2].items), voHandled)
}

// voGoToTextIssue is Return or Space on issue it in the Text Checker (or
// the rotor menus' Misspelled list), named what: the caret and VoiceOver's
// position in the text field move to the issue, said as VO-W says the word
// there (a white space issue, which has no word, by its name).
func voGoToTextIssue(a *announcer, it voItem, what string) string {
	t, el, ft, ok := voTextField(a)
	if !ok {
		return what + " closed, but VoiceOver no longer interacts with the text field: nothing moved, and nothing was said."
	}
	at, end := it.span[0], it.span[1]
	if at < 0 || end > len(ft.text) || at >= end {
		return what + " closed, but the text field's text changed since: the issue is gone, nothing moved and nothing was said."
	}
	p := &voCursorOf(a).text
	p.read, p.at, p.end, p.line = true, at, end, false
	said := voFieldTextUnit(a, ft, at, "w", 0, false)
	if strings.TrimSpace(string(ft.text[at:end])) == "" || len(said) == 0 {
		said = []string{it.text}
	}
	sayVO(a, said...)
	if !voSetFieldSelection(a, t, el, ft, at, at) {
		return what + " closed and VoiceOver moved its position in the text field to the issue and said it, but couldn't move the caret there."
	}
	return what + " closed: the caret and VoiceOver's position in the text field moved to the issue, which VoiceOver said as VO+W would."
}

// voFindTextIssue is Find Next (forward) or Find Previous Text Issue: in a
// text field VoiceOver interacts with, its position moves to the next or
// previous issue of any kind the Text Checker finds after or before it,
// which it says by its name; with none (or off a text field) VoiceOver
// plays its not-found sound.
func voFindTextIssue(a *announcer, forward bool) string {
	dir := map[bool]string{true: "next", false: "previous"}[forward]
	notFound := func(why string) string {
		sayVO(a, voSoundNotFound)
		return why + ": " + voSoundPhrase(a, "VoiceOver played its not-found sound", "VoiceOver said nothing") + ", and nothing moved. " + voHandled
	}
	_, _, ft, ok := voTextField(a)
	if !ok {
		return notFound("VoiceOver isn't interacting with a text field whose text it reads (VO+Shift+ArrowDown interacts with one)")
	}
	p := &voCursorOf(a).text
	is, ok := voNextTextIssue(voAllTextIssues(ft), *p, forward)
	if !ok {
		return notFound("There is no " + dir + " text issue in the text field")
	}
	p.read, p.at, p.end, p.line = true, is.at, is.end, false
	sayVO(a, is.said)
	return "VoiceOver moved its position in the text field to the " + dir + " text issue and said it (the caret didn't move). " + voHandled
}

// voTextCheckerKeyless runs the Text Checker's keyless commands (desc) and
// reports what happened; false for another command.
func voTextCheckerKeyless(a *announcer, desc string) (string, bool) {
	switch desc {
	case preset.VoiceOverStartTextCheckerCommand:
		return voOpenTextChecker(a), true
	case preset.VoiceOverFindNextTextIssueCommand:
		return voFindTextIssue(a, true), true
	case preset.VoiceOverFindPreviousTextIssueCommand:
		return voFindTextIssue(a, false), true
	}
	return "", false
}

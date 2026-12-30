package session

import (
	"cmp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// VoiceOver Utility's Speech > Pronunciation
// (https://support.apple.com/guide/voiceover/cpvousppronun/mac): a list of
// substitutions, each a Text ("Words, acronyms, or symbols for which you
// have specified a pronunciation"), its Substitution ("Pronunciations you
// specified"), the Application it is for (always Google Chrome or All Apps
// here) and Ignore Case ("Ignore capitalization"). The preset's
// VoiceOverPronunciations sets them (SetVoiceOverPronunciations).
//
// They apply to the page's text VoiceOver reads (preset.Announcement's
// VoiceOverText): the VoiceOver cursor's items' names and text, VO+L / VO+P
// / VO+S and VO+W's word, focus speech's name and value, live regions, and
// the text a field echoes (a finished word, the text passed, pasted or
// deleted, the line arrived on), wherever the punctuation level applies,
// before it (voiceOverSpeech). VoiceOver's own wording (role words, states,
// hints, counts, its reports, the VO+F7 date) is left alone, as the
// punctuation level leaves it, and so is a single character named alone
// (VO+C, VO+W spelling, a typed character's echo).
//
// Apple doesn't say how Text is matched. It is taken to be whole words
// (medium confidence: VoiceOver's own dictionary and macOS's speech
// dictionaries work on words): a word entry matches where no letter, digit
// or mark adjoins it, case-sensitively unless Ignore Case; a symbol (an
// entry starting or ending with one) matches wherever it is, set off by
// spaces where a word adjoins it ("a&b" with "&" for "and": "a and b").
// Where entries overlap, the one starting first wins, then the longest. A
// substitution is said as given: it isn't matched again.
//
// Apple ships some entries ("Settings for how VoiceOver should pronounce
// certain emoticons, numbers, and abbreviations") but doesn't list them,
// so none is simulated by default. NVDA's speech, symbols and dictionaries
// are apart from it.

// voPronounces reports whether s has substitutions to make.
func voPronounces(s voTextSettings) bool { return len(s.pronunciations) > 0 }

// voPronounce is text, the page's text VoiceOver reads, with prons'
// substitutions made in it.
func voPronounce(text string, prons []preset.VoiceOverPronunciation) string {
	if len(prons) == 0 || text == "" {
		return text
	}
	type entry struct {
		text       []rune
		sub        string
		ignoreCase bool
	}
	var entries []entry
	for _, p := range prons {
		t := strings.TrimSpace(p.Text)
		sub := strings.TrimSpace(p.Substitution)
		if t == "" || sub == "" {
			continue
		}
		entries = append(entries, entry{[]rune(t), sub, p.IgnoreCase})
	}
	// The longest first, so it wins where entries start together.
	slices.SortStableFunc(entries, func(a, b entry) int { return cmp.Compare(len(b.text), len(a.text)) })
	rs := []rune(text)
	matches := func(e entry, i int) bool {
		n := len(e.text)
		if i+n > len(rs) {
			return false
		}
		if e.ignoreCase {
			if !strings.EqualFold(string(rs[i:i+n]), string(e.text)) {
				return false
			}
		} else if !slices.Equal(rs[i:i+n], e.text) {
			return false
		}
		// A word's edge doesn't run on into another word; a symbol's may.
		if voiceOverWordRune(e.text[0]) && i > 0 && voiceOverWordRune(rs[i-1]) {
			return false
		}
		if voiceOverWordRune(e.text[n-1]) && i+n < len(rs) && voiceOverWordRune(rs[i+n]) {
			return false
		}
		return true
	}
	var out strings.Builder
	changed := false
	for i := 0; i < len(rs); {
		k := slices.IndexFunc(entries, func(e entry) bool { return matches(e, i) })
		if k < 0 {
			out.WriteRune(rs[i])
			i++
			continue
		}
		e := entries[k]
		if i > 0 && voiceOverWordRune(rs[i-1]) {
			out.WriteByte(' ')
		}
		out.WriteString(e.sub)
		i += len(e.text)
		if i < len(rs) && voiceOverWordRune(rs[i]) {
			out.WriteByte(' ')
		}
		changed = true
	}
	if !changed {
		return text
	}
	return out.String()
}

// voSingleCharacter reports whether text is one character (an emoji's
// variation selector aside), which VoiceOver names alone.
func voSingleCharacter(text string) bool {
	return utf8.RuneCountInString(preset.VoiceOverPunctuationSymbol(strings.TrimSpace(text))) == 1
}

// voEchoInText marks, in echo (a field's echo, voiceOverEcho), the field's
// text it reads, from texts (the field's text before and after the key),
// as the page's text (voInLang), when a's VoiceOver has substitutions to
// make: a word, the text passed, pasted or deleted, the line. A single
// character's name, VoiceOver's words ("selected", "blank",
// "misspelled"), its counts and sounds stay its own.
func voEchoInText(a *announcer, echo []string, texts ...string) []string {
	if a == nil || !voPronounces(a.voText) {
		return echo
	}
	own := map[string]bool{"blank": true, voWords["misspelled"]: true}
	for _, w := range voiceOverSelectionWords {
		own[w] = true
	}
	isText := func(s string) bool {
		s = strings.TrimSpace(s)
		if s == "" || own[s] || voSingleCharacter(s) || strings.HasPrefix(s, "(sound: ") {
			return false
		}
		return slices.ContainsFunc(texts, func(t string) bool { return strings.Contains(t, s) })
	}
	if !slices.ContainsFunc(echo, isText) {
		return echo
	}
	return voInLang("", echo, isText)
}

// voMenuItemSaid is m's selected item as VoiceOver says it, its name (the
// page's text) with the substitutions made in it, the role words after it
// as they were. Menus of VoiceOver's own wording and its system choosers
// are left as they are.
func voMenuItemSaid(a *announcer, m *voMenu) string {
	text := voSelected(m)
	if text == "" || a == nil || m.kind == voHelpMenu || m.kind == voSoundsHelpMenu || m.kind == voCommandsMenu || m.kind == voFindCommandsMenu || m.system || m.activities || m.recognition || m.verbosity || m.actions != nil {
		return text
	}
	if !voPronounces(a.voText) {
		return text
	}
	name := m.lists[m.list].items[m.shown[m.sel]].name
	rest, ok := strings.CutPrefix(text, name)
	if name == "" || !ok {
		return text
	}
	return voPronounce(name, a.voText.pronunciations) + rest
}

// voMenuSpeech is voRotorMenuSpeech with the selected item's name pronounced.
func voMenuSpeech(a *announcer, m *voMenu) []string {
	out := voRotorMenuSpeech(m)
	if m.sel >= 0 {
		out[1] = voMenuItemSaid(a, m)
	}
	return out
}

// voItemSaid is it's text with the substitutions made in its name.
func voItemSaid(a *announcer, it voItem) string {
	if a == nil || !voPronounces(a.voText) || it.name == "" {
		return it.text
	}
	rest, ok := strings.CutPrefix(it.text, it.name)
	if !ok {
		return it.text
	}
	return voPronounce(it.name, a.voText.pronunciations) + rest
}

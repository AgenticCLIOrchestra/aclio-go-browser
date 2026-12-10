package preset

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// VoiceOverPunctuationAction is what a custom punctuation group does with a
// symbol, VoiceOver Utility's action pop-up menu ("choose Ignore, Replace,
// or Remove"; https://support.apple.com/guide/voiceover/vod1f1248b5e/mac).
type VoiceOverPunctuationAction string

const (
	// VoiceOverPunctuationIgnore leaves the symbol unnamed, as written:
	// "Some punctuation you set to Ignore may still be read, depending on
	// the language and voice" (how the voice reads it can't be written
	// down: low confidence).
	VoiceOverPunctuationIgnore VoiceOverPunctuationAction = "ignore"
	// VoiceOverPunctuationReplace says the entry's Replacement in the
	// symbol's place, set off by spaces as a name is.
	VoiceOverPunctuationReplace VoiceOverPunctuationAction = "replace"
	// VoiceOverPunctuationRemove drops the symbol ("Changing the action to
	// Remove can prevent this"), as None drops one.
	VoiceOverPunctuationRemove VoiceOverPunctuationAction = "remove"
)

// VoiceOverPunctuationActions returns every VoiceOverPunctuationAction, in
// VoiceOver Utility's order.
func VoiceOverPunctuationActions() []VoiceOverPunctuationAction {
	return []VoiceOverPunctuationAction{VoiceOverPunctuationIgnore, VoiceOverPunctuationReplace, VoiceOverPunctuationRemove}
}

// VoiceOverPunctuationEntry is one entry of a custom punctuation group: a
// symbol (one character) and its action, with the text VoiceOver says
// instead for Replace (Apple's example: "*" replaced with "star").
type VoiceOverPunctuationEntry struct {
	Symbol      string
	Action      VoiceOverPunctuationAction
	Replacement string
}

// VoiceOverPunctuationGroup is a custom punctuation group, VoiceOver
// Utility's Verbosity > Text > Punctuation > Customize: "Your custom group
// will inherit and include the punctuation entries from All, Some, or
// None" (Base; "" is Some). Its Entries change what the base level does
// with their symbols; every other symbol is spoken as at Base. Preset's
// VoiceOverPunctuation names the group to use it, and the Verbosity rotor's
// Punctuation list offers it after None.
type VoiceOverPunctuationGroup struct {
	Name    string
	Base    VoiceOverPunctuation
	Entries []VoiceOverPunctuationEntry
}

// VoiceOverPunctuationGroupOf is the group of groups named name, if any.
func VoiceOverPunctuationGroupOf(groups []VoiceOverPunctuationGroup, name VoiceOverPunctuation) (VoiceOverPunctuationGroup, bool) {
	for _, g := range groups {
		if g.Name == string(name) {
			return g, true
		}
	}
	return VoiceOverPunctuationGroup{}, false
}

// validateVoiceOverPunctuationGroups reports each problem of p's custom
// punctuation groups: an empty or duplicate name (or one of the built-in
// levels', or with leading or trailing white space), an unknown base, an
// entry whose symbol isn't one character (an emoji's variation selector
// aside), is a letter, digit or white space, or repeats one, an unknown
// action, Replace without a replacement.
func validateVoiceOverPunctuationGroups(p Preset) []error {
	var errs []error
	seen := map[string]bool{}
	for i, g := range p.VoiceOverPunctuationGroups {
		field := fmt.Sprintf("VoiceOverPunctuationGroups[%d]", i)
		switch name := strings.TrimSpace(g.Name); {
		case name == "":
			errs = append(errs, fmt.Errorf("%s: empty name", field))
		case slices.ContainsFunc(VoiceOverPunctuations(), func(l VoiceOverPunctuation) bool { return strings.EqualFold(string(l), name) }):
			errs = append(errs, fmt.Errorf("%s: name %q is a built-in punctuation level", field, g.Name))
		case name != g.Name:
			errs = append(errs, fmt.Errorf("%s: name %q has leading or trailing white space", field, g.Name))
		case seen[name]:
			errs = append(errs, fmt.Errorf("%s: duplicate name %q", field, g.Name))
		}
		seen[strings.TrimSpace(g.Name)] = true
		if g.Base != "" && !slices.Contains(VoiceOverPunctuations(), g.Base) {
			errs = append(errs, fmt.Errorf("%s: unknown base %q (all, some or none)", field, g.Base))
		}
		symbols := map[string]bool{}
		for j, e := range g.Entries {
			ef := fmt.Sprintf("%s.Entries[%d]", field, j)
			sym := VoiceOverPunctuationSymbol(e.Symbol)
			switch {
			case e.Symbol == "":
				errs = append(errs, fmt.Errorf("%s: empty symbol", ef))
			case utf8.RuneCountInString(sym) != 1:
				errs = append(errs, fmt.Errorf("%s: symbol %q is not one character", ef, e.Symbol))
			case strings.ContainsFunc(sym, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsSpace(r) }):
				errs = append(errs, fmt.Errorf("%s: symbol %q is not punctuation or a symbol", ef, e.Symbol))
			case symbols[sym]:
				errs = append(errs, fmt.Errorf("%s: duplicate symbol %q", ef, e.Symbol))
			}
			symbols[sym] = true
			switch {
			case !slices.Contains(VoiceOverPunctuationActions(), e.Action):
				errs = append(errs, fmt.Errorf("%s: unknown action %q (ignore, replace or remove)", ef, e.Action))
			case e.Action == VoiceOverPunctuationReplace && strings.TrimSpace(e.Replacement) == "":
				errs = append(errs, fmt.Errorf("%s: replace without replacement text", ef))
			}
		}
	}
	return errs
}

// VoiceOverPunctuationSymbol is symbol without a trailing emoji variation
// selector (U+FE0E or U+FE0F), as emoji are typed or pasted.
func VoiceOverPunctuationSymbol(symbol string) string {
	return strings.TrimRight(symbol, "\uFE0E\uFE0F")
}

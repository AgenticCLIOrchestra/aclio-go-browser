package session

import (
	_ "embed"
	"sort"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/nvdalocale"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's CLDR symbols: its "cldr" symbol dictionary ("Unicode Consortium data
// (including emoji)"), on by default (speech.symbolDictionaries), merged
// under symbols.dic by SpeechSymbolProcessor. Its English cldr.dic (see
// cldr/README.md: Unicode CLDR data, under the Unicode License, apart from
// NVDA's own text) names emoji and other characters, at level none, so they
// are spoken at every level: "✅ Saved" is "check mark button Saved", "🔍"
// "magnifying glass tilted left". Its entries of one character are symbols
// as symbols.dic's are (repeated four times or more: "4 party popper"); the
// longer ones (flags, skin tones, ZWJ sequences, keycaps) are matched
// longest first, as NVDA's multi-character symbols are. With
// NVDASettings.CLDRSymbols off (the dictionary left out of
// speech.symbolDictionaries) they aren't: symbols.dic's symbols alone are,
// as is a locale's (nvdalocale.WithoutCLDR), and an emoji stays as it is.

//go:embed cldr/cldr.dic
var cldrDic string

// cldrSymbols are cldr.dic's symbols that symbols.dic doesn't have (whose
// fields it sets first: it sets a replacement and a level for every symbol
// both have, and cldr.dic no preserve), with their fields as cldr.dic writes
// them, a field it leaves out defaulting to level all and preserve never.
// cldrOrder are their identifiers in cldr.dic's order, as NVDA's symbol
// pronunciation dialog lists them after symbols.dic's.
var cldrSymbols, cldrOrder = parseCLDR(cldrDic)

// cldrLevels and cldrPreserves are symbols.dic's level and preserve names.
var (
	cldrLevels    = map[string]symbolLevel{"none": symbolNone, "some": symbolSome, "most": symbolMost, "all": symbolAll, "char": symbolChar}
	cldrPreserves = map[string]symbolPreserve{"never": preserveNever, "always": preserveAlways, "norep": preserveNorep}
)

// parseCLDR reads a cldr.dic's symbols: section as SpeechSymbols.load does
// (identifier, replacement[, level[, preserve]][, # display name]; "-" for
// a field left out), leaving out what symbols.dic defines, and their
// identifiers in its order.
func parseCLDR(dic string) (map[string]speechSymbol, []string) {
	out := map[string]speechSymbol{}
	var order []string
	inSymbols := false
	for _, line := range strings.Split(strings.TrimPrefix(dic, "\ufeff"), "\n") {
		line = strings.TrimRight(line, "\r\n")
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if line == "symbols:" {
			inSymbols = true
			continue
		}
		if !inSymbols {
			continue
		}
		fields := strings.Split(line, "\t")
		if strings.HasPrefix(fields[len(fields)-1], "#") {
			fields = fields[:len(fields)-1]
		}
		if len(fields) < 2 || fields[0] == "" || fields[1] == "-" {
			continue
		}
		s := speechSymbol{replacement: fields[1], level: symbolAll, preserve: preserveNever}
		if len(fields) > 2 && fields[2] != "-" {
			l, ok := cldrLevels[fields[2]]
			if !ok {
				continue
			}
			s.level = l
		}
		if len(fields) > 3 && fields[3] != "-" {
			p, ok := cldrPreserves[fields[3]]
			if !ok {
				continue
			}
			s.preserve = p
		}
		if inSymbolsDic(fields[0]) {
			continue
		}
		if _, dup := out[fields[0]]; !dup {
			order = append(order, fields[0])
		}
		out[fields[0]] = s
	}
	return out, order
}

// inSymbolsDic is whether English's symbols.dic has symbol id.
func inSymbolsDic(id string) bool {
	if _, ok := nvdaSymbols[id]; ok {
		return true
	}
	if rs := []rune(id); len(rs) == 1 && brailleSymbol(rs[0]) != "" {
		return true
	}
	for _, m := range multiSymbols {
		if m.text == id {
			return true
		}
	}
	return false
}

// multiSymbol is a symbol of more than one character, as runes.
type multiSymbol struct {
	text []rune
	sym  speechSymbol
}

// multiByFirst are the symbols of more than one character (symbols.dic's
// and cldr.dic's) by their first character, each list longest first, as
// NVDA's expression tries them; multiByFirstNoCLDR symbols.dic's alone.
var (
	multiByFirst       = multiSymbolsByFirst(true)
	multiByFirstNoCLDR = multiSymbolsByFirst(false)
)

// multiSymbolsByFirst are the symbols of more than one character, cldr.dic's
// with cldr, by their first character, each list longest first.
func multiSymbolsByFirst(cldr bool) map[rune][]multiSymbol {
	out := map[rune][]multiSymbol{}
	add := func(text string, s speechSymbol) {
		rs := []rune(text)
		out[rs[0]] = append(out[rs[0]], multiSymbol{rs, s})
	}
	for _, m := range multiSymbols {
		add(m.text, m.sym)
	}
	for id, s := range cldrSymbols {
		if cldr && len([]rune(id)) > 1 {
			add(id, s)
		}
	}
	for _, l := range out {
		sort.Slice(l, func(i, j int) bool {
			if len(l[i].text) != len(l[j].text) {
				return len(l[i].text) > len(l[j].text)
			}
			return string(l[i].text) < string(l[j].text)
		})
	}
	return out
}

// matchMulti is the symbol of more than one character at rs[i], if any
// (cldr.dic's too with cldr).
func matchMulti(rs []rune, i int, cldr bool) (multiSymbol, bool) {
	by := multiByFirst
	if !cldr {
		by = multiByFirstNoCLDR
	}
next:
	for _, m := range by[rs[i]] {
		if i+len(m.text) > len(rs) {
			continue
		}
		for k, r := range m.text {
			if rs[i+k] != r {
				continue next
			}
		}
		return m, true
	}
	return multiSymbol{}, false
}

// cldrOn is whether NVDA's cldr symbol dictionary is on under set (nil:
// NVDA's defaults, where it is).
func cldrOn(set *preset.NVDASettings) bool {
	return set == nil || set.CLDRSymbols
}

// symbolLocale is loc as NVDA's symbol processing uses it under set: without
// its cldr.dic with the dictionary off.
func symbolLocale(loc *nvdalocale.Locale, set *preset.NVDASettings) *nvdalocale.Locale {
	if cldrOn(set) {
		return loc
	}
	return nvdalocale.WithoutCLDR(loc)
}

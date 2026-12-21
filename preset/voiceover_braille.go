package preset

import "strings"

// VoiceOver's braille display output (Preset.VoiceOverBraille).
//
// What is documented:
//   - Chromium on macOS gives VoiceOver an element's aria-braillelabel as
//     kAXBrailleLabelAttribute (AXBrailleLabel) and its
//     aria-brailleroledescription as kAXBrailleRoleDescriptionAttribute
//     (AXBrailleRoleDescription), each only when the attribute is set, as
//     it is (ax_platform_node_cocoa.mm). Nothing speaks them.
//   - The display shows the item in the VoiceOver cursor
//     (https://support.apple.com/guide/voiceover/vo15607/mac, vo15620,
//     vo15621); VoiceOver Utility > Verbosity > Braille has "Default
//     Braille Verbosity: High, Medium, or Low" (cpvouverbbraille).
//   - Status cells are optional (cpvoubrastatus): "General display status"
//     (dots 1 and 2 unread / read announcements, dots 7 and 8 panning) and
//     "Text style" (dots 1 and 2 bold / italic, dot 4 misspelled), on the
//     left by default.
//
// Apple prints no cell contents and no role abbreviations, so everything
// else here is low confidence, kept in this one table to be corrected: the
// line is the parts VoiceOver speaks of the item (High verbosity), joined
// by spaces, its sounds left out, the name and the role word replaced by
// the two attributes; one character is one cell (uncontracted, as
// VoiceOver's default); the display is VoiceOverBrailleCells cells wide;
// no status cells are shown. Known limit: on focus, only the focused element's
// own aria-braillelabel / aria-brailleroledescription are substituted, not
// those of the ancestor context VoiceOver speaks with it (a group's role
// word shows as VoiceOver says it, not as its braille role description).
var voBrailleTable = struct {
	cells     int    // the display's width in cells
	separator string // between the spoken parts
	sound     string // the prefix of a sound item, left out
}{cells: VoiceOverBrailleCells, separator: " ", sound: "(sound: "}

// VoiceOverBrailleCells is how many cells the simulated braille display
// shows at once (low confidence: a common 40-cell display).
const VoiceOverBrailleCells = 40

// VoiceOverBrailleSubstitutions is what VoiceOver's braille shows of fe in
// place of the words it speaks: its name (collapsed) by its BrailleLabel,
// and its role word by its BrailleRoleDescription, as AnnounceWith (with
// o) words fe; nil when fe has neither attribute. A role word is found as
// the one word AnnounceWith changes when the braille role description
// stands as fe's aria-roledescription.
func VoiceOverBrailleSubstitutions(fe *FocusedElement, lang Language, o VoiceOverOptions) map[string]string {
	if fe == nil || fe.BrailleLabel == "" && fe.BrailleRoleDescription == "" {
		return nil
	}
	sub := map[string]string{}
	if fe.BrailleRoleDescription != "" {
		spoken := AnnounceWith(fe, nil, lang, o)
		g := *fe
		d := fe.BrailleRoleDescription
		g.RoleDescription = &d
		shown := AnnounceWith(&g, nil, lang, o)
		if len(spoken) == len(shown) {
			for i := range spoken {
				if spoken[i] != shown[i] {
					sub[spoken[i]] = shown[i]
				}
			}
		}
	}
	if fe.BrailleLabel != "" {
		name := ""
		if fe.Name != nil {
			name = strings.Join(strings.Fields(*fe.Name), " ")
		}
		sub[name] = fe.BrailleLabel
	}
	return sub
}

// VoiceOverBrailleLine is the braille line VoiceOver shows for an item it
// speaks as spoken: the parts joined (voBrailleTable), sounds left out,
// each spoken word sub has replaced, once, by its braille. A braille label
// for an item that speaks no name (sub's "") comes first. "" when nothing
// is shown.
func VoiceOverBrailleLine(spoken []string, sub map[string]string) string {
	done := map[string]bool{}
	var parts []string
	for _, s := range spoken {
		t := strings.TrimSpace(s)
		if t == "" || strings.HasPrefix(t, voBrailleTable.sound) {
			continue
		}
		key := strings.Join(strings.Fields(t), " ")
		if b, ok := sub[key]; ok && key != "" && !done[key] {
			done[key] = true
			t = b
		}
		parts = append(parts, t)
	}
	if b, ok := sub[""]; ok && b != "" {
		parts = append([]string{b}, parts...)
	}
	return strings.Join(parts, voBrailleTable.separator)
}

// VoiceOverBrailleWindow is the cells of line the display shows from cell
// start (0-based): VoiceOverBrailleCells of them, fewer at its end.
func VoiceOverBrailleWindow(line string, start int) string {
	r := []rune(line)
	if start < 0 {
		start = 0
	}
	if start >= len(r) {
		return ""
	}
	end := min(start+voBrailleTable.cells, len(r))
	return string(r[start:end])
}

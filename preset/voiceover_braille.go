package preset

import (
	"strings"
	"unicode"
)

// VoiceOver's braille display output (Preset.VoiceOverBraille).
//
// What is documented:
//   - Chromium on macOS gives VoiceOver an element's aria-braillelabel as
//     kAXBrailleLabelAttribute (AXBrailleLabel) and its
//     aria-brailleroledescription as kAXBrailleRoleDescriptionAttribute
//     (AXBrailleRoleDescription), each only when the attribute is set, as
//     it is (ax_platform_node_cocoa.mm). Nothing speaks them.
//   - "By default, VoiceOver shows multiple items on a braille display and
//     not just where the VoiceOver cursor is focused": "text to the left
//     and right of the VoiceOver cursor". "In multi-item mode VoiceOver
//     raises dots 7 and 8 to indicate the position of the VoiceOver
//     cursor"; the text insertion point is "flashing dot 8 of the braille
//     cell directly before the cursor", dot 7 of the cell just after it.
//     "VoiceOver wraps long words that don't fit on the current braille
//     line to the next line, which is displayed after you pan", and the
//     display "pans when necessary to follow" the cursor, "even wrapping to
//     the previous or next line"
//     (https://support.apple.com/guide/voiceover/vo15607/mac, vo15620,
//     vo15621).
//   - VoiceOver Utility > Braille > Layout (cpvoubralayout): "Show multiple
//     items", "Use dots 7 and 8 to indicate VoiceOver cursor" and "Use word
//     wrap", each on by default (VoiceOverBrailleLayout); "If you unselect
//     [Show multiple items], only the item in the VoiceOver cursor is
//     shown". Its Auto Advance Duration isn't simulated.
//   - VoiceOver Utility > Verbosity > Braille has "Default Braille
//     Verbosity: High, Medium, or Low" (cpvouverbbraille).
//   - Status cells are optional (cpvoubrastatus): "General display status"
//     (dots 1 and 2 unread / read announcements, dots 7 and 8 panning) and
//     "Text style" (dots 1 and 2 bold / italic, dot 4 misspelled), on the
//     left by default.
//
// Apple prints no cell contents and no role abbreviations, so everything
// else here is low confidence, kept in this one table to be corrected: an
// item is the parts VoiceOver speaks of it (High verbosity), its text and
// role word, joined by spaces, its sounds left out, the name and the role
// word replaced by the two attributes (on focus, those of the ancestor
// context VoiceOver speaks with it too); the items side by side are joined
// by one blank cell; one character is one cell (uncontracted, as
// VoiceOver's default); the display is VoiceOverBrailleCells cells wide; no
// status cells are shown. The raised dots under the cells are given as a
// second row of Unicode braille patterns: cursor (dots 7-8) under each cell
// of the VoiceOver cursor's item, dot8 / dot7 for the insertion point's
// cells (shown still, not flashing, over the cursor's dots).
var voBrailleTable = struct {
	cells         int    // the display's width in cells
	separator     string // between an item's spoken parts
	itemSeparator string // between the items shown side by side
	sound         string // the prefix of a sound item, left out
	cursor        rune   // dots 7 and 8: under the VoiceOver cursor's cells
	dot7, dot8    rune   // the cells after and before the insertion point
}{cells: VoiceOverBrailleCells, separator: " ", itemSeparator: " ", sound: "(sound: ", cursor: '⣀', dot7: '⡀', dot8: '⢀'}

// VoiceOverBrailleCells is how many cells the simulated braille display
// shows at once (low confidence: a common 40-cell display).
const VoiceOverBrailleCells = 40

// VoiceOverBrailleLayout is VoiceOver Utility > Braille > Layout
// (https://support.apple.com/guide/voiceover/cpvoubralayout/mac), for
// Preset.VoiceOverBraille's display. The zero value is Apple's default:
// each of its options on.
type VoiceOverBrailleLayout struct {
	// SingleItem turns "Show multiple items" off ("Show items to the left
	// and right of the VoiceOver cursor on the braille display"): only the
	// item in the VoiceOver cursor is shown, without the dots 7-8 cursor.
	SingleItem bool
	// CursorDotsOff turns "Use dots 7 and 8 to indicate VoiceOver cursor"
	// off: the cursor's item isn't marked.
	CursorDotsOff bool
	// WordWrapOff turns "Use word wrap" off: a window of the display can
	// end inside a word, its rest shown after panning.
	WordWrapOff bool
}

// VoiceOverBrailleRow is a line of VoiceOver's braille display: the cells
// of the items on it (Line, one rune a cell), the VoiceOver cursor's item
// among them in cells From to To (0-based, To excluded; From == To when it
// isn't on the line), and the text insertion point before cell Insertion
// (-1 for none).
type VoiceOverBrailleRow struct {
	Line      string
	From, To  int
	Insertion int
}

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

// VoiceOverBrailleContextSubstitutions is VoiceOverBrailleSubstitutions for
// c, an ancestor VoiceOver speaks as context of the focused element, its
// braille attributes in its State: nil when it has neither.
func VoiceOverBrailleContextSubstitutions(c ContextItem, lang Language, o VoiceOverOptions) map[string]string {
	if c.State.BrailleLabel == "" && c.State.BrailleRoleDescription == "" {
		return nil
	}
	role, name := c.Role, c.Name
	return VoiceOverBrailleSubstitutions(&FocusedElement{Role: &role, Name: &name, AXState: c.State}, lang, o)
}

// VoiceOverBrailleLine is the braille VoiceOver shows for an item it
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

// VoiceOverBrailleItems is the line of items (each one's VoiceOverBrailleLine)
// shown side by side, items[cursor] the VoiceOver cursor's (-1 for none):
// the items joined (voBrailleTable), an empty one left out, no insertion
// point.
func VoiceOverBrailleItems(items []string, cursor int) VoiceOverBrailleRow {
	var b strings.Builder
	row := VoiceOverBrailleRow{Insertion: -1}
	at := 0
	for i, it := range items {
		if it == "" {
			continue
		}
		if b.Len() > 0 {
			b.WriteString(voBrailleTable.itemSeparator)
			at += len([]rune(voBrailleTable.itemSeparator))
		}
		n := len([]rune(it))
		if i == cursor {
			row.From, row.To = at, at+n
		}
		b.WriteString(it)
		at += n
	}
	row.Line = b.String()
	return row
}

// VoiceOverBrailleInsertion is row with the text insertion point in value,
// the text of the VoiceOver cursor's item (its first occurrence in the
// item's cells), before its caret'th character; row as it is when value
// isn't there or caret is out of it.
func VoiceOverBrailleInsertion(row VoiceOverBrailleRow, value string, caret int) VoiceOverBrailleRow {
	v := []rune(value)
	if len(v) == 0 || caret < 0 || caret > len(v) || row.From >= row.To {
		return row
	}
	item := []rune(row.Line)[row.From:row.To]
	for i := 0; i+len(v) <= len(item); i++ {
		if string(item[i:i+len(v)]) == value {
			row.Insertion = row.From + i + caret
			return row
		}
	}
	return row
}

// voBrailleEnd is where the display's window from cell start of r ends
// (excluded): VoiceOverBrailleCells cells on, fewer at r's end, and with
// word wrap before a word the window's end would split (one longer than the
// display is split).
func voBrailleEnd(r []rune, start int, wrap bool) int {
	end := min(start+voBrailleTable.cells, len(r))
	if !wrap || end >= len(r) || unicode.IsSpace(r[end]) || unicode.IsSpace(r[end-1]) {
		return end
	}
	for k := end - 1; k > start; k-- {
		if unicode.IsSpace(r[k]) {
			return k + 1
		}
	}
	return end
}

// VoiceOverBrailleWindows are the cells line's windows start at, as
// panning steps through them, with word wrap (wrap) or without: [0] for an
// empty line.
func VoiceOverBrailleWindows(line string, wrap bool) []int {
	r := []rune(line)
	starts := []int{0}
	for s := voBrailleEnd(r, 0, wrap); s < len(r); s = voBrailleEnd(r, s, wrap) {
		starts = append(starts, s)
	}
	return starts
}

// VoiceOverBrailleWindowAt is the start of the window of line (wrap as
// VoiceOverBrailleWindows) that cell is in: the display following it.
func VoiceOverBrailleWindowAt(line string, cell int, wrap bool) int {
	starts := VoiceOverBrailleWindows(line, wrap)
	at := starts[0]
	for _, s := range starts {
		if s <= cell {
			at = s
		}
	}
	return at
}

// VoiceOverBrailleWindow is the cells of line the display shows from cell
// start (0-based): VoiceOverBrailleCells of them, fewer at its end, ending
// before a word they would split with word wrap (wrap).
func VoiceOverBrailleWindow(line string, start int, wrap bool) string {
	r := []rune(line)
	if start < 0 {
		start = 0
	}
	if start >= len(r) {
		return ""
	}
	return string(r[start:voBrailleEnd(r, start, wrap)])
}

// VoiceOverBrailleShow is what the display shows of row from cell start,
// with layout l: its cells (VoiceOverBrailleWindow), and, when dots 7 and 8
// are raised under any of them, a second row after a newline, one rune
// under each cell (a space for none, trailing ones left out): the cursor's
// mark under each cell of the VoiceOver cursor's item (multi-item mode with
// the dots 7-8 indicator on), dot 8 under the cell before the insertion
// point and dot 7 under the cell after it (voBrailleTable).
func VoiceOverBrailleShow(row VoiceOverBrailleRow, start int, l VoiceOverBrailleLayout) string {
	shown := VoiceOverBrailleWindow(row.Line, start, !l.WordWrapOff)
	if start < 0 {
		start = 0
	}
	marks := make([]rune, voBrailleTable.cells)
	n, raised := len([]rune(shown)), false
	for i := range marks {
		c := start + i
		marks[i] = ' '
		if !l.SingleItem && !l.CursorDotsOff && c >= row.From && c < row.To && i < n {
			marks[i], raised = voBrailleTable.cursor, true
		}
		if row.Insertion >= 0 && c == row.Insertion-1 {
			marks[i], raised = voBrailleTable.dot8, true
		}
		if row.Insertion >= 0 && c == row.Insertion {
			marks[i], raised = voBrailleTable.dot7, true
		}
	}
	if !raised {
		return shown
	}
	return shown + "\n" + strings.TrimRight(string(marks), " ")
}

// VoiceOverBrailleCellsOf is the cells of a braille announcement's Text
// (VoiceOverBrailleShow), without the row of raised dots under them.
func VoiceOverBrailleCellsOf(text string) string {
	cells, _, _ := strings.Cut(text, "\n")
	return cells
}

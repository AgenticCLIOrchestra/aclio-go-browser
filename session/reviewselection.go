package session

import (
	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// NVDA+Alt+Home and NVDA+Alt+End (globalCommands' review_startOfSelection
// and review_endOfSelection) move the review cursor to the first or the
// last character of the selection and say it, as moving by character
// does; with nothing selected, "No selection". The selection is browse
// mode's in browse mode (the review cursor then reviews the document), and
// otherwise the focused field's (the review cursor then reviews the field,
// as setReviewPosition makes its object the navigator object).

// fieldSelectionJS is the focused text field's value and selection (start
// and end, in characters), or null when it has none to give.
const fieldSelectionJS = `function () {
  if (typeof this.selectionStart !== 'number' || typeof this.value !== 'string') return null;
  const chars = (s) => Array.from(s).length;
  return { value: this.value, start: chars(this.value.slice(0, this.selectionStart)), end: chars(this.value.slice(0, this.selectionEnd)) };
}`

// reviewToSelection moves the review cursor to the selection's first
// character (its last, end set) and says it.
func reviewToSelection(a *announcer, st *nvdaState, full *vbuf, end bool) (string, error) {
	const noSelection = "NVDA said there is no selection; the review cursor didn't move."
	mode := modeOf(st)
	if mode == action.NVDAModeBrowse || mode == action.NVDAModeNativeSelection || (mode == action.NVDAModeReview && st.before == action.NVDAModeBrowse) {
		sel := st.sel
		if sel == nil || sel.anchor == sel.active {
			messageNVDA(a, tr(a, "No selection"))
			return noSelection, nil
		}
		text, starts := flatText(full)
		s, e := selectionBounds(*sel)
		pos := s
		if end {
			pos = min(e, len(text)) - 1
			for pos > s && text[pos] == '\n' { // NVDA's text has no line break between blocks
				pos--
			}
		}
		l := lineAt(starts, pos)
		st.reviewMode, st.nav, st.reviewStale = reviewDocument, 0, false
		nvdaBrailleAutoTether(a, true) // the review cursor moves (api.setReviewPosition)
		withReview(st, func() {
			st.url = a.page.URL()
			setCursor(st, full, l, pos-starts[l])
		})
		sayNVDA(a, spellChar(a, []rune(lineText(full.lines[l])), pos-starts[l])...)
		return "NVDA's review cursor moved to the selection and read its character: focus, the page and the browse mode cursor didn't move.", nil
	}
	var fs *struct {
		Value      string `json:"value"`
		Start, End int
	}
	if err := callOnFocus(a, fieldSelectionJS, &fs); err != nil {
		return "", err
	}
	if fs == nil || fs.Start == fs.End || a.last == nil {
		messageNVDA(a, tr(a, "No selection"))
		return noSelection, nil
	}
	value := []rune(fs.Value)
	pos := fs.Start
	if end {
		pos = fs.End - 1
	}
	pos = max(0, min(pos, len(value)-1))
	// The field's lines, as object review reads it (fieldReviewText): its
	// line breaks and where it wraps.
	var wraps []int
	if c := caretOf(a); c.OK && c.Text == fs.Value {
		wraps = c.Wraps
	}
	line, off := fieldReviewPos(value, wraps, pos)
	st.reviewMode, st.nav, st.reviewStale = reviewObject, a.last.NodeID, false
	st.review = cursorState{line: line, offset: off, url: a.page.URL()}
	l := fieldLines(value, wraps)[line]
	sayNVDA(a, spellChar(a, value[l.start:l.end], off)...)
	return "NVDA's review cursor moved to the selection in the field and read its character: focus and the caret didn't move.", nil
}

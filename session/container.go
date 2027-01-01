package session

import (
	"unicode/utf8"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA's container keys in browse mode (browseMode's
// script_moveToStartOfContainer and script_movePastEndOfContainer, with
// virtualBuffers' getEnclosingContainerRange): "<" (Shift+,) moves to the
// start of the innermost container around the cursor, "," just past its
// end. A container is a field NVDA presents as one (a list, table, block
// quote, frame, named grouping or region, article when reported, …; lists,
// tables, block quotes and frames even with their reporting off) or a
// landmark. The line it lands on is read as a focus change reads it.

// enclosingContainer is the innermost container around the cursor's
// character, false when there is none.
func enclosingContainer(buf *vbuf, st *nvdaState) (int, bool) {
	s, ok := segAt(buf, st.line, st.offset)
	if !ok {
		return 0, false
	}
	set := nvdaSettingsOf(st)
	set.ReportBlockQuotes, set.ReportTables, set.ReportLists, set.ReportFrames = true, true, true, true
	for n := s.node; n >= 0; n = buf.nodes[n].parent {
		f := buf.nodes[n].field
		if buf.nodes[n].ax.Ignored {
			continue
		}
		if preset.NVDABrowseCategory(&set, f) == preset.BrowseContainer || isLandmark(f) {
			return n, true
		}
	}
	return 0, false
}

// isLandmark reports whether f is a landmark to NVDA (its landmark
// attribute): a landmark role, a form (named or not: Chromium gives every
// kForm node the xml-roles "form"), or a named region.
func isLandmark(f preset.BrowseField) bool {
	switch f.Role {
	case "banner", "complementary", "contentinfo", "form", "main", "navigation", "search":
		return true
	case "region":
		return f.Name != ""
	}
	return false
}

// containerKey moves to the start of the container around the cursor
// (start) or just past its end, and reads the line there; "Not in a
// container" outside one, and "Bottom" past the end when the container
// ends the document (the cursor then on its last character).
func containerKey(a *announcer, buf *vbuf, start bool) {
	st := a.nvda
	n, ok := enclosingContainer(buf, st)
	if !ok {
		messageNVDA(a, tr(a, "Not in a container"))
		return
	}
	first, end, ok := nodeSpan(buf, n)
	if !ok {
		messageNVDA(a, tr(a, "Not in a container"))
		return
	}
	to := first
	if !start {
		var past bool
		to, past = positionAfter(buf, end)
		if !past {
			messageNVDA(a, tr(a, "Bottom"))
		}
	}
	items, stack := speakSegsMarks(localeOf(a), buf, buf.lines[to.line].segs, nodesOf(buf, st.stack), preset.BrowseQuickNav, &st.cell, &st.format)
	sayNVDA(a, items...)
	st.stack = backendIDs(buf, stack)
	setCursor(st, buf, to.line, to.offset)
}

// positionAfter is the first character after end (a segment's end), on the
// next line when end ends its line; false at the end of the document, with
// the document's last character.
func positionAfter(buf *vbuf, end bufPos) (bufPos, bool) {
	text := []rune(lineText(buf.lines[end.line]))
	if end.offset < len(text) {
		return bufPos{end.line, min(end.offset+1, len(text)-1)}, true // past the space after the segment
	}
	if end.line+1 < len(buf.lines) {
		return bufPos{end.line + 1, 0}, true
	}
	last := len(buf.lines) - 1
	return bufPos{last, max(0, utf8.RuneCountInString(lineText(buf.lines[last]))-1)}, false
}

// containerKeyOf reports whether k is "," (false) or "<" / Shift+, (true),
// and whether it is one of them.
func containerKeyOf(k key) (start, ok bool) {
	if k.ctrl || k.alt || k.meta || k.nvda {
		return false, false
	}
	switch {
	case k.base == "<", k.base == "," && k.shift:
		return true, true
	case k.base == ",":
		return false, true
	}
	return false, false
}

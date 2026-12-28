package session

import (
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

func TestParseKey(t *testing.T) {
	for in, want := range map[string]key{
		"h":                    {base: "h"},
		"H":                    {base: "h", shift: true},
		"Shift+H":              {base: "h", shift: true},
		"NVDA+S":               {base: "s", nvda: true}, // speech mode, not NVDA+Shift+S
		"NVDA+Shift+S":         {base: "s", nvda: true, shift: true},
		"Control+C":            {base: "c", ctrl: true},
		"NVDA+Control+V":       {base: "v", nvda: true, ctrl: true}, // the Speech settings, not NVDA+Control+Shift+V
		"Alt+F":                {base: "f", alt: true},
		"Alt":                  {base: "Alt"},               // Windows' Alt alone (Chrome's app menu button)
		"Option":               {base: "Alt", option: true}, // the Mac's Option alone
		"Opt":                  {base: "Alt", option: true},
		"Control+Home":         {base: "Home", ctrl: true},
		"NVDA+Space":           {base: "Space", nvda: true},
		"Insert+ArrowDown":     {base: "ArrowDown", nvda: true},
		"CapsLock+Space":       {base: "Space", nvda: true},
		" ":                    {base: "Space"},
		"+":                    {base: "+"},
		"Shift++":              {base: "+", shift: true},
		"Tab":                  {base: "Tab"},
		"VO+U":                 {base: "u", vo: true}, // VoiceOver's own modifier, not NVDA's
		"VO+Shift+U":           {base: "u", vo: true, shift: true},
		"VO+Command+ArrowDown": {base: "ArrowDown", vo: true, cmd: true},
		"Fn+Tab":               {base: "Tab", fn: true},
		"VO+Command+H":         {base: "h", vo: true, cmd: true},
		"VO+Command+Shift+H":   {base: "h", vo: true, cmd: true, shift: true},
		"VO+Fn+ArrowLeft":      {base: "ArrowLeft", vo: true, fn: true}, // VO-Home is voFnArrow's, not parseKey's
		"VO+Q":                 {base: "q", vo: true},
		"VO+Shift+Q":           {base: "q", vo: true, shift: true},
	} {
		if got := parseKey(in); got != want {
			t.Errorf("parseKey(%q) = %+v, want %+v", in, got, want)
		}
	}
	// An unbound NVDA+ key reaches the page without the NVDA key.
	for in, want := range map[string]string{
		"NVDA+H":           "h", // not Shift+H
		"NVDA+h":           "h",
		"Insert+h":         "h",
		"CapsLock+h":       "h",
		"NVDA+Control+F":   "Control+F",
		"NVDA+Shift+Space": "Shift+Space",
		"NVDA+Shift++":     "Shift++",
		"NVDA++":           "+",
		"Control+F":        "Control+F",
		"H":                "H",
		"Insert":           "Insert",
		"+":                "+",
	} {
		if got := withoutNVDAKey(in); got != want {
			t.Errorf("withoutNVDAKey(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestArrowChord(t *testing.T) {
	for in, want := range map[string]string{
		"ArrowLeft+ArrowRight": "Left+Right",
		"ArrowRight+ArrowLeft": "Left+Right",
		"ArrowUp+ArrowDown":    "Down+Up",
		"ArrowRight+ArrowDown": "Down+Right",
		"ArrowLeft+ArrowUp":    "Left+Up",
		"ArrowLeft":            "",
		"Shift+ArrowLeft":      "",
		"ArrowLeft+ArrowLeft":  "",
	} {
		if got := arrowChord(in); got != want {
			t.Errorf("arrowChord(%q) = %q, want %q", in, got, want)
		}
	}
}

// Only a fragment changing on the same page moves VoiceOver's cursor; a
// first URL, another page or route, or the fragment dropped don't.
func TestFragmentMove(t *testing.T) {
	for _, c := range []struct {
		was, url, want string
		ok             bool
	}{
		{"http://x/a", "http://x/a#main", "main", true},
		{"http://x/a#top", "http://x/a#main", "main", true},
		{"http://x/a", "http://x/a#caf%C3%A9", "café", true},
		{"", "http://x/a#main", "", false},
		{"http://x/a#main", "http://x/a#main", "", false},
		{"http://x/a#main", "http://x/a", "", false},
		{"http://x/a", "http://x/b#main", "", false},
		{"http://x/a", "http://x/b", "", false},
	} {
		got, ok := fragmentMove(c.was, c.url)
		if got != c.want || ok != c.ok {
			t.Errorf("fragmentMove(%q, %q) = %q, %v; want %q, %v", c.was, c.url, got, ok, c.want, c.ok)
		}
	}
}

// NVDA's browse mode keeps its document, and its cursor, when only the
// URL's fragment changes; a fragment dropped, another page or a first URL
// is another document.
func TestFragmentMoveSameDocument(t *testing.T) {
	for _, c := range []struct {
		was, url string
		want     bool
	}{
		{"http://x/a", "http://x/a#main", true},
		{"http://x/a#top", "http://x/a#main", true},
		{"http://x/a#main", "http://x/a#main", true},
		{"http://x/a#main", "http://x/a#", true},
		{"http://x/a#main", "http://x/a", false},
		{"http://x/a", "http://x/b#main", false},
		{"http://x/a", "http://x/a?q=1#main", false},
		{"", "http://x/a#main", false},
	} {
		if got := sameDocument(c.was, c.url); got != c.want {
			t.Errorf("sameDocument(%q, %q) = %v, want %v", c.was, c.url, got, c.want)
		}
	}
}

func axn(id, parent string, role string, internal bool, name string, children ...string) cdpAXNode {
	n := cdpAXNode{NodeID: id, ParentID: parent, ChildIDs: children}
	typ := "role"
	if internal {
		typ = "internalRole"
	}
	n.Role = &struct {
		Type  string `json:"type"`
		Value string `json:"value"`
	}{typ, role}
	if name != "" {
		n.Name = &cdpName{Value: name}
	}
	return n
}

// The buffer breaks lines at block elements and keeps inline ones (text, a
// link) on one line; a long text wraps at 100 characters; a list is a
// container the lines inside it are in.
func TestVbufLines(t *testing.T) {
	long := "word "
	for len(long) < 150 {
		long += "word "
	}
	nodes := []cdpAXNode{
		axn("1", "", "RootWebArea", true, "", "2", "5", "7"),
		axn("2", "1", "paragraph", false, "", "3", "4"),
		axn("3", "2", "StaticText", true, "Read the"),
		axn("4", "2", "link", false, "terms", "41"),
		axn("41", "4", "StaticText", true, "terms"),
		axn("5", "1", "list", false, "", "6"),
		axn("6", "5", "listitem", false, "", "61"),
		axn("61", "6", "StaticText", true, "Apples"),
		axn("7", "1", "paragraph", false, "", "71"),
		axn("71", "7", "StaticText", true, long),
	}
	for i := range nodes {
		nodes[i].BackendNodeID = i + 1
	}
	display := map[int]string{2: "block", 5: "inline", 6: "block", 7: "list-item", 8: "inline", 9: "block"}
	buf := vbufFromNodes(nodes, pageDOM{display: display}, nil)
	var lines []string
	for _, l := range buf.lines {
		lines = append(lines, lineText(l))
	}
	if len(lines) != 4 || lines[0] != "Read the terms" || lines[1] != "Apples" {
		t.Fatalf("lines = %q", lines)
	}
	for _, l := range lines[2:] {
		if len([]rune(l)) > 100 {
			t.Errorf("line longer than 100: %q", l)
		}
	}
	if got := buf.nodes[buf.lines[1].segs[0].node].field; got.Role != "" {
		t.Errorf("text segment field = %+v", got)
	}
	if stack := buf.stackOf(buf.lines[1].segs[0].node); len(stack) != 1 || buf.nodes[stack[0]].field.Role != "list" || buf.nodes[stack[0]].field.Items != 1 {
		t.Errorf("Apples' stack = %v", stack)
	}
	items, _ := speakSegs(nil, buf, buf.lines[0].segs, nil, preset.BrowseCaret, nil)
	if want := []string{"Read the", "link", "terms"}; !reflect.DeepEqual(items, want) {
		t.Errorf("line 1 = %q, want %q", items, want)
	}
	items, stack := speakSegs(nil, buf, buf.lines[1].segs, nil, preset.BrowseCaret, nil)
	if want := []string{"list", "with 1 item", "Apples"}; !reflect.DeepEqual(items, want) {
		t.Errorf("line 2 = %q, want %q", items, want)
	}
	if items, _ := speakSegs(nil, buf, buf.lines[2].segs, stack, preset.BrowseCaret, nil); len(items) == 0 || items[0] != "out of list" {
		t.Errorf("line 3 = %q, want out of list first", items)
	}
	// A focus change or quick navigation leaves it silently (NVDA's
	// getTextInfoSpeech skips the exits for FOCUS and QUICKNAV).
	if items, _ := speakSegs(nil, buf, buf.lines[2].segs, stack, preset.BrowseQuickNav, nil); len(items) == 0 || slices.Contains(items, "out of list") {
		t.Errorf("line 3 by quick navigation = %q, want no out of list", items)
	}
	// Only the wrapped line goes on with its paragraph on the next line.
	var wraps []bool
	for _, l := range buf.lines {
		wraps = append(wraps, l.wraps)
	}
	if want := []bool{false, false, true, false}; !reflect.DeepEqual(wraps, want) {
		t.Errorf("wraps = %v, want %v", wraps, want)
	}

	// A maximum line length of 40 (virtualBuffers.maxLineLength) wraps the
	// long text more often, each line at most 40 characters; 0 is NVDA's
	// default, 100.
	for _, c := range []struct {
		max, lines, at int
	}{{40, 6, 40}, {0, 4, 100}, {1000, 3, 1000}, {preset.NVDAMaxLineLengthUnbounded, 3, 1000}} {
		set := preset.NVDADefaults()
		set.MaxLineLength = c.max
		buf := vbufFromNodes(nodes, pageDOM{display: display}, &set)
		if len(buf.lines) != c.lines {
			t.Errorf("max line length %d: %d lines, want %d", c.max, len(buf.lines), c.lines)
		}
		for _, l := range buf.lines {
			if n := len([]rune(lineText(l))); n > c.at {
				t.Errorf("max line length %d: line of %d characters: %q", c.max, n, lineText(l))
			}
		}
	}
	// NVDA 2027.2's 0 (NVDAMaxLineLengthUnbounded): lines aren't split by
	// length, however long (VBuf_getLineOffsets wraps only with
	// maxLineLength > 0), so a 1500 character paragraph is one line.
	longer := ""
	for range 300 {
		longer += "word "
	}
	nodes[len(nodes)-1] = axn("71", "7", "StaticText", true, longer)
	nodes[len(nodes)-1].BackendNodeID = len(nodes)
	set := preset.NVDADefaults()
	set.MaxLineLength = preset.NVDAMaxLineLengthUnbounded
	buf = vbufFromNodes(nodes, pageDOM{display: display}, &set)
	if len(buf.lines) != 3 || lineText(buf.lines[2]) != longer[:len(longer)-1] || buf.lines[2].wraps {
		t.Errorf("no limit: %d lines, last %d characters (wraps %v), want 3 and the whole paragraph", len(buf.lines), len([]rune(lineText(buf.lines[len(buf.lines)-1]))), buf.lines[len(buf.lines)-1].wraps)
	}
}

// When the page removes what the browse mode cursor is on, the cursor goes
// into the deepest of its old ancestors still there, at about the same
// place in it, as NVDA's VBufStorage_buffer_t::replaceSubtrees corrects
// its selection: the last item gone leaves it on the item before, in the
// list; a middle item gone, on the next; content above removed with it
// doesn't send it to whatever took its old line number. An anchor still
// there keeps its line, and a document's saved cursor is corrected too.
func TestBrowseCursorContentRemoved(t *testing.T) {
	page := func(removed ...string) *vbuf {
		all := []cdpAXNode{
			axn("1", "", "RootWebArea", true, "", "7", "2", "6"),
			axn("7", "1", "paragraph", false, "", "71"),
			axn("71", "7", "StaticText", true, "Cookie banner"),
			axn("2", "1", "list", false, "", "3", "4", "5"),
			axn("3", "2", "listitem", false, "", "31"),
			axn("31", "3", "StaticText", true, "Apples"),
			axn("4", "2", "listitem", false, "", "41"),
			axn("41", "4", "StaticText", true, "Pears"),
			axn("5", "2", "listitem", false, "", "51"),
			axn("51", "5", "StaticText", true, "Plums"),
			axn("6", "1", "paragraph", false, "", "61"),
			axn("61", "6", "StaticText", true, "After"),
		}
		gone := func(id string) bool { return slices.Contains(removed, id) || slices.Contains(removed, id[:1]) }
		var nodes []cdpAXNode
		for _, n := range all {
			if gone(n.NodeID) {
				continue
			}
			n.ChildIDs = slices.DeleteFunc(slices.Clone(n.ChildIDs), gone)
			n.BackendNodeID, _ = strconv.Atoi(n.NodeID)
			nodes = append(nodes, n)
		}
		display := map[int]string{1: "block", 7: "block", 2: "block", 3: "list-item", 4: "list-item", 5: "list-item", 6: "block"}
		return vbufFromNodes(nodes, pageDOM{display: display}, nil)
	}
	lineOf := func(buf *vbuf, text string) int {
		t.Helper()
		for l, ln := range buf.lines {
			if lineText(ln) == text {
				return l
			}
		}
		t.Fatalf("no line %q (%d lines)", text, len(buf.lines))
		return -1
	}
	inList := func(buf *vbuf, st *nvdaState) bool {
		s, ok := segAt(buf, st.line, st.offset)
		return ok && buf.isInside(s.node, buf.byBackend[2])
	}
	for _, c := range []struct {
		name, on   string
		offset     int
		removed    []string
		want       string
		wantOffset int
		wantInList bool
	}{
		// The list's relative offset (Plums' start) is past its end now:
		// its last character, the end of Pears.
		{"last item", "Plums", 2, []string{"5"}, "Pears", 4, true},
		// Pears' start in the list is Plums' start now.
		{"middle item", "Pears", 3, []string{"4"}, "Plums", 3, true},
		{"banner and item", "Plums", 0, []string{"7", "5"}, "Pears", 4, true},
		// Its anchor still there: on its line, whatever moved.
		{"anchor kept", "Pears", 2, []string{"7"}, "Pears", 2, true},
		{"after the list", "After", 1, []string{"5"}, "After", 1, false},
	} {
		old := page()
		st := &nvdaState{}
		setCursor(st, old, lineOf(old, c.on), c.offset)
		buf := page(c.removed...)
		check := func(how string, st *nvdaState) {
			t.Helper()
			fitCursor(st, buf)
			clampCursor(st, buf)
			if got := lineText(buf.lines[st.line]); got != c.want || st.offset != c.wantOffset || inList(buf, st) != c.wantInList {
				t.Errorf("%s%s: cursor on %q offset %d (in the list %v), want %q offset %d (%v)", c.name, how, got, st.offset, inList(buf, st), c.want, c.wantOffset, c.wantInList)
			}
		}
		saved := saveCursor(st)
		check("", st)
		// A document's cursor saved while another document had the focus
		// (a dialog's, kept in docCursors) is corrected the same way.
		other := &nvdaState{}
		loadCursor(other, saved)
		check(" (saved cursor)", other)
		// Nothing more removed: it stays.
		line, offset := st.line, st.offset
		fitCursor(st, buf)
		clampCursor(st, buf)
		if st.line != line || st.offset != offset {
			t.Errorf("%s: cursor moved to %d:%d on a second rebuild, want %d:%d", c.name, st.line, st.offset, line, offset)
		}
	}
	// The path runs from the root to the cursor's text; with none there is
	// nothing to correct.
	old := page()
	path := cursorPath(old, lineOf(old, "Plums"), 0)
	if len(path) == 0 || path[0].id != 1 || path[len(path)-1].id != 51 {
		t.Fatalf("path = %+v, want the root first and Plums' text last", path)
	}
	if _, _, ok := correctedCursor(page(), nil, 0); ok {
		t.Errorf("correctedCursor with no path: ok")
	}
}

func TestInsertForNVDAKey(t *testing.T) {
	for in, want := range map[string]string{"NVDA+h": "Insert+h", "nvda+Control+F": "Insert+Control+F", "NVDA++": "Insert++", "Tab": "Tab", "Control+F": "Control+F", "NVDA": "Insert", "Insert": "Insert"} {
		if got := insertForNVDAKey(nil, in); got != want {
			t.Errorf("insertForNVDAKey(%q) = %q, want %q", in, got, want)
		}
	}
	// The first NVDA key there is (getNVDAModifierKeys): the numpad's Insert
	// gives the page Insert too; Caps Lock alone is CapsLock.
	st := &nvdaState{settings: preset.NVDADefaults()}
	st.settings.InsertNVDAKey = false
	if got := insertForNVDAKey(st, "NVDA+h"); got != "Insert+h" {
		t.Errorf("numpad Insert alone: insertForNVDAKey(NVDA+h) = %q, want Insert+h", got)
	}
	st.settings.NumpadInsertNVDAKey, st.settings.CapsLockNVDAKey = false, true
	if got := insertForNVDAKey(st, "NVDA"); got != "CapsLock" {
		t.Errorf("Caps Lock alone: insertForNVDAKey(NVDA) = %q, want CapsLock", got)
	}
}

// Lines wrap as NVDA's getLineOffsets wraps them past its maximum line
// length (100): at the last word start or text edge within each 100
// characters, the space after a word counted, else right at the limit, so
// a long word or link is cut.
func TestVbufLineWrapLikeNVDA(t *testing.T) {
	linesOf := func(texts ...string) []string {
		nodes := []cdpAXNode{axn("1", "", "RootWebArea", true, "", "2"), axn("2", "1", "paragraph", false, "", "3")}
		nodes[1].ChildIDs = nil
		for i, text := range texts {
			id := strconv.Itoa(3 + i)
			nodes[1].ChildIDs = append(nodes[1].ChildIDs, id)
			nodes = append(nodes, axn(id, "2", "StaticText", true, text))
		}
		for i := range nodes {
			nodes[i].BackendNodeID = i + 1
		}
		buf := vbufFromNodes(nodes, pageDOM{display: map[int]string{2: "block"}}, nil)
		var out []string
		for i, l := range buf.lines {
			out = append(out, lineText(l))
			if l.wraps != (i < len(buf.lines)-1) {
				t.Errorf("%q: line %d wraps = %v", texts, i+1, l.wraps)
			}
		}
		return out
	}
	a := func(n int) string { return strings.Repeat("a", n) }
	abcd := strings.Repeat("abcd ", 19)
	for _, c := range []struct {
		texts []string
		want  []string
	}{
		{[]string{"Token: " + a(250) + " end"}, []string{"Token:", a(100), a(100), a(50) + " end"}},
		{[]string{a(100)}, []string{a(100)}},
		{[]string{a(100) + " end"}, []string{a(100), "end"}},
		{[]string{a(101)}, []string{a(100), "a"}},
		{[]string{abcd + "abcdx next words here"}, []string{strings.TrimSpace(abcd), "abcdx next words here"}},
		{[]string{abcd + "abcdx"}, []string{abcd + "abcdx"}}, // the paragraph ends at 100: one line
		// A text node's edge is a break too.
		{[]string{a(60), a(60)}, []string{a(60), a(60)}},
	} {
		if got := linesOf(c.texts...); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q: lines = %q, want %q", c.texts, got, c.want)
		}
	}

	// A link's text is cut like any other: its role read again on the
	// line it goes on to, with the rest of its text.
	text := strings.TrimSpace(strings.Repeat("link text ", 15))[:149]
	nodes := []cdpAXNode{
		axn("1", "", "RootWebArea", true, "", "2"),
		axn("2", "1", "paragraph", false, "", "3", "4"),
		axn("3", "2", "StaticText", true, "See"),
		axn("4", "2", "link", false, text, "41"),
		axn("41", "4", "StaticText", true, text),
	}
	for i := range nodes {
		nodes[i].BackendNodeID = i + 1
	}
	buf := vbufFromNodes(nodes, pageDOM{display: map[int]string{2: "block", 4: "inline"}}, nil)
	if len(buf.lines) != 2 {
		t.Fatalf("link: %d lines, want 2", len(buf.lines))
	}
	first, rest := text[:94], text[95:]
	if got := lineText(buf.lines[0]); got != "See "+first {
		t.Errorf("link: line 1 = %q, want %q", got, "See "+first)
	}
	if s := buf.lines[1].segs; len(s) != 1 || !s[0].field || !s[0].cut || s[0].text != rest || s[0].at != 95 {
		t.Errorf("link: line 2 = %+v, want the link cut to %q at 95", s, rest)
	}
	items, _ := speakSegs(nil, buf, buf.lines[1].segs, nil, preset.BrowseCaret, nil)
	if want := []string{"link", rest}; !reflect.DeepEqual(items, want) {
		t.Errorf("link: line 2 read = %q, want %q", items, want)
	}

	// VoiceOver's buffer keeps a link whole.
	vo := vbufFromNodesFor(nodes, pageDOM{display: map[int]string{2: "block", 4: "inline"}}, nil, false, true)
	if len(vo.lines) != 1 || lineText(vo.lines[0]) != "See "+text {
		t.Errorf("VoiceOver: lines = %d, want the link whole on one", len(vo.lines))
	}
}

// A white-space-only line is kept as a "blank" segment, and a cut link's
// selection point is mapped onto the static text holding it.
func TestVbufCutLinkSelectionAndBlankLine(t *testing.T) {
	wide := vbufLine{segs: []vbufSeg{{node: 1, text: "a" + strings.Repeat(" ", 200) + "b"}}}
	got := wrapParagraph(wide, 100)
	for i, l := range got {
		if len(l.segs) == 0 {
			t.Errorf("line %d has no segments", i+1)
		}
	}

	t1, t2 := strings.Repeat("x", 100), strings.Repeat("y", 60)
	nodes := []cdpAXNode{
		axn("1", "", "RootWebArea", true, "", "2"),
		axn("2", "1", "paragraph", false, "", "4"),
		axn("4", "2", "link", false, t1+t2, "41", "42"),
		axn("41", "4", "StaticText", true, t1),
		axn("42", "4", "StaticText", true, t2),
	}
	for i := range nodes {
		nodes[i].BackendNodeID = i + 1
	}
	buf := vbufFromNodes(nodes, pageDOM{display: map[int]string{2: "block", 4: "inline"}}, nil)
	if len(buf.lines) < 2 {
		t.Fatalf("%d lines, want a cut link", len(buf.lines))
	}
	starts := make([]int, len(buf.lines))
	pos := 0
	for i, l := range buf.lines {
		starts[i] = pos
		pos += utf8.RuneCountInString(lineText(l)) + 1
	}
	id, off, name, ok := domPoint(buf, starts, starts[1]+5)
	if !ok || id != 5 || name != t2 || off != 5 {
		t.Errorf("domPoint = %d, %d, %q, %v, want node 5 at 5 in its text", id, off, name, ok)
	}
}

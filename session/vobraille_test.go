package session

import (
	"fmt"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// The braille display (preset's VoiceOverBraille): a line shown from its
// start, panned along by the chords, nothing with it off.
func TestVOBraillePanned(t *testing.T) {
	left, _ := voBrailleChordOf("d+Space")
	right, _ := voBrailleChordOf("k+Space")
	lcmd, _ := voBrailleCommandOf(left)
	rcmd, _ := voBrailleCommandOf(right)
	if lcmd.kind != voBraillePan || rcmd.kind != voBraillePan {
		t.Fatalf("d+Space %+v, k+Space %+v: want the pan commands", lcmd, rcmd)
	}
	// Dot 4 + Space moves the VoiceOver cursor (Move to next item): it
	// isn't a pan.
	if next, _ := voBrailleChordOf("j+Space"); func() bool { c, _ := voBrailleCommandOf(next); return c.kind == voBraillePan }() {
		t.Error("j+Space (dot 4) is a pan, want Move to next item")
	}

	off := &announcer{}
	voShowBraille(off, "Okay button")
	if len(off.said) != 0 {
		t.Errorf("display off: shown %+v, want nothing", off.said)
	}

	a := &announcer{brailleOut: true}
	if got := voBraillePanned(a, right, rcmd); !strings.Contains(got, "shows nothing yet") || len(a.said) != 0 {
		t.Errorf("nothing shown: %q, %+v", got, a.said)
	}
	// The cursor's item alone (no neighbours known): dots 7 and 8 under it.
	line := strings.Repeat("x", preset.VoiceOverBrailleCells) + " end"
	voShowBraille(a, line)
	dots := "\n" + strings.Repeat("⣀", preset.VoiceOverBrailleCells)
	want := preset.Announcement{Text: strings.Repeat("x", preset.VoiceOverBrailleCells) + dots, Braille: true}
	if len(a.said) != 1 || a.said[0] != want {
		t.Fatalf("shown %+v, want %+v", a.said, want)
	}
	a.said = nil
	if got := voBraillePanned(a, left, lcmd); !strings.Contains(got, "already shows the start of the page's first line") || len(a.said) != 0 {
		t.Errorf("pan left at the start: %q, %+v", got, a.said)
	}
	if got := voBraillePanned(a, right, rcmd); !strings.Contains(got, "panned to cells 41-44 of the line's 44") || len(a.said) != 1 || a.said[0].Text != " end\n⣀⣀⣀⣀" || !a.said[0].Braille || a.said[0].VoiceOver || a.said[0].NVDA {
		t.Errorf("pan right: %q, %+v", got, a.said)
	}
	if got := voBraillePanned(a, right, rcmd); !strings.Contains(got, "already shows the end of the page's last line") {
		t.Errorf("pan right at the end: %q", got)
	}
	a.said = nil
	if got := voBraillePanned(a, left, lcmd); !strings.Contains(got, "panned to cells 1-40") || len(a.said) != 1 {
		t.Errorf("pan left: %q, %+v", got, a.said)
	}
}

// Multi-item lines: the VoiceOver cursor's item with its neighbours on the
// same visual line, dots 7 and 8 under it; panning past a line's end shows
// the next line, past its start the previous one, the cursor staying put
// and nothing said; with "Show multiple items" off, each item alone.
func TestVOBraillePannedLines(t *testing.T) {
	tr := voTreeOf([]cdpAXNode{
		voAXNode("1", "RootWebArea", true, "Page", "a", "b", "c", "d"),
		voAXNode("a", "StaticText", true, "Alpha"),
		voAXNode("b", "StaticText", true, "Beta"),
		voAXNode("c", "StaticText", true, "The quick brown fox jumps over the lazy dog and then runs far away."),
		voAXNode("d", "StaticText", true, "Delta"),
	})
	// Alpha and Beta share a line; the long text wraps over two; Delta is
	// below it.
	boxes := func() map[int]voBrailleBox {
		return map[int]voBrailleBox{
			tr.byID["a"]: {true, 0, 20, 0, 20},
			tr.byID["b"]: {true, 0, 20, 0, 20},
			tr.byID["c"]: {true, 20, 40, 40, 60},
			tr.byID["d"]: {true, 60, 80, 60, 80},
		}
	}
	left, _ := voBrailleChordOf("d+Space")
	right, _ := voBrailleChordOf("k+Space")
	lcmd, _ := voBrailleCommandOf(left)
	rcmd, _ := voBrailleCommandOf(right)

	a := &announcer{brailleOut: true}
	voShowDisplay(a, voBrailleAround(a, tr, tr.byID["b"], "Beta", boxes()))
	type step struct {
		cmd     string
		result  string
		braille string
	}
	run := func(steps []step) {
		t.Helper()
		for i, s := range steps {
			a.said = nil
			var got string
			if s.cmd == "left" {
				got = voBraillePanned(a, left, lcmd)
			} else {
				got = voBraillePanned(a, right, rcmd)
			}
			if !strings.Contains(got, s.result) || !strings.Contains(got, "Nothing was said, the VoiceOver cursor didn't move") {
				t.Errorf("step %d (%s): %q, want %q", i, s.cmd, got, s.result)
			}
			var shown []string
			for _, it := range a.said {
				if !it.Braille || it.VoiceOver || it.NVDA {
					t.Errorf("step %d: %+v, want braille alone", i, it)
				}
				shown = append(shown, it.Text)
			}
			if s.braille == "" && len(shown) != 0 || s.braille != "" && (len(shown) != 1 || shown[0] != s.braille) {
				t.Errorf("step %d (%s): shown %q, want %q", i, s.cmd, shown, s.braille)
			}
		}
	}
	if len(a.said) != 1 || a.said[0].Text != "Alpha Beta\n      ⣀⣀⣀⣀" {
		t.Fatalf("multi-item line %+v", a.said)
	}
	run([]step{
		{"left", "already shows the start of the page's first line", ""},
		{"right", "panned on to the next line, cells 1-40 of the line's 67", "The quick brown fox jumps over the lazy "},
		{"right", "panned to cells 41-67 of the line's 67", "dog and then runs far away."},
		{"right", "panned on to the next line, cells 1-5 of the line's 5", "Delta"},
		{"right", "already shows the end of the page's last line", ""},
		{"left", "panned on to the previous line, cells 41-67", "dog and then runs far away."},
		{"left", "panned to cells 1-40", "The quick brown fox jumps over the lazy "},
		{"left", "panned on to the previous line, cells 1-10 of the line's 10", "Alpha Beta\n      ⣀⣀⣀⣀"},
	})

	// "Show multiple items" off: the cursor's item alone, no dots; the
	// previous line is the item before it.
	a = &announcer{brailleOut: true, brailleLayout: preset.VoiceOverBrailleLayout{SingleItem: true}}
	voShowDisplay(a, voBrailleAround(a, tr, tr.byID["b"], "Beta", boxes()))
	if len(a.said) != 1 || a.said[0].Text != "Beta" {
		t.Fatalf("single item %+v", a.said)
	}
	run([]step{
		{"left", "panned on to the previous line, cells 1-5 of the line's 5", "Alpha"},
		{"right", "panned on to the next line", "Beta"},
		{"right", "panned on to the next line", "The quick brown fox jumps over the lazy "},
	})

	// Dots 7 and 8 off: the multi-item line, unmarked.
	a = &announcer{brailleOut: true, brailleLayout: preset.VoiceOverBrailleLayout{CursorDotsOff: true}}
	voShowDisplay(a, voBrailleAround(a, tr, tr.byID["a"], "Alpha", boxes()))
	if len(a.said) != 1 || a.said[0].Text != "Alpha Beta" {
		t.Fatalf("dots off %+v", a.said)
	}

	// The display follows the cursor: on an item past the first window, it
	// shows the window the item starts in.
	a = &announcer{brailleOut: true}
	b := boxes()
	b[tr.byID["d"]] = voBrailleBox{true, 40, 60, 40, 60} // Delta after the text, on its last line
	voShowDisplay(a, voBrailleAround(a, tr, tr.byID["d"], "Delta", b))
	if len(a.said) != 1 || a.said[0].Text != "dog and then runs far away. Delta\n                            ⣀⣀⣀⣀⣀" {
		t.Fatalf("following the cursor %+v", a.said)
	}
}

// A line cut at voBrailleMaxSide items goes on with the rest of the same
// visual line when panned past, and is not called the next line.
func TestVOBraillePannedLongLine(t *testing.T) {
	const n = 30
	ids := make([]string, n)
	nodes := []cdpAXNode{}
	for i := range ids {
		ids[i] = fmt.Sprintf("n%d", i)
		nodes = append(nodes, voAXNode(ids[i], "StaticText", true, fmt.Sprintf("w%d", i)))
	}
	nodes = append([]cdpAXNode{voAXNode("1", "RootWebArea", true, "Page", ids...)}, nodes...)
	tr := voTreeOf(nodes)
	boxes := map[int]voBrailleBox{}
	for _, id := range ids {
		boxes[tr.byID[id]] = voBrailleBox{true, 0, 20, 0, 20}
	}
	a := &announcer{brailleOut: true}
	voShowDisplay(a, voBrailleAround(a, tr, tr.byID["n0"], "w0", boxes))
	d := a.vo.brailleShown
	if d.hi-d.lo > voBrailleMaxSide+1 {
		t.Fatalf("line shows items %d-%d, want at most %d", d.lo, d.hi, voBrailleMaxSide+1)
	}
	right, _ := voBrailleChordOf("k+Space")
	rcmd, _ := voBrailleCommandOf(right)
	var got string
	for i := 0; i < 20 && !strings.Contains(got, "rest of the line"); i++ {
		got = voBraillePanned(a, right, rcmd)
	}
	if !strings.Contains(got, "rest of the line") || strings.Contains(got, "next line") {
		t.Errorf("got %q, want the rest of the line", got)
	}
}

// The braille display's announcement history keeps VoiceOver's last 30
// announcements (the Notifications menu's 20 apart), the most recent first:
// Dots 1-3-4-5 + Space shows the most recent, Up Arrow (Dot 3 + Space)
// goes toward the oldest, Down Arrow (Dot 6 + Space) toward the most
// recent, and the chord again closes it, the current line shown again.
// VoiceOver and NVDA say nothing.
func TestVOBrailleAnnouncementHistory(t *testing.T) {
	a := &announcer{brailleOut: true}
	for i := 1; i <= 35; i++ {
		voRecordNotification(a, fmt.Sprintf("update %d", i))
	}
	if n := len(a.vo.notifications); n != voNotificationsKept || a.vo.notifications[0] != "update 16" {
		t.Errorf("the Notifications menu keeps %d from %q, want 20 from update 16", n, a.vo.notifications[0])
	}
	list := voBrailleHistoryList(a.vo)
	if len(list) != 30 || list[0] != "update 35" || list[29] != "update 6" {
		t.Fatalf("history %q, want 30, update 35 first and update 6 last", list)
	}
	voRecordBanner(a, "Mail, New message")
	if list := voBrailleHistoryList(a.vo); len(list) != 30 || list[0] != "Mail, New message" || list[29] != "update 7" {
		t.Errorf("a banner: history %q", list)
	}

	toggle, _ := voBrailleChordOf("f+s+j+k+Space")
	cmd, _ := voBrailleCommandOf(toggle)
	up, _ := voBrailleChordOf("s+Space")
	upCmd, _ := voBrailleCommandOf(up)
	shown := func(want string) {
		t.Helper()
		if len(a.said) != 1 || !a.said[0].Braille || a.said[0].VoiceOver || a.said[0].NVDA || preset.VoiceOverBrailleCellsOf(a.said[0].Text) != want {
			t.Errorf("shown %+v, want %q on the display alone", a.said, want)
		}
		a.said = nil
	}
	got := voBrailleToggleHistory(a, toggle, cmd)
	if !a.vo.historyOpen || !strings.HasPrefix(got, "Braille keyboard input, f+s+j+k+Space (Dots 1-3-4-5 + Space, Toggle announcement history): ") || !strings.Contains(got, "1 of 30") {
		t.Errorf("open: %q", got)
	}
	shown("Mail, New message")
	if got := voBrailleHistoryMove(a, false, ""); !strings.Contains(got, "already shows the most recent") || len(a.said) != 0 {
		t.Errorf("Down Arrow at the most recent: %q, %+v", got, a.said)
	}
	if got := voBrailleHistoryMove(a, voBrailleHistoryStep(up) > 0, voBrailleLabel(up, upCmd)); !strings.Contains(got, "announcement 2 of 30") {
		t.Errorf("Dot 3 + Space: %q", got)
	}
	shown("update 35")
	// A new announcement while it is open: the display stays on update 35.
	voRecordNotification(a, "update 36")
	if a.vo.historyAt != 2 {
		t.Errorf("after a new announcement at %d, want 2", a.vo.historyAt)
	}
	for range 40 {
		voBrailleHistoryMove(a, true, "")
	}
	a.said = nil
	if got := voBrailleHistoryMove(a, true, ""); !strings.Contains(got, "already shows the oldest announcement of the history, 30 of 30") {
		t.Errorf("Up Arrow at the oldest: %q", got)
	}
	voBrailleHistoryMove(a, false, "")
	shown("update 9") // the oldest kept is update 8 now
	got = voBrailleToggleHistory(a, toggle, cmd)
	if a.vo.historyOpen || !strings.Contains(got, "closed the announcement history") || len(a.said) != 0 {
		t.Errorf("close: %q, %+v", got, a.said)
	}
	// The display off closes it.
	voBrailleToggleHistory(a, toggle, cmd)
	b := &Browser{announcer: a}
	SetVoiceOverBraille(b, false)
	if a.vo.historyOpen {
		t.Error("the display off left the history open")
	}
	// A line shown while it is open (a cursor move) closes it.
	a.brailleOut = true
	voBrailleToggleHistory(a, toggle, cmd)
	voShowBraille(a, "Button Next")
	if a.vo.historyOpen {
		t.Error("moving the cursor left the history open")
	}
	// So does panning.
	voBrailleToggleHistory(a, toggle, cmd)
	pan, _ := voBrailleChordOf("k+Space")
	panCmd, _ := voBrailleCommandOf(pan)
	voBraillePanned(a, pan, panCmd)
	if a.vo.historyOpen {
		t.Error("panning left the history open")
	}
	// Empty, it doesn't open.
	e := &announcer{brailleOut: true, vo: &voState{}}
	if got := voBrailleToggleHistory(e, toggle, cmd); e.vo.historyOpen || !strings.Contains(got, "history is empty") || len(e.said) != 0 {
		t.Errorf("empty: %q, %+v", got, e.said)
	}
}

// The "Map Braille key to …" chords: Dots 1-7 + Space adds Command to the
// next braille key alone, Dots 4-8 + Space latches Shift until it comes
// again; a character, Space, Tab, Delete, Return or Escape takes them,
// another command drops the next key's; Fn makes Delete Forward Delete.
func TestVOBrailleModifierLatch(t *testing.T) {
	a := &announcer{vo: &voState{braille: true}}
	chord := func(s string) (voBrailleChord, voBrailleCommand, bool) {
		c, _ := voBrailleChordOf(s)
		cmd, ok := voBrailleCommandOf(c)
		return c, cmd, ok
	}
	modded := func(s, want string) {
		t.Helper()
		c, cmd, ok := chord(s)
		got, is := voBrailleModdedKey(a, c, cmd, ok)
		if want == "" && is || want != "" && got != want {
			t.Errorf("%s: %q (%v), want %q", s, got, is, want)
		}
	}
	modded("f", "") // nothing mapped: typed as ever
	if a.vo.brailleCap || a.vo.brailleNum {
		t.Error("the indicators changed")
	}
	c, cmd, _ := chord("f+a+Space")
	if got := voBrailleMapModifier(a, c, cmd); !strings.Contains(got, "mapped Command to the next braille key") || !strings.Contains(got, "Mapped to the next key: Command; latched: none.") || len(a.said) != 0 {
		t.Errorf("f+a+Space: %q, said %+v", got, a.said)
	}
	modded("f", "Meta+a")
	modded("f", "") // used up
	// A capital: Shift with the letter.
	voBrailleMapModifier(a, c, cmd)
	modded("l", "") // the capital indicator waits
	modded("f", "Shift+Meta+a")
	// Another command drops the next key's modifier.
	voBrailleMapModifier(a, c, cmd)
	modded("j+Space", "")
	modded("f+d", "")
	// Latched Shift stays until its chord again; the next key's adds to it.
	lc, lcmd, _ := chord("j+;+Space")
	if got := voBrailleMapModifier(a, lc, lcmd); !strings.Contains(got, "latched Shift") || a.vo.brailleLatched == 0 {
		t.Errorf("j+;+Space: %q", got)
	}
	modded("Space", "Shift+Space")
	modded("d+s+j+k+Space", "Shift+Tab")
	voBrailleMapModifier(a, c, cmd)
	modded("f+d", "Shift+Meta+b")
	modded("f+d", "Shift+b")
	if got := voBrailleMapModifier(a, lc, lcmd); !strings.Contains(got, "unlatched Shift") || a.vo.brailleLatched != 0 {
		t.Errorf("j+;+Space again: %q", got)
	}
	modded("f+d", "")
	// Fn: Delete is Forward Delete; Control and Option in order.
	fc, fcmd, _ := chord("k+a+Space")
	voBrailleMapModifier(a, fc, fcmd)
	modded("a", "Delete")
	voBrailleMapModifier(a, fc, fcmd)
	modded("f", "") // Fn dropped with a plain key: typed as ever
	oc, ocmd, _ := chord("d+a+Space")
	cc, ccmd, _ := chord("s+a+Space")
	voBrailleMapModifier(a, oc, ocmd)
	voBrailleMapModifier(a, cc, ccmd)
	modded("f+d+Space", "Control+Alt+Escape")
	// VO+Y off forgets them.
	voBrailleMapModifier(a, lc, lcmd)
	voToggleBraille(a, parseKey("VO+Y"))
	if a.vo.brailleHeld != 0 || a.vo.brailleLatched != 0 {
		t.Errorf("VO+Y off kept %d, %d", a.vo.brailleHeld, a.vo.brailleLatched)
	}
	for _, s := range a.said {
		if s.NVDA {
			t.Errorf("NVDA heard %+v", s)
		}
	}
}

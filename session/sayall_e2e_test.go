package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// Say all (NVDA+ArrowDown) reads to the end of the page, however long, and
// leaves the cursor on the last line.
func TestE2ESayAllToEnd(t *testing.T) {
	e2e(t)
	var page strings.Builder
	page.WriteString(`<!doctype html><title>Many</title>`)
	for i := 1; i <= 250; i++ {
		fmt.Fprintf(&page, "<p>Line %d</p>", i)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, page.String())
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	nvda, _, results := browseStep(t, b, press("NVDA+ArrowDown"))
	if len(nvda) != 250 || nvda[0] != "Line 1" || nvda[249] != "Line 250" {
		t.Errorf("say all: %d items, %q … %q", len(nvda), nvda[0], nvda[len(nvda)-1])
	}
	if !reflect.DeepEqual(results, []string{"NVDA read 250 sentences with say all, to the end of the page."}) {
		t.Errorf("results %q", results)
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+ArrowUp")); !reflect.DeepEqual(nvda, []string{"Line 250"}) {
		t.Errorf("NVDA+ArrowUp after: %q", nvda)
	}
}

// Say all reads by reading chunk, a sentence by default
// (sayAllReadingUnit): the first from the cursor on, then each, none
// running past its paragraph; the cursor ends at the last one's start.
func TestE2ESayAllBySentence(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/prose")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	nvda, _, results := browseStep(t, b, press("Control+Home"), press("ArrowDown"), press("Control+ArrowRight"), press("NVDA+ArrowDown"))
	want := []string{"was late.", "The", "link", "station", "was empty.", "Nobody came.", "She waited, e dot g. for a train.", "Then she left!", "The end"}
	if len(nvda) < len(want) || !reflect.DeepEqual(nvda[len(nvda)-len(want):], want) {
		t.Errorf("say all: NVDA %q, want it ending %q", nvda, want)
	}
	if !reflect.DeepEqual(results[len(results)-1:], []string{"NVDA read 6 sentences with say all, to the end of the page."}) {
		t.Errorf("results %q", results)
	}
}

// With sayAllReadingUnit, say all reads a paragraph or a line at a time
// instead of a sentence: a long paragraph (wrapped in the buffer) is one
// chunk by paragraph, its two lines by line, its two sentences by sentence.
func TestE2ESayAllReadingUnit(t *testing.T) {
	e2e(t)
	long := "Short one. Alpha " + strings.Repeat("beta gamma ", 10) + "end."
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprintf(w, `<!doctype html><title>Units</title><p>%s</p><p>Last.</p>`, long)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	for _, c := range []struct {
		unit   preset.NVDASayAllUnit
		first  string // the first thing said
		result string
	}{
		{"", "Short one.", "NVDA read 3 sentences with say all, to the end of the page."},
		{preset.NVDASayAllParagraph, "", "NVDA read 2 paragraphs with say all, to the end of the page."},
		{preset.NVDASayAllLine, "", "NVDA read 3 lines with say all, to the end of the page."},
	} {
		set := preset.NVDADefaults()
		set.SayAllReadingUnit = c.unit
		SetNVDASettings(b, &set)
		browseStep(t, b, press("Control+Home"))
		nvda, _, results := browseStep(t, b, press("NVDA+ArrowDown"))
		if !reflect.DeepEqual(last(results, 1), []string{c.result}) {
			t.Errorf("%q: results %q, want %q", c.unit, results, c.result)
		}
		// By paragraph or line, the first chunk runs on past the first
		// sentence; the text read is the same.
		if len(nvda) == 0 || (c.first != "" && nvda[0] != c.first) || (c.first == "" && !strings.HasPrefix(nvda[0], "Short one. Alpha")) {
			t.Errorf("%q: NVDA %q", c.unit, nvda)
		}
		if got := strings.Join(nvda, " "); got != long+" Last." {
			t.Errorf("%q: NVDA read %q, want the whole page", c.unit, got)
		}
	}
}

// A live region speaking during say all (before the next batch takes it as
// heard) is spoken within it: an assertive one (Spri.NEXT) after the chunk
// being said, a polite one after the chunks queued ahead (ten), say all
// going on after each.
func TestE2ESayAllLiveRegions(t *testing.T) {
	e2e(t)
	var page strings.Builder
	page.WriteString(`<!doctype html><title>Lines</title>`)
	for i := 1; i <= 15; i++ {
		fmt.Fprintf(&page, "<p>Line %d</p>", i)
	}
	page.WriteString(`<div aria-live="assertive" id="a"></div><div aria-live="polite" id="p"></div>`)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, page.String())
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	Perform(b, []action.Action{press("NVDA+ArrowDown")})
	b.active.Evaluate(`() => { document.getElementById('a').textContent = 'Connection lost'; document.getElementById('p').textContent = 'Draft saved'; }`)
	time.Sleep(300 * time.Millisecond)
	nvda := preset.NVDASaid(TakeAnnouncements(b))
	var want []string
	for i := 1; i <= 15; i++ {
		want = append(want, fmt.Sprintf("Line %d", i))
		switch i {
		case 1:
			want = append(want, "Connection lost")
		case 10:
			want = append(want, "Draft saved")
		}
	}
	if !reflect.DeepEqual(nvda, want) {
		t.Errorf("say all with live regions: NVDA %q, want %q", nvda, want)
	}
}

// The review cursor's say all (NumpadPlus) reads by reading chunk too, from
// the review position, moving the review cursor, not the browse mode one.
func TestE2EReviewSayAllBySentence(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/prose")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"), press("ArrowDown"))
	nvda, _, results := browseStep(t, b, press("NumpadAdd"))
	want := []string{"It was late.", "The", "link", "station", "was empty.", "Nobody came.", "She waited, e dot g. for a train.", "Then she left!", "The end"}
	if !reflect.DeepEqual(nvda, want) {
		t.Errorf("review say all: NVDA %q, want %q", nvda, want)
	}
	if !reflect.DeepEqual(results, []string{"NVDA read 6 sentences with the review cursor's say all; focus, the page and the browse mode cursor didn't move."}) {
		t.Errorf("results %q", results)
	}
	if nvda, _, _ := browseStep(t, b, press("Numpad8")); !reflect.DeepEqual(nvda, []string{"The end"}) {
		t.Errorf("the review cursor's line after: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+ArrowUp")); len(nvda) == 0 || nvda[0] != "It was late. The" {
		t.Errorf("the browse mode cursor's line after: NVDA %q", nvda)
	}
}

// Say all in a focused field, cut off by a key in the same batch before any
// of it is heard, leaves the caret where it started (NVDA moves it to each
// chunk as its speech starts); heard, in an earlier batch, the caret is at
// the last chunk.
func TestE2EFieldSayAllCutOff(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Field</title><textarea aria-label="Notes">One. Two.
Three</textarea>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeFocus), press("Tab"))
	b.active.Evaluate(`() => document.querySelector('textarea').setSelectionRange(0, 0)`)
	last := func(nvda []string) string {
		if len(nvda) == 0 {
			return ""
		}
		return nvda[len(nvda)-1]
	}
	// Cut off: the caret is still at the start, so the arrow says "n".
	if nvda, _, _ := browseStep(t, b, press("NVDA+ArrowDown"), press("ArrowRight")); last(nvda) != "n" {
		t.Errorf("cut off: NVDA %q, want the arrow from the start", nvda)
	}
	// Control alone cuts it off as well.
	b.active.Evaluate(`() => document.querySelector('textarea').setSelectionRange(0, 0)`)
	browseStep(t, b, press("NVDA+ArrowDown"), press("Control"))
	if nvda, _, _ := browseStep(t, b, press("ArrowRight")); last(nvda) != "n" {
		t.Errorf("cut off by Control: NVDA %q, want the arrow from the start", nvda)
	}
	// Heard: the caret is at "Three", so the arrow says "h".
	b.active.Evaluate(`() => document.querySelector('textarea').setSelectionRange(0, 0)`)
	browseStep(t, b, press("NVDA+ArrowDown"))
	if nvda, _, _ := browseStep(t, b, press("ArrowRight")); last(nvda) != "h" {
		t.Errorf("heard: NVDA %q, want the arrow from the last chunk", nvda)
	}
}

// A key in the same batch cuts say all off before any of it is heard, and
// NVDA's cursor stays where say all started (say all moves it line by line
// as it speaks); in a later batch, or after a wait, say all was heard to
// the end and the cursor is on the last line.
func TestE2ESayAllCutOff(t *testing.T) {
	e2e(t)
	var page strings.Builder
	page.WriteString(`<!doctype html><title>Lines</title>`)
	for i := 1; i <= 10; i++ {
		fmt.Fprintf(&page, "<p>Line %d</p>", i)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, page.String())
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"), press("ArrowDown")) // Line 2
	last := func(nvda []string) string {
		if len(nvda) == 0 {
			return ""
		}
		return nvda[len(nvda)-1]
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+ArrowDown"), press("ArrowDown")); last(nvda) != "Line 3" {
		t.Errorf("say all cut off by ArrowDown: then %q, want Line 3 (the cursor stayed on Line 2)", last(nvda))
	}
	// Control alone stops say all (speech.cancelSpeech), all of it cut off,
	// the cursor where it started; so does Shift alone (a pause) not
	// resumed.
	for _, stop := range []string{"Control", "Shift"} {
		browseStep(t, b, press("Control+Home"), press("ArrowDown")) // Line 2
		said := Perform(b, []action.Action{press("NVDA+ArrowDown"), press(stop)})
		for _, d := range said {
			if !d.Succeeded {
				t.Fatalf("%v failed: %s", d.Action.Type, *d.Reason)
			}
		}
		time.Sleep(200 * time.Millisecond)
		all := TakeAnnouncements(b)
		heard := 0
		for _, a := range all {
			if a.NVDA && !a.NVDACutOff {
				heard++
			}
		}
		if len(preset.NVDASaid(all)) == 0 || heard != 0 {
			t.Errorf("say all, then %s: %d of NVDA's %d items not cut off", stop, heard, len(preset.NVDASaid(all)))
		}
		if nvda, _, _ := browseStep(t, b, press("ArrowDown")); last(nvda) != "Line 3" {
			t.Errorf("say all cut off by %s, then ArrowDown: %q, want Line 3 (the cursor stayed on Line 2)", stop, nvda)
		}
	}
	// Shift twice resumes it: heard, the cursor on the last line.
	browseStep(t, b, press("NVDA+ArrowDown"), press("Shift"), press("Shift"))
	if nvda, _, _ := browseStep(t, b, press("ArrowUp")); last(nvda) != "Line 9" {
		t.Errorf("say all paused and resumed, then ArrowUp: %q, want Line 9", last(nvda))
	}
	browseStep(t, b, press("NVDA+ArrowDown"))
	if nvda, _, _ := browseStep(t, b, press("ArrowUp")); last(nvda) != "Line 9" {
		t.Errorf("say all heard, then ArrowUp: %q, want Line 9", last(nvda))
	}
	wait := action.Action{Type: action.TypeWait, Data: action.Wait{Milliseconds: 10}}
	if nvda, _, _ := browseStep(t, b, press("Control+Home"), press("NVDA+ArrowDown"), wait, press("ArrowUp")); last(nvda) != "Line 9" {
		t.Errorf("say all, a wait, then ArrowUp: %q, want Line 9", last(nvda))
	}
}

// NVDA+F pressed twice shows the formatting in a browseable message, saying
// and reads it as it opens: the dialog, its title as the document's name,
// then a line per attribute. Escape closes it, back in the page. NVDA+Shift+F
// (at the review cursor) does the same. Another key in between starts over.
func TestE2EFormattingTwice(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/doc")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	for _, k := range []string{"NVDA+f", "NVDA+Shift+f"} {
		nvda, _, _ := browseStep(t, b, press(k))
		if len(nvda) != 1 {
			t.Fatalf("%s: NVDA %q, want the formatting", k, nvda)
		}
		// The repeat counts only within one batch: both presses go together, the
		// first speaking the formatting, the second opening the window.
		said, _, results := browseStep(t, b, press(k), press(k))
		if len(said) < 5 || said[0] != nvda[0] || !reflect.DeepEqual(said[1:4], []string{"Formatting", "dialog", "Formatting"}) ||
			strings.Join(said[4:], " ") != nvda[0] || len(results) != 2 || !strings.HasPrefix(results[1], "NVDA showed the formatting in a window") {
			t.Errorf("%s twice: NVDA %q, results %q", k, said, results)
		}
		if said, _, _ := browseStep(t, b, press("Escape")); !reflect.DeepEqual(said, []string{"Doc", "document", "heading", "level 1", "Welcome"}) {
			t.Errorf("Escape: NVDA %q", said)
		}
		browseStep(t, b, press("ArrowDown"))
		if nvda, _, _ := browseStep(t, b, press(k)); len(nvda) != 1 {
			t.Errorf("%s after another key: NVDA %q, want the formatting", k, nvda)
		}
		browseStep(t, b, press("Control+Home"))
	}
}

// In a message window NVDA's global commands work: those that don't look at
// the page as anywhere (the time, the status line, the last speech), the
// report commands at the window's own cursor (its line, its title, its
// document, no selection). In on-demand speech mode the window opens
// silently, but its reports speak.
func TestE2EBrowseableGlobals(t *testing.T) {
	e2e(t)
	saved := clock
	clock = func() time.Time { return time.Date(2026, 12, 3, 9, 5, 0, 0, time.Local) }
	t.Cleanup(func() { clock = saved })
	b := openAnnouncing(t, liveServer(t), "/doc")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	nvda, _, _ := browseStep(t, b, press("NVDA+f"), press("NVDA+f"))
	lines := nvda[4:] // after the formatting, the window: "Formatting", "dialog", "Formatting", then its lines
	b.active.Evaluate(`() => window.keys.splice(0)`)
	for _, s := range []struct {
		key  string
		want []string
	}{
		{"NVDA+ArrowUp", []string{lines[len(lines)-1]}}, // the cursor ends on its last line, read through
		{"NVDA+t", []string{"Formatting"}},
		{"NVDA+Tab", []string{"Formatting", "document"}},
		{"NVDA+Shift+ArrowUp", []string{"No selection"}},
		{"NVDA+F12", []string{"9:05 AM"}},
		{"NVDA+End", []string{"No status line found"}},
		{"NVDA+x", []string{"No status line found"}},
		{"NVDA+h", nil}, // NVDA's own window keeps it: it doesn't reach the page
	} {
		if got, _, _ := browseStep(t, b, press(s.key)); len(got)+len(s.want) > 0 && !reflect.DeepEqual(got, s.want) {
			t.Errorf("%s in the window: NVDA %q, want %q", s.key, got, s.want)
		}
	}
	// A selection, reported (NVDA+Shift+Up arrow);
	// say all (NVDA+Down arrow) reads from the cursor on.
	first := strings.Join(strings.Fields(lines[0]), " ")
	for _, s := range []struct {
		keys []string
		want []string
	}{
		{[]string{"Control+Home"}, []string{lines[0]}},
		{[]string{"Shift+ArrowRight"}, []string{string([]rune(lines[0])[:1]) + " selected"}},
		{[]string{"Shift+End"}, []string{string([]rune(first)[1:]) + " selected"}},
		{[]string{"NVDA+Shift+ArrowUp"}, []string{first + " selected"}},
		{[]string{"Control+End"}, []string{lines[len(lines)-1]}},
		{[]string{"Control+Home", "ArrowDown", "NVDA+ArrowDown"}, append([]string{lines[0], lines[1]}, lines[1:]...)},
		{[]string{"NVDA+ArrowUp"}, []string{lines[len(lines)-1]}},
	} {
		var presses []action.Action
		for _, k := range s.keys {
			presses = append(presses, press(k))
		}
		got, _, _ := browseStep(t, b, presses...)
		if !reflect.DeepEqual(got, s.want) {
			t.Errorf("%q in the window: NVDA %q, want %q", s.keys, got, s.want)
		}
	}
	if v, err := b.active.Evaluate(`() => window.keys.length`); err != nil || v != 0 {
		t.Errorf("keys in the window reached the page: %v (%v)", v, err)
	}
	// The global commands as in NVDA's other windows (see nvdawindow.go).
	checkNVDAWindowGlobals(t, b, "Formatting", []string{"Formatting", "document"})
	browseStep(t, b, press("Escape"))

	// On-demand speech: the window opens silently; its reports speak.
	browseStep(t, b, press("NVDA+s"))
	// Both presses in one batch: the first reports, the window opens silently.
	if got, _, res := browseStep(t, b, press("NVDA+f"), press("NVDA+f")); len(got) != 1 || len(res) != 2 || !strings.Contains(res[1], "window") {
		t.Errorf("NVDA+F twice, on demand: NVDA %q, results %q", got, res)
	}
	if got, _, _ := browseStep(t, b, press("NVDA+t")); !reflect.DeepEqual(got, []string{"Formatting"}) {
		t.Errorf("NVDA+T in the window, on demand: NVDA %q", got)
	}
}

// NVDA's other browseable messages: NVDA+X twice (titled "Last spoken
// information"), NVDA+K twice ("Destination of: …") and NVDA+Shift+Up
// arrow four times ("NVDA Message"). In the window the arrows read its
// lines, Tab reaches its buttons and Alt+C copies.
func TestE2EBrowseableMessages(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/doc")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"), press("ArrowDown"), press("k")) // the terms link
	if nvda, _, _ := browseStep(t, b, press("NVDA+x"), press("NVDA+x")); !reflect.DeepEqual(nvda, []string{
		"terms", "same page", "link", // NVDA+X: the last speech again
		"Last spoken information", "dialog", "Last spoken information", "terms  same page  link"}) {
		t.Errorf("NVDA+X twice: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("Tab")); !reflect.DeepEqual(nvda, []string{"Copy", "button", "Alt plus C"}) {
		t.Errorf("Tab: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("Tab")); !reflect.DeepEqual(nvda, []string{"Close", "button"}) {
		t.Errorf("Tab again: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("Enter")); len(nvda) < 2 || nvda[0] != "Doc" {
		t.Errorf("Close: NVDA %q", nvda)
	}

	// NVDA+K: the destination (its symbols spoken), then twice the window,
	// reading the destination, its one line.
	nvda, _, _ := browseStep(t, b, press("NVDA+k"), press("NVDA+k"))
	if len(nvda) != 5 || !strings.HasSuffix(nvda[0], "doc number terms") || !reflect.DeepEqual(nvda[1:4], []string{"Destination of: terms", "dialog", "Destination of: terms"}) || nvda[4] != nvda[0] {
		t.Errorf("NVDA+K twice: NVDA %q", nvda)
	}
	if said, _, _ := browseStep(t, b, press("ArrowDown")); len(said) != 1 || said[0] != nvda[0] {
		t.Errorf("ArrowDown in the window: NVDA %q", said)
	}
	if said, _, _ := browseStep(t, b, press("Alt+c")); !reflect.DeepEqual(said, []string{"Copied to clipboard"}) {
		t.Errorf("Alt+C: NVDA %q", said)
	}
	browseStep(t, b, press("Escape"))

	browseStep(t, b, press("Shift+ArrowRight"), press("Shift+ArrowRight"))
	nvda, _, _ = browseStep(t, b, press("NVDA+Shift+ArrowUp"), press("NVDA+Shift+ArrowUp"), press("NVDA+Shift+ArrowUp"), press("NVDA+Shift+ArrowUp"))
	if got := nvda[len(nvda)-4:]; !reflect.DeepEqual(got[:3], []string{"NVDA Message", "dialog", "NVDA Message"}) {
		t.Errorf("NVDA+Shift+ArrowUp four times: NVDA %q", nvda)
	}
	browseStep(t, b, press("Escape"))

	// The document's caret keys, as browse mode's (cursorManager): by
	// character (symbols spoken), word, line start and end; Shift selects,
	// NVDA+Shift+Up arrow reports it, Control+C copies it, the caret moving
	// unselects it; Control+A selects all. VoiceOver hears none of it.
	b.announcer.mu.Lock()
	openBrowseable(b.announcer, "NVDA Message", "Hello world.\nSecond line")
	b.announcer.mu.Unlock()
	if nvda, _, _ := browseStep(t, b); !reflect.DeepEqual(nvda, []string{"NVDA Message", "dialog", "NVDA Message", "Hello world.", "Second line"}) {
		t.Errorf("the window opening: NVDA %q", nvda)
	}
	type step = struct {
		key  string
		want []string
	}
	check := func(steps []step) {
		t.Helper()
		for _, s := range steps {
			nvda, vo, results := browseStep(t, b, press(s.key))
			if !reflect.DeepEqual(nvda, s.want) || len(vo) != 0 {
				t.Errorf("%s in the window: NVDA %q (VoiceOver %q), want %q", s.key, nvda, vo, s.want)
			}
			if len(results) == 1 && strings.Contains(results[0], "isn't simulated") {
				t.Errorf("%s in the window: %q", s.key, results[0])
			}
		}
	}
	check([]step{
		{"Control+Home", []string{"Hello world."}},
		{"ArrowRight", []string{"e"}},
		{"Control+ArrowRight", []string{"world"}},
		{"Control+ArrowRight", []string{"dot"}},
		{"ArrowRight", []string{"(higher pitch)", "S"}}, // no character between the lines
		{"ArrowLeft", []string{"dot"}},
		{"Control+ArrowRight", []string{"Second"}},
		{"End", []string{"e"}},
		{"Home", []string{"(higher pitch)", "S"}},
		{"ArrowDown", []string{"Second line"}}, // the last line: it stays
		{"Control+ArrowLeft", []string{"dot"}},
		{"Control+Home", []string{"Hello world."}},
		{"Shift+ArrowRight", []string{"H selected"}},
		{"Shift+ArrowRight", []string{"e selected"}},
		{"Shift+ArrowRight", []string{"l selected"}},
		{"NVDA+Shift+ArrowUp", []string{"Hel selected"}},
		{"Control+c", []string{"Copied to clipboard: Hel"}},
		{"Shift+ArrowLeft", []string{"l unselected"}},
		{"ArrowRight", []string{"l", "He unselected"}},
		{"Shift+End", []string{"llo world. selected"}},
		{"Home", []string{"(higher pitch)", "H", "llo world. unselected"}},
		{"Control+c", []string{"No selection"}},
		{"Control+a", []string{"Hello world. Second line selected"}},
		{"Control+c", []string{"Copied to clipboard: Hello world. Second line"}},
		// From the last position (POSITION_LAST), collapsed: NVDA says
		// nothing of the selection it drops.
		{"Control+End", []string{"Second line"}},
	})
	if b.nvda.clipboard != "Hello world.\r\nSecond line" {
		t.Errorf("clipboard %q", b.nvda.clipboard)
	}
	// The review cursor followed the caret, in document review
	// (handleCaretMove): it reads the message, NVDA+Numpad1 / 7 switching
	// between object and document review there.
	check([]step{
		{"Numpad8", []string{"Second line"}},
		{"Numpad7", []string{"Hello world."}},
		{"Numpad6", []string{"world"}},
		{"NVDA+Numpad1", []string{"Object review", "NVDA Message"}},
		{"NVDA+Numpad7", []string{"Document review", "Hello world."}},
		{"NVDA+Numpad7", []string{"Screen review", "blank"}},
		{"NVDA+Numpad1", []string{"Document review", "Hello world."}},
		{"Numpad9", []string{"Second line"}},
	})
	browseStep(t, b, press("Escape"))

	// Over a JavaScript dialog (see jsdialog.go) the window opens as over
	// the page and has the keys; closing it, focus goes back to the dialog's
	// focused control, which NVDA says with the dialog, as focus returning
	// (doPreGainFocus), and the dialog is still open.
	if _, err := b.active.Evaluate(`() => { setTimeout(() => alert('Hi'), 0); }`); err != nil {
		t.Fatal(err)
	}
	title := jsDialogTitleFor(b.active.URL())
	dialog := []string{title, "dialog", "Hi", "OK", "button"}
	ends := func(said, want []string) bool {
		return len(said) >= len(want) && reflect.DeepEqual(said[len(said)-len(want):], want)
	}
	if nvda, _, _ := browseStep(t, b, action.Action{Type: action.TypeWait, Data: action.Wait{Milliseconds: 500}}); !ends(nvda, dialog) {
		t.Fatalf("the alert: NVDA %q", nvda)
	}
	nvda, vo, _ := browseStep(t, b, press("NVDA+x"), press("NVDA+x"))
	if i := strings.Join(nvda, "|"); !strings.Contains(i, "|Last spoken information|dialog|Last spoken information|") || len(vo) != 0 {
		t.Errorf("NVDA+X twice over the alert: NVDA %q, VoiceOver %q", nvda, vo)
	}
	if nvda, _, _ := browseStep(t, b, press("Tab")); !reflect.DeepEqual(nvda, []string{"Copy", "button", "Alt plus C"}) {
		t.Errorf("Tab in the window over the alert: NVDA %q", nvda)
	}
	if nvda, _, _ := browseStep(t, b, press("Shift+Tab"), press("Escape")); !ends(nvda, dialog) || !dialogOpen(gateOf(b)) {
		t.Errorf("Escape in the window over the alert: NVDA %q, open %v", nvda, dialogOpen(gateOf(b)))
	}
	browseStep(t, b, press("Enter"))
	if dialogOpen(gateOf(b)) {
		t.Error("the alert is still open after Enter")
	}
}

// In beeps mode say all's speech is dropped wherever it starts from a key:
// the review cursor's (Numpad plus), the focused field's and the table's
// each give one beep and read nothing, and say all waits for the next key.
func TestE2ESayAllBeepsOtherPaths(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, `<!doctype html><title>Mixed</title><table><tr><th>Name</th><th>Score</th></tr><tr><td>Ann</td><td>1</td></tr></table><textarea aria-label="Notes">One. Two.
Three</textarea><div contenteditable="true" role="textbox" aria-label="Rich">Alpha. Beta.</div>`)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"), press("ArrowDown"), press("ArrowDown"))
	browseStep(t, b, press("NVDA+s"), press("NVDA+s"), press("NVDA+s"))
	if NVDASpeechMode(b) != preset.NVDASpeechBeeps {
		t.Fatalf("speech mode %q, want beeps", NVDASpeechMode(b))
	}
	check := func(name string, keys ...string) {
		t.Helper()
		steps := make([]action.Action, len(keys))
		for i, k := range keys {
			steps[i] = press(k)
		}
		nvda, _, results := browseStep(t, b, steps...)
		if !reflect.DeepEqual(nvda, []string{"(beep)"}) || len(results) != 1 || !strings.Contains(results[0], "beeped once and read nothing") {
			t.Errorf("%s: NVDA %q, results %q; want one beep and a stalled say all", name, nvda, results)
		}
	}
	check("review say all", "NumpadAdd")
	check("table say all", "NVDA+Control+Alt+ArrowDown")
	browseStep(t, b, nvdaMode(action.NVDAModeFocus), press("Tab"))
	b.active.Evaluate(`() => document.querySelector('textarea').setSelectionRange(0, 0)`)
	check("field say all", "NVDA+ArrowDown")
	if b.nvda.sayAllWaiting != sayAllFieldWaiting {
		t.Errorf("after the field say all: waiting %v, want the field's", b.nvda.sayAllWaiting)
	}
	// The caret stayed, and the next key stops the waiting say all.
	if nvda, _, _ := browseStep(t, b, press("ArrowRight")); len(nvda) == 0 || nvda[len(nvda)-1] != "(beep)" {
		t.Errorf("after the field say all: NVDA %q", nvda)
	}
	if pos, _ := b.active.Evaluate(`() => document.querySelector('textarea').selectionStart`); fmt.Sprint(pos) != "1" {
		t.Errorf("caret %v, want 1: the dropped say all must not have moved it", pos)
	}
	if b.nvda.sayAllWaiting != sayAllNotWaiting {
		t.Errorf("after the next key: waiting %v, want none", b.nvda.sayAllWaiting)
	}
	browseStep(t, b, press("Tab"))
	b.active.Evaluate(`() => { const r = document.createRange(), e = document.querySelector('[contenteditable]'); r.setStart(e.firstChild, 0); r.collapse(true); const s = getSelection(); s.removeAllRanges(); s.addRange(r) }`)
	check("rich say all", "NVDA+ArrowDown")
	if off, _ := b.active.Evaluate(`() => getSelection().anchorOffset`); fmt.Sprint(off) != "0" {
		t.Errorf("rich editor caret %v, want 0: the dropped say all must not have moved it", off)
	}
}

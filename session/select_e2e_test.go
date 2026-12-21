package session

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/engine"
)

// selectPage has a native single-choice <select> (one option disabled) in a
// form, between two buttons. Every key the <select> gets, and its input and
// change events, are logged into window.selectEvents; a change also writes
// the new value into a polite live region, as a page reloading its results
// would announce something.
const selectPage = `<!doctype html>
<title>Select</title>
<main>
<button id="before">Before</button>
<form onsubmit="return false">
<label for="s">Fruit</label>
<select id="s">
<option>Apples</option>
<option>Bananas</option>
<option disabled>Cherries</option>
<option>Dates</option>
<option>Elderberries</option>
<option>Figs</option>
</select>
</form>
<button id="after">After</button>
<p aria-live="polite" id="log"></p>
</main>
<script>
window.selectEvents = [];
const s = document.getElementById('s');
s.addEventListener('keydown', (e) => selectEvents.push('keydown ' + e.key));
s.addEventListener('input', () => selectEvents.push('input ' + s.value));
s.addEventListener('change', () => {
  selectEvents.push('change ' + s.value);
  document.getElementById('log').textContent = 'Showing ' + s.value;
});
</script>`

// selectStep is one step of the recording: a label and the actions it runs.
type selectStep struct {
	label   string
	actions []action.Action
}

// selectReset puts the <select> back on its first option, with no events
// logged and focus on the button before it, and tabs onto it.
var selectReset = selectStep{"reset, Tab onto the select", []action.Action{
	js(`(() => { s.selectedIndex = 0; document.getElementById('log').textContent = ''; document.getElementById('before').focus(); })()`),
	press("Tab"),
}}

// selectSequences are the key sequences recorded on a native <select>, closed
// and open, in focus mode, NVDA browse mode and NVDA's on-demand speech mode.
func selectSequences() []selectStep {
	steps := func(keys ...string) []selectStep {
		out := make([]selectStep, len(keys))
		for i, k := range keys {
			out[i] = selectStep{k, []action.Action{press(k)}}
		}
		return out
	}
	reread := selectStep{"re-read: Shift+Tab, Tab", []action.Action{press("Shift+Tab"), press("Tab")}}
	var seq []selectStep
	add := func(s ...selectStep) { seq = append(seq, s...) }

	// Closed: stepping, over the disabled option, the edges, paging.
	add(selectStep{"# closed: stepping", nil}, selectReset)
	add(steps("ArrowDown", "ArrowDown", "ArrowUp", "ArrowRight", "ArrowLeft", "End", "ArrowDown", "Home", "ArrowUp", "PageDown", "PageUp")...)
	add(reread)
	// Closed: type-ahead.
	add(selectStep{"# closed: type-ahead", nil}, selectReset)
	add(steps("f", "d")...)
	add(reread)
	// Each key that may open the dropdown, then moving and cancelling.
	for _, k := range []string{"Space", "Enter", "F4", "Alt+ArrowDown", "Alt+ArrowUp"} {
		add(selectStep{"# opening with " + k + ", ArrowDown, Escape", nil}, selectReset)
		add(steps(k, "ArrowDown", "ArrowDown", "Escape")...)
		add(reread)
	}
	// Open: choosing with Enter, with Space, closing with the opening key,
	// leaving with Tab, type-ahead.
	add(selectStep{"# open, move, Enter", nil}, selectReset)
	add(steps("Alt+ArrowDown", "ArrowDown", "ArrowDown", "Enter")...)
	add(reread)
	add(selectStep{"# open, move, Space", nil}, selectReset)
	add(steps("Alt+ArrowDown", "ArrowDown", "Space")...)
	add(reread)
	add(selectStep{"# open, move, Alt+ArrowUp", nil}, selectReset)
	add(steps("Alt+ArrowDown", "ArrowDown", "Alt+ArrowUp")...)
	add(reread)
	add(selectStep{"# open, End, Home, PageDown", nil}, selectReset)
	add(steps("Alt+ArrowDown", "End", "Home", "PageDown", "Enter")...)
	add(reread)
	add(selectStep{"# open, move, Tab away", nil}, selectReset)
	add(steps("Alt+ArrowDown", "ArrowDown", "Tab", "Shift+Tab")...)
	add(selectStep{"# open, type-ahead, Enter", nil}, selectReset)
	add(steps("Alt+ArrowDown", "d", "Enter")...)
	add(reread)
	// NVDA browse mode: reaching the select, activating it, stepping.
	add(selectStep{"# NVDA browse mode", nil}, selectReset)
	add(selectStep{"focus Before, browse mode", []action.Action{
		js(`document.getElementById('before').focus()`), nvdaMode(action.NVDAModeBrowse),
	}})
	add(steps("Tab", "ArrowDown")...)
	add(selectStep{"browse mode again", []action.Action{nvdaMode(action.NVDAModeBrowse)}})
	add(steps("Enter", "ArrowDown", "Alt+ArrowDown", "ArrowDown", "Enter")...)
	add(selectStep{"focus mode", []action.Action{nvdaMode(action.NVDAModeFocus)}})
	// NVDA's on-demand speech mode (NVDA+S from talk).
	add(selectStep{"# NVDA on-demand speech mode", nil}, selectReset)
	add(steps("NVDA+s", "ArrowDown", "Alt+ArrowDown", "ArrowDown", "Enter", "NVDA+s", "NVDA+s", "NVDA+s")...)
	return seq
}

// selectState is the <select>'s value, the events it got and how the readers
// see the focused element, for the recording.
func selectState(t *testing.T, b *Browser) string {
	t.Helper()
	ds := Perform(b, []action.Action{js(`(() => { const e = selectEvents.splice(0); return JSON.stringify({value: s.value, index: s.selectedIndex, focused: document.activeElement.id || document.activeElement.tagName, events: e}); })()`)})
	if len(ds) != 1 || !ds[0].Succeeded || ds[0].Result == nil {
		t.Fatalf("reading the select: %+v", ds)
	}
	var sb strings.Builder
	sb.WriteString("page: " + *ds[0].Result)
	fe, err := Focused(b)
	if err != nil {
		t.Fatal(err)
	}
	if fe != nil {
		str := func(p *string) string {
			if p == nil {
				return "-"
			}
			return *p
		}
		expanded := "-"
		if fe.Expanded != nil {
			expanded = fmt.Sprint(*fe.Expanded)
		}
		fmt.Fprintf(&sb, "\nfocused: role %s, name %q, value %q, expanded %s", str(fe.Role), str(fe.Name), str(fe.Value), expanded)
		if ad := fe.ActiveDescendant; ad != nil {
			fmt.Fprintf(&sb, ", active descendant %s %q", str(ad.Role), str(ad.Name))
		}
	}
	return sb.String()
}

// pageServer serves page at every path.
func pageServer(t *testing.T, page string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, page)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// recordSelect runs the sequences on a fresh page and returns the transcript:
// for each step, what each reader said, the action results and the state.
func recordSelect(t *testing.T) string {
	t.Helper()
	b := openAnnouncing(t, pageServer(t, selectPage), "/")
	var out strings.Builder
	for _, st := range selectSequences() {
		if strings.HasPrefix(st.label, "# ") {
			fmt.Fprintf(&out, "\n%s\n", st.label)
			continue
		}
		var results []string
		for _, d := range Perform(b, st.actions) {
			if !d.Succeeded {
				reason := ""
				if d.Reason != nil {
					reason = *d.Reason
				}
				results = append(results, "FAILED: "+reason)
				continue
			}
			if d.Result != nil && d.Action.Type != action.TypeJavascript {
				results = append(results, *d.Result)
			}
		}
		vo, nvda := heardBoth(t, b, "", 400*time.Millisecond)
		fmt.Fprintf(&out, "\n## %s\nVoiceOver: %q\nNVDA: %q\n", st.label, vo, nvda)
		if len(results) > 0 {
			fmt.Fprintf(&out, "results: %q\n", results)
		}
		fmt.Fprintf(&out, "%s\n", selectState(t, b))
	}
	return out.String()
}

// compareSelect compares this platform's transcript with testdata/golden.
// ACLIO_SELECT_RECORD=dir writes it to dir/golden instead.
func compareSelect(t *testing.T, golden string) {
	t.Helper()
	got := recordSelect(t)
	if dir := os.Getenv("ACLIO_SELECT_RECORD"); dir != "" {
		path := filepath.Join(dir, golden)
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Logf("wrote %s", path)
		return
	}
	want, err := os.ReadFile(filepath.Join("testdata", golden))
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Errorf("the native <select> transcript differs from testdata/%s; record it with ACLIO_SELECT_RECORD=dir and diff:\n%s", golden, got)
	}
}

// A native <select> with the emulation (selectmenu.go), on any platform:
// testdata/select.golden. It behaves for the page as Chromium's own does on
// Linux (TestSelectGoldensSamePage), and the readers hear the dropdown.
func TestE2ENativeSelect(t *testing.T) {
	e2e(t)
	compareSelect(t, "select.golden")
}

// Chromium's own native <select> on Linux, without the emulation:
// testdata/select_linux.golden, the ground truth for what the page gets.
func TestE2ENativeSelectLinux(t *testing.T) {
	e2e(t)
	if runtime.GOOS != "linux" {
		t.Skip("Chromium's own <select> behaves as recorded on Linux only")
	}
	was := emulateSelectMenus
	emulateSelectMenus = false
	t.Cleanup(func() { emulateSelectMenus = was })
	compareSelect(t, "select_linux.golden")
}

// otherSelectsPage has the elements the emulation leaves alone: list boxes
// (<select multiple>, <select size="4">), which Chromium draws in the page
// everywhere, a custom combo box and a customizable select (appearance:
// base-select), whose picker Chromium draws in the page. Each logs its keys
// and changes, and whether its keydown was left to the page (not
// defaultPrevented: the page's window listener runs after the emulation's).
const otherSelectsPage = `<!doctype html>
<title>Other selects</title>
<style>#base, #base::picker(select) { appearance: base-select }</style>
<select id="multi" multiple><option>A</option><option>B</option><option>C</option></select>
<select id="sized" size="4"><option>A</option><option>B</option><option>C</option></select>
<div id="custom" role="combobox" tabindex="0" aria-expanded="false">A</div>
<select id="base"><option id="baseA">A</option><option id="baseB">B</option><option id="baseC">C</option></select>
<script>
window.log = [];
for (const el of document.querySelectorAll('#multi, #sized, #custom')) {
  el.addEventListener('change', () => log.push(el.id + ' change ' + el.value));
}
window.addEventListener('keyup', (e) => log.push(e.target.id + ' ' + e.key + (e.defaultPrevented ? ' prevented' : '')));
window.addEventListener('keydown', (e) => { if (e.defaultPrevented) log.push(e.target.id + ' ' + e.key + ' prevented'); });
</script>`

// The emulation leaves list boxes, custom combo boxes and customizable
// selects alone, and Opts.NativeSelectMenus turns it off.
func TestE2ESelectMenusLeaveOthersAlone(t *testing.T) {
	e2e(t)
	b, _ := open(t, engine.Chromium)
	if !b.selectMenus {
		t.Fatal("the emulation isn't installed")
	}
	if err := Navigate(b, pageServer(t, otherSelectsPage).URL); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"multi", "sized", "custom"} {
		do(t, b, js(`document.getElementById('`+id+`').focus()`), press("ArrowDown"), press("Space"))
	}
	time.Sleep(100 * time.Millisecond)
	got, err := b.active.Evaluate(`() => log.join('|')`)
	if err != nil {
		t.Fatal(err)
	}
	// The list boxes move and change by themselves; nothing is prevented.
	want := "multi change A|multi ArrowDown|multi  |sized change A|sized ArrowDown|sized  |custom ArrowDown|custom  "
	if got != want {
		t.Errorf("log = %q, want %q", got, want)
	}

	// The customizable select: Chromium's ArrowDown opens its in-page picker,
	// focusing the selected option, which gets the keyup; nothing is
	// prevented. Escape closes it, the value unchanged.
	do(t, b, js(`(() => { log.length = 0; document.getElementById('base').focus(); })()`), press("ArrowDown"))
	time.Sleep(100 * time.Millisecond)
	got, err = b.active.Evaluate(`() => [log.join('|'), base.matches(':open'), document.activeElement.id].join(' / ')`)
	if err != nil {
		t.Fatal(err)
	}
	if want := "baseA ArrowDown / true / baseA"; got != want {
		t.Errorf("base-select, ArrowDown: log / open / focused = %q, want %q", got, want)
	}
	do(t, b, press("Escape"))
	time.Sleep(100 * time.Millisecond)
	got, err = b.active.Evaluate(`() => [base.matches(':open'), document.activeElement.id, base.value].join(' / ')`)
	if err != nil {
		t.Fatal(err)
	}
	if want := "false / base / A"; got != want {
		t.Errorf("base-select, Escape: open / focused / value = %q, want %q", got, want)
	}

	dir := t.TempDir()
	off, err := Open(Opts{VideoDir: filepath.Join(dir, "video"), ArtifactsDir: filepath.Join(dir, "artifacts"), NativeSelectMenus: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = Close(off) })
	if off.selectMenus {
		t.Error("NativeSelectMenus: the emulation is installed")
	}
}

// With Opts.MacSelectKeys, a closed native <select> takes Chromium's macOS
// keys (select_type.cc with LayoutThemeMac): ArrowUp / ArrowDown, Space, F4
// and Alt+arrows open the dropdown, VoiceOver saying the menu's opening
// speech, and the value changes only when an option is chosen there; the
// other navigation keys leave it alone and scroll, and Enter submits the
// form instead of opening it.
func TestE2ENativeSelectMacKeys(t *testing.T) {
	e2e(t)
	dir := t.TempDir()
	b, err := Open(Opts{Browser: engine.Chromium, VideoDir: filepath.Join(dir, "video"), ArtifactsDir: filepath.Join(dir, "artifacts"), MacSelectKeys: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = Close(b) })
	if err := Navigate(b, pageServer(t, selectPage).URL); err != nil {
		t.Fatal(err)
	}
	if err := StartAnnouncing(b, ""); err != nil {
		t.Fatal(err)
	}
	// The page is tall enough to scroll, and its form has a submit button
	// that logs its clicks.
	do(t, b, js(`(() => {
  document.body.style.height = '5000px';
  const go = document.createElement('button');
  go.id = 'go'; go.textContent = 'Go';
  go.addEventListener('click', () => selectEvents.push('submit click'));
  document.querySelector('form').append(go);
})()`))
	state := func() (value string, events []string, expanded bool) {
		t.Helper()
		ds := Perform(b, []action.Action{js(`(() => JSON.stringify({value: s.value, events: selectEvents.splice(0)}))()`)})
		if len(ds) != 1 || !ds[0].Succeeded || ds[0].Result == nil {
			t.Fatalf("reading the select: %+v", ds)
		}
		var st struct {
			Value  string   `json:"value"`
			Events []string `json:"events"`
		}
		var raw string // the result is the returned string, JSON-quoted
		if err := json.Unmarshal([]byte(*ds[0].Result), &raw); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal([]byte(raw), &st); err != nil {
			t.Fatal(err)
		}
		fe, err := Focused(b)
		if err != nil {
			t.Fatal(err)
		}
		return st.Value, st.Events, fe != nil && fe.Expanded != nil && *fe.Expanded
	}
	reset := func() {
		t.Helper()
		do(t, b, selectReset.actions...)
		heardBoth(t, b, "", 400*time.Millisecond)
		state()
	}
	opening := []string{"menu", "6 items", "Apples", "checkmark"}

	// Each opening key opens the dropdown, as Space does, with the value
	// unchanged; Escape closes it.
	for _, k := range []string{"ArrowDown", "ArrowUp", "Space", "F4", "Alt+ArrowDown", "Alt+ArrowUp"} {
		reset()
		do(t, b, press(k))
		vo, _ := heardBoth(t, b, "checkmark", 2*time.Second)
		if fmt.Sprint(vo) != fmt.Sprint(opening) {
			t.Errorf("%s: VoiceOver said %q, want %q", k, vo, opening)
		}
		value, events, expanded := state()
		if value != "Apples" || !expanded || strings.Contains(strings.Join(events, "|"), "change") {
			t.Errorf("%s: value %q, expanded %v, events %q; want Apples, open, no change", k, value, expanded, events)
		}
		do(t, b, press("Escape"))
		heardBoth(t, b, "", 400*time.Millisecond)
		if value, _, expanded := state(); value != "Apples" || expanded {
			t.Errorf("%s, Escape: value %q, expanded %v", k, value, expanded)
		}
	}

	// ArrowDown, ArrowDown, Enter chooses the next option: input and change
	// fire once, when it is chosen.
	reset()
	do(t, b, press("ArrowDown"))
	heardBoth(t, b, "checkmark", 2*time.Second)
	if value, events, _ := state(); value != "Apples" || fmt.Sprint(events) != "[keydown ArrowDown]" {
		t.Errorf("ArrowDown: value %q, events %q", value, events)
	}
	do(t, b, press("ArrowDown"), press("Enter"))
	heardBoth(t, b, "", 400*time.Millisecond)
	if value, events, expanded := state(); value != "Bananas" || expanded || fmt.Sprint(events) != "[input Bananas change Bananas]" {
		t.Errorf("ArrowDown, Enter: value %q, expanded %v, events %q; want Bananas, closed, one input and change", value, expanded, events)
	}

	// The other navigation keys leave a closed <select> alone and scroll
	// the page; Enter doesn't open it but clicks the form's submit button.
	reset()
	for _, k := range []string{"ArrowRight", "ArrowLeft", "PageDown", "PageUp", "Home", "End", "Enter"} {
		do(t, b, press(k))
		time.Sleep(100 * time.Millisecond)
		value, events, expanded := state()
		want := "[keydown " + k + "]"
		if k == "Enter" {
			want = "[keydown Enter submit click]"
		}
		if value != "Apples" || expanded || fmt.Sprint(events) != want {
			t.Errorf("%s: value %q, expanded %v, events %q; want Apples, closed, %s", k, value, expanded, events, want)
		}
	}
	got, err := b.active.Evaluate(`() => window.scrollY > 0`)
	if err != nil {
		t.Fatal(err)
	}
	if got != true {
		t.Errorf("End: page scrolled: %v", got)
	}
	do(t, b, press("Home"))
	time.Sleep(100 * time.Millisecond)
	if got, err := b.active.Evaluate(`() => window.scrollY === 0`); err != nil || got != true {
		t.Errorf("Home: scrollY is 0: %v (%v)", got, err)
	}
}

// customizableSelectPage has a customizable select (appearance: base-select,
// its picker too) and a classic one, after a button.
const customizableSelectPage = `<!doctype html>
<title>Customizable select</title>
<style>#colour, #colour::picker(select) { appearance: base-select }</style>
<main>
<button id="before">Before</button>
<label for="colour">Colour</label>
<select id="colour"><option>Red</option><option selected>Green</option><option>Blue</option></select>
<label for="size">Size</label>
<select id="size"><option>Small</option><option>Medium</option></select>
<style>#only { appearance: base-select }</style>
<label for="only">Only</label>
<select id="only"><option>Red</option><option selected>Green</option><option>Blue</option></select>
</main>`

// A customizable select is left to Chromium's own keys and in-page picker,
// with the emulation in either mode: Space, the arrow keys or a click open
// the picker, focusing the selected option, and VoiceOver says it as
// Chromium exposes it (name, "selected", position), never the native menu's
// "menu", "checkmark" or "Closing menu". A classic select on the same page
// is still emulated.
func TestE2ECustomizableSelect(t *testing.T) {
	e2e(t)
	for _, mac := range []bool{false, true} {
		t.Run(fmt.Sprintf("MacSelectKeys=%v", mac), func(t *testing.T) {
			dir := t.TempDir()
			b, err := Open(Opts{Browser: engine.Chromium, VideoDir: filepath.Join(dir, "video"), ArtifactsDir: filepath.Join(dir, "artifacts"), MacSelectKeys: mac})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = Close(b) })
			if err := Navigate(b, pageServer(t, customizableSelectPage).URL); err != nil {
				t.Fatal(err)
			}
			if err := StartAnnouncing(b, ""); err != nil {
				t.Fatal(err)
			}
			TakeAnnouncements(b)
			state := func() string {
				t.Helper()
				got, err := b.active.Evaluate(`() => [colour.matches(':open'), document.activeElement.textContent, colour.value].join(' / ')`)
				if err != nil {
					t.Fatal(err)
				}
				return fmt.Sprint(got)
			}
			menuWords := func(what string, vo []string) {
				t.Helper()
				for _, w := range vo {
					if w == "menu" || w == "checkmark" || w == "Closing menu" || strings.HasSuffix(w, " items") {
						t.Errorf("%s: VoiceOver said the native menu's %q: %q", what, w, vo)
					}
				}
			}
			focusColour := func() {
				t.Helper()
				do(t, b, js(`document.getElementById('before').focus()`), press("Tab"))
				heardBoth(t, b, "", 400*time.Millisecond)
			}
			opened := []string{"Green", "selected", "2 of 3"}
			for _, k := range []string{"Space", "ArrowDown"} {
				focusColour()
				do(t, b, press(k))
				vo, _ := heardBoth(t, b, "2 of 3", 2*time.Second)
				if len(vo) < 3 || fmt.Sprint(vo[len(vo)-3:]) != fmt.Sprint(opened) {
					t.Errorf("%s: VoiceOver said %q, want it to end %q", k, vo, opened)
				}
				menuWords(k, vo)
				if got, want := state(), "true / Green / Green"; got != want {
					t.Errorf("%s: open / focused / value = %q, want %q", k, got, want)
				}
				do(t, b, press("ArrowDown"))
				vo, _ = heardBoth(t, b, "3 of 3", 2*time.Second)
				if fmt.Sprint(vo) != fmt.Sprint([]string{"Blue", "3 of 3"}) {
					t.Errorf("%s, ArrowDown: VoiceOver said %q, want [Blue 3 of 3]", k, vo)
				}
				do(t, b, press("Escape"))
				vo, _ = heardBoth(t, b, "", 600*time.Millisecond)
				menuWords(k+", Escape", vo)
				if got, want := state(), "false / RedGreenBlue / Green"; got != want {
					t.Errorf("%s, Escape: open / focused / value = %q, want %q", k, got, want)
				}
			}
			// A click opens it too.
			do(t, b, click("#colour"))
			vo, _ := heardBoth(t, b, "2 of 3", 2*time.Second)
			menuWords("click", vo)
			if got, want := state(), "true / Green / Green"; got != want {
				t.Errorf("click: open / focused / value = %q, want %q", got, want)
			}
			do(t, b, press("Escape"))
			heardBoth(t, b, "", 400*time.Millisecond)

			// The classic select is still the emulated native menu.
			do(t, b, js(`document.getElementById('size').focus()`))
			heardBoth(t, b, "", 400*time.Millisecond)
			do(t, b, press("Space"))
			vo, _ = heardBoth(t, b, "checkmark", 2*time.Second)
			if want := []string{"menu", "2 items", "Small", "checkmark"}; fmt.Sprint(vo) != fmt.Sprint(want) {
				t.Errorf("classic select, Space: VoiceOver said %q, want %q", vo, want)
			}
			do(t, b, press("Escape"))
			heardBoth(t, b, "", 600*time.Millisecond)

			// appearance: base-select on the select alone (its picker computes
			// to none) is not customizable: Chromium opens its native popup, so
			// it is still the emulated menu.
			do(t, b, js(`document.getElementById('only').focus()`))
			heardBoth(t, b, "", 400*time.Millisecond)
			do(t, b, press("Space"))
			vo, _ = heardBoth(t, b, "checkmark", 2*time.Second)
			if want := []string{"menu", "3 items", "Green", "checkmark"}; fmt.Sprint(vo) != fmt.Sprint(want) {
				t.Errorf("select-only base-select, Space: VoiceOver said %q, want %q", vo, want)
			}
		})
	}
}

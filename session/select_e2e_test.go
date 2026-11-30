package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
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

// compareSelect compares this platform's transcript with Linux's.
func compareSelect(t *testing.T) {
	t.Helper()
	got := recordSelect(t)
	if path := os.Getenv("ACLIO_SELECT_RECORD"); path != "" {
		if err := os.WriteFile(path, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Logf("wrote %s", path)
		return
	}
	want, err := os.ReadFile(filepath.Join("testdata", "select_linux.golden"))
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Errorf("the native <select> transcript differs from Linux's (testdata/select_linux.golden); record it with ACLIO_SELECT_RECORD=path and diff:\n%s", got)
	}
}

// The ground truth for native <select> parity: the keys a closed and an open
// native <select> gets, recorded on Linux (Chromium's own behaviour) into
// testdata/select_linux.golden. On macOS the emulation (selectmenu.go) must
// give the same transcript. ACLIO_SELECT_RECORD=path writes this platform's
// transcript to path instead of comparing it with the golden file.
func TestE2ENativeSelect(t *testing.T) {
	e2e(t)
	compareSelect(t)
}

// The emulation, turned on wherever the test runs, gives Linux's transcript
// too: on Linux, this checks it against Chromium's own behaviour.
func TestE2ENativeSelectEmulated(t *testing.T) {
	e2e(t)
	was := emulateSelectMenus
	emulateSelectMenus = true
	t.Cleanup(func() { emulateSelectMenus = was })
	compareSelect(t)
}

// otherSelectsPage has the elements the emulation leaves alone: list boxes
// (<select multiple>, <select size="4">), which Chromium draws in the page
// everywhere, and a custom combo box. Each logs its keys and changes, and
// whether its keydown was left to the page (not defaultPrevented: the page's
// window listener runs after the emulation's).
const otherSelectsPage = `<!doctype html>
<title>Other selects</title>
<select id="multi" multiple><option>A</option><option>B</option><option>C</option></select>
<select id="sized" size="4"><option>A</option><option>B</option><option>C</option></select>
<div id="custom" role="combobox" tabindex="0" aria-expanded="false">A</div>
<script>
window.log = [];
for (const el of document.querySelectorAll('#multi, #sized, #custom')) {
  el.addEventListener('change', () => log.push(el.id + ' change ' + el.value));
}
window.addEventListener('keyup', (e) => log.push(e.target.id + ' ' + e.key + (e.defaultPrevented ? ' prevented' : '')));
window.addEventListener('keydown', (e) => { if (e.defaultPrevented) log.push(e.target.id + ' ' + e.key + ' prevented'); });
</script>`

// The emulation leaves list boxes and custom combo boxes alone, and
// Opts.NativeSelectMenus turns it off.
func TestE2ESelectMenusLeaveOthersAlone(t *testing.T) {
	e2e(t)
	was := emulateSelectMenus
	emulateSelectMenus = true
	t.Cleanup(func() { emulateSelectMenus = was })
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

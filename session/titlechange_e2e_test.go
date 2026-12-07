package session

import (
	"reflect"
	"testing"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

const titleChangePage = `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>Home – App</title></head><body><p>Start</p><button id="b">Save</button></body></html>`

// The page's script changing document.title while the document is NVDA's
// focus (nothing focused): NVDA speaks the new title alone
// (event_nameChange on its focus), in browse mode and in focus mode after
// focus was lost. Not while a button has focus, not asleep, not an unchanged
// title, not a title set while the page loads (the load says it once);
// VoiceOver hears nothing of it.
func TestE2EDocumentTitleChange(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, pageServer(t, titleChangePage), "/")

	// Chromium fires EVENT_OBJECT_NAMECHANGE on the root only when its name
	// doesn't come from its contents: Blink takes it from <title>.
	cdp, err := b.active.Context().NewCDPSession(b.active)
	if err != nil {
		t.Fatal(err)
	}
	res, err := cdp.Send("Accessibility.getFullAXTree", map[string]any{})
	cdp.Detach() //nolint:errcheck
	if err != nil {
		t.Fatal(err)
	}
	nodes, _ := res.(map[string]any)["nodes"].([]any)
	if len(nodes) == 0 {
		t.Fatal("no accessibility tree")
	}
	root, _ := nodes[0].(map[string]any)
	if role, _ := root["role"].(map[string]any); role["value"] != "RootWebArea" {
		t.Fatalf("root role %v", role)
	}
	name, _ := root["name"].(map[string]any)
	if name["value"] != "Home – App" {
		t.Fatalf("root name %v, want the title", name["value"])
	}
	var used string
	sources, _ := name["sources"].([]any)
	for _, s := range sources {
		src, _ := s.(map[string]any)
		if src["value"] != nil && src["superseded"] != true {
			used, _ = src["type"].(string)
			if ns, _ := src["nativeSource"].(string); ns != "" {
				used += "/" + ns
			}
			break
		}
	}
	if used == "" || used == "contents" {
		t.Fatalf("root name from %q (sources %v), want not contents", used, sources)
	}
	t.Logf("root web area's name from %s", used)

	setTitle := func(title string) action.Action { return js(`document.title = '` + title + `'`) }
	check := func(label string, nvda, vo, want []string) {
		t.Helper()
		if len(nvda) == 0 && len(want) == 0 {
			nvda = nil
		}
		if !reflect.DeepEqual(nvda, want) {
			t.Errorf("%s: NVDA %q, want %q", label, nvda, want)
		}
		if len(vo) != 0 {
			t.Errorf("%s: VoiceOver %q, want nothing", label, vo)
		}
	}

	// Browse mode, nothing focused: the new title, kept as NVDA+X's.
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	do(t, b, setTitle("Settings – App"))
	vo, nvda := heardBoth(t, b, "Settings – App", 2*time.Second)
	check("browse mode", nvda, vo, []string{"Settings – App"})
	nvda, vo, _ = browseStep(t, b, press("NVDA+x"))
	check("NVDA+X", nvda, vo, []string{"Settings – App"})
	// The same title again: no change.
	nvda, vo, _ = browseStep(t, b, setTitle("Settings – App"))
	check("unchanged", nvda, vo, nil)
	// In NVDA's speech mode: on-demand silent, beeps one beep.
	browseStep(t, b, press("NVDA+s"))
	nvda, vo, _ = browseStep(t, b, setTitle("Inbox (3) – App"))
	check("on-demand", nvda, vo, nil)
	browseStep(t, b, press("NVDA+s"), press("NVDA+s")) // off, beeps
	nvda, vo, _ = browseStep(t, b, setTitle("Inbox (4) – App"))
	check("beeps", nvda, vo, []string{"(beep)"})
	browseStep(t, b, press("NVDA+s")) // talk

	// A button focused: the document isn't NVDA's focus.
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	if err := b.active.Focus("#b"); err != nil {
		t.Fatal(err)
	}
	heardBoth(t, b, "button", 2*time.Second)
	nvda, vo, _ = browseStep(t, b, setTitle("Profile – App"))
	check("a button focused", nvda, vo, nil)

	// Focus mode after focus was lost: "<title> document", then the change.
	do(t, b, js(`document.getElementById('b').blur()`))
	vo, nvda = heardBoth(t, b, "document", 2*time.Second)
	check("focus lost", nvda, vo, []string{"Profile – App", "document"})
	do(t, b, setTitle("Settings – App"))
	vo, nvda = heardBoth(t, b, "Settings – App", 2*time.Second)
	check("focus mode after focus lost", nvda, vo, []string{"Settings – App"})

	// Asleep: nothing, and nothing on waking for it.
	if nvda, _, _ := browseStep(t, b, press("NVDA+Shift+S")); !reflect.DeepEqual(nvda, []string{"Sleep mode on"}) {
		t.Fatalf("NVDA+Shift+S: NVDA %q", nvda)
	}
	nvda, vo, _ = browseStep(t, b, setTitle("Asleep – App"))
	check("asleep", nvda, vo, nil)
	browseStep(t, b, press("NVDA+Shift+S"))
	if title, _ := b.active.Title(); title != "Asleep – App" {
		t.Errorf("title %q", title)
	}

	// A title set while the page loads (by its script, and in its load
	// handler) is part of the load, which says it once.
	loading := pageServer(t, `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>First</title></head><body><p>Loaded</p>`+
		`<script>document.title = 'Second'; addEventListener('load', () => { document.title = 'Ready – App'; });</script></body></html>`)
	if err := Navigate(b, loading.URL+"/"); err != nil {
		t.Fatal(err)
	}
	_, nvda = heardBoth(t, b, "", 1500*time.Millisecond)
	count := 0
	for _, s := range nvda {
		switch s {
		case "Ready – App":
			count++
		case "First", "Second":
			t.Errorf("page load: NVDA %q, says a title set before it loaded", nvda)
		}
	}
	if count != 1 {
		t.Errorf("page load: NVDA %q, want the title once", nvda)
	}
}

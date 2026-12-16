package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// frameServer serves an outer page with a same-origin and a cross-origin
// iframe (the server answers on localhost and 127.0.0.1, two origins): open
// it at the URL it returns.
func frameServer(t *testing.T) (*httptest.Server, string) {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		if r.URL.Path == "/inner" {
			fmt.Fprint(w, `<!doctype html><title>Inner</title><h2>Inner heading</h2><button id="b">Inner button</button>
<div role="status" id="s"></div>
<script>document.getElementById('b').onclick = () => { document.getElementById('s').textContent = 'Clicked ' + location.search.slice(1); };</script>`)
			return
		}
		port := r.Host[strings.LastIndex(r.Host, ":"):]
		fmt.Fprintf(w, `<!doctype html><title>Outer</title><main><h1>Outer</h1>
<button id="before">Before</button>
<iframe title="Same" src="/inner?same"></iframe>
<iframe title="Cross" src="http://127.0.0.1%s/inner?cross"></iframe>
<p>After</p></main>`, port)
	}))
	t.Cleanup(srv.Close)
	return srv, strings.Replace(srv.URL, "127.0.0.1", "localhost", 1) + "/"
}

// Iframes, same-origin and cross-origin: browse mode reads into them ("…
// frame", "out of frame"), focus inside them is heard (NVDA announcing the
// frame and its document as it enters them), their live regions speak, and
// the report commands and Focused look inside them.
func TestE2EFrames(t *testing.T) {
	e2e(t)
	srv, url := frameServer(t)
	b := openAnnouncing(t, srv, "/inner")
	if err := Navigate(b, url); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	for _, want := range [][]string{
		{"button", "Before"},
		{"Same", "frame", "heading", "level 2", "Inner heading"},
		{"button", "Inner button"},
		{"out of frame", "Cross", "frame", "heading", "level 2", "Inner heading"},
		{"button", "Inner button"},
		{"out of frame", "After"},
	} {
		if nvda, _, _ := browseStep(t, b, press("ArrowDown")); !reflect.DeepEqual(nvda, want) {
			t.Errorf("ArrowDown: NVDA %q, want %q", nvda, want)
		}
	}
	browseStep(t, b, press("Control+Home"))
	if nvda, _, _ := browseStep(t, b, press("b"), press("b")); !reflect.DeepEqual(nvda, []string{"Before", "button", "Same", "frame", "Inner button", "button"}) {
		t.Errorf("quick navigation into a frame: NVDA %q", nvda)
	}

	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	if err := b.active.Focus("#before"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	for _, c := range []struct {
		key       string
		nvda, vo  []string
		frameName string // Focused's frame afterwards
	}{
		{"Tab", []string{"Same", "frame", "Inner", "document", "Inner button", "button"}, []string{"Inner button", "button", onPage("button"), buttonHint, exitHint}, "Same"},
		{"Tab", []string{"Cross", "frame", "Inner", "document", "Inner button", "button"}, []string{"Inner button", "button", onPage("button"), buttonHint, exitHint}, "Cross"},
		{"Enter", []string{"Clicked cross"}, []string{"Clicked cross"}, "Cross"}, // its live region
		{"NVDA+Tab", []string{"Inner button", "button", "focused"}, nil, "Cross"},
		{"NVDA+ArrowUp", []string{"Inner button"}, nil, "Cross"},
		{"Shift+Tab", []string{"Same", "frame", "Inner", "document", "Inner button", "button"}, []string{"Inner button", "button", onPage("button"), buttonHint, exitHint}, "Same"},
		{"Shift+Tab", []string{"Before", "button"}, []string{"Before", "button", onIn("button", "main"), buttonHint}, ""},
	} {
		nvda, vo, _ := browseStep(t, b, press(c.key))
		if !reflect.DeepEqual(nvda, c.nvda) || !reflect.DeepEqual(vo, c.vo) && len(vo)+len(c.vo) > 0 {
			t.Errorf("%s: NVDA %q VoiceOver %q, want NVDA %q VoiceOver %q", c.key, nvda, vo, c.nvda, c.vo)
		}
		fe, err := Focused(b)
		if err != nil || fe == nil {
			t.Fatalf("%s: Focused %v, err %v", c.key, fe, err)
		}
		frame := ""
		for _, ctx := range fe.Context {
			if ctx.Role == "iframe" {
				frame = ctx.Name
			}
		}
		if frame != c.frameName {
			t.Errorf("%s: Focused's frame %q, want %q (context %+v)", c.key, frame, c.frameName, fe.Context)
		}
	}

	browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
	if nvda, _, _ := browseStep(t, b, press("Tab")); !reflect.DeepEqual(nvda, []string{"Same", "frame", "Inner button", "button"}) {
		t.Errorf("browse mode focus into a frame: NVDA %q", nvda)
	}
	if got := NVDAMode(b); got != action.NVDAModeBrowse {
		t.Errorf("mode %q, want Browse", got)
	}
	// Enter activates the frame's button; its live region speaks in browse
	// mode too, for both readers (VoiceOver is a separate program).
	if nvda, vo, _ := browseStep(t, b, press("Enter")); !reflect.DeepEqual(nvda, []string{"Clicked same"}) || !reflect.DeepEqual(vo, []string{"Clicked same"}) {
		t.Errorf("browse mode Enter: NVDA %q VoiceOver %q, want both Clicked same", nvda, vo)
	}

	// Native selection mode selects inside the frame's own document.
	browseStep(t, b, nvdaMode(action.NVDAModeNativeSelection), press("Control+Home"), press("ArrowDown"), press("ArrowDown"))
	if nvda, _, _ := browseStep(t, b, press("Shift+End")); !reflect.DeepEqual(nvda, []string{"Inner heading selected"}) {
		t.Errorf("Shift+End in the frame: NVDA %q", nvda)
	}
	selections := map[string]string{}
	for _, f := range b.active.Frames() {
		v, _ := f.Evaluate(`() => getSelection().toString()`)
		s, _ := v.(string)
		selections[f.URL()] = s
	}
	for u, s := range selections {
		want := ""
		if strings.HasSuffix(u, "?same") {
			want = "Inner heading"
		}
		if s != want {
			t.Errorf("page selection in %s = %q, want %q", u, s, want)
		}
	}
}

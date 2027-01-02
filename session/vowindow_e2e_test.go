package session

import (
	"reflect"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// VoiceOver's cursor leaves the web area for Chrome's window (vowindow.go):
// VO-Shift-Up at the page's top level and VO-Shift-Escape; VO-Right /
// VO-Left (and flickRight / flickLeft) move among the tab strip, the toolbar
// and the web area; VO-Shift-Down interacts with the tab strip and the
// toolbar, whose tabs and controls are read and pressed with VO-Space;
// VO-Shift-Down on the web area goes back into the page. The page's
// commands do nothing there. NVDA hears none of the VO keys.
func TestE2EVoiceOverChromeWindow(t *testing.T) {
	e2e(t)
	srv := voServer(t)
	b := openAnnouncing(t, srv, "/")
	SetNVDAModes(b, []action.NVDAMode{action.NVDAModeFocus})
	// A second tab, "Other", then back to the first, "Shop".
	browseStep(t, b, action.Action{Type: action.TypeTabOpen, Data: action.TabOpen{}})
	browseStep(t, b, goTo(srv.URL+"/"))
	browseStep(t, b, js(`document.title = 'Other'`))
	browseStep(t, b, action.Action{Type: action.TypeTabSwitch, Data: action.TabSwitch{Index: 1}})

	toolbarGroup := []string{"toolbar", inWindow("toolbar", "Shop"), "To enter this toolbar, press Control-Option-Shift-Down Arrow."}
	inToolbar := onIn("button", "toolbar")
	for _, c := range []struct {
		key    string
		want   []string
		result string
	}{
		// The hint's promise: out of the web area, onto it in the window.
		{"VO+Shift+ArrowUp", []string{voSoundStopInteracting, "out of web content", "Shop", "web content", webAreaHint("Shop"), enterWebAreaHint}, "stopped interacting with the web area"},
		{"VO+ArrowRight", []string{voSoundBoundary}, "last item of Chrome's window"},
		{"VO+ArrowLeft", toolbarGroup, "the toolbar"},
		// The page's commands do nothing there.
		{"VO+U", nil, "aren't simulated in Chrome's own interface"},
		{"VO+A", nil, "aren't simulated in Chrome's own interface"},
		{"VO+Shift+N", toolbarGroup[1:], "hint"},
		// The tab came from about:blank: Back is enabled, Forward dimmed.
		{"VO+Shift+ArrowDown", []string{voSoundInteract, "Back", "button", inToolbar, buttonHint, "Press to go back, context menu to see history"}, "Keyboard focus followed it"},
		{"VO+ArrowRight", []string{"Forward", "dimmed", "button", inToolbar, "This item is dimmed.", "Press to go forward, context menu to see history"}, ""},
		{"VO+Space", nil, "dimmed"},
		{"VO+ArrowRight", []string{"Reload", "button", inToolbar, buttonHint, "Reload this page"}, "Keyboard focus followed it"},
		{"VO+ArrowRight", nil, ""}, // the address bar: checked below
		{"VO+ArrowRight", []string{"Chrome", "menu pop-up", "button", inToolbar, "To display a list of options, press Control-Option-Space.", "Customize and control Google Chrome"}, ""},
		{"VO+ArrowRight", []string{voSoundBoundary}, "last item of the toolbar"},
		{"VO+Space", nil, "isn't simulated"},
		{"VO+Shift+ArrowUp", append([]string{voSoundStopInteracting, "out of toolbar"}, toolbarGroup...), "stopped interacting with the toolbar"},
		{"VO+ArrowLeft", []string{"tab group", inWindow("tab group", "Shop"), "To enter this tab group, press Control-Option-Shift-Down Arrow."}, "the tab strip"},
		{"VO+ArrowLeft", []string{voSoundBoundary}, "first item of Chrome's window"},
		{"VO+Shift+ArrowDown", []string{voSoundInteract, "Shop", "selected", "tab", "1 of 2", onIn("tab", "tab group"), "To select this tab, press Control-Option-Space."}, "interacting with the tab strip"},
		{"VO+Space", nil, "the active tab already"},
		{"VO+ArrowRight", []string{"Other", "tab", "2 of 2", onIn("tab", "tab group"), "To select this tab, press Control-Option-Space."}, ""},
	} {
		nvda, vo, results := browseStep(t, b, press(c.key))
		if len(nvda) != 0 {
			t.Errorf("%s: NVDA %q, want nothing (a VO key)", c.key, nvda)
		}
		if c.want == nil && c.key == "VO+ArrowRight" {
			// The address bar: its name, its address, "edit text".
			if len(vo) < 3 || vo[0] != "Address and search bar" || vo[2] != "edit text" || !slicesContain(vo, onIn("edit text", "toolbar")) {
				t.Errorf("%s onto the address bar: VoiceOver %q", c.key, vo)
			}
			continue
		}
		if !reflect.DeepEqual(vo, c.want) && !(len(vo) == 0 && len(c.want) == 0) {
			t.Errorf("%s: VoiceOver %q, want %q", c.key, vo, c.want)
		}
		if c.result != "" && (len(results) == 0 || !strings.Contains(strings.Join(results, " "), c.result)) {
			t.Errorf("%s: results %q, want %q in them", c.key, results, c.result)
		}
	}
	// VO-Space on another tab activates it, heard as a tab switch.
	_, vo, _ := browseStep(t, b, press("VO+Space"))
	if want := []string{"Other", "web content"}; !reflect.DeepEqual(vo, want) {
		t.Errorf("VO+Space on the second tab: VoiceOver %q, want %q", vo, want)
	}
	if title, _ := b.active.Title(); title != "Other" {
		t.Errorf("VO+Space on the second tab: active tab %q, want Other", title)
	}

	// VO-Shift-Escape from inside the page reaches the window too; on the
	// toolbar's address bar VO-Space focuses it; VO-Right goes on from
	// there to the Chrome button, focus with it.
	browseStep(t, b, press("VO+ArrowRight"), press("VO+ArrowRight"))
	if _, vo, _ := browseStep(t, b, press("VO+Shift+Escape")); !reflect.DeepEqual(vo, []string{voSoundStopInteracting, "out of web content", "Other", "web content", webAreaHint("Other"), enterWebAreaHint}) {
		t.Errorf("VO+Shift+Escape in the page: VoiceOver %q", vo)
	}
	browseStep(t, b, press("VO+ArrowLeft"), press("VO+Shift+ArrowDown"), press("VO+ArrowRight"), press("VO+ArrowRight"), press("VO+ArrowRight"))
	nvda, vo, results := browseStep(t, b, press("VO+Space"))
	if len(nvda) != 0 || len(vo) < 5 || vo[0] != "Address and search bar" || vo[2] != "edit text" || vo[len(vo)-1] != "selected" {
		t.Errorf("VO+Space on the address bar: NVDA %q, VoiceOver %q, want VoiceOver's speech of the field focused", nvda, vo)
	}
	if !omniboxFocused(b) || !strings.Contains(strings.Join(results, " "), "address bar already had focus") {
		t.Errorf("VO+Space on the address bar: focused %v, results %q", omniboxFocused(b), results)
	}
	if _, vo, _ := browseStep(t, b, press("VO+ArrowRight")); len(vo) == 0 || vo[0] != "Chrome" {
		t.Errorf("VO+ArrowRight from the focused address bar: VoiceOver %q, want the Chrome button", vo)
	}
	if omniboxFocused(b) || !toolbarFocused(b.nvda) {
		t.Errorf("VO+ArrowRight from the focused address bar: address bar focused %v, toolbar %v, want focus on the Chrome button", omniboxFocused(b), toolbarFocused(b.nvda))
	}
	// Escape gives focus back to the page, the cursor with it.
	browseStep(t, b, press("Escape"))
	if _, vo, _ := browseStep(t, b, press("VO+Shift+Home")); len(vo) == 0 || vo[0] != "Welcome" {
		t.Errorf("VO+Shift+Home after Escape: VoiceOver %q, want the page's first item", vo)
	}

	// Trackpad Commander: twoFingerFlickLeft out, flickLeft along, and
	// twoFingerFlickRight on the web area back in.
	browseStep(t, b, voGesture(action.VOGestureVORotateClockwise))
	if _, vo, _ := browseStep(t, b, voGesture(action.VOGestureTwoFingerFlickLeft)); len(vo) < 2 || vo[1] != "out of web content" {
		t.Errorf("twoFingerFlickLeft at the top level: VoiceOver %q, want out of the web area", vo)
	}
	if _, vo, _ := browseStep(t, b, voGesture(action.VOGestureFlickLeft)); len(vo) == 0 || vo[0] != "toolbar" {
		t.Errorf("flickLeft in the window: VoiceOver %q, want the toolbar", vo)
	}
	browseStep(t, b, voGesture(action.VOGestureFlickRight))
	if _, vo, _ := browseStep(t, b, voGesture(action.VOGestureTwoFingerFlickRight)); len(vo) < 2 || vo[0] != voSoundInteract || vo[1] != "Welcome" {
		t.Errorf("twoFingerFlickRight on the web area: VoiceOver %q, want back on the heading", vo)
	}

	// VO-Space on Reload reloads the page, the cursor back in it.
	browseStep(t, b, press("VO+Shift+Escape"), press("VO+ArrowLeft"), press("VO+Shift+ArrowDown"), press("VO+ArrowRight"), press("VO+ArrowRight"))
	_, vo, results = browseStep(t, b, press("VO+Space"))
	if !strings.Contains(strings.Join(results, " "), "Chrome reloaded") || !slicesContain(vo, "web content") {
		t.Errorf("VO+Space on Reload: VoiceOver %q, results %q", vo, results)
	}
	if _, vo, _ := browseStep(t, b, press("VO+ArrowRight")); len(vo) == 0 || vo[0] != "Welcome" {
		t.Errorf("VO+ArrowRight after the reload: VoiceOver %q, want the page's first item", vo)
	}
}

func slicesContain(s []string, v string) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

// Allow cursor wrapping in Chrome's window (voWindowStep): VO-Right on its
// last item, the web area, goes round to the first, the tab strip, and
// VO-Left back, each with the wrap sound before the item and no boundary
// sound; "Mute sound effects" silences it. NVDA hears none of it.
func TestE2EVoiceOverChromeWindowWrapping(t *testing.T) {
	e2e(t)
	srv := voServer(t)
	for _, muted := range []bool{false, true} {
		b := openAnnouncing(t, srv, "/")
		SetVoiceOverCursorWrapping(b, true)
		SetVoiceOverMuteSounds(b, muted)
		browseStep(t, b, press("VO+Shift+ArrowUp"))
		for _, c := range []struct{ key, first string }{
			{"VO+ArrowRight", "tab group"}, // web area → tab strip
			{"VO+ArrowLeft", "Shop"},       // tab strip → web area
		} {
			nvda, vo, results := browseStep(t, b, press(c.key))
			if len(nvda) != 0 {
				t.Errorf("muted %v, %s: NVDA %q, want nothing (a VO key)", muted, c.key, nvda)
			}
			want := c.first
			if !muted {
				if len(vo) == 0 || vo[0] != voSoundWrap {
					t.Errorf("muted %v, %s: VoiceOver %q, want %q first", muted, c.key, vo, voSoundWrap)
				} else {
					vo = vo[1:]
				}
			}
			if len(vo) == 0 || vo[0] != want || slicesContain(vo, voSoundWrap) || slicesContain(vo, voSoundBoundary) {
				t.Errorf("muted %v, %s: VoiceOver %q, want %q after the wrap (and no other sound)", muted, c.key, vo, want)
			}
			r := strings.Join(results, " ")
			if !strings.Contains(r, "wrapped around") || strings.Contains(r, "plays its wrap sound") == muted {
				t.Errorf("muted %v, %s: results %q, want the wrap and the sound worded", muted, c.key, results)
			}
		}
	}
}

package session

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// NVDA+B in NVDA's own windows reads the window's objects: the dialog,
// then its controls in order, each after the containers it is in, a
// message box's message as a text object of its own; the navigator object
// isn't simulated there.
func TestSpeakForegroundWindows(t *testing.T) {
	b := &Browser{}
	a := &announcer{nvda: nvdaOf(b)}
	st := a.nvda
	read := func(label string, want []string) {
		t.Helper()
		from := len(a.said)
		msg, err := speakForegroundKey(a, st)
		if err != nil {
			t.Fatal(err)
		}
		if got := preset.NVDASaid(a.said[from:]); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: NVDA %q, want %q", label, got, want)
		}
		if !strings.Contains(msg, "say all over objects") || !strings.Contains(msg, "didn't reach the page") {
			t.Errorf("%s: result %q", label, msg)
		}
	}

	openSettingsPanel(a, panelReviewCursor)
	st.settingsPanel.msg = &panelMessage{title: "Error", text: "Something wrong", yesNo: true}
	read("a settings message box", []string{"Error", "dialog", "Something wrong", "Something wrong", "Yes", "button", "No", "button"})
	st.settingsPanel = nil

	openFind(a, false)
	read("the Find dialog", []string{"Find", "dialog", "Type the text you wish to find", "combo box", "Type the text you wish to find", "edit", "blank",
		"Case sensitive", "check box", "not checked", "Alt plus S", "OK", "button", "Cancel", "button"})
	st.find = nil

	st.exitDialog = &exitDialog{focus: exitCancel}
	read("the Exit dialog", []string{"Exit NVDA", "dialog", "What would you like to do?", "combo box", "Exit", "collapsed", "Alt plus D",
		"OK", "button", "Cancel", "button"})
	st.exitDialog = nil

	openBrowseable(a, "Last spoken information", "hello\nworld")
	read("a message window", []string{"Last spoken information", "dialog", "Last spoken information", "document", "hello", "world",
		"Copy", "button", "Alt plus C", "Close", "button"})
	st.message = nil

	st.dialog = &elementsList{focus: ctlTree, selected: -1}
	from := len(a.said)
	if _, err := speakForegroundKey(a, st); err != nil {
		t.Fatal(err)
	}
	got := preset.NVDASaid(a.said[from:])
	if want := []string{"Activate", "button", "unavailable", "Move to", "button", "unavailable", "Alt plus M", "Cancel", "button"}; len(got) < len(want) ||
		!reflect.DeepEqual(got[:4], []string{"Elements List", "dialog", "Type:", "grouping"}) || !reflect.DeepEqual(got[len(got)-len(want):], want) {
		t.Errorf("the Elements List: NVDA %q", got)
	}
	st.dialog = nil

	// NVDA's menu: the foreground window is the hidden main frame, which the
	// simulation has no objects for.
	st.nvdaMenu = &nvdaMenu{path: []int{0}}
	from = len(a.said)
	msg, err := speakForegroundKey(a, st)
	if err != nil {
		t.Fatal(err)
	}
	if got := preset.NVDASaid(a.said[from:]); len(got) != 0 || !strings.Contains(msg, "hidden main frame") {
		t.Errorf("NVDA's menu: NVDA %q, result %q", got, msg)
	}
	st.nvdaMenu = nil

	// No page: Chrome's window and its tool bar (Back and Forward
	// unavailable with no history), no document; the navigator object on
	// the last object read, the app menu button.
	from = len(a.said)
	msg, err = speakForegroundKey(a, st)
	if err != nil {
		t.Fatal(err)
	}
	got = preset.NVDASaid(a.said[from:])
	if len(got) < 3 || got[1] != "window" || got[2] != "tool bar" || slices.Contains(got, "document") ||
		!slices.Contains(got, "Back") || !reflect.DeepEqual(got[len(got)-4:len(got)-2], []string{"Chrome", "menu button"}) ||
		!strings.Contains(msg, "no document") || !strings.Contains(msg, "tab strip") || strings.Contains(msg, "toolbars and tabs") {
		t.Errorf("no page: NVDA %q, result %q", got, msg)
	}
	if st.winNav.window != chromeWindowKey || st.winNav.inPage {
		t.Errorf("no page: navigator %+v, want on Chrome's app menu button", st.winNav)
	}
	st.winNav = winNavState{}

	// The JavaScript dialogs and the Open dialog: their own objects.
	for _, c := range []struct {
		jd   *jsDialog
		want []string
	}{
		{&jsDialog{kind: "alert", title: "example.com says", message: "Saved"}, []string{"example dot com says", "dialog", "Saved", "Saved", "OK", "button"}},
		{&jsDialog{kind: "prompt", title: "example.com says", message: "Name?", text: []rune("Ann")}, []string{"example dot com says", "dialog", "Name?", "edit", "Ann",
			"OK", "button", "Cancel", "button"}},
		{&jsDialog{kind: fileChooserKind, title: fileChooserTitle, focus: jsField}, []string{"Open", "dialog", "File name:", "combo box", "blank",
			"Open", "button", "Cancel", "button"}},
	} {
		from := len(a.said)
		if msg := jsDialogForeground(a, c.jd); !strings.Contains(msg, "still open") {
			t.Errorf("%s: result %q", c.jd.kind, msg)
		}
		if got := preset.NVDASaid(a.said[from:]); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: NVDA %q, want %q", c.jd.kind, got, c.want)
		}
	}
}

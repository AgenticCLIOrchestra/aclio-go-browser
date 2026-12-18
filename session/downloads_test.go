package session

import (
	"reflect"
	"testing"
	"time"
)

// Chrome's download bubble strings, as generated_resources.grd has them on
// Windows, and the status line and byte counts built from them.
func TestDownloadWords(t *testing.T) {
	if got, want := downloadWords.inactive, "This dialog is not currently focused. Press Alt-Shift A to focus this dialog."; got != want {
		t.Errorf("IDS_SHOW_BUBBLE_INACTIVE_DESCRIPTION = %q, want %q", got, want)
	}
	for _, c := range []struct{ got, want string }{
		{downloadWords.title, "Recent download history"},
		{downloadWords.tooltip, "Downloads"},
		{downloadWords.inProgressOne, "1 download in progress"},
		{downloadWords.newDownload, "New download available"},
	} {
		if c.got != c.want {
			t.Errorf("got %q, want %q", c.got, c.want)
		}
	}
	for _, c := range []struct {
		n    int64
		want string
	}{
		{0, "0 B"}, {8, "8 B"}, {2048, "2,048 B"}, {3072, "3.0 KB"}, {150 * 1024, "150 KB"},
		{2 << 20, "2.0 MB"}, {1536 << 20, "1.5 GB"},
	} {
		if got := formatBytes(c.n); got != c.want {
			t.Errorf("formatBytes(%d) = %q, want %q", c.n, got, c.want)
		}
	}
	now := time.Now()
	for _, c := range []struct {
		it   dlItem
		want string
	}{
		{dlItem{state: dlInProgress, total: 8}, "0/8 B • Starting..."},
		{dlItem{state: dlInProgress, received: 1 << 20, total: 4 << 20}, "1.0/4.0 MB • Resuming..."},
		{dlItem{state: dlInProgress, received: 100}, "100 B • Resuming..."},
		{dlItem{state: dlCompleted, total: 8, doneAt: now}, "8 B • Done"},
		{dlItem{state: dlCompleted, total: 8, doneAt: now.Add(-90 * time.Second)}, "8 B • 1 minute ago"},
		{dlItem{state: dlCompleted, total: 8, doneAt: now.Add(-3 * time.Hour)}, "8 B • 3 hours ago"},
		{dlItem{state: dlCanceled}, "Canceled"},
	} {
		if got := dlStatus(&c.it, now); got != c.want {
			t.Errorf("dlStatus(%+v) = %q, want %q", c.it, got, c.want)
		}
	}
}

// The downloads' state machine: the bubble opens (announced) for the first
// download only, rows are added newest first, the tooltip follows the
// downloads, and the controls' names follow the rows' states.
func TestDownloadState(t *testing.T) {
	ds := &dlState{}
	now := time.Now()
	if got := ds.tooltip(); got != "Downloads" {
		t.Errorf("tooltip before any = %q", got)
	}
	if !ds.begin("a", "report.csv", "http://x/report.csv") || !ds.shown {
		t.Fatal("the first download didn't open the bubble")
	}
	if ds.begin("a", "report.csv", "http://x/report.csv") {
		t.Error("the same download began twice")
	}
	if got := ds.tooltip(); got != "1 download in progress" {
		t.Errorf("tooltip in progress = %q", got)
	}
	names := func() []string {
		var out []string
		for _, c := range dlControls(ds) {
			out = append(out, dlControlName(c, now))
		}
		return out
	}
	if got, want := names(), []string{"report.csv 0 B • Starting...", "Pause report.csv", "Cancel report.csv"}; !reflect.DeepEqual(got, want) {
		t.Errorf("controls in progress = %q, want %q", got, want)
	}
	ds.focused, ds.focus = true, 1
	if ds.begin("b", "a.pdf", "http://x/a.pdf") {
		t.Error("a second download announced the open bubble again")
	}
	if ds.focus != 4 {
		t.Errorf("focus after a row was added above = %d, want 4 (Pause report.csv)", ds.focus)
	}
	if got := ds.tooltip(); got != "2 downloads in progress" {
		t.Errorf("tooltip, two in progress = %q", got)
	}
	ds.progress("b", dlCompleted, 1234, 1234, now)
	ds.progress("a", dlCompleted, 8, 8, now)
	if got := ds.tooltip(); got != "New download available" {
		t.Errorf("tooltip once done = %q", got)
	}
	want := []string{"a.pdf 1,234 B • Done", "Show a.pdf in folder", "Open a.pdf", "report.csv 8 B • Done", "Show report.csv in folder", "Open report.csv"}
	if got := names(); !reflect.DeepEqual(got, want) {
		t.Errorf("controls done = %q, want %q", got, want)
	}
	fe := dlElement(ds, 0, now)
	if len(fe.Context) != 1 || fe.Context[0].Role != "dialog" || fe.Context[0].Name != "Recent download history" || *fe.Role != "button" {
		t.Errorf("dlElement = %+v", fe)
	}
	ds.close()
	if ds.shown || ds.focused || len(ds.rows) != 0 {
		t.Error("close left the bubble open")
	}
	if !ds.begin("c", "c.txt", "blob:x") || len(ds.rows) != 1 || ds.focused {
		t.Error("a download after the bubble closed didn't open it anew with its row alone")
	}
	ds.progress("c", dlCanceled, 0, 0, now)
	if got := names(); !reflect.DeepEqual(got, []string{"c.txt Canceled"}) {
		t.Errorf("a canceled download's controls = %q", got)
	}
	for k, want := range map[string]bool{"Alt+Shift+A": true, "Alt+Shift+a": true, "Shift+Alt+KeyA": true, "Alt+A": false, "Control+Alt+Shift+A": false} {
		if got := isFocusInactivePopupKey(k); got != want {
			t.Errorf("isFocusInactivePopupKey(%q) = %v", k, got)
		}
	}
}

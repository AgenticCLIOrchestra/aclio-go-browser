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
	// The grd's is_macosx variant, which VoiceOver hears.
	if got, want := downloadWords.inactiveMac, "This dialog is not currently focused. Press Command-Shift-Option A to focus this dialog."; got != want {
		t.Errorf("IDS_SHOW_BUBBLE_INACTIVE_DESCRIPTION (Mac) = %q, want %q", got, want)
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
		{dlItem{state: dlInProgress, received: 1 << 20, total: 4 << 20, rate: 1 << 20}, "↓ 1.0/4.0 MB • 3 seconds left"},
		{dlItem{state: dlInProgress, received: 1, total: 2, rate: 1}, "↓ 1/2 B • 1 second left"},
		{dlItem{state: dlInProgress, received: 1 << 20, total: 100 << 20, rate: 1 << 20}, "↓ 1.0/100 MB • 2 minutes left"},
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

// dlLeft rounds to the nearest unit as Chrome's TimeFormat does.
func TestDownloadLeftRounding(t *testing.T) {
	for _, c := range []struct {
		d    time.Duration
		want string
	}{
		{2300 * time.Millisecond, "2 seconds left"},
		{59400 * time.Millisecond, "59 seconds left"},
		{59500 * time.Millisecond, "1 minute left"},
		{3580 * time.Second, "1 hour left"},
		{59*time.Minute + 20*time.Second, "59 minutes left"},
		{23*time.Hour + 48*time.Minute, "1 day left"},
		{23 * time.Hour, "23 hours left"},
	} {
		if got := dlLeft(c.d); got != c.want {
			t.Errorf("dlLeft(%v) = %q, want %q", c.d, got, c.want)
		}
	}
}

// The downloads' state machine: the bubble opens (announced) for the first
// download only, rows are added newest first, the tooltip follows the
// downloads, and the controls' names follow the rows' states.
func TestDownloadState(t *testing.T) {
	ds := &dlState{}
	now := time.Now()
	if got := dlTooltip(ds); got != "Downloads" {
		t.Errorf("tooltip before any = %q", got)
	}
	if !dlBegin(ds, "a", "report.csv", "http://x/report.csv", now) || !ds.shown {
		t.Fatal("the first download didn't open the bubble")
	}
	if dlBegin(ds, "a", "report.csv", "http://x/report.csv", now) {
		t.Error("the same download began twice")
	}
	if got := dlTooltip(ds); got != "1 download in progress" {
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
	if dlBegin(ds, "b", "a.pdf", "http://x/a.pdf", now) {
		t.Error("a second download announced the open bubble again")
	}
	if ds.focus != 4 {
		t.Errorf("focus after a row was added above = %d, want 4 (Pause report.csv)", ds.focus)
	}
	if got := dlTooltip(ds); got != "2 downloads in progress" {
		t.Errorf("tooltip, two in progress = %q", got)
	}
	dlProgress(ds, "b", dlCompleted, 1234, 1234, now)
	dlProgress(ds, "a", dlCompleted, 8, 8, now)
	if got := dlTooltip(ds); got != "New download available" {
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
	dlClose(ds)
	if ds.shown || ds.focused || len(ds.rows) != 0 {
		t.Error("close left the bubble open")
	}
	if !dlBegin(ds, "c", "c.txt", "blob:x", now) || len(ds.rows) != 1 || ds.focused {
		t.Error("a download after the bubble closed didn't open it anew with its row alone")
	}
	dlProgress(ds, "c", dlCanceled, 0, 0, now)
	if got := names(); !reflect.DeepEqual(got, []string{"c.txt Canceled"}) {
		t.Errorf("a canceled download's controls = %q", got)
	}
	// A row above the focused control losing its quick actions keeps focus on
	// the same control.
	ds = &dlState{}
	dlBegin(ds, "a", "a", "u", now)
	dlProgress(ds, "a", dlCompleted, 8, 8, now)
	dlBegin(ds, "b", "b", "u", now)
	ds.focused, ds.focus = true, 5 // Open a
	dlProgress(ds, "b", dlCanceled, 0, 0, now)
	if got := dlControlName(dlControls(ds)[ds.focus], now); got != "Open a" {
		t.Errorf("focus after a row above was canceled is on %q, want Open a", got)
	}
	for k, want := range map[string]bool{"Alt+Shift+A": true, "Alt+Shift+a": true, "Shift+Alt+KeyA": true, "Alt+A": false, "Control+Alt+Shift+A": false} {
		if got := isFocusInactivePopupKey(k); got != want {
			t.Errorf("isFocusInactivePopupKey(%q) = %v", k, got)
		}
	}
}

// The rate comes from successive progress events, and the time left follows.
func TestDownloadRate(t *testing.T) {
	ds := &dlState{}
	now := time.Now()
	dlBegin(ds, "a", "a.bin", "u", now)
	dlProgress(ds, "a", dlInProgress, 0, 100, now.Add(time.Second))
	if got := dlStatus(ds.items[0], now.Add(time.Second)); got != "0/100 B • Starting..." {
		t.Errorf("status before bytes = %q", got)
	}
	dlProgress(ds, "a", dlInProgress, 10, 100, now.Add(2*time.Second))
	if got := dlStatus(ds.items[0], now.Add(2*time.Second)); got != "↓ 10/100 B • 9 seconds left" {
		t.Errorf("status with a rate = %q", got)
	}
}

package session

import "testing"

// Blink's rules for the active modal dialog, from focusin records.
func TestLiveModalAfterFocus(t *testing.T) {
	const dlg, button, container, other = 1, 2, 3, 4
	shown := []liveDialog{{ID: dlg, Modal: true}}
	inFocused := []liveDialog{{ID: dlg, Modal: true, InFocused: true}}
	for _, c := range []struct {
		name   string
		active int
		f      liveFocusMove
		want   int
	}{
		{"focus inside makes it active", 0, liveFocusMove{Focus: button, Modal: dlg, Dialogs: shown}, dlg},
		{"focus on the active dialog keeps it", dlg, liveFocusMove{Focus: dlg, Modal: dlg, Dialogs: shown}, dlg},
		{"focus on a dialog that wasn't active", 0, liveFocusMove{Focus: dlg, Modal: dlg, Dialogs: shown}, 0},
		{"focus on another dialog itself ends the active one", dlg, liveFocusMove{Focus: other, Modal: other, Dialogs: shown}, 0},
		{"focus on an element containing it keeps it", dlg, liveFocusMove{Focus: container, Dialogs: inFocused}, dlg},
		{"focus elsewhere ends it", dlg, liveFocusMove{Focus: other, Dialogs: shown}, 0},
		{"no longer modal", dlg, liveFocusMove{Focus: container, Dialogs: []liveDialog{{ID: dlg, InFocused: true}}}, 0},
		{"hidden or gone", dlg, liveFocusMove{Focus: container, Dialogs: []liveDialog{{ID: dlg, Modal: true, Hidden: true, InFocused: true}}}, 0},
		{"not known any more", dlg, liveFocusMove{Focus: container}, 0},
		{"no focus: checked alone", dlg, liveFocusMove{Dialogs: shown}, dlg},
	} {
		if got := liveModalAfterFocus(c.active, c.f); got != c.want {
			t.Errorf("%s: %d, want %d", c.name, got, c.want)
		}
	}
	if got := liveModalNow(dlg, shown); got != dlg {
		t.Errorf("a batch with it shown: %d, want it kept", got)
	}
	if got := liveModalNow(dlg, []liveDialog{{ID: dlg, Modal: true, Hidden: true}}); got != 0 {
		t.Errorf("a batch with it hidden: %d, want none", got)
	}
	if got := liveModalNow(0, shown); got != 0 {
		t.Errorf("none active: %d", got)
	}
}

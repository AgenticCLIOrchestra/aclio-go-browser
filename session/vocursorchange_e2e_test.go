package session

import (
	"testing"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// VoiceOver speaks changes to the item under its cursor that isn't focused,
// as Chromium posts its value, row count and expanded notifications for any
// element: VO+Space on an unfocusable role=checkbox says "checked", a
// progress bar under the cursor its new value (or a tone), a table the cursor
// is in its new row count, a status (not live) its new text. NVDA's feed is
// unchanged: its progress bar beeps alone.
func TestE2EVoiceOverCursorChanges(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	SetVoiceOverHints(b, false)
	do(t, b, js(`document.body.innerHTML = '<h1>Tasks</h1>'
  + '<div role="checkbox" id="c" aria-checked="false">Agree</div>'
  + '<div role="progressbar" id="p" aria-label="Upload" aria-valuenow="10"></div>'
  + '<div role="button" id="x" aria-expanded="false">More</div>'
  + '<table id="t" role="treegrid"><tr role="row" id="r1" aria-expanded="false"><td>A</td></tr><tr role="row" id="r2" hidden><td>A1</td></tr></table>'
  + '<div role="status" id="s" aria-live="off">Idle</div>';
const c = document.getElementById('c');
c.addEventListener('click', () => c.setAttribute('aria-checked', c.getAttribute('aria-checked') === 'true' ? 'false' : 'true'));
const x = document.getElementById('x');
x.addEventListener('click', () => x.setAttribute('aria-expanded', x.getAttribute('aria-expanded') === 'true' ? 'false' : 'true'));`))
	TakeAnnouncements(b)
	step := func(name string, wantVO, wantNVDA []string, as ...action.Action) {
		t.Helper()
		nvda, vo, _ := browseStep(t, b, as...)
		if v, n := heardBoth(t, b, "", 300*time.Millisecond); len(v)+len(n) > 0 {
			vo, nvda = append(vo, v...), append(nvda, n...)
		}
		if !sameSpeech(vo, wantVO) || !sameSpeech(nvda, wantNVDA) {
			t.Errorf("%s: VoiceOver %q, NVDA %q; want VoiceOver %q, NVDA %q", name, vo, nvda, wantVO, wantNVDA)
		}
	}
	browseStep(t, b, press("VO+Shift+Home"), press("VO+ArrowRight")) // Tasks, then the checkbox
	step("VO+Space", []string{"checked"}, nil, press("VO+Space"))
	step("VO+Space again", []string{"unchecked"}, nil, press("VO+Space"))
	// The page changing it, the cursor on it, is heard the same.
	step("page checks it", []string{"checked"}, nil, js(`document.getElementById('c').setAttribute('aria-checked', 'true')`))

	// A progress bar under the cursor: its new value; NVDA beeps as before.
	browseStep(t, b, press("VO+ArrowRight"))
	setP := func(v string) action.Action {
		return js(`document.getElementById('p').setAttribute('aria-valuenow', '` + v + `')`)
	}
	step("progress 40", []string{"40"}, []string{"(sound: progress beep 40%)"}, setP("40"))
	SetVoiceOverProgressChanges(b, preset.VoiceOverProgressPlayTone)
	step("progress 50, play tone", []string{voProgressTone}, []string{"(sound: progress beep 50%)"}, setP("50"))
	SetVoiceOverProgressChanges(b, preset.VoiceOverProgressDoNothing)
	step("progress 60, do nothing", nil, []string{"(sound: progress beep 60%)"}, setP("60"))

	// VO+Backslash on an unfocusable aria-expanded element.
	browseStep(t, b, press("VO+ArrowRight"))
	step("VO+Backslash", []string{"expanded"}, nil, press("VO+Backslash"))
	// aria-disabled and aria-label changes are not value or expanded notifications.
	step("aria-disabled and aria-label", nil, nil, js(`var x = document.getElementById('x'); x.setAttribute('aria-disabled', 'true'); x.setAttribute('aria-label', 'New')`))

	// Rows of the treegrid the cursor is on: said when a row expands and the
	// count changes, not when rows are inserted (Chromium posts no row count
	// change for that) nor when an expanded row adds none.
	if _, vo, _ := browseStep(t, b, press("VO+ArrowRight")); len(vo) == 0 || vo[0] != "tree grid" {
		t.Fatalf("VO+ArrowRight to the treegrid: VoiceOver %q", vo)
	}
	step("hidden row, no change", nil, nil, js(`var r = document.getElementById('t').insertRow(); r.hidden = true; document.getElementById('r1').setAttribute('aria-expanded', 'true')`))
	step("insert row", nil, nil, js(`document.getElementById('t').insertRow().insertCell().textContent = 'B'`))
	step("row expands", []string{"3 rows"}, nil, js(`document.getElementById('r2').hidden = false; document.getElementById('r1').setAttribute('aria-expanded', 'false'); document.getElementById('r1').setAttribute('aria-expanded', 'true')`))
	SetVoiceOverRowChanges(b, preset.VoiceOverRowsPlayTone)
	step("rows, play tone", []string{voRowsTone}, nil, js(`document.getElementById('r2').hidden = true; document.getElementById('r1').setAttribute('aria-expanded', 'false')`))

	// A status that isn't live: its new text. A live one is said once, by
	// its live region.
	browseStep(t, b, press("VO+Shift+End"))
	step("status", []string{"Saved"}, nil, js(`document.getElementById('s').textContent = 'Saved'`))
	do(t, b, js(`document.getElementById('s').removeAttribute('aria-live')`))
	step("live status", []string{"Done"}, []string{"Done"}, js(`document.getElementById('s').textContent = 'Done'`))
	SetVoiceOverStatusChanges(b, preset.VoiceOverStatusPlayTone)
	step("live status, play tone", []string{"Sent", voStatusTone}, []string{"Sent"}, js(`document.getElementById('s').textContent = 'Sent'`))

	// Not on the cursor's item: nothing.
	step("elsewhere", nil, nil, js(`document.getElementById('c').setAttribute('aria-checked', 'false')`))
}

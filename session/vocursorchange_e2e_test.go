package session

import (
	"reflect"
	"testing"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// VoiceOver speaks changes to the item under its cursor that isn't focused,
// as Chromium posts its value, row count and expanded notifications for any
// element: VO+Space on an unfocusable role=checkbox says "checked", "Agree",
// "checkbox" (focus speech's words for the change), a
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
	step("VO+Space", []string{"checked", "Agree", "checkbox"}, nil, press("VO+Space"))
	step("VO+Space again", []string{"unchecked", "Agree", "checkbox"}, nil, press("VO+Space"))
	// The page changing it, the cursor on it, is heard the same.
	step("page checks it", []string{"checked", "Agree", "checkbox"}, nil, js(`document.getElementById('c').setAttribute('aria-checked', 'true')`))

	// A progress bar under the cursor: its new value as a percentage of its
	// range (0 to 100 here); NVDA beeps as before.
	browseStep(t, b, press("VO+ArrowRight"))
	setP := func(v string) action.Action {
		return js(`document.getElementById('p').setAttribute('aria-valuenow', '` + v + `')`)
	}
	step("progress 40", []string{"40 percent"}, []string{"(sound: progress beep 40%)"}, setP("40"))
	SetVoiceOverProgressChanges(b, preset.VoiceOverProgressPlayTone)
	step("progress 50, play tone", []string{voProgressTone}, []string{"(sound: progress beep 50%)"}, setP("50"))
	SetVoiceOverProgressChanges(b, preset.VoiceOverProgressDoNothing)
	step("progress 60, do nothing", nil, []string{"(sound: progress beep 60%)"}, setP("60"))
	// Of a range of 0 to 200, 100 is 50 percent to VoiceOver; NVDA's beep
	// is unchanged, by the value as it is.
	SetVoiceOverProgressChanges(b, preset.VoiceOverProgressSpeakUpdate)
	do(t, b, js(`document.getElementById('p').setAttribute('aria-valuemax', '200')`))
	TakeAnnouncements(b)
	step("progress 100 of 200", []string{"50 percent"}, []string{"(sound: progress beep 100%)"}, setP("100"))

	// VO+Backslash on an unfocusable aria-expanded element.
	browseStep(t, b, press("VO+ArrowRight"))
	step("VO+Backslash", []string{"More", "expanded", "button"}, nil, press("VO+Backslash"))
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
	// The change from the count VoiceOver last heard of, 1: the inserted row
	// B posted none, so with A1 shown it is 2 rows added, not 1.
	step("row expands", []string{"2 rows added"}, nil, js(`document.getElementById('r2').hidden = false; document.getElementById('r1').setAttribute('aria-expanded', 'false'); document.getElementById('r1').setAttribute('aria-expanded', 'true')`))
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

	// A watched hot spot (VO+Command+Shift+number): a change to its item's
	// text or value is said as its new text, by VoiceOver alone, wherever
	// the cursor is; once, with the cursor on it. Unwatched, or removed,
	// nothing.
	do(t, b, js(`document.body.insertAdjacentHTML('beforeend', '<p id="chat">No messages</p><div role="slider" id="v" aria-label="Volume" aria-valuenow="3"></div>')`))
	TakeAnnouncements(b)
	browseStep(t, b, press("VO+Shift+End"), press("VO+ArrowLeft")) // the chat
	step("set hot spot", []string{"Hot spot 1 set"}, nil, press("VO+Shift+1"))
	step("change, not watched", nil, nil, js(`document.getElementById('chat').textContent = 'Ann: hi'`))
	step("watch", []string{"Watching hot spot 1"}, nil, press("VO+Command+Shift+1"))
	browseStep(t, b, press("VO+Shift+Home"))
	step("watched change", []string{"Bob: hello"}, nil, js(`document.getElementById('chat').textContent = 'Bob: hello'`))
	step("same text", nil, nil, js(`document.getElementById('chat').textContent = 'Bob: hello'`))
	step("describe", []string{"Bob: hello"}, nil, press("VO+Command+1"))
	step("jump", []string{"Bob: hello"}, nil, press("VO+1"))
	step("watched change, cursor on it", []string{"Cy: hey"}, nil, js(`document.getElementById('chat').textContent = 'Cy: hey'`))
	// A value: the slider's, watched from elsewhere.
	browseStep(t, b, press("VO+Shift+End"))
	step("set hot spot 2", []string{"Hot spot 2 set"}, nil, press("VO+Shift+2"))
	step("watch 2", []string{"Watching hot spot 2"}, nil, press("VO+Command+Shift+2"))
	browseStep(t, b, press("VO+Shift+Home"))
	step("watched value", []string{"7"}, nil, js(`document.getElementById('v').setAttribute('aria-valuenow', '7')`))
	step("unwatch", []string{"Stopped watching hot spot 1"}, nil, press("VO+Command+Shift+1"))
	step("unwatched change", nil, nil, js(`document.getElementById('chat').textContent = 'Dee: bye'`))
	step("jump to 2", []string{"Volume slider"}, nil, press("VO+2"))
	step("remove watched 2", []string{"Hot spot 2 removed"}, nil, press("VO+Shift+2"))
	browseStep(t, b, press("VO+Shift+Home"))
	step("removed hot spot's change", nil, nil, js(`document.getElementById('v').setAttribute('aria-valuenow', '9')`))
}

// A hot spot on a run of text is kept on its element only when the text is
// all the element holds: in a mixed paragraph, or loose in the body, it stays
// on the text itself, so each run is its own spot and a watch reads only it.
func TestE2EVoiceOverHotSpotTextRuns(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	SetVoiceOverHints(b, false)
	do(t, b, js(`document.body.innerHTML = '<h1>Top</h1><p id="m">Hello <b>world</b> again</p>Loose text<p>End</p>'`))
	TakeAnnouncements(b)
	step := func(name string, want []string, as ...action.Action) {
		t.Helper()
		_, vo, _ := browseStep(t, b, as...)
		if v, _ := heardBoth(t, b, "", 300*time.Millisecond); len(v) > 0 {
			vo = append(vo, v...)
		}
		if !sameSpeech(vo, want) {
			t.Errorf("%s: VoiceOver %q; want %q", name, vo, want)
		}
	}
	// to puts the cursor on the n-th item after the heading (1 Hello, 2
	// world, 3 again, 4 Loose text, 5 End).
	to := func(n int) {
		t.Helper()
		browseStep(t, b, press("VO+Shift+Home"))
		for range n {
			browseStep(t, b, press("VO+ArrowRight"))
		}
	}
	to(3)
	step("set 3 on again", []string{"Hot spot 3 set"}, press("VO+Shift+3"))
	to(1)
	step("set 4 on Hello", []string{"Hot spot 4 set"}, press("VO+Shift+4"))
	step("3 is not removed from Hello", []string{"Hot spot 3 set"}, press("VO+Shift+3"))
	step("jump 3", []string{"Hello"}, press("VO+3"))
	step("remove 3", []string{"Hot spot 3 removed"}, press("VO+Shift+3"))
	to(4)
	step("set 5 on loose text", []string{"Hot spot 5 set"}, press("VO+Shift+5"))
	step("watch 5", []string{"Watching hot spot 5"}, press("VO+Command+Shift+5"))
	to(5)
	step("jump 5", []string{"Loose text"}, press("VO+5"))
	to(5)
	step("unrelated change", nil, js(`document.getElementById('m').lastChild.textContent = ' later'`))
}

// A menu button opening its menu: focus moves to the menu's first item as the
// button's aria-expanded changes. VoiceOver's cursor follows focus to the
// item before Chromium's expanded notification for the button reaches it, so
// VoiceOver says the item with its position and the menu after it, and no
// "expanded" (real VoiceOver with Chrome: "Rename menu item (1 of 3) menu
// Actions"). With cursor tracking off the cursor stays on the button, and its
// expanded change is said as the button read again ("Actions", "Actions",
// "menu pop-up", "expanded", "button"; not measured).
func TestE2EVoiceOverMenuButtonOpens(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	SetVoiceOverHints(b, false)
	do(t, b, js(`document.body.innerHTML = '<button id="btn" aria-haspopup="menu" aria-expanded="false" aria-controls="m">Actions</button>'
  + '<div role="menu" id="m" aria-label="Actions" hidden>'
  + '<div role="menuitem" tabindex="-1">Rename</div><div role="menuitem" tabindex="-1">Duplicate</div><div role="menuitem" tabindex="-1">Delete</div></div>'
  + '<button id="exp">Export</button><div role="dialog" id="d" aria-label="Revenue by region" hidden>'
  + '<div role="menu" aria-label="Revenue by region"><div role="menuitem" id="csv" tabindex="-1">Export to CSV</div><div role="menuitem" tabindex="-1">Export to PDF</div></div></div>';
const btn = document.getElementById('btn'), m = document.getElementById('m');
const items = () => [...m.querySelectorAll('[role=menuitem]')];
btn.addEventListener('click', () => { m.hidden = false; btn.setAttribute('aria-expanded', 'true'); items()[0].focus(); });
m.addEventListener('keydown', e => {
  const i = items().indexOf(document.activeElement);
  if (e.key === 'ArrowDown') { e.preventDefault(); items()[(i + 1) % 3].focus(); }
  if (e.key === 'Escape') { m.hidden = true; btn.setAttribute('aria-expanded', 'false'); btn.focus(); }
});
document.getElementById('exp').addEventListener('click', () => { document.getElementById('d').hidden = false; document.getElementById('csv').focus(); });`))
	do(t, b, js(`document.getElementById('btn').focus()`))
	TakeAnnouncements(b)
	step := func(name string, want []string, as ...action.Action) {
		t.Helper()
		_, vo, _ := browseStep(t, b, as...)
		if v, _ := heardBoth(t, b, "", 500*time.Millisecond); len(v) > 0 {
			vo = append(vo, v...)
		}
		if !sameSpeech(vo, want) {
			t.Errorf("%s: VoiceOver %q, want %q", name, vo, want)
		}
	}
	step("open", []string{"Rename", "menu item", "1 of 3", "menu", "Actions"}, press("Enter"))
	step("next", []string{"Duplicate", "menu item", "2 of 3"}, press("ArrowDown"))
	do(t, b, press("Escape"))
	TakeAnnouncements(b)

	// Case 34: a dialog whose menu is named like the dialog.
	do(t, b, js(`document.getElementById('exp').focus()`))
	TakeAnnouncements(b)
	_, vo, _ := browseStep(t, b, press("Enter"))
	if v, _ := heardBoth(t, b, "", 500*time.Millisecond); len(v) > 0 {
		vo = append(vo, v...)
	}
	if want := []string{"Export to CSV", "menu item", "1 of 2", "menu", "Revenue by region"}; len(vo) < len(want) || !reflect.DeepEqual(vo[len(vo)-len(want):], want) {
		t.Errorf("dialog's menu: VoiceOver %q, want it to end %q", vo, want)
	}
	do(t, b, js(`document.getElementById('d').hidden = true`))

	// Cursor tracking off: the cursor stays on the button, which expands.
	do(t, b, js(`document.getElementById('btn').focus()`))
	TakeAnnouncements(b)
	browseStep(t, b, press("VO+Shift+Fn+F3"))
	TakeAnnouncements(b)
	step("open, tracking off", []string{"Rename", "menu item", "1 of 3", "menu", "Actions", "Actions", "menu pop-up", "expanded", "button"}, press("Enter"))
}

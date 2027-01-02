package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

const editingPage = `<!doctype html><title>Edit</title>
<label for="t">Name</label> <input id="t">
<label for="pw">PIN</label> <input id="pw" type="password">
<label for="ta">Notes</label> <textarea id="ta"></textarea>
<div contenteditable id="rich" aria-label="Body"><p>One</p><p>Two words</p></div>
<div role="listbox" tabindex="0" id="lb" aria-label="Food" aria-activedescendant="o1">
  <div role="group" aria-label="Fruit"><div role="option" id="o1">Apple</div><div role="option" id="o2">Pear</div></div>
  <div role="group" aria-label="Vegetables"><div role="option" id="o3">Leek</div></div>
</div>
<div id="card" tabindex="0" aria-label="Card">Card body</div>
<label for="pf">City</label> <input id="pf" value="Paris">
<button id="sel" onmousedown="event.preventDefault()" onclick="document.getElementById('pf').select()">Select city</button>
<button id="open" onclick="document.getElementById('d').showModal(); document.getElementById('ok').focus()">Open</button>
<dialog id="d" aria-labelledby="dh"><h2 id="dh">Delete file?</h2><p>This can't be undone.</p><button id="ok">OK</button></dialog>
<div role="dialog" aria-label="Settings" id="ad"><p>Some text</p><button id="ab">Close</button></div>
<div role="alertdialog" aria-labelledby="ah" id="al"><h2 id="ah">Session expiring</h2><p>You will be <b>signed out</b>.</p><button id="alb">Stay</button></div>
<script>
const lb = document.getElementById('lb');
const ids = ['o1', 'o2', 'o3'];
lb.addEventListener('keydown', (e) => {
  const i = ids.indexOf(lb.getAttribute('aria-activedescendant'));
  if (e.key === 'ArrowDown' && i < ids.length - 1) { lb.setAttribute('aria-activedescendant', ids[i + 1]); e.preventDefault(); }
  if (e.key === 'ArrowUp' && i > 0) { lb.setAttribute('aria-activedescendant', ids[i - 1]); e.preventDefault(); }
});
</script>`

func editingServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, editingPage)
	}))
	t.Cleanup(srv.Close)
	return srv
}

// NVDA in focus mode: typing is echoed character by character (not the
// field's value), moving the caret speaks the character, word or line at it,
// Backspace the character it deleted, Delete the one now at the caret,
// Shift-selecting the selection change; a group around a list box's active
// descendant is announced as it's entered; a native <dialog> and an
// alertdialog have their text read on entry, a role="dialog" doesn't.
func TestE2EFocusModeEditing(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, editingServer(t), "/edit")
	expect := func(label string, want []string, as ...action.Action) {
		t.Helper()
		if nvda, _, _ := browseStep(t, b, as...); !reflect.DeepEqual(nvda, want) {
			t.Errorf("%s: NVDA %q, want %q", label, nvda, want)
		}
	}
	focus := func(sel string, want []string) {
		t.Helper()
		if err := b.active.Focus(sel); err != nil {
			t.Fatal(err)
		}
		expect("focus "+sel, want)
	}

	focus("#t", []string{"Name", "edit", "blank"}) // its empty text
	expect("typing", []string{"a", "b", "space", "c"}, typeText("#t", "ab c"))
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"ArrowLeft", []string{"c"}},
		{"ArrowLeft", []string{"space"}},
		{"Home", []string{"a"}},
		{"End", []string{"blank"}},
		{"Backspace", []string{"c"}}, // the character deleted
		{"ArrowLeft", []string{"space"}},
		{"Delete", []string{"blank"}}, // the character now at the caret
		{"Shift+ArrowLeft", []string{"b selected"}},
		{"Shift+Home", []string{"a selected"}},
		// A plain arrow collapsing the selection: the character, then what
		// is no longer selected (NVDA's auto select detection).
		{"ArrowRight", []string{"blank", "ab unselected"}},
		{"Control+ArrowLeft", []string{"ab"}},
		{"x", []string{"x"}},
		{"!", []string{"bang"}}, // NVDA's symbol name
		{"Shift+ArrowLeft", []string{"bang selected"}},
		{"ArrowRight", []string{"a", "bang unselected"}},
	} {
		expect(c.key, c.want, press(c.key))
	}
	if v, _ := b.active.Evaluate(`() => document.getElementById('t').value`); v != "x!ab" {
		t.Errorf("value %q, want x!ab", v)
	}
	expect("password", []string{"PIN", "edit", "protected", "blank", "star", "star"}, typeText("#pw", "12"))
	expect("textarea", []string{"Notes", "edit", "multi line", "blank", "o", "n", "e", "t", "w", "o"}, typeText("#ta", "one\ntwo"))
	expect("ArrowUp", []string{"one"}, press("ArrowUp"))
	expect("ArrowDown", []string{"two"}, press("ArrowDown"))

	// The groups are embedded groups to Chromium, which it looks through:
	// the options are one set (AXNode::IsEmbeddedGroup).
	focus("#lb", []string{"Food", "list", "Fruit", "grouping", "Apple", "1 of 3"})
	expect("ArrowDown", []string{"Pear", "2 of 3"}, press("ArrowDown"))
	expect("ArrowDown", []string{"Vegetables", "grouping", "Leek", "3 of 3"}, press("ArrowDown"))
	expect("ArrowUp", []string{"Fruit", "grouping", "Pear", "2 of 3"}, press("ArrowUp"))

	// A focusable <div> is a section to NVDA (Chrome's IA2_ROLE_SECTION);
	// VoiceOver says no role for it.
	if err := b.active.Focus("#card"); err != nil {
		t.Fatal(err)
	}
	if nvda, vo, _ := browseStep(t, b); !reflect.DeepEqual(nvda, []string{"Card", "section"}) || !reflect.DeepEqual(vo, []string{"Card"}) {
		t.Errorf("focusable div: NVDA %q VoiceOver %q", nvda, vo)
	}

	// Tab into a prefilled field selects its text, which NVDA reads; a
	// letter typed over it is echoed, then the selection's removal (the text
	// changed: speakSelectionChange's generalize). A button whose script
	// selects the field's text, focus staying in the field: NVDA hears that
	// too.
	expect("Tab into a prefilled field", []string{"City", "edit", "selected Paris"}, press("Tab"))
	expect("typed over its selection", []string{"x", "selection removed"}, press("x"))
	expect("typed on", []string{"y", "z"}, typeText("#pf", "yz"))
	expect("selected by the page", []string{"xyz selected"}, click("#sel"))
	expect("Backspace over it", []string{"z", "selection removed"}, press("Backspace"))

	expect("native dialog", []string{"Delete file?", "dialog", "This can't be undone.", "OK", "button"}, click("#open"))
	b.active.Evaluate(`() => document.getElementById('d').close()`)
	browseStep(t, b)
	focus("#ab", []string{"Settings", "dialog", "Close", "button"}) // role="dialog": no text
	// A full stop after a space doesn't end a sentence to NVDA: it's a "dot".
	focus("#alb", []string{"Session expiring", "dialog", "You will be signed out dot", "Stay", "button"})
}

// VoiceOver in an editable field echoes what each key did, as Chromium tells
// it the text inserted or deleted and the caret's moves: the typed character,
// the word a space or punctuation finishes, the character deleted, the text
// the caret passed, the line arrived on; never the field's whole value, and
// nothing in a password field. NVDA's echo is unchanged beside it.
func TestE2EVoiceOverEditingEcho(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, editingServer(t), "/edit")
	expect := func(label string, wantVO, wantNVDA []string, as ...action.Action) {
		t.Helper()
		nvda, vo, _ := browseStep(t, b, as...)
		if len(vo)+len(wantVO) > 0 && !reflect.DeepEqual(vo, wantVO) {
			t.Errorf("%s: VoiceOver %q, want %q", label, vo, wantVO)
		}
		if wantNVDA != nil && len(nvda)+len(wantNVDA) > 0 && !reflect.DeepEqual(nvda, wantNVDA) {
			t.Errorf("%s: NVDA %q, want %q", label, nvda, wantNVDA)
		}
	}
	// NVDA has no Option or Command key: it says nothing for the Mac's
	// editing keys.
	silent := []string{}
	if err := b.active.Focus("#t"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	expect("typing", []string{"h", "i", "hi", "t", "h", "e", "r", "e"},
		[]string{"h", "i", "space", "t", "h", "e", "r", "e"}, typeText("#t", "hi there"))
	expect("punctuation", []string{"there", "period"}, []string{"dot"}, press("."))
	expect("backspace", []string{"(lower pitch)", "period"}, []string{"dot"}, press("Backspace"))
	expect("arrow left", []string{"e"}, nil, press("ArrowLeft"))
	expect("end", []string{"e"}, nil, press("End"))
	// The Mac's word move, Option+ArrowLeft, on every host (macOS's
	// moveWordLeft:, maceditkeys.go).
	expect("word left", []string{"there"}, silent, press("Option+ArrowLeft"))
	expect("arrow right", []string{"t"}, nil, press("ArrowRight"))
	// Selecting: the text added, then "selected"; the text taken out (or
	// deselected by a plain arrow), then "unselected". NVDA says its own
	// words for it: after a plain arrow, the character at the caret, then
	// what is no longer selected (its auto select detection).
	expect("select a character", []string{"h", "selected"}, []string{"h selected"}, press("Shift+ArrowRight"))
	expect("select to the end", []string{"ere", "selected"}, []string{"ere selected"}, press("Shift+End"))
	expect("shrink", []string{"e", "unselected"}, []string{"e unselected"}, press("Shift+ArrowLeft"))
	expect("collapse", []string{"her", "unselected"}, []string{"h", "her unselected"}, press("ArrowLeft"))
	// Command+A, the Mac's select-all (selectAll:): VoiceOver's echo alone,
	// though NVDA then knows the selection, as its collapse shows.
	expect("select all", []string{"hi there", "selected"}, silent, press("Meta+a"))
	expect("collapse all", []string{"hi there", "unselected"}, []string{"blank", "hi there unselected"}, press("ArrowRight"))
	if _, err := b.active.Evaluate(`() => document.getElementById('t').setSelectionRange(2, 2)`); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	expect("select a space", []string{"space", "selected"}, []string{"space selected"}, press("Shift+ArrowRight"))
	expect("collapse a space", []string{"space", "unselected"}, []string{"t", "space unselected"}, press("ArrowRight"))
	// The Mac's editing keys, on every host (maceditkeys.go): VoiceOver
	// echoes the text the caret passed, the selection's change and the text
	// deleted; NVDA says nothing.
	expect("Command+ArrowLeft", []string{"hi"}, silent, press("Meta+ArrowLeft"))
	expect("Option+ArrowRight", []string{"hi"}, silent, press("Option+ArrowRight"))
	expect("Command+ArrowRight", []string{"there"}, silent, press("Command+ArrowRight"))
	expect("Option+Shift+ArrowLeft", []string{"there", "selected"}, silent, press("Option+Shift+ArrowLeft"))
	expect("collapse a word", []string{"there", "unselected"}, []string{"blank", "there unselected"}, press("ArrowRight"))
	expect("Shift+Command+ArrowLeft", []string{"hi there", "selected"}, silent, press("Shift+Meta+ArrowLeft"))
	expect("Command+ArrowRight collapsing", []string{"hi there", "unselected"}, silent, press("Meta+ArrowRight"))
	if _, err := b.active.Evaluate(`() => document.getElementById('t').setSelectionRange(2, 2)`); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	expect("Shift+Command+ArrowRight", []string{"there", "selected"}, silent, press("Shift+Meta+ArrowRight"))
	expect("Option+ArrowRight collapsing", []string{"there", "unselected"}, silent, press("Opt+ArrowRight"))
	expect("Option+Backspace", []string{"(lower pitch)", "there"}, silent, press("Option+Backspace"))
	expect("Command+Backspace", []string{"(lower pitch)", "hi"}, silent, press("Meta+Backspace"))
	if v, _ := b.active.Evaluate(`() => document.getElementById('t').value`); v != "" {
		t.Errorf("after Option+Backspace and Command+Backspace: value %q, want it empty", v)
	}
	// The Edit menu's keys, on every host (undo:, redo:, cut:, copy:,
	// paste:, maceditkeys.go): VoiceOver echoes the text they put in or took
	// out, as Chromium's value change tells it, once; copying says nothing.
	// NVDA hears none of them.
	value := func(label, want string) {
		t.Helper()
		if v, _ := b.active.Evaluate(`() => document.getElementById('t').value`); v != want {
			t.Errorf("after %s: value %q, want %q", label, v, want)
		}
	}
	expect("type abc", []string{"a", "b", "c"}, []string{"a", "b", "c"}, typeText("#t", "abc"))
	expect("Command+A before cutting", []string{"abc", "selected"}, silent, press("Meta+a"))
	expect("Command+X", []string{"(lower pitch)", "abc"}, silent, press("Meta+x"))
	value("Command+X", "")
	expect("Command+V", []string{"abc"}, silent, press("Meta+v"))
	value("Command+V", "abc")
	expect("Command+Z", []string{"(lower pitch)", "abc"}, silent, press("Meta+z"))
	value("Command+Z", "")
	expect("Shift+Command+Z", []string{"abc"}, silent, press("Shift+Meta+z"))
	value("Shift+Command+Z", "abc")
	// The page's paste event is the trusted one Chrome fires: cancelling it
	// pastes nothing, and VoiceOver says nothing.
	if _, err := b.active.Evaluate(`() => document.getElementById('t').addEventListener('paste', (e) => {
		window.__pasteTrusted = e.isTrusted;
		e.preventDefault();
	}, { once: true })`); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	expect("Command+V cancelled", nil, silent, press("Meta+v"))
	value("a cancelled Command+V", "abc")
	if v, _ := b.active.Evaluate(`() => window.__pasteTrusted`); v != true {
		t.Errorf("Command+V: the paste event's isTrusted %v, want true", v)
	}
	expect("Command+A before copying", []string{"abc", "selected"}, silent, press("Meta+a"))
	expect("Command+C", nil, silent, press("Meta+c"))
	value("Command+C", "abc")
	if clip := b.announcer.nvda.clipboard; clip != "abc" {
		t.Errorf("after Command+C: the clipboard holds %q, want \"abc\"", clip)
	}
	expect("Command+X clearing", []string{"(lower pitch)", "abc"}, silent, press("Meta+x"))
	value("Command+X clearing", "")
	// Outside a field Command+C copies the page's selection too.
	if _, err := b.active.Evaluate(`() => {
		const card = document.getElementById('card'); card.focus();
		getSelection().selectAllChildren(card);
	}`); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	browseStep(t, b, press("Meta+c"))
	if clip := b.announcer.nvda.clipboard; clip != "Card body" {
		t.Errorf("after Command+C on the page: the clipboard holds %q, want \"Card body\"", clip)
	}
	if err := b.active.Focus("#t"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	// Change Pitch, the default for capitals and for deleting: VoiceOver's
	// "(higher pitch)" before a typed capital, "(lower pitch)" before the
	// text deleted, each an item of VoiceOver's alone; NVDA's own capital
	// pitch marker (capItems) is unchanged beside it.
	expect("capital typed", []string{"(higher pitch)", "H", "i"}, []string{"(higher pitch)", "H", "i"}, typeText("#t", "Hi"))
	expect("deleted at a lower pitch", []string{"(lower pitch)", "i"}, []string{"i"}, press("Backspace"))
	expect("capital deleted", []string{"(lower pitch)", "(higher pitch)", "H"}, []string{"(higher pitch)", "H"}, press("Backspace"))

	if err := b.active.Focus("#pw"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	expect("password", []string{voSoundSecureCharacter, voSoundSecureCharacter}, []string{"star", "star"}, typeText("#pw", "12"))
	expect("password arrow", nil, nil, press("ArrowLeft"))
	expect("password backspace", nil, nil, press("Backspace"))

	if err := b.active.Focus("#ta"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	expect("textarea", []string{"o", "n", "e", "one", "t", "w", "o"}, nil, typeText("#ta", "one\ntwo"))
	expect("line up", []string{"one"}, nil, press("ArrowUp"))
	// Verbosity > Hints > "Append phonetic pronunciation to single
	// characters": VoiceOver says each character it echoes alone, then its
	// phonetic word; NVDA's echo doesn't change.
	SetVoiceOverPhoneticCharacters(b, true)
	expect("phonetic typing", []string{"a alpha"}, []string{"a"}, press("a"))
	expect("phonetic digit", []string{"1 one"}, []string{"1"}, press("1"))
	expect("phonetic backspace", []string{"(lower pitch)", "1 one"}, nil, press("Backspace"))
	expect("phonetic arrow left", []string{"a alpha"}, nil, press("ArrowLeft"))
	SetVoiceOverPhoneticCharacters(b, false)
	expect("phonetic off", []string{"a"}, nil, press("ArrowRight"))
	// A custom punctuation group: Email (on Some) Ignores "+", Replaces ","
	// with "pause" and "@" with "at sign", Removes "?". A character typed
	// alone keeps its name; the word or line echoed takes the group, as do
	// the characters the caret passes. NVDA's echo doesn't change.
	SetVoiceOverPunctuationGroups(b, voTestGroups)
	SetVoiceOverPunctuation(b, "Email")
	// NVDA, not VoiceOver, hears Chrome's spell checker (spellcheck.go): the
	// line break ends "onea", which it marks, so NVDA plays its error sound.
	expect("group typing", []string{"new line", "a", "a", "plus", "b", "b", "comma", "x", "x", "at", "y", "y", "question mark"},
		[]string{textErrorSound, "a", "plus", "b", "comma", "x", "at", "y", "question"}, typeText("#ta", "\na+b,x@y?"))
	expect("group line up", []string{"onea"}, nil, press("ArrowUp"))
	expect("group line down", []string{"a+b pause x at sign y"}, nil, press("ArrowDown"))
	SetVoiceOverPunctuation(b, "")
	// Command+ArrowDown / ArrowUp go to the document's end and start: the
	// line arrived on, when it is another.
	expect("Command+ArrowDown", []string{"two"}, silent, press("Meta+ArrowDown"))
	expect("Command+ArrowUp", []string{"onea"}, silent, press("Meta+ArrowUp"))

	// A rich text editor's lines are its blocks, as NVDA reads them: the
	// caret's moves are worked out from those, not from its innerText.
	if _, err := b.active.Evaluate(`() => {
		const ed = document.getElementById('rich'); ed.focus();
		const r = document.createRange(); r.setStart(ed.firstChild.firstChild, 3); r.collapse(true);
		const s = getSelection(); s.removeAllRanges(); s.addRange(r);
	}`); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	expect("rich punctuation", []string{"One", "exclamation point"}, nil, press("!"))
	expect("rich enter", []string{"new line"}, nil, press("Enter"))
	expect("rich typing", []string{"x"}, nil, press("x"))
	expect("rich line down", []string{"Two words"}, nil, press("ArrowDown"))
	expect("rich line up", []string{"x"}, nil, press("ArrowUp"))
	expect("rich home", []string{"x"}, nil, press("Home"))
	// Its selected text is read from those lines too.
	expect("rich select a line", []string{"x", "selected"}, nil, press("Shift+End"))
	expect("rich shrink", []string{"x", "unselected"}, nil, press("Shift+ArrowLeft"))
	expect("rich line down again", []string{"Two words"}, nil, press("ArrowDown"))
	expect("rich select a word", []string{"Two", "selected"}, silent, press("Shift+Option+ArrowRight"))
	expect("rich collapse", []string{"Two", "unselected"}, []string{"(higher pitch)", "T", "Two unselected"}, press("ArrowLeft"))
}

// Waking NVDA (NVDA+Shift+S) on a rich text editor announces the focus and
// reads the editor's line at the caret, as gaining focus does.
func TestE2EWakeOnRichEditorReadsLine(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, editingServer(t), "/edit")
	if err := b.active.Focus("#rich"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b, press("NVDA+Shift+S"))
	nvda, _, _ := browseStep(t, b, press("NVDA+Shift+S"))
	if !slices.Contains(nvda, "One") {
		t.Errorf("waking on a rich editor: NVDA %q, want its line \"One\" read", nvda)
	}
}

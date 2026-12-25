package session

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

const scriptEditPage = `<!doctype html><title>Script edits</title>
<label for="t">Name</label> <input id="t">
<label for="c">Code</label> <input id="c" value="abc">
<label for="pw">PIN</label> <input id="pw" type="password">
<label for="ta">Notes</label> <textarea id="ta"></textarea>
<div contenteditable id="ce" aria-label="Body"><p>Hi</p></div>
<label for="ph">Phone</label> <input id="ph">
<label for="cb">Country</label> <input id="cb" role="combobox" aria-autocomplete="list">
<script>
// An input mask applied in the field's own input handler, within the key.
const ph = document.getElementById('ph');
ph.addEventListener('input', () => {
  const d = ph.value.replace(/\D/g, '');
  ph.value = d.length > 3 ? d.slice(0, 3) + '-' + d.slice(3) : d;
});
</script>`

// VoiceOver echoes the text a script puts into or takes out of the focused
// text field, with no key: Chromium on macOS diffs the old and new value
// (computeTextEdit) and posts the text inserted and deleted with
// VALUE_IN_TEXT_FIELD_CHANGED, whatever changed it. NVDA says nothing
// (EditableTextWithAutoSelectDetection.event_valueChange). A change a key's
// handler made is in the key's echo, and isn't said again.
func TestE2EVoiceOverScriptTextEdit(t *testing.T) {
	e2e(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, scriptEditPage)
	}))
	t.Cleanup(srv.Close)
	b := openAnnouncing(t, srv, "/edit")
	focus := func(sel string) {
		t.Helper()
		if err := b.active.Focus(sel); err != nil {
			t.Fatal(err)
		}
		browseStep(t, b)
	}
	script := func(label, js string, want []string) {
		t.Helper()
		if _, err := b.active.Evaluate(js); err != nil {
			t.Fatal(err)
		}
		nvda, vo, _ := browseStep(t, b)
		if len(vo)+len(want) > 0 && !reflect.DeepEqual(vo, want) {
			t.Errorf("%s: VoiceOver %q, want %q", label, vo, want)
		}
		if len(nvda) > 0 {
			t.Errorf("%s: NVDA %q, want nothing", label, nvda)
		}
	}

	focus("#t")
	script("value set", `() => { document.getElementById('t').value = 'Hello'; }`, []string{"Hello"})
	script("value set again, same text", `() => { document.getElementById('t').value = 'Hello'; }`, nil)
	script("text appended", `() => { const el = document.getElementById('t'); el.value += ' world'; }`, []string{"world"})
	script("setRangeText", `() => { document.getElementById('t').setRangeText('!', 11, 11, 'end'); }`, []string{"world", "exclamation point"})

	focus("#c")
	script("cleared", `() => { document.getElementById('c').value = ''; }`, []string{"(lower pitch)", "abc"})
	SetVoiceOverDeleting(b, preset.VoiceOverDeletingSpeak)
	script("filled", `() => { document.getElementById('c').value = 'abc'; }`, []string{"abc"})
	script("cleared, deleting speak", `() => { document.getElementById('c').value = ''; }`, []string{"deleting", "abc"})
	SetVoiceOverDeleting(b, preset.VoiceOverDeletingChangePitch)

	focus("#pw")
	script("password filled", `() => { document.getElementById('pw').value = '123'; }`,
		[]string{voSoundSecureCharacter, voSoundSecureCharacter, voSoundSecureCharacter})
	script("password cleared", `() => { document.getElementById('pw').value = ''; }`, nil)

	focus("#ta")
	script("textarea", `() => { document.getElementById('ta').value = 'one two'; }`, []string{"one two"})
	script("textarea cut", `() => { const el = document.getElementById('ta'); el.value = el.value.slice(0, 3); }`, []string{"(lower pitch)", "two"})

	focus("#ce")
	script("contenteditable", `() => { document.querySelector('#ce p').append(' there'); }`, []string{"there"})
	script("contenteditable execCommand", `() => {
		const p = document.querySelector('#ce p');
		const r = document.createRange(); r.selectNodeContents(p); r.collapse(false);
		const s = getSelection(); s.removeAllRanges(); s.addRange(r);
		document.execCommand('insertText', false, ' you');
	}`, []string{"you"})

	focus("#cb")
	script("combo box, short text", `() => { document.getElementById('cb').value = 'Ch'; }`, []string{"Ch"})
	script("combo box, whole value", `() => { document.getElementById('cb').value = 'Chile'; }`, []string{"Chile"})
	script("combo box cleared", `() => { document.getElementById('cb').value = ''; }`, nil)

	focus("#t")
	script("non-breaking space for a space", `() => { document.getElementById('t').value = 'a b'; }`, []string{"a b"})
	script("whitespace only", `() => { document.getElementById('t').value = 'a\u00a0b'; }`, nil)
	script("emoji appended", `() => { document.getElementById('t').value += '😀'; }`, []string{"grinning face"})

	// The mask's hyphen comes in the fourth key's echo, once.
	focus("#ph")
	if _, vo, _ := browseStep(t, b, typeText("#ph", "123")); !reflect.DeepEqual(vo, []string{"1", "2", "3"}) {
		t.Errorf("typing: VoiceOver %q, want each digit", vo)
	}
	_, vo, _ := browseStep(t, b, press("4"))
	if !reflect.DeepEqual(vo, []string{"minus 4"}) { // the text the key put in, "-4", once
		t.Errorf("a key the mask changed: VoiceOver %q, want its echo alone", vo)
	}
	if v, _ := b.active.Evaluate(`() => document.getElementById('ph').value`); v != "123-4" {
		t.Errorf("masked value %q, want 123-4", v)
	}
	// A script's change after it is said.
	script("after the key", `() => { document.getElementById('ph').value = '123-45'; }`, []string{"5"})
}

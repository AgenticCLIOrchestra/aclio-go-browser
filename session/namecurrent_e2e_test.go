package session

import (
	"reflect"
	"testing"
	"time"
)

// With focus staying on the same element, NVDA speaks a new aria-current on
// it (Chromium's IA2_EVENT_OBJECT_ATTRIBUTE_CHANGED, ia2Web's
// IA2AttributeChange: "current page"; nothing when it is removed) and a new
// name taken from its aria-labelledby target or its <label>
// (EVENT_OBJECT_NAMECHANGE, event_nameChange). VoiceOver says the new name
// too (Chromium's Mac NAME_CHANGED is a title changed notification), but
// nothing for aria-current (ARIA_CURRENT_CHANGED posts no Mac notification).
func TestE2ENVDACurrentAndLabelChange(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, liveServer(t), "/blank")
	do(t, b, js(`document.body.innerHTML = '<nav aria-label="Pages"><a href="#2" id="p2">2</a></nav>'
		+ '<button id="mute" aria-labelledby="mutelabel" onclick="var l = document.getElementById(\'mutelabel\'); l.textContent = l.textContent === \'Mute\' ? \'Unmute\' : \'Mute\'">'
		+ '<svg aria-hidden="true" width="8" height="8"></svg></button><span id="mutelabel">Mute</span>'
		+ '<label for="email" id="emaillabel">Email</label><input id="email">'
		+ '<label for="pw" id="pwlabel">Password<span class="opt hide">(required)</span></label><input id="pw"><style>.hide{display:none}</style>';
		document.getElementById('p2').addEventListener('keydown', (e) => {
			if (e.key !== 'Enter') return;
			e.preventDefault();
			const a = e.currentTarget;
			if (a.hasAttribute('aria-current')) a.removeAttribute('aria-current'); else a.setAttribute('aria-current', 'page');
		})`))
	focus := func(id string) {
		t.Helper()
		do(t, b, js(`document.getElementById('`+id+`').focus()`))
		TakeAnnouncements(b)
	}

	// aria-current given by a keydown handler, then removed.
	focus("p2")
	do(t, b, press("Enter"))
	if vo, nvda := heardBoth(t, b, "", 500*time.Millisecond); len(vo) != 0 || !reflect.DeepEqual(nvda, []string{"current page"}) {
		t.Errorf("aria-current set: VoiceOver %q, NVDA %q, want only NVDA's \"current page\"", vo, nvda)
	}
	do(t, b, press("Enter"))
	if vo, nvda := heardBoth(t, b, "", 500*time.Millisecond); len(vo) != 0 || len(nvda) != 0 {
		t.Errorf("aria-current removed: VoiceOver %q, NVDA %q, want nothing", vo, nvda)
	}

	// The aria-labelledby target's text changing renames the button.
	focus("mute")
	do(t, b, press("Enter"))
	if vo, nvda := heardBoth(t, b, "", 500*time.Millisecond); !reflect.DeepEqual(vo, []string{"Unmute"}) || !reflect.DeepEqual(nvda, []string{"Unmute"}) {
		t.Errorf("labelledby text changed: VoiceOver %q, NVDA %q, want \"Unmute\" from both", vo, nvda)
	}
	do(t, b, press("Enter"))
	if vo, nvda := heardBoth(t, b, "", 500*time.Millisecond); !reflect.DeepEqual(vo, []string{"Mute"}) || !reflect.DeepEqual(nvda, []string{"Mute"}) {
		t.Errorf("labelledby text changed back: VoiceOver %q, NVDA %q, want \"Mute\" from both", vo, nvda)
	}

	// The field's <label> gaining "(required)".
	focus("email")
	do(t, b, js(`document.getElementById('emaillabel').textContent = 'Email (required)'`))
	if vo, nvda := heardBoth(t, b, "", 500*time.Millisecond); !reflect.DeepEqual(vo, []string{"Email (required)"}) || !reflect.DeepEqual(nvda, []string{"Email (required)"}) {
		t.Errorf("label text changed: VoiceOver %q, NVDA %q, want \"Email (required)\" from both", vo, nvda)
	}

	// An attribute inside the label changing its name: a class showing "(required)".
	focus("pw")
	do(t, b, js(`document.querySelector('#pwlabel .opt').classList.remove('hide')`))
	if vo, nvda := heardBoth(t, b, "", 500*time.Millisecond); !reflect.DeepEqual(vo, []string{"Password(required)"}) || !reflect.DeepEqual(nvda, []string{"Password(required)"}) {
		t.Errorf("label class changed: VoiceOver %q, NVDA %q, want \"Password(required)\" from both", vo, nvda)
	}
}

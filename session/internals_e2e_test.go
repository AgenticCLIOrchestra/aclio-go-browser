package session

import (
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// internalsPage has custom elements whose ARIA is set through their
// ElementInternals alone: a link that is the current page, a status region,
// a polite region made atomic, and a link whose aria-current attribute wins
// over its internals'.
const internalsPage = `<!doctype html><title>Internals</title>
<x-nav id="cust" data-label="Home" data-current="page"></x-nav>
<x-nav id="attr" data-label="About" data-current="page" aria-current="false"></x-nav>
<x-toast id="xt">Idle</x-toast>
<x-live id="xl"><span id="xla">Step</span> <span id="xlb">one</span></x-live>
<script>
customElements.define('x-nav', class extends HTMLElement {
  connectedCallback() {
    if (this.internals) return;
    this.internals = this.attachInternals();
    this.internals.role = 'link';
    this.internals.ariaLabel = this.dataset.label;
    this.internals.ariaCurrent = this.dataset.current;
    this.tabIndex = 0;
  }
});
customElements.define('x-toast', class extends HTMLElement {
  constructor() { super(); this.attachInternals().role = 'status'; }
});
customElements.define('x-live', class extends HTMLElement {
  constructor() { super(); const i = this.attachInternals(); i.ariaLive = 'polite'; i.ariaAtomic = 'true'; }
});
window.$ = (id) => document.getElementById(id);
</script>`

// openInternals opens internalsPage announcing, loaded again so that the page
// side is there before the custom elements make their internals.
func openInternals(t *testing.T) *Browser {
	t.Helper()
	srv := pageServer(t, internalsPage)
	b := openAnnouncing(t, srv, "/")
	if err := Navigate(b, srv.URL+"/"); err != nil {
		t.Fatal(err)
	}
	SetVoiceOverHints(b, false)
	TakeAnnouncements(b)
	return b
}

// aria-current set through ElementInternals is the current page to both
// screen readers, as Chromium reads it when the attribute is absent
// (AXObject::AriaAttribute); an aria-current attribute still wins.
func TestE2EInternalsCurrent(t *testing.T) {
	e2e(t)
	b := openInternals(t)
	nvda, vo, _ := browseStep(t, b, js("$('cust').focus()"))
	if !slices.Contains(nvda, "current page") || !slices.Contains(nvda, "Home") {
		t.Errorf("internals' aria-current: NVDA %q, want it to say \"Home\" and \"current page\"", nvda)
	}
	if !reflect.DeepEqual(withoutVOHint(vo), []string{"current page", "link", "Home"}) {
		t.Errorf("internals' aria-current: VoiceOver %q, want [current page link Home]", vo)
	}
	nvda, vo, _ = browseStep(t, b, js("$('attr').focus()"))
	if slices.Contains(nvda, "current page") || slices.Contains(vo, "current page") {
		t.Errorf("aria-current=\"false\" over internals' page: NVDA %q, VoiceOver %q, want no \"current page\"", nvda, vo)
	}
}

// A custom element whose internals make it a status region, or polite and
// atomic, is a live region: its changes are heard by both screen readers.
func TestE2EInternalsLiveRegion(t *testing.T) {
	e2e(t)
	b := openInternals(t)
	do(t, b, js("$('xt').textContent = 'Saved'"))
	vo, nvda := heardBoth(t, b, "", 700*time.Millisecond)
	if !reflect.DeepEqual(nvda, []string{"Saved"}) || !reflect.DeepEqual(vo, []string{"Saved"}) {
		t.Errorf("status set through internals: VoiceOver %q, NVDA %q, want \"Saved\" from both", vo, nvda)
	}
	// Atomic: the whole region is said for a change to part of it.
	do(t, b, js("$('xlb').textContent = 'two'"))
	vo, nvda = heardBoth(t, b, "", 700*time.Millisecond)
	if !reflect.DeepEqual(nvda, []string{"Step two"}) || !reflect.DeepEqual(vo, []string{"Step two"}) {
		t.Errorf("polite atomic region set through internals: VoiceOver %q, NVDA %q, want \"Step two\" from both", vo, nvda)
	}
}

// NVDA's browse mode reads a custom element's aria-current set through its
// ElementInternals ("current page"), which no DOM snapshot carries; an
// aria-current attribute ("false") still wins.
func TestE2EInternalsBrowseCurrent(t *testing.T) {
	e2e(t)
	b := openInternals(t)
	nvda, _, _ := browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	want := []string{"link", "current page", "Home", "link", "About", "Idle", "Step", "one"}
	if !reflect.DeepEqual(nvda, want) {
		t.Errorf("browse mode's first line: NVDA %q, want %q", nvda, want)
	}
}

// A focus ancestor's aria-current set through its ElementInternals is said
// as focus enters it, as an aria-current attribute's is (NVDA's
// focusEntered; VoiceOver says the group's name and role alone).
func TestE2EInternalsContextCurrent(t *testing.T) {
	e2e(t)
	srv := pageServer(t, `<!doctype html><title>Steps</title>
<button id="start">Start</button>
<x-step data-label="Size"><input type="radio" name="s" aria-label="Small"></x-step>
<script>
customElements.define('x-step', class extends HTMLElement {
  constructor() { super(); const i = this.attachInternals(); i.role = 'radiogroup'; i.ariaLabel = this.dataset.label; i.ariaCurrent = 'step'; }
});
</script>`)
	b := openAnnouncing(t, srv, "/")
	if err := Navigate(b, srv.URL+"/"); err != nil {
		t.Fatal(err)
	}
	do(t, b, js(`document.getElementById('start').focus()`))
	TakeAnnouncements(b)
	do(t, b, press("Tab"))
	vo, nvda := heardBoth(t, b, "1 of 1", 2*time.Second)
	nvda = slices.DeleteFunc(nvda, func(s string) bool { return s == "(sound: focus mode)" }) // NVDA's mode, not the point here
	if want := []string{"Size", "grouping", "current step", "Small", "radio button", "not checked", "1 of 1"}; !reflect.DeepEqual(nvda, want) {
		t.Errorf("NVDA %q, want %q", nvda, want)
	}
	if len(vo) < 2 || vo[0] != "Size" || slices.Contains(vo, "current step") {
		t.Errorf("VoiceOver %q, want the group's name and role alone first", vo)
	}
}

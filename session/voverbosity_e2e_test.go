package session

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// VO+V opens VoiceOver's Verbosity rotor: ArrowRight / ArrowLeft say a list
// and its setting, ArrowUp / ArrowDown each setting, Space selects one, for
// the session, and Escape or Fn+Tab closes. Every key goes to the rotor while
// it is open, reaching neither the page nor NVDA. Typing echo Words then
// echoes only "hi" for "hi "; Speak Cap says "cap H"; Deleting Text Do Nothing
// says nothing for Backspace. The first list, Verbosity (the default speech
// verbosity), keeps Medium, the result saying speech stays as at High; Low
// leaves out a radio button's selection state and "clickable" on text, unless
// the control's own level is above Low. The six lists of votext.go take
// effect: numbers as digits, repeated punctuation counted, "misspelled", the
// character right of the caret, the indentation level. Low passes over a
// table's blank column, which High stops in (the table control's own level
// winning). NVDA's echo is unchanged throughout.
func TestE2EVoiceOverVerbosityRotor(t *testing.T) {
	e2e(t)
	b := openAnnouncing(t, editingServer(t), "/edit")
	value := func() string {
		t.Helper()
		v, err := b.active.InputValue("#t")
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	// rotor presses key with the rotor open (or opening it): VoiceOver says
	// wantVO, NVDA nothing, and the field doesn't change.
	rotor := func(key string, wantVO ...string) {
		t.Helper()
		was := value()
		nvda, vo, _ := browseStep(t, b, press(key))
		if len(vo)+len(wantVO) > 0 && !reflect.DeepEqual(vo, wantVO) {
			t.Errorf("%s: VoiceOver %q, want %q", key, vo, wantVO)
		}
		if len(nvda) > 0 {
			t.Errorf("%s: NVDA heard it, saying %q", key, nvda)
		}
		if now := value(); now != was {
			t.Errorf("%s reached the page: the field went from %q to %q", key, was, now)
		}
	}
	expect := func(label string, wantVO, wantNVDA []string, as ...action.Action) {
		t.Helper()
		nvda, vo, _ := browseStep(t, b, as...)
		if len(vo)+len(wantVO) > 0 && !reflect.DeepEqual(vo, wantVO) {
			t.Errorf("%s: VoiceOver %q, want %q", label, vo, wantVO)
		}
		if wantNVDA != nil && !reflect.DeepEqual(nvda, wantNVDA) {
			t.Errorf("%s: NVDA %q, want %q", label, nvda, wantNVDA)
		}
	}
	if err := b.active.Focus("#t"); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)

	// Capitals and Deleting Text at Change Pitch, their defaults: the pitch
	// markers before a typed capital and the text deleted.
	expect("capital, change pitch", []string{"(higher pitch)", "H"}, nil, press("Shift+H"))
	expect("deleting, change pitch", []string{"(lower pitch)", "(higher pitch)", "H"}, nil, press("Backspace"))

	rotor("VO+V", "Verbosity", "High")
	rotor("h") // no command there
	rotor("ArrowRight", "Punctuation", "Some")
	rotor("ArrowRight", "Typing Echo", "Characters and Words")
	rotor("ArrowDown", "Words")
	rotor("Space", "Words")
	rotor("Escape")
	expect("words", []string{"hi"}, []string{"h", "i", "space"}, typeText("#t", "hi "))

	// It opens again on the list used last.
	rotor("VO+V", "Typing Echo", "Words")
	rotor("ArrowDown", "Characters")
	rotor("Enter", "Characters")
	rotor("ArrowRight", "Text Attributes", "Do Nothing")
	rotor("ArrowRight", "Capitals", "Change Pitch")
	rotor("ArrowDown", "Play Tone")
	rotor("ArrowDown", "Speak Cap")
	rotor("Space", "Speak Cap")
	rotor("ArrowRight", "Deleting Text", "Change Pitch")
	rotor("ArrowDown", "Play Tone")
	rotor("ArrowDown", "Speak")
	rotor("Space", "Speak")
	rotor("Fn+Tab")
	expect("characters, speak cap", []string{"cap H", "space"}, nil, typeText("#t", "H "))
	expect("deleting speak", []string{"deleting", "space"}, []string{"space"}, press("Backspace"))
	expect("typed again", []string{"space"}, nil, typeText("#t", " "))
	rotor("VO+V", "Deleting Text", "Speak")
	rotor("ArrowDown", "Do Nothing")
	rotor("ArrowDown") // the last setting: nothing said
	rotor("Space", "Do Nothing")
	rotor("Fn+Tab")
	expect("deleting do nothing", nil, []string{"space"}, press("Backspace"))
	if got := value(); got != "hi H" {
		t.Errorf("the field has %q, want %q", got, "hi H")
	}

	// The settings stay for the session.
	rotor("VO+V", "Deleting Text", "Do Nothing")
	rotor("ArrowLeft", "Capitals", "Speak Cap")
	rotor("ArrowLeft", "Text Attributes", "Do Nothing")
	rotor("ArrowLeft", "Typing Echo", "Characters")
	rotor("ArrowLeft", "Punctuation", "Some")
	rotor("ArrowLeft", "Verbosity", "High")
	rotor("ArrowUp") // the first setting: nothing said
	rotor("ArrowDown", "Medium")
	// Medium is kept, but the result says speech stays as at High.
	nvda, said, results := browseStep(t, b, press("Space"))
	if want := []string{"Medium"}; !reflect.DeepEqual(said, want) {
		t.Errorf("Space on Verbosity: VoiceOver %q, want %q", said, want)
	}
	if len(nvda) > 0 {
		t.Errorf("Space on Verbosity: NVDA heard it, saying %q", nvda)
	}
	if r := strings.Join(results, " "); !strings.Contains(r, `set Verbosity to "Medium"`) || !strings.Contains(r, "still speaks as at High") {
		t.Errorf("Space on Verbosity: result %q doesn't say Medium is set but speech stays as at High", r)
	}
	b.announcer.mu.Lock()
	level := voSpeechVerbosity(b.announcer.voText)
	b.announcer.mu.Unlock()
	if level != preset.VoiceOverSpeechVerbosityMedium {
		t.Errorf("the session's speech verbosity is %q, want %q", level, preset.VoiceOverSpeechVerbosityMedium)
	}
	rotor("Escape")
	// It is kept, and reported back; speech is as at High.
	rotor("VO+V", "Verbosity", "Medium")
	rotor("ArrowRight", "Punctuation", "Some")
	rotor("ArrowLeft", "Verbosity", "Medium")
	rotor("Escape")
	expect("medium, speech as at high", []string{"cap A", "space"}, nil, typeText("#t", "A "))

	// Text Attributes: Do Nothing (the default) says nothing of a change;
	// Play Tone plays a tone before text whose bold, italic, underline or
	// size differs from the text read before; Speak Attributes says what
	// changed. NVDA hears none of it.
	b = openAnnouncing(t, pageServer(t, `<!doctype html><title>Styles</title>
<p>Plain start</p><p><b>Bold middle</b></p><p>Plain end</p><p><i>Slanted</i></p>
<div contenteditable="true" id="ed">ab<b>cd</b></div>`), "/")
	vo := func(label string, wantVO []string, key string) {
		t.Helper()
		nvda, vo, _ := browseStep(t, b, press(key))
		if len(vo)+len(wantVO) > 0 && !reflect.DeepEqual(vo, wantVO) {
			t.Errorf("%s: VoiceOver %q, want %q", label, vo, wantVO)
		}
		if len(nvda) > 0 && strings.HasPrefix(key, "VO+") {
			t.Errorf("%s: NVDA heard it, saying %q", label, nvda)
		}
	}
	vo("do nothing", []string{"Plain start"}, "VO+ArrowRight")
	vo("do nothing", []string{"Bold middle"}, "VO+ArrowRight")
	vo("open", []string{"Verbosity", "High"}, "VO+V")
	vo("next", []string{"Punctuation", "Some"}, "ArrowRight")
	vo("next", []string{"Typing Echo", "Characters and Words"}, "ArrowRight")
	vo("next", []string{"Text Attributes", "Do Nothing"}, "ArrowRight")
	vo("tone", []string{"Play Tone"}, "ArrowDown")
	vo("select", []string{"Play Tone"}, "Space")
	vo("close", nil, "Escape")
	vo("tone", []string{voAttributeTone, "Plain end"}, "VO+ArrowRight")
	vo("tone, same", []string{"Plain end"}, "VO+L")
	vo("open", []string{"Text Attributes", "Play Tone"}, "VO+V")
	vo("speak", []string{"Speak Attributes"}, "ArrowDown")
	vo("select", []string{"Speak Attributes"}, "Space")
	vo("close", nil, "Escape")
	vo("speak", []string{"italic", "Slanted"}, "VO+ArrowRight")
	vo("speak, VO+L", []string{"Slanted"}, "VO+L")
	vo("speak, top", []string{"not italic", "Plain start"}, "VO+Shift+Home")
	_, got, _ := browseStep(t, b, press("VO+A"))
	if want := []string{"Plain start", "bold", "Bold middle", "not bold", "Plain end", "italic", "Slanted"}; len(got) < len(want) || !reflect.DeepEqual(got[:len(want)], want) {
		t.Errorf("speak, VO+A: VoiceOver %q, want it to start %q", got, want)
	}
	// The caret's echo in a rich text editor: plain text after VO+A ended
	// on the editor's plain text, then bold text.
	if _, err := b.active.Evaluate(`() => { const e = document.getElementById('ed'); e.focus(); const r = document.createRange(); r.setStart(e.firstChild, 1); r.collapse(true); const s = getSelection(); s.removeAllRanges(); s.addRange(r); }`); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	vo("caret, plain", []string{"b"}, "ArrowRight")
	vo("caret, bold", []string{"bold", "c"}, "ArrowRight")

	// The rest of the Text settings (votext.go), from the rotor's last
	// lists back: Read numbers as Digits, Misspelled Words Speak Attributes
	// (a page's spelling-error highlight), Moving the Cursor to the right of
	// it, Line Indentation by level and Repeated Punctuation with a count.
	b = openAnnouncing(t, pageServer(t, `<!doctype html><title>Text</title>
<p id="n">Room 123 is free!!!</p><p id="m">I saw teh cat.</p>
<textarea id="ta">one
    two</textarea>
<div contenteditable="true" id="ed">my teh cat</div>
<script>
const at = (el, s, e) => { const r = new Range(); r.setStart(el.firstChild, s); r.setEnd(el.firstChild, e); return r; };
const h = new Highlight(at(document.getElementById('m'), 6, 9), at(document.getElementById('ed'), 3, 6));
h.type = 'spelling-error';
CSS.highlights.set('spelling', h);
</script>`), "/")
	vo("defaults", []string{"Room 123 is free!!!"}, "VO+ArrowRight")
	vo("defaults", []string{"I saw teh cat."}, "VO+ArrowRight")
	vo("open", []string{"Verbosity", "High"}, "VO+V")
	vo("numbers", []string{"Numbers", "Words"}, "ArrowLeft")
	vo("digits", []string{"Digits"}, "ArrowDown")
	vo("select", []string{"Digits"}, "Space")
	vo("misspelled", []string{"Misspelled Words", "Do Nothing"}, "ArrowLeft")
	vo("tone", []string{"Play Tone"}, "ArrowDown")
	vo("speak", []string{"Speak Attributes"}, "ArrowDown")
	vo("select", []string{"Speak Attributes"}, "Space")
	vo("cursor", []string{"Moving the Cursor", "Speak Text the Cursor Passes"}, "ArrowLeft")
	vo("right", []string{"Speak Text to the Right of the Cursor"}, "ArrowDown")
	vo("select", []string{"Speak Text to the Right of the Cursor"}, "Space")
	vo("indentation", []string{"Line Indentation", "Do Nothing"}, "ArrowLeft")
	vo("tone", []string{"Play Level Tone"}, "ArrowUp")
	vo("level", []string{"Speak Level"}, "ArrowUp")
	vo("select", []string{"Speak Level"}, "Space")
	vo("spaces", []string{"Repeated Spaces", "Do Nothing"}, "ArrowLeft")
	vo("punctuation", []string{"Repeated Punctuation", "Always"}, "ArrowLeft")
	vo("count", []string{"With a Count"}, "ArrowDown")
	vo("select", []string{"With a Count"}, "Space")
	vo("close", nil, "Escape")
	vo("misspelled, VO+L", []string{"I saw misspelled teh cat."}, "VO+L")
	vo("digits and count", []string{"Room 1 2 3 is free 3 exclamation points"}, "VO+ArrowLeft")
	vo("digits and count, VO+L", []string{"Room 1 2 3 is free 3 exclamation points"}, "VO+L")
	vo("misspelled, VO+ArrowRight", []string{"I saw misspelled teh cat."}, "VO+ArrowRight")
	// The caret: the character right of it, and the line's indentation.
	if _, err := b.active.Evaluate(`() => { const t = document.getElementById('ta'); t.focus(); t.setSelectionRange(0, 0); }`); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	vo("right of the caret", []string{"n"}, "ArrowRight")
	vo("indent level", []string{"indent level 1", "    two"}, "ArrowDown")
	// A rich text editor's misspelled word, to the right of the caret.
	if _, err := b.active.Evaluate(`() => { const e = document.getElementById('ed'); e.focus(); const r = document.createRange(); r.setStart(e.firstChild, 2); r.collapse(true); const s = getSelection(); s.removeAllRanges(); s.addRange(r); }`); err != nil {
		t.Fatal(err)
	}
	browseStep(t, b)
	vo("misspelled, right of the caret", []string{"misspelled", "t"}, "ArrowRight")

	// Custom punctuation groups: one the preset sets, then each picked in
	// the Punctuation list after None. Code (on All) Ignores "?", Replaces
	// "*" with "star" and "." with "dot", Removes "!"; Email (on Some)
	// Removes "?", Ignores "+", Replaces "@" and ","; None is as before.
	b = openAnnouncing(t, pageServer(t, `<!doctype html><title>Groups</title>
<p>Why? a*b! Mail a+b@x.com</p>`), "/")
	SetVoiceOverPunctuationGroups(b, voTestGroups)
	vo("some", []string{"Why? a asterisk b! Mail a plus b at x.com"}, "VO+ArrowRight")
	SetVoiceOverPunctuation(b, "Code")
	vo("preset's group", []string{"Why? a star b Mail a plus b at x dot com"}, "VO+L")
	SetVoiceOverPunctuation(b, "")
	vo("open", []string{"Verbosity", "High"}, "VO+V")
	vo("punctuation", []string{"Punctuation", "Some"}, "ArrowRight")
	vo("none", []string{"None"}, "ArrowDown")
	vo("code", []string{"Code"}, "ArrowDown")
	vo("email", []string{"Email"}, "ArrowDown")
	vo("select", []string{"Email"}, "Space")
	vo("close", nil, "Escape")
	vo("email", []string{"Why a asterisk b! Mail a+b at sign x.com"}, "VO+L")
	vo("open", []string{"Punctuation", "Email"}, "VO+V")
	vo("code", []string{"Code"}, "ArrowUp")
	vo("select", []string{"Code"}, "Space")
	vo("close", nil, "Escape")
	vo("code", []string{"Why? a star b Mail a plus b at x dot com"}, "VO+L")
	vo("open", []string{"Punctuation", "Code"}, "VO+V")
	vo("none", []string{"None"}, "ArrowUp")
	vo("select", []string{"None"}, "Space")
	vo("close", nil, "Escape")
	vo("none as before", []string{"Why? a b! Mail a b x.com"}, "VO+L")

	// Verbosity > Speech > "Additional options": a checkbox set to Custom
	// with Status, name says its state first and no role word, on focus; a link's Low level
	// is kept, its speech as at High. A heading set to Custom with type,
	// name says "heading level 2" first as VO+Command+H reaches it, and an
	// image with name alone says its alt text alone as VO+Command+G does
	// (Apple: "headings, images, and more"). Another control and NVDA are
	// unchanged. The Verbosity rotor's result names both.
	b = openAnnouncing(t, pageServer(t, `<!doctype html><title>Controls</title>
<input type="checkbox" id="agree" aria-label="Agree" checked> <a href="#x" id="home">Home</a> <button id="go">Go</button>
<h2>Pricing</h2><p><img alt="Red apple" width="16" height="16" src="data:image/gif;base64,R0lGODlhAQABAAAAACwAAAAAAQABAAA="></p>`), "/")
	focus := func(sel string) (nvda, vo []string) {
		t.Helper()
		if err := b.active.Focus(sel); err != nil {
			t.Fatal(err)
		}
		nvda, vo, _ = browseStep(t, b)
		return nvda, vo
	}
	// headingImage moves to the heading, then the image: NVDA by h and g
	// in browse mode from the top, VoiceOver by VO+Command+H and
	// VO+Command+G from the link (focus moved there from the button, so
	// the VoiceOver cursor follows it). The link has focus after it.
	headingImage := func() (voH, voG, nvdaH, nvdaG []string) {
		t.Helper()
		browseStep(t, b, nvdaMode(action.NVDAModeBrowse))
		browseStep(t, b, press("Control+Home"))
		nvdaH, _, _ = browseStep(t, b, press("h"))
		nvdaG, _, _ = browseStep(t, b, press("g"))
		focus("#go")
		focus("#home")
		_, voH, _ = browseStep(t, b, press("VO+Command+H"))
		_, voG, _ = browseStep(t, b, press("VO+Command+G"))
		return voH, voG, nvdaH, nvdaG
	}
	starts := func(said, want []string) bool {
		return len(said) >= len(want) && reflect.DeepEqual(said[:len(want)], want)
	}
	focus("#go")
	nvdaAgree, voAgree := focus("#agree")
	if want := []string{"Agree", "checked", "checkbox"}; len(voAgree) < len(want) || !reflect.DeepEqual(voAgree[:len(want)], want) {
		t.Errorf("default order: VoiceOver %q, want it to start %q", voAgree, want)
	}
	voH, voG, nvdaH, nvdaG := headingImage()
	if want := []string{"Pricing", "heading level 2"}; !starts(voH, want) {
		t.Errorf("default heading: VoiceOver %q, want it to start %q", voH, want)
	}
	if want := []string{"Red apple", "image"}; !starts(voG, want) {
		t.Errorf("default image: VoiceOver %q, want it to start %q", voG, want)
	}
	if len(nvdaH) == 0 || len(nvdaG) == 0 {
		t.Errorf("NVDA said %q for h and %q for g, want the heading and the image", nvdaH, nvdaG)
	}
	focus("#go")
	_, voHome := focus("#home")
	SetVoiceOverControlVerbosity(b, map[string]preset.VoiceOverControlSetting{
		preset.VoiceOverControlCheckbox: {Verbosity: preset.VoiceOverControlCustom,
			Order: []preset.VoiceOverSpeechPart{preset.VoiceOverPartStatus, preset.VoiceOverPartName}},
		preset.VoiceOverControlLink: {Verbosity: preset.VoiceOverControlLow},
		preset.VoiceOverControlHeading: {Verbosity: preset.VoiceOverControlCustom,
			Order: []preset.VoiceOverSpeechPart{preset.VoiceOverPartType, preset.VoiceOverPartName}},
		preset.VoiceOverControlImage: {Verbosity: preset.VoiceOverControlCustom,
			Order: []preset.VoiceOverSpeechPart{preset.VoiceOverPartName}},
	})
	voH2, voG2, nvdaH2, nvdaG2 := headingImage()
	if want := []string{"heading level 2", "Pricing"}; !starts(voH2, want) {
		t.Errorf("heading, type first: VoiceOver %q, want it to start %q", voH2, want)
	}
	if want := []string{"Red apple"}; !starts(voG2, want) || slices.Contains(voG2, "image") {
		t.Errorf("image, name alone: VoiceOver %q, want it to start %q, without \"image\"", voG2, want)
	}
	if !reflect.DeepEqual(nvdaH2, nvdaH) || !reflect.DeepEqual(nvdaG2, nvdaG) {
		t.Errorf("NVDA said %q for h and %q for g, want %q and %q as before", nvdaH2, nvdaG2, nvdaH, nvdaG)
	}
	focus("#go")
	nvda, said = focus("#agree")
	// Status, name, Type off: no role word (AppleVis: "Allow VoiceOver to be
	// controlled with AppleScript, checked").
	if want := []string{"checked", "Agree"}; len(said) < len(want) || !reflect.DeepEqual(said[:len(want)], want) || slices.Contains(said, "checkbox") {
		t.Errorf("status first, no type: VoiceOver %q, want it to start %q, without \"checkbox\"", said, want)
	}
	if !reflect.DeepEqual(nvda, nvdaAgree) {
		t.Errorf("status first, no type: NVDA %q, want %q as before", nvda, nvdaAgree)
	}
	if _, got := focus("#home"); !reflect.DeepEqual(got, voHome) {
		t.Errorf("link at Low: VoiceOver %q, want %q as at High", got, voHome)
	}
	b.announcer.mu.Lock()
	linkLevel := voControlVerbosity(b.announcer.voText, b.announcer.voControls, preset.VoiceOverControlLink)
	buttonLevel := voControlVerbosity(b.announcer.voText, b.announcer.voControls, preset.VoiceOverControlButton)
	b.announcer.mu.Unlock()
	if linkLevel != preset.VoiceOverControlLow || buttonLevel != preset.VoiceOverControlHigh {
		t.Errorf("control levels: link %q, button %q, want low and high (the default level)", linkLevel, buttonLevel)
	}
	vo("open", []string{"Verbosity", "High"}, "VO+V")
	_, _, results = browseStep(t, b, press("Space"))
	if r := strings.Join(results, " "); !strings.Contains(r, "Per-control levels (Additional options) are kept: link low; their speech too is as at High, but a radio button at Low") ||
		!strings.Contains(r, "Per-control custom orders (Additional options) apply, whatever this level: checkbox (status, name);") {
		t.Errorf("Space on Verbosity: result %q doesn't name the per-control settings", r)
	}
	vo("close", nil, "Escape")

	// Low (AppleVis, medium-low confidence): a radio button says no
	// selection state, by Tab, and text says no "clickable", by Tab and
	// VO+ArrowRight. The control's own level wins over the default: a radio
	// button at Medium says "selected" again, text at Medium keeps
	// "clickable", text at Low drops it with the default at High. NVDA is
	// unchanged throughout.
	b = openAnnouncing(t, pageServer(t, `<!doctype html><title>Low</title>
<button id="start">Start</button>
<div tabindex="0" id="open" onclick="document.title = 'Opened'">Open settings</div>
<div role="radiogroup" aria-label="Shipping">
<input type="radio" name="s" aria-label="Express" checked>
<input type="radio" name="s" aria-label="Standard">
<input type="radio" name="s" aria-label="Pickup">
</div>`), "/")
	type lowSpeech struct{ cursorVO, divVO, radioVO, cursorNVDA, divNVDA, radioNVDA []string }
	walk := func() lowSpeech {
		t.Helper()
		var s lowSpeech
		focus("#start")
		s.cursorNVDA, s.cursorVO, _ = browseStep(t, b, press("VO+ArrowRight"))
		focus("#start")
		s.divNVDA, s.divVO, _ = browseStep(t, b, press("Tab"))
		s.radioNVDA, s.radioVO, _ = browseStep(t, b, press("Tab"))
		return s
	}
	without := func(said []string, word string) []string {
		return slices.DeleteFunc(slices.Clone(said), func(s string) bool { return s == word })
	}
	high := walk()
	clickable := []string{"Open settings", "clickable"}
	if !reflect.DeepEqual(high.cursorVO, clickable) || !reflect.DeepEqual(high.divVO, clickable) {
		t.Errorf("High: VO+ArrowRight %q, Tab %q, want %q", high.cursorVO, high.divVO, clickable)
	}
	if want := []string{"Express", "selected", "radio button", "1 of 3"}; !starts(high.radioVO[max(slices.Index(high.radioVO, "Express"), 0):], want) {
		t.Errorf("High: Tab onto the radio button: VoiceOver %q, want it to hold %q", high.radioVO, want)
	}
	sameNVDA := func(label string, s lowSpeech) {
		t.Helper()
		if !reflect.DeepEqual(s.cursorNVDA, high.cursorNVDA) || !reflect.DeepEqual(s.divNVDA, high.divNVDA) || !reflect.DeepEqual(s.radioNVDA, high.radioNVDA) {
			t.Errorf("%s: NVDA %q, %q, %q, want %q, %q, %q as at High", label, s.cursorNVDA, s.divNVDA, s.radioNVDA, high.cursorNVDA, high.divNVDA, high.radioNVDA)
		}
	}
	vo("open", []string{"Verbosity", "High"}, "VO+V")
	vo("medium", []string{"Medium"}, "ArrowDown")
	vo("low", []string{"Low"}, "ArrowDown")
	_, _, results = browseStep(t, b, press("Space"))
	if r := strings.Join(results, " "); !strings.Contains(r, `set Verbosity to "Low"`) || !strings.Contains(r, "a radio button's selection state") || !strings.Contains(r, `"clickable" on text`) {
		t.Errorf("Space on Low: result %q doesn't say what Low leaves out", r)
	}
	vo("close", nil, "Escape")
	low := walk()
	if want := []string{"Open settings"}; !reflect.DeepEqual(low.cursorVO, want) || !reflect.DeepEqual(low.divVO, want) {
		t.Errorf("Low: VO+ArrowRight %q, Tab %q, want %q", low.cursorVO, low.divVO, want)
	}
	if want := without(high.radioVO, "selected"); !reflect.DeepEqual(low.radioVO, want) {
		t.Errorf("Low: Tab onto the radio button: VoiceOver %q, want %q", low.radioVO, want)
	}
	sameNVDA("Low", low)
	SetVoiceOverControlVerbosity(b, map[string]preset.VoiceOverControlSetting{
		preset.VoiceOverControlRadioButton: {Verbosity: preset.VoiceOverControlMedium},
		preset.VoiceOverControlText:        {Verbosity: preset.VoiceOverControlMedium},
	})
	medium := walk()
	if !reflect.DeepEqual(medium.cursorVO, clickable) || !reflect.DeepEqual(medium.divVO, clickable) || !reflect.DeepEqual(medium.radioVO, high.radioVO) {
		t.Errorf("default Low, radio button and text Medium: VoiceOver %q, %q, %q, want %q, %q, %q as at High", medium.cursorVO, medium.divVO, medium.radioVO, clickable, clickable, high.radioVO)
	}
	sameNVDA("controls Medium", medium)
	SetVoiceOverSpeechVerbosity(b, preset.VoiceOverSpeechVerbosityHigh)
	SetVoiceOverControlVerbosity(b, map[string]preset.VoiceOverControlSetting{
		preset.VoiceOverControlText: {Verbosity: preset.VoiceOverControlLow},
	})
	textLow := walk()
	if want := []string{"Open settings"}; !reflect.DeepEqual(textLow.cursorVO, want) || !reflect.DeepEqual(textLow.divVO, want) || !reflect.DeepEqual(textLow.radioVO, high.radioVO) {
		t.Errorf("text Low: VoiceOver %q, %q, %q, want %q, %q, %q", textLow.cursorVO, textLow.divVO, textLow.radioVO, want, want, high.radioVO)
	}
	sameNVDA("text Low", textLow)

	// The table verbosity (Apple: blank columns are passed over "unless
	// table verbosity is set to High"): the "table" control, else the
	// default speech verbosity. At the default, High, VO+ArrowRight stops in
	// the blank column; Low from the rotor passes over it, its result saying
	// so; the table control at High stops in it again with the default at
	// Low. NVDA hears none of it.
	b = openAnnouncing(t, pageServer(t, `<!doctype html><title>Gaps</title>
<table><caption>Gaps</caption>
<tr><th>A</th><th></th><th>C</th></tr>
<tr><td>1</td><td></td><td>3</td></tr>
</table>`), "/")
	for _, k := range []string{"VO+ArrowRight", "VO+Shift+ArrowDown", "VO+ArrowDown"} {
		browseStep(t, b, press(k))
	}
	vo("table High, into the blank column", []string{"column 2 of 3"}, "VO+ArrowRight")
	vo("table High, out of it", []string{"C", "3", "column 3 of 3"}, "VO+ArrowRight")
	vo("open", []string{"Verbosity", "High"}, "VO+V")
	vo("medium", []string{"Medium"}, "ArrowDown")
	vo("low", []string{"Low"}, "ArrowDown")
	_, _, results = browseStep(t, b, press("Space"))
	if r := strings.Join(results, " "); !strings.Contains(r, "In a table VO+ArrowRight / VO+ArrowLeft pass over a blank column (the table verbosity follows this level, below High") {
		t.Errorf("Space on Low: result %q doesn't say blank columns are passed over", r)
	}
	vo("close", nil, "Escape")
	vo("table Low, past the blank column", []string{"A", "1", "column 1 of 3"}, "VO+ArrowLeft")
	vo("table Low, past it again", []string{"C", "3", "column 3 of 3"}, "VO+ArrowRight")
	SetVoiceOverControlVerbosity(b, map[string]preset.VoiceOverControlSetting{
		preset.VoiceOverControlTable: {Verbosity: preset.VoiceOverControlHigh},
	})
	vo("table control High, default Low", []string{"column 2 of 3"}, "VO+ArrowLeft")
}

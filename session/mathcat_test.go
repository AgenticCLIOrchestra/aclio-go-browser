package session

import (
	"reflect"
	"strconv"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// MathCAT's SSML as NVDA speaks it (convertSSMLTextForNVDA, for OneCore):
// characters and runs of text as items, breaks and prosody silent, a
// phoneme its text, the capital beep a sound, in MathCAT's language.
func TestMathSSMLSpeech(t *testing.T) {
	en, back := langItem("en"), langItem("")
	for _, c := range []struct {
		ssml string
		want []string
	}{
		{"<say-as interpret-as='characters'>x</say-as> squared", []string{en, "x", "squared", back}},
		{"<say-as interpret-as='characters'>x</say-as> squared  plus  1", []string{en, "x", "squared plus 1", back}},
		{"in base <break time='400ms'/> <say-as interpret-as='characters'>x</say-as>", []string{en, "in base", "x", back}},
		{"<prosody pitch='130%'>cap <say-as interpret-as='characters'>A</say-as></prosody> ", []string{en, "cap", "A", back}},
		{"<audio src='beep.mp4'>beep</audio> <phoneme alphabet='ipa' ph='eɪ'>a</phoneme>", []string{en, "(sound: capital beep)", "a", back}},
		{"end of math <break time='800ms'/>", []string{en, "end of math", back}},
	} {
		if got := mathSSMLSpeech(c.ssml, "en", "en_US"); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%q: %q, want %q", c.ssml, got, c.want)
		}
	}

	// The buffer speaks MathCAT's speech for math, but not for role="math"
	// on an <img>, a graphic field in NVDA's buffer whatever its MathML.
	buf := mathImgBuf(false)
	buf.mathSpeech = func(n int) []string { return []string{"said " + strconv.Itoa(n)} }
	for n, want := range map[int][]string{1: {"said 1"}, 2: {"said 2"}, 3: nil, 4: nil, 5: nil} {
		if got := buf.math(n); !reflect.DeepEqual(got, want) {
			t.Errorf("node %d: buffer math speech %q, want %q", n, got, want)
		}
	}
	// As an object with MathML, it is math, with MathCAT's speech.
	if got := objectElement(buf, 4).MathSpeech; !reflect.DeepEqual(got, []string{"said 4"}) {
		t.Errorf(`<img role="math" data-mathml> object: math speech %q, want "said 4"`, got)
	}
}

// NVDA's math navigation keys (navCommands.py) and their input help.
func TestMathNavCommands(t *testing.T) {
	for _, c := range []struct{ key, command, doc string }{
		{"ArrowLeft", "MovePrevious", "Move to previous item in math"},
		{"Control+Alt+ArrowRight", "MoveCellNext", "Move to next table cell or digit in math"},
		{"Control+Shift+ArrowUp", "ZoomOutAll", "Zoom out all the way in math"},
		{"Shift+Space", "ToggleSpeakMode", "Toggle math speech mode between read and describe"},
		{"Control+Enter", "WhereAmIAll", "Report global position in math"},
		{"Shift+End", "MoveColumnEnd", "Move to end of column in math"},
		{"Backspace", "MoveLastLocation", "Move back to last position in math"},
		{"0", "MoveTo0", "Jump to placemarker 10 in math"},
		{"Control+3", "SetPlacemarker3", "Set placemarker 3 in math"},
		{"Control+Shift+9", "Describe9", "Describe placemarker 9 in math"},
	} {
		k := parseKey(c.key)
		if got := mathNavCommands[gestureID(k)].command; got != c.command {
			t.Errorf("%s: command %q, want %q", c.key, got, c.command)
		}
		if doc, ok := mathCommandDoc(nil, k); !ok || doc != c.doc {
			t.Errorf("%s: input help %q (%v), want %q", c.key, doc, ok, c.doc)
		}
	}
	for key, doc := range map[string]string{"Escape": "Exit math interaction", "Control+c": "Copy navigation focus to clipboard"} {
		if got, ok := mathCommandDoc(nil, parseKey(key)); !ok || got != doc {
			t.Errorf("%s: input help %q (%v), want %q", key, got, ok, doc)
		}
	}
	for _, key := range []string{"Tab", "a", "Alt+ArrowLeft", "NVDA+ArrowLeft"} {
		if _, ok := mathCommandDoc(nil, parseKey(key)); ok {
			t.Errorf("%s: a math command, want none", key)
		}
	}

	// role="math" on an <img> is a graphic in NVDA's buffer (gecko_ia2,
	// #16007), MathML or not: not math to its quick navigation, G finds it;
	// a <math> and a <div role="math"> are math as before, and VoiceOver's
	// buffer is unchanged.
	buf := mathImgBuf(false)
	math, g := gestureItems["math"].match, quickNavKeys["g"].match
	for _, c := range []struct {
		n             int
		what, role    string
		math, graphic bool
	}{
		{1, "<math>", "", true, false}, // its role is MathMLMath, internal
		{2, `<div role="math">`, "math", true, false},
		{3, `<img role="math">`, "image", false, true},
		{4, `<img role="math" data-mathml>`, "image", false, true},
		{5, "<img>", "image", false, true},
	} {
		f := buf.nodes[c.n].field
		if f.Role != c.role || math(buf, c.n) != c.math || collapsedMath(buf, c.n) != c.math || g(f) != c.graphic || f.MathGraphic != (c.n == 3 || c.n == 4) {
			t.Errorf("%s: role %q, math %v, collapsed %v, G %v, MathGraphic %v; want %q, math %v, G %v",
				c.what, f.Role, math(buf, c.n), collapsedMath(buf, c.n), g(f), f.MathGraphic, c.role, c.math, c.graphic)
		}
	}
	// As objects (navigator), the one with MathML is math, the other a
	// graphic (ia2Web.Math._get_role).
	if r := derefString(objectElement(buf, 3).Role); r != "image" {
		t.Errorf(`<img role="math"> object: role %q, want "image"`, r)
	}
	if o := objectElement(buf, 4); derefString(o.Role) != "math" || o.MathGraphic {
		t.Errorf(`<img role="math" data-mathml> object: role %q (MathGraphic %v), want "math"`, derefString(o.Role), o.MathGraphic)
	}
	vo := mathImgBuf(true)
	if f := vo.nodes[3].field; f.Role != "math" || f.MathGraphic || !gestureItems["math"].match(vo, 3) {
		t.Errorf(`VoiceOver's <img role="math">: role %q, MathGraphic %v, math %v; want unchanged math`, f.Role, f.MathGraphic, gestureItems["math"].match(vo, 3))
	}
	// VoiceOver's buffer has the <math> as one item, its content its
	// expression in VoiceOver's words, the Item Chooser's "math x squared";
	// as an object it is "math", "x squared". NVDA's keeps it its math
	// marker, MathCAT's to speak, its content not VoiceOver's words.
	if f := vo.nodes[1].field; vo.nodes[1].cat != preset.BrowseSingleLine || f.Content != "x squared" {
		t.Errorf("VoiceOver's <math>: category %v, content %q; want a single line, \"x squared\"", vo.nodes[1].cat, f.Content)
	}
	if got := preset.VoiceOverItem(preset.DefaultLanguage, vo.nodes[1].field); got != "math x squared" {
		t.Errorf("VoiceOver's <math> in the Item Chooser: %q, want \"math x squared\"", got)
	}
	if got := preset.Announce(objectElement(vo, 1), nil, preset.DefaultLanguage); !reflect.DeepEqual(got, []string{"math", "x squared"}) {
		t.Errorf("VoiceOver's <math> as an object: %q, want \"math\", \"x squared\"", got)
	}
	if f := buf.nodes[1].field; buf.nodes[1].cat == preset.BrowseSingleLine || f.Content == "x squared" || objectElement(buf, 1).VoiceOverMath != "" {
		t.Errorf("NVDA's <math>: category %v, content %q, VoiceOver's words %q; want NVDA's math marker as before", buf.nodes[1].cat, f.Content, objectElement(buf, 1).VoiceOverMath)
	}
}

// mathImgBuf is a buffer (VoiceOver's when voiceOver is set) with a <math>
// holding x² (<msup><mi>x</mi><mn>2</mn></msup>, Chromium's mathematical
// italic x), a <div role="math">, an <img role="math"> without and with
// data-mathml, and a plain <img>.
func mathImgBuf(voiceOver bool) *vbuf {
	nodes := []cdpAXNode{
		axn("0", "", "RootWebArea", true, "", "1", "2", "3", "4", "5"),
		axn("1", "0", "MathMLMath", true, "", "6"),
		axn("2", "0", "math", false, "x squared"),
		axn("3", "0", "math", false, "E equals m c squared"),
		axn("4", "0", "math", false, "a plus b"),
		axn("5", "0", "image", false, "A cat"),
		axn("6", "1", "MathMLSup", true, "", "7", "9"),
		axn("7", "6", "MathMLIdentifier", true, "", "8"),
		axn("8", "7", "StaticText", true, "𝑥"),
		axn("9", "6", "MathMLNumber", true, "", "10"),
		axn("10", "9", "StaticText", true, "2"),
	}
	for i := range nodes {
		nodes[i].BackendNodeID = 10 + i
	}
	dom := pageDOM{tag: map[int]string{13: "img", 14: "img", 15: "img"}, imgMathML: map[int]bool{14: true}}
	return vbufFromNodesFor(nodes, dom, nil, false, voiceOver)
}

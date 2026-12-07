package session

import (
	"reflect"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// x² + 1, as TestE2EMath's page has it.
const xSquaredPlusOne = `<math><msup><mi>x</mi><mn>2</mn></msup><mo>+</mo><mn>1</mn></math>`

// MathCAT's SSML as NVDA speaks it (convertSSMLTextForNVDA): tags dropped,
// a spelled character as itself, the text in MathCAT's language.
func TestSSMLForNVDA(t *testing.T) {
	for _, c := range []struct {
		ssml string
		want []string
	}{
		{"<say-as interpret-as='characters'>x</say-as> squared  plus  1", []string{langItem("en"), "x squared plus 1", langItem("")}},
		{"1 <break time='800ms'/> inside of nothing more <break time='800ms'/>", []string{langItem("en"), "1 inside of nothing more", langItem("")}},
		{"<prosody pitch='130%'> <say-as interpret-as='characters'>a</say-as></prosody> over 2", []string{langItem("en"), "a over 2", langItem("")}},
		{"<phoneme alphabet='ipa' ph='ə'>a</phoneme> b", []string{langItem("en"), "a b", langItem("")}},
		{"<audio src='beep.mp4'>cap</audio> <say-as interpret-as='characters'>B</say-as>", []string{langItem("en"), "(sound: capital beep)", "B", langItem("")}},
		{"", []string{langItem("en"), langItem("")}},
	} {
		if got := ssmlForNVDA(c.ssml); !reflect.DeepEqual(got, c.want) {
			t.Errorf("ssmlForNVDA(%q) = %q, want %q", c.ssml, got, c.want)
		}
	}
}

// MathCAT with NVDA's defaults (ClearSpeak, medium verbosity, English).
func TestMathSpeech(t *testing.T) {
	if got, want := mathSpeech(nil, nil, xSquaredPlusOne), []string{langItem("en"), "x squared plus 1", langItem("")}; !reflect.DeepEqual(got, want) {
		t.Errorf("x^2+1: %q, want %q", got, want)
	}
	// ClearSpeak's simple fraction; a capital with NVDA's capital settings.
	frac := `<math><mfrac><mn>1</mn><mn>2</mn></mfrac></math>`
	if got, want := mathSpeech(nil, nil, frac), []string{langItem("en"), "1 half", langItem("")}; !reflect.DeepEqual(got, want) {
		t.Errorf("1/2: %q, want %q", got, want)
	}
	set := preset.NVDADefaults()
	set.BeepForCapitals = true
	got := mathSpeech(nil, &set, `<math><mi>B</mi></math>`)
	// MathCAT marks the capital (its beep, or "cap") and spells the letter
	// in lower case.
	if !reflect.DeepEqual(got, []string{langItem("en"), "(sound: capital beep)", "b", langItem("")}) {
		t.Errorf("B with beepForCapitals: %q", got)
	}
	set.BeepForCapitals, set.SayCapForCapitals = false, true
	if got := mathSpeech(nil, &set, `<math><mi>B</mi></math>`); !reflect.DeepEqual(got, []string{langItem("en"), "cap b", langItem("")}) {

		t.Errorf("B with sayCapForCapitals: %q", got)
	}
	// Invalid MathML: NVDA says so and speaks empty math.
	if got := mathSpeech(nil, nil, `<math><mi>x</mo></math>`); len(got) == 0 || got[0] != "Invalid math formatting found" {
		t.Errorf("invalid MathML: %q", got)
	}
}

// MathCAT's navigation, as NVDA's interaction drives it.
func TestMathCATNavigation(t *testing.T) {
	e, err := newMathCAT()
	if err != nil {
		t.Fatal(err)
	}
	defer e.close()
	if v, err := e.call(mcGetVersion, "", ""); err != nil || v != "0.7.2" {
		t.Errorf("version %q (%v)", v, err)
	}
	if v, err := e.call(mcGetPreference, "SpeechStyle", ""); err != nil || v != "ClearSpeak" {
		t.Errorf("SpeechStyle %q (%v)", v, err)
	}
	if _, err := e.call(mcSetMathML, xSquaredPlusOne, ""); err != nil {
		t.Fatal(err)
	}
	for _, step := range []struct{ cmd, want string }{
		{"ZoomIn", "x squared"},
		{"MoveNext", "plus"},
		{"MoveNext", "1"},
		{"ZoomOut", "x squared plus 1"},
	} {
		text, err := e.call(mcDoNavigateCommand, step.cmd, "")
		if err != nil {
			t.Fatalf("%s: %v", step.cmd, err)
		}
		if got := ssmlForNVDA(text); len(got) != 3 || got[1] != step.want {
			t.Errorf("%s: %q, want %q", step.cmd, got, step.want)
		}
	}
	if _, err := e.call(mcDoNavigateCommand, "NoSuchCommand", ""); err == nil {
		t.Error("an unknown command: no error")
	}
}

// The MathML NVDA gets (ia2Web.Math._get_mathMl): a <math>'s inner HTML in a
// <math> with its language, a data-mathml given the element's language
// when it has none.
func TestMathMLFrom(t *testing.T) {
	for _, c := range []struct {
		src  mathSource
		lang string
		want string
	}{
		{mathSource{native: true, inner: "<mi>x</mi>"}, "", "<math><mi>x</mi></math>"},
		{mathSource{native: true, inner: "<mi>x</mi>"}, "de_DE", `<math xml:lang="de_DE"><mi>x</mi></math>`},
		{mathSource{data: "<math display='block'><mi>y</mi></math>"}, "fr", `<math display='block' xml:lang="fr"><mi>y</mi></math>`},
		{mathSource{data: `<math xml:lang="en"><mi>y</mi></math>`}, "fr", `<math xml:lang="en"><mi>y</mi></math>`},
		{mathSource{data: "<math><mi>y</mi></math>"}, "", "<math><mi>y</mi></math>"},
	} {
		if got := mathMLFrom(c.src, c.lang); got != c.want {
			t.Errorf("mathMLFrom(%+v, %q) = %q, want %q", c.src, c.lang, got, c.want)
		}
	}
}

// NVDA's math buffer: a <math> is a marker whose contents aren't rendered,
// read as MathCAT speaks it, without its role by line and with it on quick
// navigation. VoiceOver's buffer (no MathML taken) keeps Chromium's text.
func TestMathBuffer(t *testing.T) {
	nodes := []cdpAXNode{
		axn("1", "", "RootWebArea", true, "", "2"),
		axn("2", "1", "paragraph", false, "", "3"),
		axn("3", "2", "MathMLMath", true, "", "4"),
		axn("4", "3", "StaticText", true, "x 2"),
	}
	for i := range nodes {
		nodes[i].BackendNodeID = i + 1
	}
	display := map[int]string{2: "block", 3: "math"}
	nvda := vbufFromNodes(nodes, pageDOM{display: display, mathml: map[int]mathSource{3: {native: true, inner: "<msup><mi>x</mi><mn>2</mn></msup><mo>+</mo><mn>1</mn>"}}}, nil)
	if len(nvda.lines) != 1 || len(nvda.lines[0].segs) != 1 || !nvda.lines[0].segs[0].field || nvda.lines[0].segs[0].node != 2 {
		t.Fatalf("NVDA's lines: %+v", nvda.lines)
	}
	got, _ := speakSegs(nil, nvda, nvda.lines[0].segs, nil, preset.BrowseCaret, nil)
	if want := []string{langItem("en"), "x squared plus 1", langItem("")}; !reflect.DeepEqual(got, want) {
		t.Errorf("by line: %q, want %q", got, want)
	}
	got, _ = speakSegs(nil, nvda, nvda.lines[0].segs, nil, preset.BrowseQuickNav, nil)
	if want := []string{"math", langItem("en"), "x squared plus 1", langItem("")}; !reflect.DeepEqual(got, want) {
		t.Errorf("quick navigation: %q, want %q", got, want)
	}
	vo := vbufFromNodes(nodes, pageDOM{display: display}, nil)
	if lineText(vo.lines[0]) != "x 2" || vo.nodes[2].math {
		t.Errorf("VoiceOver's buffer: %q", lineText(vo.lines[0]))
	}
}

// MathCAT's keys while its interaction has the focus (NAV_COMMANDS), and
// their input help.
func TestMathNavKeys(t *testing.T) {
	for k, want := range map[string]string{
		"ArrowRight": "MoveNext", "ArrowLeft": "MovePrevious", "ArrowUp": "ZoomOut", "ArrowDown": "ZoomIn",
		"Space": "ReadCurrent", "Enter": "WhereAmI", "Home": "MoveStart", "End": "MoveEnd",
		"Control+Alt+ArrowLeft": "MoveCellPrevious", "Shift+3": "Read3", "Control+0": "SetPlacemarker0",
	} {
		if got := mathNavCommands[gestureID(parseKey(k))]; got != want {

			t.Errorf("%s: %q, want %q", k, got, want)
		}
	}
	if _, ok := mathNavCommands[gestureID(parseKey("h"))]; ok {
		t.Error("h is a math command")
	}
	for k, want := range map[string]string{
		"ArrowRight": "Move to next item in math", "Escape": "Exit math interaction", "0": "Jump to placemarker 10 in math",
		"Control+c": "Copy navigation focus to clipboard", "h": "",
	} {
		if got := mathNavDoc(nil, parseKey(k)); got != want {
			t.Errorf("input help for %s: %q, want %q", k, got, want)
		}
	}
	if !mathNavTakes(parseKey("Escape")) || !mathNavTakes(parseKey("ArrowDown")) || mathNavTakes(parseKey("Tab")) {
		t.Error("mathNavTakes")
	}
}

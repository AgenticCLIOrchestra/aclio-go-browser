package action

import (
	"encoding/json"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go/jsonschema"
)

func ptr[T any](v T) *T { return &v }

var (
	sel = Target{Selector: ptr("button.save")}
	pt  = Target{Point: &Point{X: 10, Y: 20}}
)

// valid has one valid sample per built-in type.
var valid = map[Type]Data{
	TypeClick:          Click{Target: sel},
	TypeDoubleClick:    DoubleClick{Target: pt},
	TypeHover:          Hover{Target: sel},
	TypeMouseDown:      MouseDown{},
	TypeMouseUp:        MouseUp{Target: &pt},
	TypeScroll:         Scroll{DeltaY: 300},
	TypeType:           Typing{Text: "hello"},
	TypeFill:           Fill{Target: sel, Value: ""},
	TypePress:          Press{Key: "Enter"},
	TypeWait:           Wait{Milliseconds: 500},
	TypeGoTo:           GoTo{URL: "/home"},
	TypeTabOpen:        TabOpen{},
	TypeTabSwitch:      TabSwitch{Index: 2},
	TypeTabClose:       TabClose{Index: 1},
	TypeJavascript:     Javascript{Code: "1+1"},
	TypeScreenshot:     Screenshot{Name: "pricing", FullPage: true},
	TypeCreateArtifact: CreateArtifact{Name: "notes.md", Content: "hi"},
	TypeReadArtifact:   ReadArtifact{Name: "notes.md"},
	TypeListArtifacts:  ListArtifacts{},
	TypeNVDAChangeMode: NVDAChangeMode{Mode: NVDAModeBrowse},
	TypeVOGesture:      VOGesture{Gesture: VOGestureFlickRight},
	TypeNVDATouch:      NVDATouch{Gesture: NVDATouchTap, Point: &Point{X: 10, Y: 20}},
}

func TestSamplesCoverRegistry(t *testing.T) {
	if len(valid) != len(All()) {
		t.Fatalf("samples cover %d types, registry has %d", len(valid), len(All()))
	}
}

// Every built-in survives a marshal → unmarshal round trip as its own payload
// type, so registry entries can't be wired to the wrong struct.
func TestRoundTrip(t *testing.T) {
	for typ, data := range valid {
		b, err := json.Marshal(Action{Type: typ, Data: data})
		if err != nil {
			t.Fatalf("%s: marshal: %v", typ, err)
		}
		var got Action
		if err := json.Unmarshal(b, &got); err != nil {
			t.Fatalf("%s: unmarshal: %v", typ, err)
		}
		if got.Type != typ || !reflect.DeepEqual(got.Data, data) {
			t.Errorf("%s: round trip = %#v, want %#v", typ, got.Data, data)
		}
	}
}

func TestUnmarshalUnknownType(t *testing.T) {
	var a Action
	err := json.Unmarshal([]byte(`{"type":"teleport","data":{}}`), &a)
	if err == nil || !strings.Contains(err.Error(), "teleport") {
		t.Fatalf("err = %v, want unknown type error", err)
	}
}

// Every JSON name the agent sees is camelCase.
func TestCamelCase(t *testing.T) {
	camel := regexp.MustCompile(`^[a-z][a-zA-Z0-9]*$`)
	for _, typ := range All() {
		if !camel.MatchString(string(typ)) {
			t.Errorf("type %q is not camelCase", typ)
		}
	}
	s, err := Schema(All(), Targeting{Selector: true, Point: true}, jsonschema.DialectClaude)
	if err != nil {
		t.Fatal(err)
	}
	var walk func(map[string]any)
	walk = func(node map[string]any) {
		props, _ := node["properties"].(map[string]any)
		for name, child := range props {
			if !camel.MatchString(name) {
				t.Errorf("field %q is not camelCase", name)
			}
			if m, ok := child.(map[string]any); ok {
				walk(m)
			}
		}
	}
	walk(s)
}

func TestAllReturnsCopy(t *testing.T) {
	a := All()
	a[0] = "mutated"
	if All()[0] == "mutated" {
		t.Fatal("All shares its slice between calls")
	}
}

// Artifacts are create-only: no payload carries a way to overwrite one.
func TestArtifactsAreCreateOnly(t *testing.T) {
	s, err := Schema(ArtifactTypes(), Targeting{Selector: true, Point: true}, jsonschema.DialectClaude)
	if err != nil {
		t.Fatal(err)
	}
	data := s["properties"].(map[string]any)["data"].(map[string]any)["properties"].(map[string]any)
	for _, f := range []string{"overwrite", "override", "append", "replace"} {
		if _, ok := data[f]; ok {
			t.Errorf("artifact schema offers %q", f)
		}
	}
}

func TestScreenshotFileName(t *testing.T) {
	if got := ScreenshotFileName(Screenshot{Name: "pricing"}); got != "pricing.png" {
		t.Errorf("ScreenshotFileName = %q", got)
	}
}

func TestArtifactTypes(t *testing.T) {
	want := []Type{TypeScreenshot, TypeCreateArtifact, TypeReadArtifact, TypeListArtifacts}
	if got := ArtifactTypes(); !slices.Equal(got, want) {
		t.Errorf("ArtifactTypes = %v, want %v", got, want)
	}
}

func targetProps(t *testing.T, s map[string]any) (map[string]any, bool) {
	t.Helper()
	data := s["properties"].(map[string]any)["data"].(map[string]any)["properties"].(map[string]any)
	target, ok := data["target"].(map[string]any)
	if !ok {
		return nil, false
	}
	return target["properties"].(map[string]any), true
}

func TestSchemaTargeting(t *testing.T) {
	types := []Type{TypeType, TypeScreenshot}

	s, err := Schema(types, Targeting{Selector: true}, jsonschema.DialectClaude)
	if err != nil {
		t.Fatal(err)
	}
	tp, ok := targetProps(t, s)
	if !ok {
		t.Fatal("target missing")
	}
	if _, ok := tp["point"]; ok {
		t.Error("point offered without point targeting")
	}
	if _, ok := tp["selector"]; !ok {
		t.Error("selector missing")
	}

	s, err = Schema(types, Targeting{}, jsonschema.DialectClaude)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := targetProps(t, s); ok {
		t.Error("target offered with no targeting")
	}

	enum := s["properties"].(map[string]any)["type"].(map[string]any)["enum"].([]any)
	if !reflect.DeepEqual(enum, []any{"type", "screenshot"}) {
		t.Errorf("enum = %v", enum)
	}
}

// In the strict dialect each type is an envelope of its own, its target
// (nullable or not) restricted inside it, a removed name leaving required
// too; nested in an object, it passes CheckStrict.
func TestSchemaStrictTargeting(t *testing.T) {
	types := []Type{TypeClick, TypeType, TypeScroll}
	s, err := Schema(types, Targeting{Point: true}, jsonschema.DialectOpenAIStrict)
	if err != nil {
		t.Fatal(err)
	}
	wrapped, _ := json.Marshal(map[string]any{
		"type": "object", "additionalProperties": false, "required": []string{"a"},
		"properties": map[string]any{"a": s},
	})
	if err := jsonschema.CheckStrict(wrapped); err != nil {
		t.Fatal(err)
	}
	variants := s["anyOf"].([]any)
	if len(variants) != len(types) {
		t.Fatalf("%d variants", len(variants))
	}
	for i, v := range variants {
		props := v.(map[string]any)["properties"].(map[string]any)
		if enum := props["type"].(map[string]any)["enum"]; !reflect.DeepEqual(enum, []any{string(types[i])}) {
			t.Errorf("variant %d type = %v", i, enum)
		}
		target, ok := props["data"].(map[string]any)["properties"].(map[string]any)["target"].(map[string]any)
		if types[i] == TypeScroll {
			if ok {
				t.Error("scroll has a target")
			}
			continue
		}
		if anyOf, ok := target["anyOf"].([]any); ok {
			target = anyOf[0].(map[string]any)
		}
		if _, ok := target["properties"].(map[string]any)["selector"]; ok || !reflect.DeepEqual(target["required"], []string{"point"}) {
			t.Errorf("%s target = %v, want point alone", types[i], target)
		}
	}

	s, err = Schema([]Type{TypeType, TypeScreenshot}, Targeting{}, jsonschema.DialectOpenAIStrict)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range s["anyOf"].([]any) {
		data := v.(map[string]any)["properties"].(map[string]any)["data"].(map[string]any)
		if _, ok := data["properties"].(map[string]any)["target"]; ok || slices.Contains(data["required"].([]string), "target") {
			t.Errorf("target offered with no targeting: %v", data)
		}
	}
}

func TestSchemaErrors(t *testing.T) {
	cases := map[string][]Type{
		"empty":                   nil,
		"unknown type":            {"teleport"},
		"duplicate":               {TypeWait, TypeWait},
		"needs target, gets none": {TypeClick},
	}
	for name, types := range cases {
		for _, d := range []jsonschema.Dialect{jsonschema.DialectClaude, jsonschema.DialectOpenAIStrict} {
			if _, err := Schema(types, Targeting{}, d); err == nil {
				t.Errorf("%s (dialect %d): want error", name, d)
			}
		}
	}
	if _, err := Schema([]Type{TypeWait}, Targeting{}, jsonschema.Dialect(9)); err == nil {
		t.Error("unknown dialect: want error")
	}
}

func TestValidateAcceptsSamples(t *testing.T) {
	for typ, data := range valid {
		if err := Validate(Action{Type: typ, Data: data}); err != nil {
			t.Errorf("%s: %v", typ, err)
		}
	}
}

func TestValidateRejects(t *testing.T) {
	cases := map[string]Action{
		"unknown type":                       {Type: "teleport", Data: Wait{Milliseconds: 1}},
		"mismatched data":                    {Type: TypeClick, Data: Wait{Milliseconds: 1}},
		"nil data":                           {Type: TypeWait},
		"click without target":               {Type: TypeClick, Data: Click{}},
		"click with both":                    {Type: TypeClick, Data: Click{Target: Target{Selector: ptr("a"), Point: &Point{}}}},
		"empty selector":                     {Type: TypeHover, Data: Hover{Target: Target{Selector: ptr(" ")}}},
		"zero scroll":                        {Type: TypeScroll, Data: Scroll{}},
		"empty text":                         {Type: TypeType, Data: Typing{}},
		"composition step without text":      {Type: TypeType, Data: Typing{Text: "日本", Composition: []CompositionStep{{}}}},
		"candidates without selected":        {Type: TypeType, Data: Typing{Text: "日本", Composition: []CompositionStep{{Text: "日本", Candidates: []string{"日本"}}}}},
		"selected past candidates":           {Type: TypeType, Data: Typing{Text: "日本", Composition: []CompositionStep{{Text: "日本", Candidates: []string{"日本"}, Selected: 2}}}},
		"selected without candidates":        {Type: TypeType, Data: Typing{Text: "日本", Composition: []CompositionStep{{Text: "日本", Selected: 1}}}},
		"candidate with a line break":        {Type: TypeType, Data: Typing{Text: "日本", Composition: []CompositionStep{{Text: "日本", Candidates: []string{"日\n本"}, Selected: 1}}}},
		"empty candidate":                    {Type: TypeType, Data: Typing{Text: "日本", Composition: []CompositionStep{{Text: "日本", Candidates: []string{""}, Selected: 1}}}},
		"composition without a result":       {Type: TypeType, Data: Typing{Composition: []CompositionStep{{Text: "に"}}}},
		"empty key":                          {Type: TypePress, Data: Press{}},
		"zero wait":                          {Type: TypeWait, Data: Wait{}},
		"long wait":                          {Type: TypeWait, Data: Wait{Milliseconds: 60_001}},
		"tab index 0":                        {Type: TypeTabSwitch, Data: TabSwitch{}},
		"empty code":                         {Type: TypeJavascript, Data: Javascript{}},
		"fullPage and target":                {Type: TypeScreenshot, Data: Screenshot{Name: "x", FullPage: true, Target: &sel}},
		"screenshot no name":                 {Type: TypeScreenshot, Data: Screenshot{}},
		"screenshot name too long with .png": {Type: TypeScreenshot, Data: Screenshot{Name: strings.Repeat("a", 252)}},
		"artifact escapes dir":               {Type: TypeCreateArtifact, Data: CreateArtifact{Name: "../../some-shit.md"}},
		"read escapes dir":                   {Type: TypeReadArtifact, Data: ReadArtifact{Name: "../secret"}},
		"unknown NVDA mode":                  {Type: TypeNVDAChangeMode, Data: NVDAChangeMode{Mode: "browse"}},
		"unknown gesture":                    {Type: TypeVOGesture, Data: VOGesture{Gesture: "swipe"}},
		"no gesture":                         {Type: TypeVOGesture, Data: VOGesture{}},
		"unknown touch gesture":              {Type: TypeNVDATouch, Data: NVDATouch{Gesture: "swipe"}},
		"tap without a point":                {Type: TypeNVDATouch, Data: NVDATouch{Gesture: NVDATouchTap}},
		"flick with a point":                 {Type: TypeNVDATouch, Data: NVDATouch{Gesture: NVDATouchFlickDown, Point: &Point{}}},
	}
	for name, a := range cases {
		if err := Validate(a); err == nil {
			t.Errorf("%s: want error", name)
		}
	}
}

func TestValidateURL(t *testing.T) {
	for _, ok := range []string{"https://example.com/a?b=c", "http://x", "/root", "../up", "page.html", "?q=1", "#frag", "//cdn.example.com/x", "about:blank", "ABOUT:blank"} {
		if err := ValidateURL(ok); err != nil {
			t.Errorf("%q: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "javascript:alert(1)", "JavaScript:alert(1)", " javascript:alert(1)", "java\tscript:alert(1)", "file:///etc/passwd", "data:text/html,hi", "chrome://settings", "about:config", "about:srcdoc", "about:Blank", "about:blank?x", "about:blank#x", "about://blank"} {
		if err := ValidateURL(bad); err == nil {
			t.Errorf("%q: want error", bad)
		}
	}
}

func TestValidateFileName(t *testing.T) {
	for _, ok := range []string{"notes.md", "report 2026.csv", ".hidden", "a..b"} {
		if err := ValidateFileName(ok); err != nil {
			t.Errorf("%q: %v", ok, err)
		}
	}
	for _, bad := range []string{"", ".", "..", "../../some-shit.md", "a/b", `a\b`, "/etc/passwd", "C:x", "a\x00b", strings.Repeat("a", 256)} {
		if err := ValidateFileName(bad); err == nil {
			t.Errorf("%q: want error", bad)
		}
	}
}

func TestCheckTargeting(t *testing.T) {
	bySel := Action{Type: TypeClick, Data: Click{Target: sel}}
	byPoint := Action{Type: TypeClick, Data: Click{Target: pt}}
	untargeted := Action{Type: TypeType, Data: Typing{Text: "x"}}

	if err := CheckTargeting(bySel, Targeting{Point: true}); err == nil {
		t.Error("selector allowed without selector targeting")
	}
	if err := CheckTargeting(byPoint, Targeting{Selector: true}); err == nil {
		t.Error("point allowed without point targeting")
	}
	if err := CheckTargeting(byPoint, Targeting{Point: true}); err != nil {
		t.Error(err)
	}
	if err := CheckTargeting(untargeted, Targeting{}); err != nil {
		t.Error(err)
	}
}

func TestCompact(t *testing.T) {
	got := Compact(Screenshot{Name: "x"})
	if !reflect.DeepEqual(got, map[string]any{"name": "x"}) {
		t.Errorf("Compact = %v", got)
	}
}

// Every listed mode is valid, an empty one means Focus, and the schema offers
// exactly the listed modes.
func TestNVDAModes(t *testing.T) {
	for _, m := range append(NVDAModes(), "") {
		if err := Validate(Action{Type: TypeNVDAChangeMode, Data: NVDAChangeMode{Mode: m}}); err != nil {
			t.Errorf("%q: %v", m, err)
		}
	}
	if m, err := ResolveNVDAMode(""); err != nil || m != NVDAModeFocus {
		t.Errorf("zero = %q, %v", m, err)
	}
	s, err := Schema([]Type{TypeNVDAChangeMode}, Targeting{}, jsonschema.DialectClaude)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(s)
	for _, m := range NVDAModes() {
		if !strings.Contains(string(b), `"`+string(m)+`"`) {
			t.Errorf("schema lacks mode %q: %s", m, b)
		}
	}
}

// Every Trackpad Commander gesture is valid and offered by the schema, in
// VOGestures' order; any other name, or none, is refused.
func TestVOGestures(t *testing.T) {
	for _, g := range VOGestures() {
		if err := Validate(Action{Type: TypeVOGesture, Data: VOGesture{Gesture: g}}); err != nil {
			t.Errorf("%q: %v", g, err)
		}
	}
	for _, bad := range []VOGestureName{"", "FlickRight", "flick right", "fourFingerFlickUp", "rotateClockwise"} {
		if err := Validate(Action{Type: TypeVOGesture, Data: VOGesture{Gesture: bad}}); err == nil {
			t.Errorf("%q: want error", bad)
		}
	}
	if VOGestures()[0] != VOGestureVORotateClockwise {
		t.Errorf("first gesture %q, want the one turning Trackpad Commander on", VOGestures()[0])
	}
	f, _ := reflect.TypeOf(VOGesture{}).FieldByName("Gesture")
	want := make([]string, 0, len(VOGestures()))
	for _, g := range VOGestures() {
		if slices.Contains(want, string(g)) {
			t.Errorf("gesture %q listed twice", g)
		}
		want = append(want, string(g))
	}
	if got := strings.Split(f.Tag.Get("enum"), ","); !slices.Equal(got, want) {
		t.Errorf("schema enum %q, want %q", got, want)
	}
	if !IsScreenReader(TypeVOGesture) || RequiresTarget(TypeVOGesture) || IsArtifact(TypeVOGesture) {
		t.Errorf("%s: a screen-reader action without target or artifacts", TypeVOGesture)
	}
	// A modifier, for a User command set's gesture: one of
	// VOGestureModifiers, offered by the schema, never with the VO rotations.
	for _, m := range VOGestureModifiers() {
		if err := Validate(Action{Type: TypeVOGesture, Data: VOGesture{Gesture: VOGestureFlickRight, Modifier: m}}); err != nil {
			t.Errorf("%s+flickRight: %v", m, err)
		}
	}
	for _, bad := range []VOGesture{{Gesture: VOGestureFlickRight, Modifier: "Fn"}, {Gesture: VOGestureFlickRight, Modifier: "command"},
		{Gesture: VOGestureVORotateClockwise, Modifier: VOGestureModifierCommand}} {
		if err := Validate(Action{Type: TypeVOGesture, Data: bad}); err == nil {
			t.Errorf("%+v: want error", bad)
		}
	}
	m, _ := reflect.TypeOf(VOGesture{}).FieldByName("Modifier")
	var mods []string
	for _, x := range VOGestureModifiers() {
		mods = append(mods, string(x))
	}
	if got := strings.Split(m.Tag.Get("enum"), ","); !slices.Equal(got, mods) {
		t.Errorf("modifier schema enum %q, want %q", got, mods)
	}
}

// Every NVDA touch gesture is valid and offered by the schema, in
// NVDATouchGestures' order, a point with tap, hoverDown and hover alone;
// any other name, or none, is refused.
func TestNVDATouchGestures(t *testing.T) {
	for _, g := range NVDATouchGestures() {
		d := NVDATouch{Gesture: g}
		if NVDATouchTakesPoint(g) {
			d.Point = &Point{X: 1, Y: 2}
		}
		if err := Validate(Action{Type: TypeNVDATouch, Data: d}); err != nil {
			t.Errorf("%q: %v", g, err)
		}
	}
	for _, bad := range []NVDATouchGestureName{"", "3finger_tap", "double_tap", "flick right", "fourFingerTap"} {
		if err := Validate(Action{Type: TypeNVDATouch, Data: NVDATouch{Gesture: bad}}); err == nil {
			t.Errorf("%q: want error", bad)
		}
	}
	f, _ := reflect.TypeOf(NVDATouch{}).FieldByName("Gesture")
	want := make([]string, 0, len(NVDATouchGestures()))
	for _, g := range NVDATouchGestures() {
		if slices.Contains(want, string(g)) {
			t.Errorf("gesture %q listed twice", g)
		}
		want = append(want, string(g))
	}
	if got := strings.Split(f.Tag.Get("enum"), ","); !slices.Equal(got, want) {
		t.Errorf("schema enum %q, want %q", got, want)
	}
	if !IsScreenReader(TypeNVDATouch) || RequiresTarget(TypeNVDATouch) || IsArtifact(TypeNVDATouch) {
		t.Errorf("%s: a screen-reader action without target or artifacts", TypeNVDATouch)
	}
	// Any gesture may start from an edge (touchTracker.TouchEdge); no other.
	f, _ = reflect.TypeOf(NVDATouch{}).FieldByName("Edge")
	var edges []string
	for _, e := range NVDATouchEdges() {
		edges = append(edges, string(e))
		if err := Validate(Action{Type: TypeNVDATouch, Data: NVDATouch{Gesture: NVDATouchFlickRightThenLeft, Edge: e}}); err != nil {
			t.Errorf("edge %q: %v", e, err)
		}
	}
	if got := strings.Split(f.Tag.Get("enum"), ","); !slices.Equal(got, edges) {
		t.Errorf("edge schema enum %q, want %q", got, edges)
	}
	for _, bad := range []NVDATouchEdge{"Left", "left edge", "middle"} {
		if err := Validate(Action{Type: TypeNVDATouch, Data: NVDATouch{Gesture: NVDATouchFlickUp, Edge: bad}}); err == nil {
			t.Errorf("edge %q: want error", bad)
		}
	}
}

// Each NVDA touch gesture's ids are NVDA's (TouchInputGesture.identifiers,
// normalized): its finger count, plural and edge before its action, a held
// finger's hold+ (with its finger count first), every one told apart.
func TestNVDATouchIDs(t *testing.T) {
	for _, c := range []struct {
		g    NVDATouchGestureName
		edge NVDATouchEdge
		want []string
	}{
		{NVDATouchTap, "", []string{"tap"}},
		{NVDATouchHoverDown, "", []string{"hoverdown"}},
		{NVDATouchTwoFingerDoubleTap, "", []string{"2finger_double_tap"}},
		{NVDATouchTapAndHold, "", []string{"tapandhold"}},
		{NVDATouchThreeFingerFlickDown, "", []string{"3finger_flickdown"}},
		{NVDATouchFlickRightThenLeft, "", []string{"flickrightthenleft"}},
		{NVDATouchFlickDownThenLeft, "", []string{"flickdownthenleft"}},
		{NVDATouchPinchIn, "", []string{"2finger_pinchin"}},
		{NVDATouchPinchOut, NVDATouchEdgeTop, []string{"2finger_top_pinchout"}},
		{NVDATouchFlickRight, NVDATouchEdgeLeft, []string{"left_flickright"}},
		{NVDATouchDoubleTap, NVDATouchEdgeBottom, []string{"double_bottom_tap"}},
		{NVDATouchHold, "", []string{"1finger_hold+tap", "hold+tap"}},
		{NVDATouchHold, NVDATouchEdgeRight, []string{"1finger_hold+right_tap", "hold+right_tap"}},
		{"swipe", "", nil},
	} {
		if got := NVDATouchIDs(c.g, c.edge); !slices.Equal(got, c.want) {
			t.Errorf("%s from %q: %q, want %q", c.g, c.edge, got, c.want)
		}
	}
	seen := map[string]NVDATouchGestureName{}
	for _, g := range NVDATouchGestures() {
		for _, e := range append([]NVDATouchEdge{""}, NVDATouchEdges()...) {
			for _, id := range NVDATouchIDs(g, e) {
				if other, ok := seen[id]; ok {
					t.Errorf("%q is both %s's and %s's", id, other, g)
				}
				seen[id] = g
			}
		}
	}
}

// A type action composing through an input method validates, and the
// schema offers its steps in both dialects.
func TestComposition(t *testing.T) {
	a := Action{Type: TypeType, Data: Typing{Text: "日本", Composition: []CompositionStep{
		{Text: "に", Reading: true}, {Text: "にほん"}, {Text: "日本", Candidates: []string{"日本", "二本"}, Selected: 2},
	}}}
	if err := Validate(a); err != nil {
		t.Errorf("Validate: %v", err)
	}
	for _, d := range []jsonschema.Dialect{jsonschema.DialectClaude, jsonschema.DialectOpenAIStrict} {
		s, err := Schema([]Type{TypeType}, Targeting{Selector: true}, d)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := json.Marshal(s)
		for _, field := range []string{`"composition"`, `"reading"`, `"candidates"`, `"selected"`} {
			if !strings.Contains(string(b), field) {
				t.Errorf("dialect %d: schema lacks %s: %s", d, field, b)
			}
		}
	}
}

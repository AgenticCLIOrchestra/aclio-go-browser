package session

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
	"github.com/mxschmitt/playwright-go"
)

func TestParseKeyVoiceOver(t *testing.T) {
	for _, c := range []struct {
		in   string
		want key
	}{
		{"VO+ArrowRight", key{base: "ArrowRight", vo: true}},
		{"VO+Shift+ArrowDown", key{base: "ArrowDown", shift: true, vo: true}},
		{"vo+W", key{base: "w", vo: true}}, // a capital after VO+ is the key's name, not Shift
		{"VO+Space", key{base: "Space", vo: true}},
		{"VO+Shift+Space", key{base: "Space", shift: true, vo: true}},
		{"VO+Command+Space", key{base: "Space", cmd: true, vo: true}},
		{"VO+Command+Slash", key{base: "Slash", cmd: true, vo: true}},
		{"VO+Backslash", key{base: "Backslash", vo: true}},
		{"VO+Return", key{base: "Return", vo: true}},
		{"VO+Shift+L", key{base: "l", shift: true, vo: true}},
		{"VO+Shift+R", key{base: "r", shift: true, vo: true}}, // the image recognition menu
		// Drag and drop: VO-Comma, VO-Period, VO-Less Than, VO-Greater Than.
		{"VO+Comma", key{base: "Comma", vo: true}},
		{"VO+Period", key{base: "Period", vo: true}},
		{"VO+Shift+Comma", key{base: "Comma", shift: true, vo: true}},
		{"VO+<", key{base: "<", vo: true}},
		{"VO+>", key{base: ">", vo: true}},
		{"VO+Shift+Escape", key{base: "Escape", shift: true, vo: true}},
		{"VO+Command+Escape", key{base: "Escape", cmd: true, vo: true}},
		// Apple's window and object keys: VO-Tilde, VO-Accent (Grave Accent).
		{"VO+~", key{base: "~", vo: true}},
		{"VO+`", key{base: "`", vo: true}},
		{"VO+Command+~", key{base: "~", cmd: true, vo: true}},
		{"VO+Command+Shift+`", key{base: "`", shift: true, cmd: true, vo: true}},
		{"NVDA+ArrowDown", key{base: "ArrowDown", nvda: true}},
		{"CapsLock+A", key{base: "a", nvda: true}}, // NVDA's as parsed; VoiceOver's only with its modifier setting (below)
		// Apple's web commands.
		{"VO+Command+F", key{base: "f", vo: true, cmd: true}},
		{"VO+Command+Shift+N", key{base: "n", shift: true, vo: true, cmd: true}},
		{"VO+Command+]", key{base: "]", vo: true, cmd: true}},
		{"VO+Command+[", key{base: "[", vo: true, cmd: true}},
		{"VO+Command+Shift+}", key{base: "}", shift: true, vo: true, cmd: true}},
		{"VO+Command+Shift+{", key{base: "{", shift: true, vo: true, cmd: true}},
		{"VO+Command+PageDown", key{base: "PageDown", vo: true, cmd: true}},
		{"VO+Shift+PageDown", key{base: "PageDown", shift: true, vo: true}},
		{"VO+Shift+PageUp", key{base: "PageUp", shift: true, vo: true}},
		{"VO+Shift+A", key{base: "a", shift: true, vo: true}},
		{"VO+Command+Home", key{base: "Home", vo: true, cmd: true}},
		{"VO+Command+End", key{base: "End", vo: true, cmd: true}},
		{"VO+B", key{base: "b", vo: true}},
		{"VO+Shift+I", key{base: "i", shift: true, vo: true}},
		// VO-Vertical Line: the key "|" without Shift (with it, page statistics).
		{"VO+|", key{base: "|", vo: true}},
		{"VO+Shift+|", key{base: "|", shift: true, vo: true}},
		// Navigation and orientation commands.
		{"VO+ArrowUp", key{base: "ArrowUp", vo: true}},
		{"VO+ArrowDown", key{base: "ArrowDown", vo: true}},
		{"VO+J", key{base: "j", vo: true}},
		{"VO+Shift+M", key{base: "m", shift: true, vo: true}},
		{"VO+Shift+W", key{base: "w", shift: true, vo: true}},
		{"VO+Fn+F6", key{base: "F6", vo: true, fn: true}},
		{"VO+Shift+Fn+F3", key{base: "F3", shift: true, vo: true, fn: true}},
		{"VO+Shift+Fn+F4", key{base: "F4", shift: true, vo: true, fn: true}},
		{"VO+Fn+Command+F4", key{base: "F4", vo: true, cmd: true, fn: true}},
		// Multiple selection: VO-Command-F4 without Fn, apart from the one above.
		{"VO+Command+Return", key{base: "Return", vo: true, cmd: true}},
		{"VO+Command+F4", key{base: "F4", vo: true, cmd: true}},
		// Mouse pointer commands and the sticky mouse.
		{"VO+Fn+F5", key{base: "F5", vo: true, fn: true}},
		{"VO+Fn+5", key{base: "5", vo: true, fn: true}},
		{"VO+Shift+Fn+F5", key{base: "F5", shift: true, vo: true, fn: true}},
		{"VO+Fn+Command+F5", key{base: "F5", vo: true, cmd: true, fn: true}},
		{"VO+Command+Shift+Space", key{base: "Space", shift: true, vo: true, cmd: true}},
		// General commands: help, menus and the VO lock.
		{"VO+K", key{base: "k", vo: true}},
		{"VO+H", key{base: "h", vo: true}},
		{"VO+Shift+F", key{base: "f", shift: true, vo: true}},
		{"VO+N", key{base: "n", vo: true}},
		{"VO+Semicolon", key{base: "Semicolon", vo: true}},
		{"VO+;", key{base: ";", vo: true}},
		// Table item grouping, by its character or Playwright's key name.
		{"VO+Command+=", key{base: "=", vo: true, cmd: true}},
		{"VO+Command+Equal", key{base: "Equal", vo: true, cmd: true}},
		// Interacting with a slider, stepper or text field: VO+Shift+ArrowDown /
		// ArrowUp, the VO arrows, VO+Return (and VO+Enter) for a text selection.
		{"VO+Shift+ArrowUp", key{base: "ArrowUp", shift: true, vo: true}},
		{"VO+ArrowLeft", key{base: "ArrowLeft", vo: true}},
		{"VO+Enter", key{base: "Enter", vo: true}},
		// Hot spots and window spots.
		{"VO+1", key{base: "1", vo: true}},
		{"VO+Shift+0", key{base: "0", shift: true, vo: true}},
		{"VO+Command+3", key{base: "3", vo: true, cmd: true}},
		{"VO+Command+Shift+Digit4", key{base: "Digit4", shift: true, vo: true, cmd: true}},
		{"VO+Shift+X", key{base: "x", shift: true, vo: true}},
		// Interacting with scroll bars (voscroll.go).
		{"VO+Shift+S", key{base: "s", shift: true, vo: true}},
		{"VO+}", key{base: "}", vo: true}},
		{"VO+Shift+[", key{base: "[", shift: true, vo: true}},
		{"VO+]", key{base: "]", vo: true}},
		// Fn with an arrow, Apple's spelling of Home / End / Page Up / Page
		// Down "on some keyboards", parsed as written (voFnArrow rewrites it).
		{"VO+Fn+ArrowRight", key{base: "ArrowRight", vo: true, fn: true}},
		{"VO+Shift+Fn+ArrowLeft", key{base: "ArrowLeft", shift: true, vo: true, fn: true}},
		{"VO+Command+Fn+ArrowDown", key{base: "ArrowDown", vo: true, cmd: true, fn: true}},
	} {
		if got := parseKey(c.in); got != c.want {
			t.Errorf("parseKey(%q) = %+v, want %+v", c.in, got, c.want)
		}
	}
	if parseKey("VO+A").plain() || parseKey("VO+A").isChar() {
		t.Error("a VO key is neither plain nor a typed character")
	}
	// The Option (Alt) key's side, for "Which option key": a bare Alt+ or
	// Option+ is the left key; RightOption+ and AltRight+ the right.
	for in, want := range map[string]key{
		"Option+J":         {base: "j", alt: true, option: true},
		"Alt+J":            {base: "j", alt: true},
		"LeftOption+J":     {base: "j", alt: true, option: true},
		"AltLeft+J":        {base: "j", alt: true},
		"RightOption+J":    {base: "j", alt: true, option: true, rightAlt: true},
		"RightOpt+Shift+J": {base: "j", shift: true, alt: true, option: true, rightAlt: true},
		"OptionRight+J":    {base: "j", alt: true, option: true, rightAlt: true},
		"AltRight+J":       {base: "j", alt: true, rightAlt: true},
		"RightAlt+J":       {base: "j", alt: true, rightAlt: true},
		"RightOption":      {base: "Alt", option: true, rightAlt: true},
		"LeftOption":       {base: "Alt", option: true},
	} {
		if got := parseKey(in); got != want {
			t.Errorf("parseKey(%q) = %+v, want %+v", in, got, want)
		}
	}
	// Pressed, each is Playwright's key: AltRight (code AltRight, location
	// 2) for the right, Alt / AltLeft (location 1) for the left.
	for in, want := range map[string]string{
		"Option+J": "Alt+J", "Alt+J": "Alt+J", "LeftOption+J": "AltLeft+J", "AltLeft+J": "AltLeft+J",
		"RightOption+J": "AltRight+J", "rightopt+Shift+j": "AltRight+Shift+j", "AltRight+J": "AltRight+J", "RightAlt+J": "AltRight+J",
		"RightOption": "AltRight", "LeftOption": "AltLeft", "Option": "Alt", "AltRight": "AltRight",
	} {
		if got := optionAsAlt(in); got != want {
			t.Errorf("optionAsAlt(%q) = %q, want %q", in, got, want)
		}
	}
	// The Command (Meta) key's side, for "Enable fast searching"'s key: a
	// bare Meta+ or Command+, LeftCommand+ and MetaLeft+, is the left key;
	// RightCommand+, RightCmd+, CommandRight+, MetaRight+ and RightMeta+ the
	// right.
	for in, want := range map[string]key{
		"Meta+e":               {base: "e", meta: true},
		"MetaLeft+e":           {base: "e", meta: true},
		"LeftMeta+e":           {base: "e", meta: true},
		"Command+e":            {base: "e", cmd: true},
		"Cmd+e":                {base: "e", cmd: true},
		"LeftCommand+e":        {base: "e", cmd: true},
		"LeftCmd+e":            {base: "e", cmd: true},
		"CommandLeft+e":        {base: "e", cmd: true},
		"RightCommand+l":       {base: "l", cmd: true, rightMeta: true},
		"RightCmd+Shift+E":     {base: "e", shift: true, cmd: true, rightMeta: true},
		"CommandRight+l":       {base: "l", cmd: true, rightMeta: true},
		"MetaRight+l":          {base: "l", meta: true, rightMeta: true},
		"RightMeta+L":          {base: "l", meta: true, rightMeta: true},
		"rightcommand+ArrowUp": {base: "ArrowUp", cmd: true, rightMeta: true},
	} {
		if got := parseKey(in); got != want {
			t.Errorf("parseKey(%q) = %+v, want %+v", in, got, want)
		}
	}
	// Pressed, each is Playwright's key: MetaRight (code MetaRight, location
	// 2) for the right, Meta / MetaLeft (location 1) for the left.
	for in, want := range map[string]string{
		"Meta+e": "Meta+e", "MetaLeft+e": "MetaLeft+e", "LeftMeta+e": "Meta+e", "Command+e": "Meta+e", "Cmd+e": "Meta+e",
		"LeftCommand+e": "Meta+e", "CommandLeft+e": "Meta+e",
		"RightCommand+l": "MetaRight+l", "RightCmd+Shift+e": "MetaRight+Shift+e", "CommandRight+l": "MetaRight+l",
		"MetaRight+l": "MetaRight+l", "RightMeta+l": "MetaRight+l", "Meta": "Meta",
	} {
		if got := commandAsMeta(in); got != want {
			t.Errorf("commandAsMeta(%q) = %q, want %q", in, got, want)
		}
	}
	// NVDA, whose gestures name no side, hears either Command key as the
	// Windows key: the same gesture.
	for _, in := range []string{"MetaRight+x", "RightCommand+x", "MetaLeft+x", "LeftCommand+x", "Command+x"} {
		if got, want := gestureID(parseKey(commandAsMeta(in))), gestureID(parseKey("Meta+x")); got != want || want != "windows+x" {
			t.Errorf("NVDA's gesture for %q = %q, want %q (windows+x)", in, got, want)
		}
	}
	// With Caps Lock VoiceOver's modifier (General > "VoiceOver modifier"
	// "caps lock" or "caps lock or control option", CapsLockNVDAKey off),
	// perform reads CapsLock+ as VO+ (capsLockAsVO) before parsing it.
	b := &Browser{}
	b.announcer = &announcer{nvda: nvdaOf(b)}
	SetVoiceOverModifier(b, preset.VoiceOverModifierEither)
	for in, want := range map[string]key{
		"CapsLock+A":               {base: "a", vo: true},
		"CapsLock+ArrowRight":      {base: "ArrowRight", vo: true},
		"CapsLock+Shift+ArrowDown": {base: "ArrowDown", shift: true, vo: true},
	} {
		if got := parseKey(capsLockAsVO(b, in)); got != want {
			t.Errorf("parseKey(capsLockAsVO(%q)) = %+v, want %+v", in, got, want)
		}
	}
}

// voAXNode is an accessibility node for tests: id, role (internal for
// Chromium's own), name, children.
func voAXNode(id, role string, internal bool, name string, children ...string) cdpAXNode {
	n := cdpAXNode{NodeID: id, ChildIDs: children}
	typ := "role"
	if internal {
		typ = "internalRole"
	}
	n.Role = &struct {
		Type  string `json:"type"`
		Value string `json:"value"`
	}{typ, role}
	n.Name = &cdpName{Value: name}
	return n
}

func TestVoTreeItems(t *testing.T) {
	tr := voTreeOf([]cdpAXNode{
		voAXNode("1", "RootWebArea", true, "Shop", "2", "3", "5", "9", "10", "11"),
		voAXNode("2", "heading", false, "Welcome", "2t"),
		voAXNode("3", "generic", false, "", "4"),
		voAXNode("4", "paragraph", false, "", "4t"),
		voAXNode("5", "list", false, "", "6", "7"),
		voAXNode("6", "listitem", false, "", "6m", "6t"),
		voAXNode("7", "listitem", false, "", "8"),
		voAXNode("8", "link", false, "Pears", "8t"),
		voAXNode("9", "list", false, ""),       // empty: an item of its own, nothing to interact with
		voAXNode("10", "image", false, ""),     // no alt text: VoiceOver doesn't navigate to it
		voAXNode("11", "image", false, "Logo"), // alt text: an item
		voAXNode("2t", "StaticText", true, "Welcome"),
		voAXNode("4t", "StaticText", true, "Fresh  fruit"),
		voAXNode("6m", "ListMarker", true, "• "),
		voAXNode("6t", "StaticText", true, "Apples"),
		voAXNode("8t", "StaticText", true, "Pears"),
	})
	ids := func(ns []int) []string {
		var out []string
		for _, n := range ns {
			out = append(out, tr.nodes[n].id)
		}
		return out
	}
	if got := ids(voItems(tr, tr.root)); !reflect.DeepEqual(got, []string{"2", "4t", "5", "9", "11"}) {
		t.Errorf("top items %q", got)
	}
	list := tr.byID["5"]
	if voTreeKind(tr, list) != voGroup || voTreeKind(tr, tr.byID["9"]) != voLeaf {
		t.Error("a list with items is a group, an empty one a leaf")
	}
	// A list item with a link in it: the link is the list's item.
	if got := ids(voItems(tr, list)); !reflect.DeepEqual(got, []string{"6", "8"}) {
		t.Errorf("list items %q", got)
	}
	if got := voTreeText(tr, tr.byID["6"]); got != "Apples" {
		t.Errorf("list item text %q (no marker)", got)
	}
	// The marker is said before the item's text, a bullet by its name; a
	// list item with no marker (its link is the item) has none.
	if got := voListMarker(tr, tr.byID["6"]); got != "bullet" {
		t.Errorf("list marker %q, want \"bullet\"", got)
	}
	if got := voListMarker(tr, tr.byID["7"]); got != "" {
		t.Errorf("list marker %q, want none", got)
	}
	for text, want := range map[string]string{"•": "bullet", "◦": "white bullet", "1.": "1.", "iv.": "iv."} {
		if got := voMarkerWord(text); got != want {
			t.Errorf("voMarkerWord(%q) = %q, want %q", text, got, want)
		}
	}
	// An image with no alt text is read by Chromium's URL tail: from the
	// last '/' on, the slash, query and fragment kept, nothing decoded.
	long := "data:image/png;base64," + strings.Repeat("A", voMaxURLBytes) + "/tail"
	noSlash := "javascript:void(0)"
	for src, want := range map[string]string{
		"https://example.com/img/red%20apple.png?v=2#x": "/red%20apple.png?v=2#x",
		"/img/":                           "/",
		"/logo.svg":                       "/logo.svg",
		"https://example.com/":            "/",
		"https://example.com/a.png?x=b/c": "/c",
		"data:image/png;base64,iVBOR":     "/png;base64,iVBOR",
		"data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='10' height='10'/%3E": "/%3E",
		"blob:https://example.com/5f0c": "/5f0c",
		long:                            long[len("data:image"):voMaxURLBytes], // cut before "/tail"
		noSlash:                         noSlash,                               // no '/': the whole URL
		"":                              "",
	} {
		if got := voImageURLTail(src); got != want {
			t.Errorf("voImageURLTail(%q) = %q, want %q", src, got, want)
		}
	}
	if got := voImageURLTail("/" + strings.Repeat("é", voMaxURLBytes)); len(got) != voMaxURLBytes-1 || !utf8.ValidString(got) {
		t.Errorf("voImageURLTail cuts a long URL at %d bytes, valid UTF-8: %d bytes", voMaxURLBytes, len(got))
	}
	for _, c := range []struct {
		nd   voNode
		want string
	}{
		{voNode{role: "image", url: "/img/a.png"}, "/a.png"},
		{voNode{role: "img", url: "/img/a.png"}, "/a.png"},
		{voNode{role: "image"}, ""},                                        // role="img" on a <div>: no kUrl
		{voNode{role: "image", url: "/img/a.png", children: []int{3}}, ""}, // not Chromium's isImage
		{voNode{role: "link", url: "/img/a.png"}, ""},
	} {
		if got := voImageURLName(c.nd); got != c.want {
			t.Errorf("voImageURLName(%+v) = %q, want %q", c.nd, got, c.want)
		}
	}
	if got := ids(voFlat(tr, tr.root, nil)); !reflect.DeepEqual(got, []string{"2", "4t", "5", "6", "8", "9", "11"}) {
		t.Errorf("reading order %q", got)
	}
	if voTreeKind(tr, tr.byID["10"]) != voSkip {
		t.Error("an image with no name is skipped")
	}
	// A text run of no-break spaces alone (an &nbsp; in a span, a ::before's
	// "\00a0") is a stop of its own, said "space" (NHS.UK Frontend issue
	// #2270); a run of ordinary white space isn't. A heading's name is said
	// as Chromium computes it, its no-break spaces kept.
	nb := voTreeOf([]cdpAXNode{
		voAXNode("1", "RootWebArea", true, "Page", "2", "3", "c"),
		voAXNode("2", "heading", false, "Search\u00a0 all content\u00a0", "2a", "2b", "2c"),
		voAXNode("3", "paragraph", false, "", "3a", "3b", "3c", "3d", "3e"),
		voAXNode("2a", "StaticText", true, "Search"),
		voAXNode("2b", "StaticText", true, "\u00a0"),
		voAXNode("2c", "StaticText", true, " all content"),
		voAXNode("3a", "StaticText", true, "Call"),
		voAXNode("3b", "StaticText", true, "\u00a0"),
		voAXNode("3c", "StaticText", true, " "),
		voAXNode("3d", "StaticText", true, " \u00a0\u00a0 "),
		voAXNode("3e", "StaticText", true, "now"),
		voAXNode("c", "StaticText", true, ""),
	})
	var nbIDs []string
	for _, n := range voFlat(nb, nb.root, nil) {
		nbIDs = append(nbIDs, nb.nodes[n].id)
	}
	if got := nbIDs; !reflect.DeepEqual(got, []string{"2", "3a", "3b", "3d", "3e"}) {
		t.Errorf("no-break space stops %q, want the heading, Call, the two no-break space runs and now", got)
	}
	if voTreeKind(nb, nb.byID["3c"]) != voSkip || voTreeKind(nb, nb.byID["c"]) != voSkip {
		t.Error("a run of plain white space, or an empty text, is no stop")
	}
	for _, id := range []string{"3b", "3d"} {
		if got := voStaticText(nb, nb.byID[id]); got != "space" {
			t.Errorf("no-break space run %s said %q, want \"space\"", id, got)
		}
	}
	// The cursor says the heading by Chromium's name, its no-break spaces kept
	// (the e2e test checks the speech); voTreeText, the text commands' joining
	// of the runs inside it, is collapsed as before.
	if got := nb.nodes[nb.byID["2"]].name; got != "Search\u00a0 all content\u00a0" {
		t.Errorf("heading name %q, want Chromium's name with its no-break spaces kept", got)
	}
	if got := voTreeText(nb, nb.byID["2"]); got != "Search all content" {
		t.Errorf("heading's runs joined %q, want Search all content", got)
	}
	if got := voStaticText(nb, nb.byID["3a"]); got != "Call" {
		t.Errorf("text %q, want Call", got)
	}
	if !voNbspRun("\u00a0") || voNbspRun(" ") || voNbspRun("") || voNbspRun("a\u00a0") || collapseSpace("\u00a0") != "" {
		t.Error("voNbspRun: a run of no-break spaces alone; collapseSpace unchanged")
	}
	// VoiceOver's Navigate Images: With Descriptions (the default, above)
	// skips the image with no name; Never skips both images, Always neither.
	// A focusable image is an item whatever the setting.
	for _, c := range []struct {
		images preset.VoiceOverNavigateImages
		want   []string
	}{
		{preset.VoiceOverImagesWithDescriptions, []string{"2", "4t", "5", "9", "11", "12"}},
		{preset.VoiceOverImagesNever, []string{"2", "4t", "5", "9", "12"}},
		{preset.VoiceOverImagesAlways, []string{"2", "4t", "5", "9", "10", "11", "12"}},
	} {
		img := voTreeOf([]cdpAXNode{
			voAXNode("1", "RootWebArea", true, "Shop", "2", "3", "5", "9", "10", "11", "12"),
			voAXNode("2", "heading", false, "Welcome", "2t"),
			voAXNode("3", "generic", false, "", "4"),
			voAXNode("4", "paragraph", false, "", "4t"),
			voAXNode("5", "list", false, "", "6"),
			voAXNode("6", "listitem", false, "", "6i", "6t"),
			voAXNode("9", "list", false, ""),
			voAXNode("10", "image", false, ""),
			voAXNode("11", "image", false, "Logo"),
			voAXNode("12", "image", false, "Profile"),
			voAXNode("2t", "StaticText", true, "Welcome"),
			voAXNode("4t", "StaticText", true, "Fresh fruit"),
			voAXNode("6i", "image", false, "Apple"),
			voAXNode("6t", "StaticText", true, "Apples"),
		})
		img.nodes[img.byID["12"]].focusable = true
		img.images = c.images
		if got := voTreeIDs(img, voItems(img, img.root)); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Navigate Images %q: top items %q, want %q", c.images, got, c.want)
		}
		// A list item with a named image in it: the image is the list's
		// item beside the text, unless images are never navigated to.
		inner := voHasInner(img, img.byID["6"])
		if want := c.images != preset.VoiceOverImagesNever; inner != want {
			t.Errorf("Navigate Images %q: image inside a list item is an item %v, want %v", c.images, inner, want)
		}
	}
	// A deletion, insertion, highlight, comment or suggestion in running
	// text is an item of its own, its word before its text; one with a link
	// in it isn't (the link is the item). A blockquote is no item.
	runs := voTreeOf([]cdpAXNode{
		voAXNode("1", "RootWebArea", true, "Shop", "2", "20"),
		voAXNode("2", "paragraph", false, "", "2t", "3", "4", "5", "6", "7", "8"),
		voAXNode("2t", "StaticText", true, "Price"),
		voAXNode("3", "deletion", false, "", "3t"),
		voAXNode("3t", "StaticText", true, "$10"),
		voAXNode("4", "insertion", false, "", "4t"),
		voAXNode("4t", "StaticText", true, "$8"),
		voAXNode("5", "mark", false, "", "5t"),
		voAXNode("5t", "StaticText", true, "today"),
		voAXNode("6", "suggestion", false, "", "6t"),
		voAXNode("6t", "StaticText", true, "maybe"),
		voAXNode("7", "comment", false, "", "7t"),
		voAXNode("7t", "StaticText", true, "nice"),
		voAXNode("8", "insertion", false, "", "9"),
		voAXNode("9", "link", false, "More", "9t"),
		voAXNode("9t", "StaticText", true, "More"),
		voAXNode("20", "blockquote", false, "", "21"),
		voAXNode("21", "paragraph", false, "", "21t"),
		voAXNode("21t", "StaticText", true, "Quoted"),
	})
	if got := voTreeIDs(runs, voItems(runs, runs.root)); !reflect.DeepEqual(got, []string{"2t", "3", "4", "5", "6", "7", "9", "21t"}) {
		t.Errorf("runs: top items %q", got)
	}
	if voTreeKind(runs, runs.byID["20"]) != voTransparent {
		t.Error("a blockquote is read as normal text (TetraLogical), not as a group")
	}
	// TetraLogical's VoiceOver with Chrome: a named <output> (role status)
	// and a titled <abbr> are one item each, an unnamed one's text read in
	// its place; a named <video> is a group of its controls, an unnamed
	// one's controls are read one by one; a list box's <optgroup> labelled
	// by aria-label is said "dimmed", one labelled otherwise isn't.
	heard := voTreeOf([]cdpAXNode{
		voAXNode("1", "RootWebArea", true, "Shop", "2", "3", "4", "5", "6", "7", "8"),
		voAXNode("2", "status", false, "Total", "2t"),
		voAXNode("2t", "StaticText", true, "42"),
		voAXNode("3", "status", false, "", "3t"),
		voAXNode("3t", "StaticText", true, "7"),
		voAXNode("4", "Abbr", true, "World Health Organization", "4t"),
		voAXNode("4t", "StaticText", true, "WHO"),
		voAXNode("5", "Abbr", true, "", "5t"),
		voAXNode("5t", "StaticText", true, "UN"),
		voAXNode("6", "Video", true, "Intro", "6g"),
		voAXNode("6g", "generic", false, "", "6b"),
		voAXNode("6b", "button", false, "play"),
		voAXNode("7", "Video", true, "", "7b"),
		voAXNode("7b", "button", false, "play"),
		voAXNode("8", "listbox", false, "Food", "8a", "8b"),
		voAXNode("8a", "group", false, "Fruit", "8ao"),
		voAXNode("8ao", "option", false, "Apple"),
		voAXNode("8b", "group", false, "Veg", "8bo"),
		voAXNode("8bo", "option", false, "Leek"),
	})
	heard.nodes[heard.byID["7"]].focusable = true
	heard.nodes[heard.byID["8a"]].nameFrom = "aria-label"
	heard.nodes[heard.byID["8b"]].nameFrom = "attribute"
	if got, want := voTreeIDs(heard, voItems(heard, heard.root)), []string{"2", "3t", "4", "5t", "6", "7b", "8"}; !reflect.DeepEqual(got, want) {
		t.Errorf("heard: top items %q, want %q", got, want)
	}
	if voTreeKind(heard, heard.byID["6"]) != voGroup || voTreeKind(heard, heard.byID["2"]) != voLeaf || voTreeKind(heard, heard.byID["4"]) != voLeaf {
		t.Error("a named video is a group, a named output and a titled abbr one item each")
	}
	if !voLabelledOptGroup(heard, heard.byID["8a"]) || voLabelledOptGroup(heard, heard.byID["8b"]) {
		t.Error("only the optgroup labelled by aria-label is said \"dimmed\"")
	}
	// An <audio>, named or not, is a group of its controls; an <embed> and
	// an <object> one item each (a "frame"); a named <canvas> one item (an
	// "image"), an unnamed one's fallback content read in its place.
	media := voTreeOf([]cdpAXNode{
		voAXNode("1", "RootWebArea", true, "Media", "2", "3", "4", "5", "6", "7", "8"),
		voAXNode("2", "Audio", true, "Podcast", "2g"),
		voAXNode("2g", "generic", false, "", "2b"),
		voAXNode("2b", "button", false, "play"),
		voAXNode("3", "Audio", true, "", "3b"),
		voAXNode("3b", "button", false, "play"),
		voAXNode("4", "EmbeddedObject", true, ""),
		voAXNode("5", "PluginObject", true, "Movie"),
		voAXNode("6", "Canvas", true, "Chart"),
		voAXNode("7", "Canvas", true, "", "7p"),
		voAXNode("7p", "paragraph", false, "", "7t"),
		voAXNode("7t", "StaticText", true, "Fallback"),
		voAXNode("8", "Canvas", true, "Named", "8a"),
		voAXNode("8a", "link", false, "Fallback link"),
	})
	if got, want := voTreeIDs(media, voItems(media, media.root)), []string{"2", "3", "4", "5", "6", "7t", "8a"}; !reflect.DeepEqual(got, want) {
		t.Errorf("media: top items %q, want %q", got, want)
	}
	for id, want := range map[string]voKindOf{"2": voGroup, "3": voGroup, "4": voLeaf, "5": voLeaf, "6": voLeaf, "7": voTransparent, "8": voTransparent} {
		if got := voTreeKind(media, media.byID[id]); got != want {
			t.Errorf("media: kind of %s = %v, want %v", id, got, want)
		}
	}
	if got, want := voTreeIDs(media, voItems(media, media.byID["2"])), []string{"2b"}; !reflect.DeepEqual(got, want) {
		t.Errorf("media: the named audio's items %q, want %q", got, want)
	}
	for id, want := range map[string]string{"3": "deletion", "4": "insertion", "5": "highlighted", "6": "suggestion", "7": "comment", "8": "insertion", "2": "", "20": ""} {
		if got := voRunWord(runs, runs.byID[id]); got != want {
			t.Errorf("voRunWord(%s) = %q, want %q", id, got, want)
		}
	}
	if got := voItemLine(runs, runs.byID["3"]); got != "deletion $10" {
		t.Errorf("deletion line %q", got)
	}
	if got := voTreeText(runs, runs.byID["2"]); got != "Price deletion $10 insertion $8 highlighted today suggestion maybe comment nice insertion More" {
		t.Errorf("paragraph text %q", got)
	}
	if got, at := voParagraph(runs, runs.byID["4"]); got != "Price deletion $10 insertion $8 highlighted today suggestion maybe comment nice insertion link More" || at != len("Price deletion $10 ") {
		t.Errorf("paragraph %q at %d", got, at)
	}
	if got := voItemText(runs, runs.byID["3"]); got != "$10" {
		t.Errorf("deletion text %q (VO-W's, VO-C's: no word)", got)
	}
	// A suggestion wrapping an insertion: VO-W and VO-C read the text, not
	// the insertion's word; VO-L still says it.
	nest := voTreeOf([]cdpAXNode{
		voAXNode("1", "RootWebArea", true, "Shop", "2"),
		voAXNode("2", "paragraph", false, "", "2t", "6"),
		voAXNode("2t", "StaticText", true, "Sale"),
		voAXNode("6", "suggestion", false, "", "7"),
		voAXNode("7", "insertion", false, "", "7t"),
		voAXNode("7t", "StaticText", true, "soon"),
	})
	if got := voItemText(nest, nest.byID["6"]); got != "soon" {
		t.Errorf("suggestion text %q, want \"soon\"", got)
	}
	if got := voItemLine(nest, nest.byID["6"]); got != "suggestion insertion soon" {
		t.Errorf("suggestion line %q", got)
	}
	// A deletion inside an emphasis, and a deletion inside a highlight, are
	// items with their word as well.
	inl := voTreeOf([]cdpAXNode{
		voAXNode("1", "RootWebArea", true, "Price", "2"),
		voAXNode("2", "paragraph", false, "", "2t", "3", "5"),
		voAXNode("2t", "StaticText", true, "Price "),
		voAXNode("3", "emphasis", false, "", "4"),
		voAXNode("4", "deletion", false, "", "4t"),
		voAXNode("4t", "StaticText", true, "$10"),
		voAXNode("5", "mark", false, "", "6"),
		voAXNode("6", "deletion", false, "", "6t"),
		voAXNode("6t", "StaticText", true, "$9"),
	})
	if got := voItemLine(inl, inl.byID["4"]); got != "deletion $10" {
		t.Errorf("deletion in emphasis line %q", got)
	}
	if got := voItemLine(inl, inl.byID["6"]); got != "deletion $9" {
		t.Errorf("deletion in highlight line %q", got)
	}
	if got := voListItemCount(tr, list); got != 2 {
		t.Errorf("list item count %d, want 2", got)
	}
	// A <dl> counts its terms and definitions, those in a <div> too, not
	// a nested list's items.
	dl := voTreeOf([]cdpAXNode{
		voAXNode("1", "DescriptionList", true, "", "2", "3", "4"),
		voAXNode("2", "term", false, "Apple"),
		voAXNode("3", "definition", false, "Red"),
		voAXNode("4", "generic", false, "", "5", "6"),
		voAXNode("5", "term", false, "Pear"),
		voAXNode("6", "definition", false, "", "7"),
		voAXNode("7", "DescriptionList", true, "", "8", "9"),
		voAXNode("8", "term", false, "Kind"),
		voAXNode("9", "definition", false, "Green"),
	})
	if got := voListItemCount(dl, 0); got != 4 {
		t.Errorf("description list item count %d, want 4", got)
	}
	if got := voItemCount(2); got != "2 items" {
		t.Errorf("count %q", got)
	}
	if got := voItemCount(1); got != "1 item" {
		t.Errorf("count %q", got)
	}
	item, stack := voLocate(tr, tr.byID["8t"])
	if tr.nodes[item].id != "8" || !reflect.DeepEqual(ids(stack), []string{"5"}) {
		t.Errorf("locate: item %q in %q", tr.nodes[item].id, ids(stack))
	}
	if p, at := voParagraph(tr, tr.byID["4t"]); p != "Fresh fruit" || at != 0 {
		t.Errorf("paragraph %q at %d", p, at)
	}
	// VO-P and VO-L say "link" before a link's text.
	if p, at := voParagraph(tr, tr.byID["8"]); p != "link Pears" || at != 0 {
		t.Errorf("link's paragraph %q at %d", p, at)
	}
	if got := voLine(nil, tr, tr.byID["8"]); got != "link Pears" {
		t.Errorf("link's line %q", got)
	}

	// Navigate webpages by Grouping items: a paragraph, a run of text in a
	// <div>, a list item with a link are one item each, read whole as VO-P
	// reads them; those with links are groups VO-Right steps over and
	// VO-Shift-Down enters. A text-only paragraph is one item too. In DOM
	// order (the default) the same page is item by item.
	grouped := func(grouping bool) *voTree {
		g := voTreeOf([]cdpAXNode{
			voAXNode("1", "RootWebArea", true, "News", "2", "3", "4", "5", "6", "8"),
			voAXNode("2", "heading", false, "Today", "2t"),
			voAXNode("8", "list", false, "", "9"),
			voAXNode("9", "listitem", false, "", "9l", "10"),
			voAXNode("9l", "link", false, "Products", "9lt"),
			voAXNode("9lt", "StaticText", true, "Products"),
			voAXNode("10", "list", false, "", "11"),
			voAXNode("11", "listitem", false, "", "11l"),
			voAXNode("11l", "link", false, "Alpha", "11lt"),
			voAXNode("11lt", "StaticText", true, "Alpha"),
			voAXNode("3", "paragraph", false, "", "3a", "3l", "3b"),
			voAXNode("4", "paragraph", false, "", "4a", "4b"),
			voAXNode("5", "generic", false, "", "5a", "5l"),
			voAXNode("6", "list", false, "", "7"),
			voAXNode("7", "listitem", false, "", "7m", "7l"),
			voAXNode("2t", "StaticText", true, "Today"),
			voAXNode("3a", "StaticText", true, "Read the"),
			voAXNode("3l", "link", false, "report", "3lt"),
			voAXNode("3lt", "StaticText", true, "report"),
			voAXNode("3b", "StaticText", true, "now."),
			voAXNode("4a", "StaticText", true, "Plain"),
			voAXNode("4b", "StaticText", true, "text."),
			voAXNode("5a", "StaticText", true, "See"),
			voAXNode("5l", "link", false, "more", "5lt"),
			voAXNode("5lt", "StaticText", true, "more"),
			voAXNode("7m", "ListMarker", true, "• "),
			voAXNode("7l", "link", false, "Home", "7lt"),
			voAXNode("7lt", "StaticText", true, "Home"),
		})
		g.grouping = grouping
		return g
	}
	dom := grouped(false)
	if got := voTreeIDs(dom, voFlatGrouped(dom, dom.root, nil, func(int) bool { return false })); !reflect.DeepEqual(got,
		[]string{"2", "3a", "3l", "3b", "4a", "4b", "5a", "5l", "6", "7l", "8", "9l", "10", "11l"}) {
		t.Errorf("DOM order walk %q", got)
	}
	g := grouped(true)
	walk := voFlatGrouped(g, g.root, nil, func(int) bool { return false })
	if got := voTreeIDs(g, walk); !reflect.DeepEqual(got, []string{"2", "3", "4", "5", "6", "7", "8", "9l", "10", "11"}) {
		t.Errorf("grouping items walk %q", got)
	}
	for id, want := range map[string]voKindOf{"3": voGroup, "4": voLeaf, "5": voGroup, "7": voGroup, "2": voLeaf} {
		if got := voTreeKind(g, g.byID[id]); got != want {
			t.Errorf("grouping items: %s is kind %d, want %d", id, got, want)
		}
	}
	for id, want := range map[string][]string{
		"3": {"Read the link report now."},
		"4": {"Plain text."},
		"5": {"See link more"},
		"7": {"bullet link Home"},
	} {
		if got := voGroupingSpeech(g, g.byID[id]); !reflect.DeepEqual(got, want) {
			t.Errorf("grouping items: %s said %q, want %q", id, got, want)
		}
	}
	if voGroupingSpeech(g, g.byID["2"]) != nil || voGroupingSpeech(dom, dom.byID["3"]) != nil {
		t.Error("a heading, and a paragraph in DOM order, aren't read as a group of information")
	}
	// A list item with a nested list isn't a group: its own link and the
	// inner list are walked as in DOM order; the inner item is a group.
	if voGroupingNode(g, g.byID["9"]) || !voGroupingNode(g, g.byID["11"]) {
		t.Error("a list item with a nested list is no group; the inner item is")
	}
	// VO-Shift-Down into a paragraph reaches its link on its own.
	if got := voTreeIDs(g, voItems(g, g.byID["3"])); !reflect.DeepEqual(got, []string{"3a", "3l", "3b"}) {
		t.Errorf("paragraph's items %q", got)
	}
	if item, stack := voLocate(g, g.byID["3lt"]); g.nodes[item].id != "3l" || !reflect.DeepEqual(voTreeIDs(g, stack), []string{"3"}) {
		t.Errorf("grouping items: locate %q in %q", g.nodes[item].id, voTreeIDs(g, stack))
	}
	// VO-P in a run reads the run; VO-A reads each group once.
	if p, _ := voParagraph(g, g.byID["5l"]); p != "See link more" {
		t.Errorf("run's paragraph %q", p)
	}
	if got := voTreeIDs(g, voReadOnce(g, voFlat(g, g.root, nil))); !reflect.DeepEqual(got, []string{"2", "3", "4", "5", "6", "7", "8", "9l", "10", "11"}) {
		t.Errorf("read once %q", got)
	}
}

func TestVoWordsAndCharacters(t *testing.T) {
	if got := voFirstWord("“Fresh” fruit."); got != "Fresh" {
		t.Errorf("first word %q", got)
	}
	if got := voUnmarked(voSpell(voTextSettings{}, "", "Ab1", true)); !reflect.DeepEqual(got, []string{"(higher pitch)", "alpha", "bravo", "one"}) {
		t.Errorf("phonetic %q", got)
	}
	if got := voUnmarked(voSpell(voTextSettings{}, "", "a@b+1!", false)); !reflect.DeepEqual(got, []string{"a", "at", "b", "plus", "1", "exclamation point"}) {
		t.Errorf("symbols spelled %q", got)
	}
	if got := voUnmarked(voSpell(voTextSettings{}, preset.LanguageEnGB, "a.", false)); !reflect.DeepEqual(got, []string{"a", "full stop"}) {
		t.Errorf("British spelled %q", got)
	}
	if got := voUnmarked(voSpell(voTextSettings{}, "", "a b.", false)); !reflect.DeepEqual(got, []string{"a", "space", "b", "period"}) {
		t.Errorf("spelled %q", got)
	}
	if got := voUnmarked(voSpell(voTextSettings{capitals: preset.VoiceOverCapitalsSpeakCap}, "", "Ab", false)); !reflect.DeepEqual(got, []string{"cap A", "b"}) {
		t.Errorf("spelled with Speak Cap %q", got)
	}
	// "Append phonetic pronunciation to single characters": VO+W-W spells
	// "a alpha n november t tango"; VO+W-W-W stays phonetic alone; a mark
	// has no phonetic word.
	phonetic := voTextSettings{phonetic: true}
	if got := voUnmarked(voSpell(phonetic, "", "ant", false)); !reflect.DeepEqual(got, []string{"a alpha", "n november", "t tango"}) {
		t.Errorf("spelled with phonetic characters %q", got)
	}
	if got := voUnmarked(voSpell(phonetic, "", "a1!", true)); !reflect.DeepEqual(got, []string{"alpha", "one", "exclamation point"}) {
		t.Errorf("phonetic spelling with phonetic characters %q", got)
	}
	if got := voUnmarked(voSpell(phonetic, "", "a.", false)); !reflect.DeepEqual(got, []string{"a alpha", "period"}) {
		t.Errorf("punctuation with phonetic characters %q", got)
	}

	// VO-C is a table cell's column header only in a table: a cell's
	// table is found, and outside one VO-C (and VO-C-C) says the character.
	tr := voTreeOf([]cdpAXNode{
		voAXNode("1", "RootWebArea", true, "", "2", "5"),
		voAXNode("2", "table", false, "People", "3"),
		voAXNode("3", "row", false, "", "4"),
		voAXNode("4", "cell", false, "Ann", "4t"),
		voAXNode("4t", "StaticText", true, "Ann"),
		voAXNode("5", "paragraph", false, "", "5t"),
		voAXNode("5t", "StaticText", true, "Fresh fruit"),
	})
	if got := voTableOf(tr, tr.byID["4"]); got != tr.byID["2"] {
		t.Errorf("the cell's table: node %d, want %d", got, tr.byID["2"])
	}
	text := tr.byID["5t"]
	if voTableOf(tr, text) != -1 || voTableOf(tr, tr.byID["3"]) != -1 {
		t.Error("text, or a row, is no table cell")
	}
	if got := voUnmarked(voTextCommand(nil, tr, text, "c", 0)); !reflect.DeepEqual(got, []string{"(higher pitch)", "F"}) {
		t.Errorf("VO-C outside a table %q", got)
	}
	if got := voUnmarked(voTextCommand(nil, tr, text, "c", 1)); !reflect.DeepEqual(got, []string{"(higher pitch)", "foxtrot"}) {
		t.Errorf("VO-C-C outside a table %q", got)
	}
	// VO-C on a symbol names it, from VoiceOver's symbol table.
	at := voTreeOf([]cdpAXNode{
		voAXNode("1", "RootWebArea", true, "", "2"),
		voAXNode("2", "paragraph", false, "", "2t"),
		voAXNode("2t", "StaticText", true, "@home"),
	})
	if got := voUnmarked(voTextCommand(nil, at, at.byID["2t"], "c", 0)); !reflect.DeepEqual(got, []string{"at"}) {
		t.Errorf("VO-C on @ %q", got)
	}

	// "When encountering a misspelled word" (votext.go): Speak Attributes
	// says "misspelled" before a misspelled word VO-P, VO-S, VO-W and the
	// cursor read; Play Tone its tone, an item of its own.
	sp := func() *voTree {
		p := voAXNode("2", "paragraph", false, "", "2t")
		s := voAXNode("2t", "StaticText", true, "I saw teh cat. It ran.")
		p.BackendNodeID, s.BackendNodeID = 20, 21
		tr := voTreeOf([]cdpAXNode{voAXNode("1", "RootWebArea", true, "", "2"), p, s})
		tr.misspelled = map[int][]markRun{tr.byID["2t"]: {{start: 6, end: 9, marks: textMarks{spelling: true}}}}
		return tr
	}
	mt := sp()
	mt.misspelledMark = voWords["misspelled"]
	for cmd, want := range map[string][]string{
		"p": {"I saw misspelled teh cat. It ran."},
		"s": {"I saw misspelled teh cat."},
		"w": {"I"},
	} {
		if got := voUnmarked(voTextCommand(nil, mt, mt.byID["2t"], cmd, 0)); !reflect.DeepEqual(got, want) {
			t.Errorf("Speak Attributes, VO-%s: %q, want %q", cmd, got, want)
		}
	}
	if got := voSpeakAfter(nil, mt, mt.byID["2t"], nil); !reflect.DeepEqual(got, []string{"I saw misspelled teh cat. It ran."}) {
		t.Errorf("Speak Attributes, the cursor's text %q", got)
	}
	mt.nodes[mt.byID["2t"]].name = "teh cat"
	mt.misspelled[mt.byID["2t"]] = []markRun{{start: 0, end: 3, marks: textMarks{spelling: true}}}
	if got := voUnmarked(voTextCommand(nil, mt, mt.byID["2t"], "w", 0)); !reflect.DeepEqual(got, []string{"misspelled", "teh"}) {
		t.Errorf("Speak Attributes, VO-W on a misspelled word: %q", got)
	}
	if got := voUnmarked(voTextCommand(nil, mt, mt.byID["2t"], "w", 1)); !reflect.DeepEqual(got, []string{"t", "e", "h"}) {
		t.Errorf("VO-W-W spells it without the mark: %q", got)
	}
	mt = sp()
	mt.misspelledMark = voMisspelledTone
	if got := voUnmarked(voTextCommand(nil, mt, mt.byID["2t"], "p", 0)); !reflect.DeepEqual(got, []string{"I saw", voMisspelledTone, "teh cat. It ran."}) {
		t.Errorf("Play Tone, VO-P: %q", got)
	}
	// Change Pitch: "(lower pitch)" just before the misspelled word, an
	// item of its own.
	mt = sp()
	mt.misspelledMark = voMisspelledPitchMark
	for cmd, want := range map[string][]string{
		"p": {"I saw", "(lower pitch)", "teh cat. It ran."},
		"s": {"I saw", "(lower pitch)", "teh cat."},
	} {
		if got := voUnmarked(voTextCommand(nil, mt, mt.byID["2t"], cmd, 0)); !reflect.DeepEqual(got, want) {
			t.Errorf("Change Pitch, VO-%s: %q, want %q", cmd, got, want)
		}
	}
	mt.nodes[mt.byID["2t"]].name = "teh cat"
	mt.misspelled[mt.byID["2t"]] = []markRun{{start: 0, end: 3, marks: textMarks{spelling: true}}}
	if got := voUnmarked(voTextCommand(nil, mt, mt.byID["2t"], "w", 0)); !reflect.DeepEqual(got, []string{"(lower pitch)", "teh"}) {
		t.Errorf("Change Pitch, VO-W on a misspelled word: %q", got)
	}
	mt = sp() // Do Nothing: no mark
	if got := voUnmarked(voTextCommand(nil, mt, mt.byID["2t"], "p", 0)); !reflect.DeepEqual(got, []string{"I saw teh cat. It ran."}) {
		t.Errorf("Do Nothing, VO-P: %q", got)
	}
	for set, want := range map[preset.VoiceOverMisspelled]string{
		"": "", preset.VoiceOverMisspelledDoNothing: "", preset.VoiceOverMisspelledChangePitch: voMisspelledPitchMark,
		preset.VoiceOverMisspelledSpeak: "misspelled", preset.VoiceOverMisspelledPlayTone: voMisspelledTone,
	} {
		if got := voMisspelledMark(voTextSettings{misspelled: set}); got != want {
			t.Errorf("voMisspelledMark(%q) = %q, want %q", set, got, want)
		}
	}
	// The caret passing a misspelled word in a rich text editor.
	v := voSpeech{text: voTextSettings{misspelled: preset.VoiceOverMisspelledSpeak}}
	runs := []markRun{{start: 3, end: 6, marks: textMarks{spelling: true}}}
	if got := voMarkedText(v, []rune("my teh cat"), 0, 7, runs); !reflect.DeepEqual(got, []string{"my misspelled teh"}) {
		t.Errorf("passing a misspelled word: %q", got)
	}
	if got := voMarkedText(v, []rune("my teh cat"), 3, 4, runs); !reflect.DeepEqual(got, []string{"misspelled", "t"}) {
		t.Errorf("passing a misspelled word's letter: %q", got)
	}
	if got := voMarkedText(v, []rune("my teh cat"), 7, 10, runs); !reflect.DeepEqual(got, []string{"cat"}) {
		t.Errorf("passing a word spelled right: %q", got)
	}

	// A rich text editor's line: its segments' markers, over the line's text.
	sb := &vbuf{
		nodes: []vbufNode{
			{marks: []markRun{{start: 3, end: 6, marks: textMarks{spelling: true}}}},
			{marks: []markRun{{start: 0, end: 2, marks: textMarks{grammar: true}}, {start: 4, end: 7, marks: textMarks{spelling: true}}}},
		},
		lines: []vbufLine{{segs: []vbufSeg{{node: 0, text: "my teh"}, {node: 1, text: "cta", at: 4}}}},
	}
	if got, want := voLineSpelling(sb, 0), []markRun{{start: 3, end: 6, marks: textMarks{spelling: true}}, {start: 7, end: 10, marks: textMarks{spelling: true}}}; !reflect.DeepEqual(got, want) {
		t.Errorf("a line's spelling runs %+v, want %+v", got, want)
	}

	// A heading as the cursor's item, and an image-only link: the walk
	// still says "link" before each link's text or image alt text.
	tr = voTreeOf([]cdpAXNode{
		voAXNode("1", "RootWebArea", true, "", "2", "5"),
		voAXNode("2", "heading", false, "See docs and FAQ", "2a", "3", "2b", "4", "4x"),
		voAXNode("2a", "StaticText", true, "See"),
		voAXNode("3", "link", false, "docs", "3t"),
		voAXNode("3t", "StaticText", true, "docs"),
		voAXNode("2b", "StaticText", true, "and"),
		voAXNode("4", "link", false, "FAQ", "4t"),
		voAXNode("4t", "StaticText", true, "FAQ"),
		voAXNode("4x", "StaticText", true, "."),
		voAXNode("5", "paragraph", false, "", "5a", "6", "5b"),
		voAXNode("5a", "StaticText", true, "Go"),
		voAXNode("6", "link", false, "Home icon", "6i"),
		voAXNode("6i", "image", false, "Home icon"),
		voAXNode("5b", "StaticText", true, "now."),
	})
	if p, at := voParagraph(tr, tr.byID["2"]); p != "See link docs and link FAQ ." || at != 0 {
		t.Errorf("heading paragraph %q at %d", p, at)
	}
	if p, _ := voParagraph(tr, tr.byID["5b"]); p != "Go link Home icon now." {
		t.Errorf("image link paragraph %q", p)
	}

	// A link in a paragraph: VO-L, VO-P and VO-S say "link" before its
	// text (Verbosity > Text, links: Speak), VO-W and VO-C don't.
	tr = voTreeOf([]cdpAXNode{
		voAXNode("1", "RootWebArea", true, "", "2", "6"),
		voAXNode("2", "paragraph", false, "", "2a", "3", "2b"),
		voAXNode("2a", "StaticText", true, "Read the"),
		voAXNode("3", "link", false, "terms", "3t"),
		voAXNode("3t", "StaticText", true, "terms"),
		voAXNode("2b", "StaticText", true, "before you sign. Then send it."),
		voAXNode("6", "link", false, "Home", "6t"),
		voAXNode("6t", "StaticText", true, "Home"),
	})
	link := tr.byID["3"]
	if p, at := voParagraph(tr, link); p != "Read the link terms before you sign. Then send it." || at != 9 {
		t.Errorf("paragraph %q at %d", p, at)
	}
	for _, c := range []struct {
		n    int
		cmd  string
		want []string
	}{
		{link, "l", []string{"link terms"}},
		{link, "p", []string{"Read the link terms before you sign. Then send it."}},
		{link, "s", []string{"Read the link terms before you sign."}},
		{tr.byID["2b"], "s", []string{"Read the link terms before you sign."}},
		{link, "w", []string{"terms"}},
		{link, "c", []string{"t"}},
		{tr.byID["6"], "l", []string{"link Home"}}, // outside a paragraph
		{tr.byID["6"], "p", []string{"link Home"}},
		{tr.byID["6"], "s", []string{"link Home"}},
		{tr.byID["6"], "w", []string{"Home"}},
	} {
		if got := voUnmarked(voTextCommand(nil, tr, c.n, c.cmd, 0)); !reflect.DeepEqual(got, c.want) {
			t.Errorf("VO-%s on %q: %q, want %q", c.cmd, tr.nodes[c.n].id, got, c.want)
		}
	}

	// VoiceOver's Verbosity > Text settings: links Do Nothing drops "link",
	// punctuation All names the marks, None leaves them out, Speak Cap says
	// "cap" before VO-C's capital.
	a := &announcer{voText: voTextSettings{links: preset.VoiceOverLinksDoNothing}}
	tr.noLinkWord = voLinksSilent(a.voText)
	for _, c := range []struct {
		set  voTextSettings
		n    int
		cmd  string
		want []string
	}{
		{voTextSettings{links: preset.VoiceOverLinksDoNothing}, link, "p", []string{"Read the terms before you sign. Then send it."}},
		{voTextSettings{links: preset.VoiceOverLinksDoNothing}, link, "s", []string{"Read the terms before you sign."}},
		{voTextSettings{links: preset.VoiceOverLinksDoNothing}, tr.byID["6"], "l", []string{"Home"}},
		{voTextSettings{links: preset.VoiceOverLinksDoNothing, punctuation: preset.VoiceOverPunctuationAll}, link, "s", []string{"Read the terms before you sign."}},
		{voTextSettings{links: preset.VoiceOverLinksDoNothing, punctuation: preset.VoiceOverPunctuationNone}, link, "p", []string{"Read the terms before you sign. Then send it."}},
		{voTextSettings{links: preset.VoiceOverLinksDoNothing, capitals: preset.VoiceOverCapitalsSpeakCap}, tr.byID["6"], "c", []string{"cap H"}},
		{voTextSettings{links: preset.VoiceOverLinksDoNothing, capitals: preset.VoiceOverCapitalsSpeakCap}, link, "c", []string{"t"}},
	} {
		a.voText = c.set
		if got := voUnmarked(voTextCommand(a, tr, c.n, c.cmd, 0)); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%+v: VO-%s on %q: %q, want %q", c.set, c.cmd, tr.nodes[c.n].id, got, c.want)
		}
	}

	// Links Play Tone: a sound item stands in for "link".
	tone := voTextSettings{links: preset.VoiceOverLinksPlayTone}
	tr.noLinkWord, tr.linkTone = voLinksSilent(tone), voLinkTonePlayed(tone)
	if got := voUnmarked(voTextCommand(nil, tr, tr.byID["6"], "l", 0)); !reflect.DeepEqual(got, []string{voLinkTone, "Home"}) {
		t.Errorf("link tone: VO-L on a link: %q", got)
	}
	if got := voUnmarked(voTextCommand(nil, tr, link, "s", 0)); !reflect.DeepEqual(got, []string{"Read the", voLinkTone, "terms before you sign."}) {
		t.Errorf("link tone: VO-S in a link: %q", got)
	}

	// Links Change Pitch: the pitch marker "(different pitch)" stands for
	// "link", an item of its own just before the link's text.
	pitch := voTextSettings{links: preset.VoiceOverLinksChangePitch}
	tr.noLinkWord, tr.linkTone, tr.linkPitch = voLinksSilent(pitch), voLinkTonePlayed(pitch), voLinkPitched(pitch)
	for _, c := range []struct {
		n    int
		cmd  string
		want []string
	}{
		{tr.byID["6"], "l", []string{"(different pitch)", "Home"}},
		{link, "l", []string{"(different pitch)", "terms"}},
		{link, "p", []string{"Read the", "(different pitch)", "terms before you sign. Then send it."}},
		{link, "s", []string{"Read the", "(different pitch)", "terms before you sign."}},
		{link, "w", []string{"terms"}},
	} {
		if got := voUnmarked(voTextCommand(nil, tr, c.n, c.cmd, 0)); !reflect.DeepEqual(got, c.want) {
			t.Errorf("link pitch: VO-%s on %q: %q, want %q", c.cmd, tr.nodes[c.n].id, got, c.want)
		}
	}
	if voLinksSilent(pitch) || !voLinksSilent(voTextSettings{links: preset.VoiceOverLinksDoNothing}) {
		t.Error("voLinksSilent: Change Pitch says a marker, Do Nothing nothing")
	}
}

// The cell the VoiceOver cursor spoke last stands in for VoiceOver's
// previous element inside the new cell's containers down to their shared
// table, so focus speech enters none of them again; in another table, or for
// a focused element that isn't a cell, it is left as it is.
func TestVoCellContext(t *testing.T) {
	ctx := []preset.ContextItem{{Role: "main"}, {Role: "grid", Name: "G"}, {Role: "row"}}
	prev := &preset.FocusedElement{Context: []preset.ContextItem{{Role: "navigation"}}, TableCell: &preset.BrowseTableCell{Table: 7, Column: 1}}
	got := voCellContext(prev, &preset.FocusedElement{Context: ctx, TableCell: &preset.BrowseTableCell{Table: 7, Row: 2, Column: 1}})
	if want := ctx[:2]; !reflect.DeepEqual(got.Context, want) || got.TableCell != prev.TableCell {
		t.Errorf("same table: context %v, cell %v; want %v, %v", got.Context, got.TableCell, want, prev.TableCell)
	}
	if prev.Context[0].Role != "navigation" {
		t.Errorf("prev changed: %v", prev.Context)
	}
	for _, fe := range []*preset.FocusedElement{
		{Context: ctx, TableCell: &preset.BrowseTableCell{Table: 8, Row: 2, Column: 1}},
		{Context: ctx},
	} {
		if got := voCellContext(prev, fe); got != prev {
			t.Errorf("%+v: got %+v, want prev", fe.TableCell, got)
		}
	}
}

// The VoiceOver cursor's moves in a table's grid: along the row, passing a
// blank column, and up and down the column, past empty slots and spanning
// cells; the first and last cells; the rest of a row or column.
func TestVoTableGrid(t *testing.T) {
	// A 3×4 grid: column 3 is blank throughout, row 3's first cell spans
	// two columns, and slot (2, 4) has no cell.
	cell := func(node, row, col, colSpan int, blank bool) voGridCell {
		return voGridCell{node: node, blank: blank, place: preset.BrowseTableCell{GridRow: row, GridColumn: col, RowSpan: 1, ColumnSpan: colSpan}}
	}
	g := newVoGrid([]voGridCell{
		cell(34, 3, 4, 1, false), cell(31, 3, 1, 2, false), cell(33, 3, 3, 1, true),
		cell(11, 1, 1, 1, false), cell(12, 1, 2, 1, false), cell(13, 1, 3, 1, true), cell(14, 1, 4, 1, false),
		cell(21, 2, 1, 1, false), cell(22, 2, 2, 1, false), cell(23, 2, 3, 1, true),
	})
	node := func(i int) int {
		if i < 0 {
			return -1
		}
		return g.cells[i].node
	}
	at := func(n int) int { return g.indexOf(n) }
	for _, c := range []struct {
		name         string
		from, dr, dc int
		skipBlank    bool
		want         int
	}{
		{"right", 11, 0, 1, true, 12},
		{"right past the blank column", 12, 0, 1, true, 14},
		{"right into the blank column (VO-Command-Y)", 12, 0, 1, false, 13},
		{"left past the blank column", 14, 0, -1, true, 12},
		{"right at the row's end", 14, 0, 1, true, -1},
		{"left at the row's start", 21, 0, -1, true, -1},
		{"right past an empty slot to the edge", 22, 0, 1, true, -1},
		{"down", 12, 1, 0, false, 22},
		{"down into a spanning cell", 22, 1, 0, false, 31},
		{"down past an empty slot", 14, 1, 0, false, 34},
		{"down at the bottom", 31, 1, 0, false, -1},
		{"up at the top", 12, -1, 0, false, -1},
		{"right from a spanning cell", 31, 0, 1, false, 33},
	} {
		if got := node(g.step(at(c.from), c.dr, c.dc, c.skipBlank)); got != c.want {
			t.Errorf("%s: cell %d, want %d", c.name, got, c.want)
		}
	}
	// The table verbosity decides skipBlank (voSkipBlankColumns): the
	// "table" control's own level, else the default speech verbosity (High
	// when unset); below High VO-Right / VO-Left pass over the blank column,
	// at High they stop in it.
	table := func(l preset.VoiceOverControlLevel) map[string]preset.VoiceOverControlSetting {
		return map[string]preset.VoiceOverControlSetting{preset.VoiceOverControlTable: {Verbosity: l}}
	}
	for _, c := range []struct {
		name     string
		speech   preset.VoiceOverSpeechVerbosity
		controls map[string]preset.VoiceOverControlSetting
		skip     bool
	}{
		{"defaults (High)", "", nil, false},
		{"speech High", preset.VoiceOverSpeechVerbosityHigh, nil, false},
		{"speech Medium", preset.VoiceOverSpeechVerbosityMedium, nil, true},
		{"speech Low", preset.VoiceOverSpeechVerbosityLow, nil, true},
		{"table Default, speech Low", preset.VoiceOverSpeechVerbosityLow, table(preset.VoiceOverControlDefault), true},
		{"table High, speech Low", preset.VoiceOverSpeechVerbosityLow, table(preset.VoiceOverControlHigh), false},
		{"table Medium, speech High", "", table(preset.VoiceOverControlMedium), true},
		{"table Low, speech High", preset.VoiceOverSpeechVerbosityHigh, table(preset.VoiceOverControlLow), true},
		{"table Custom counts as Default", preset.VoiceOverSpeechVerbosityMedium, table(preset.VoiceOverControlCustom), true},
		{"another control Low", "", map[string]preset.VoiceOverControlSetting{preset.VoiceOverControlLink: {Verbosity: preset.VoiceOverControlLow}}, false},
	} {
		skip := voSkipBlankColumns(voTextSettings{speech: c.speech}, c.controls)
		if skip != c.skip {
			t.Errorf("%s: skipBlank %v, want %v", c.name, skip, c.skip)
		}
		want, wantLeft := 13, 13 // stopping in the blank column
		if c.skip {
			want, wantLeft = 14, 12
		}
		if got := node(g.step(at(12), 0, 1, skip)); got != want {
			t.Errorf("%s: right from 12 to %d, want %d", c.name, got, want)
		}
		if got := node(g.step(at(14), 0, -1, skip)); got != wantLeft {
			t.Errorf("%s: left from 14 to %d, want %d", c.name, got, wantLeft)
		}
	}
	if first, last := node(g.corner(false)), node(g.corner(true)); first != 11 || last != 34 {
		t.Errorf("first and last cells %d, %d", first, last)
	}
	rest := func(ns []int) []int {
		var out []int
		for _, i := range ns {
			out = append(out, node(i))
		}
		return out
	}
	if got := rest(g.rest(at(12), true)); !reflect.DeepEqual(got, []int{12, 13, 14}) {
		t.Errorf("rest of the row %v", got)
	}
	if got := rest(g.rest(at(12), false)); !reflect.DeepEqual(got, []int{12, 22, 31}) {
		t.Errorf("rest of the column %v", got)
	}
	// A cell's whole column from the top (VO-Vertical Line's headers), a
	// spanning cell once.
	if got := rest(g.column(at(22))); !reflect.DeepEqual(got, []int{12, 22, 31}) {
		t.Errorf("column %v", got)
	}
	if got := rest(g.column(at(34))); !reflect.DeepEqual(got, []int{14, 34}) {
		t.Errorf("column with an empty slot %v", got)
	}
}

// VO+ is VoiceOver's modifier, apart from NVDA's; Fn plus a number key is
// its function key; the key on the page is Control+Alt with it.
func TestVoiceOverKeys(t *testing.T) {
	for _, c := range []struct {
		key, id, physical string
	}{
		{"VO+Z", "vo+z", "Control+Alt+z"},
		{"vo+z", "vo+z", "Control+Alt+z"},
		{"VO+Shift+C", "vo+shift+c", "Control+Alt+Shift+c"},
		{"VO+Fn+F4", "vo+fn+f4", "Control+Alt+F4"},
		{"VO+Fn+4", "vo+fn+f4", "Control+Alt+4"},
		{"VO+Fn+Digit7", "vo+fn+f7", "Control+Alt+Digit7"},
		{"VO+F4", "vo+f4", "Control+Alt+F4"},
		{"VO+Tab", "vo+tab", "Control+Alt+Tab"},
		{"VO+Shift+ArrowRight", "vo+shift+arrowright", "Control+Alt+Shift+ArrowRight"},
		{"VO+Shift+End", "vo+shift+end", "Control+Alt+Shift+End"},
		{"VO+Shift+Space", "vo+shift+space", "Control+Alt+Shift+Space"},
		{"VO+Command+Space", "vo+cmd+space", "Control+Alt+Meta+Space"},
		{"VO+Command+Slash", "vo+cmd+slash", "Control+Alt+Meta+Slash"},
		{"VO+Backslash", "vo+backslash", "Control+Alt+Backslash"},
		{"VO+Shift+L", "vo+shift+l", "Control+Alt+Shift+l"},
		{"VO+Shift+R", "vo+shift+r", "Control+Alt+Shift+r"},
		{"VO+Shift+Escape", "vo+shift+escape", "Control+Alt+Shift+Escape"},
		{"VO+Command+Escape", "vo+cmd+escape", "Control+Alt+Meta+Escape"},
		{"VO+Command+Shift+}", "vo+shift+cmd+}", "Control+Alt+Shift+Meta+}"},
		{"VO+Command+]", "vo+cmd+]", "Control+Alt+Meta+]"},
		{"VO+Command+PageDown", "vo+cmd+pagedown", "Control+Alt+Meta+PageDown"},
		{"VO+Command+PageUp", "vo+cmd+pageup", "Control+Alt+Meta+PageUp"},
		{"VO+Shift+PageDown", "vo+shift+pagedown", "Control+Alt+Shift+PageDown"},
		{"VO+Shift+PageUp", "vo+shift+pageup", "Control+Alt+Shift+PageUp"},
		{"VO+Shift+A", "vo+shift+a", "Control+Alt+Shift+a"},
		{"VO+Command+Home", "vo+cmd+home", "Control+Alt+Meta+Home"},
		{"VO+Command+End", "vo+cmd+end", "Control+Alt+Meta+End"},
		{"VO+Shift+I", "vo+shift+i", "Control+Alt+Shift+i"},
		{"VO+B", "vo+b", "Control+Alt+b"},
		{"VO+R", "vo+r", "Control+Alt+r"},
		{"VO+Shift+T", "vo+shift+t", "Control+Alt+Shift+t"},
		{"VO+Command+Y", "vo+cmd+y", "Control+Alt+Meta+y"},
		{"VO+Command+Shift+Y", "vo+shift+cmd+y", "Control+Alt+Shift+Meta+y"},
		{"VO+ArrowUp", "vo+arrowup", "Control+Alt+ArrowUp"},
		{"VO+ArrowDown", "vo+arrowdown", "Control+Alt+ArrowDown"},
		{"VO+Shift+ArrowDown", "vo+shift+arrowdown", "Control+Alt+Shift+ArrowDown"},
		{"VO+Shift+ArrowUp", "vo+shift+arrowup", "Control+Alt+Shift+ArrowUp"},
		{"VO+J", "vo+j", "Control+Alt+j"},
		{"VO+Shift+M", "vo+shift+m", "Control+Alt+Shift+m"},
		{"VO+Shift+W", "vo+shift+w", "Control+Alt+Shift+w"},
		{"VO+Fn+F6", "vo+fn+f6", "Control+Alt+F6"},
		{"VO+Fn+6", "vo+fn+f6", "Control+Alt+6"},
		{"VO+Shift+Fn+F3", "vo+fn+shift+f3", "Control+Alt+Shift+F3"},
		{"VO+Fn+Shift+3", "vo+fn+shift+f3", "Control+Alt+Shift+3"},
		{"VO+Shift+Fn+F4", "vo+fn+shift+f4", "Control+Alt+Shift+F4"},
		{"VO+Fn+Command+F4", "vo+fn+cmd+f4", "Control+Alt+Meta+F4"},
		{"VO+Command+Fn+4", "vo+fn+cmd+f4", "Control+Alt+Meta+4"},
		{"VO+Command+F4", "vo+cmd+f4", "Control+Alt+Meta+F4"},
		{"VO+Command+Return", "vo+cmd+return", "Control+Alt+Meta+Return"},
		{"VO+Command+Enter", "vo+cmd+enter", "Control+Alt+Meta+Enter"},
		{"VO+Fn+F5", "vo+fn+f5", "Control+Alt+F5"},
		{"VO+Fn+5", "vo+fn+f5", "Control+Alt+5"},
		{"VO+Shift+Fn+F5", "vo+fn+shift+f5", "Control+Alt+Shift+F5"},
		{"VO+Fn+Command+F5", "vo+fn+cmd+f5", "Control+Alt+Meta+F5"},
		{"VO+Command+Fn+5", "vo+fn+cmd+f5", "Control+Alt+Meta+5"},
		{"VO+Fn+Command+F3", "vo+fn+cmd+f3", "Control+Alt+Meta+F3"},
		{"VO+Command+Fn+3", "vo+fn+cmd+f3", "Control+Alt+Meta+3"},
		{"VO+Slash", "vo+slash", "Control+Alt+Slash"},
		{"VO+Command+Shift+Space", "vo+shift+cmd+space", "Control+Alt+Shift+Meta+Space"},
		{"VO+K", "vo+k", "Control+Alt+k"},
		{"VO+H", "vo+h", "Control+Alt+h"},
		{"VO+Shift+F", "vo+shift+f", "Control+Alt+Shift+f"},
		{"VO+N", "vo+n", "Control+Alt+n"},
		{"VO+Semicolon", "vo+;", "Control+Alt+Semicolon"},
		{"VO+;", "vo+;", "Control+Alt+;"},
		{"VO+Command+=", "vo+cmd+=", "Control+Alt+Meta+="},
		{"VO+Command+Equal", "vo+cmd+equal", "Control+Alt+Meta+Equal"},
		{"VO+ArrowLeft", "vo+arrowleft", "Control+Alt+ArrowLeft"},
		{"VO+ArrowRight", "vo+arrowright", "Control+Alt+ArrowRight"},
		{"VO+Return", "vo+return", "Control+Alt+Return"},
		{"VO+1", "vo+1", "Control+Alt+1"},
		{"VO+Digit2", "vo+2", "Control+Alt+Digit2"},
		{"VO+Shift+3", "vo+shift+3", "Control+Alt+Shift+3"},
		{"VO+Command+4", "vo+cmd+4", "Control+Alt+Meta+4"},
		{"VO+Command+Shift+0", "vo+shift+cmd+0", "Control+Alt+Shift+Meta+0"},
		{"VO+Shift+X", "vo+shift+x", "Control+Alt+Shift+x"},
		{"VO+Shift+S", "vo+shift+s", "Control+Alt+Shift+s"},
		{"VO+]", "vo+]", "Control+Alt+]"},
		{"VO+[", "vo+[", "Control+Alt+["},
		{"VO+|", "vo+|", "Control+Alt+|"},
		{"VO+Shift+Fn+F11", "vo+fn+shift+f11", "Control+Alt+Shift+F11"},
		{"VO+Fn+Command+F11", "vo+fn+cmd+f11", "Control+Alt+Meta+F11"},
		{"VO+Fn+Command+F10", "vo+fn+cmd+f10", "Control+Alt+Meta+F10"},
		{"VO+Command+Fn+0", "vo+fn+cmd+f10", "Control+Alt+Meta+0"},
		{"VO+Shift+Fn+F10", "vo+fn+shift+f10", "Control+Alt+Shift+F10"},
		{"VO+Fn+Command+F9", "vo+fn+cmd+f9", "Control+Alt+Meta+F9"},
		{"VO+Shift+Fn+9", "vo+fn+shift+f9", "Control+Alt+Shift+9"},
		{"VO+Fn+F10", "vo+fn+f10", "Control+Alt+F10"},
		{"VO+Fn+0", "vo+fn+f10", "Control+Alt+0"},
		{"VO+Clear", "vo+clear", "Control+Alt+Clear"},
		{"VO+Y", "vo+y", "Control+Alt+y"},
		// Drag and drop (vo14056).
		{"VO+Comma", "vo+comma", "Control+Alt+Comma"},
		{"VO+Period", "vo+period", "Control+Alt+Period"},
		{"VO+Shift+Comma", "vo+shift+comma", "Control+Alt+Shift+Comma"},
		{"VO+Shift+Period", "vo+shift+period", "Control+Alt+Shift+Period"},
		{"VO+<", "vo+<", "Control+Alt+<"},
		{"VO+>", "vo+>", "Control+Alt+>"},
	} {
		k := parseKey(c.key)
		if !k.vo || k.nvda {
			t.Errorf("%s: vo %v, nvda %v", c.key, k.vo, k.nvda)
		}
		if got := voGestureID(k); got != c.id {
			t.Errorf("%s: gesture %q, want %q", c.key, got, c.id)
		}
		if got := voPhysicalKey(k); got != c.physical {
			t.Errorf("%s: physical key %q, want %q", c.key, got, c.physical)
		}
	}
	// VO+Slash's label field takes typed characters, Space and Backspace,
	// as the Find field does; other keys aren't typed into it.
	field := ""
	for _, s := range []string{"Shift+c", "l", "o", "s", "Space", "x", "Backspace", "Backspace"} {
		if !voFieldEdit(&field, parseKey(s)) {
			t.Errorf("voFieldEdit(%s) didn't type", s)
		}
	}
	if field != "Clos" {
		t.Errorf("label field %q, want \"Clos\"", field)
	}
	if voFieldEdit(&field, parseKey("Enter")) || voFieldEdit(&field, parseKey("ArrowLeft")) || field != "Clos" {
		t.Errorf("Enter or ArrowLeft typed into the label field: %q", field)
	}
	// A custom label names VoiceOver's copy of the element, per tab and URL
	// (its fragment aside); the element itself, which NVDA reads, keeps its
	// name.
	page := &fakePage{url: "http://x/a#top"}
	la := &announcer{vo: &voState{}, page: page}
	voLabelsOf(la, true)[7] = "Close"
	page.url = "http://x/a#other"
	fe := &preset.FocusedElement{NodeID: 7}
	if got := voLabelled(la, fe); got == fe || got.Name == nil || *got.Name != "Close" || fe.Name != nil {
		t.Errorf("voLabelled: %+v (original name %v), want a copy named Close", got, fe.Name)
	}
	if other := (&preset.FocusedElement{NodeID: 8}); voLabelled(la, other) != other {
		t.Error("voLabelled changed an unlabelled element")
	}
	page.url = "http://x/b"
	if got := voLabelled(la, fe); got != fe {
		t.Error("voLabelled used another URL's label")
	}
	// Fn with an arrow is the key it stands for on a Mac keyboard (Apple's
	// "VO-Fn-Left Arrow" for VO-Home, and so on): the same gesture (so
	// repeats count across both spellings), keys, and command; Fn with a
	// number key, or with any other key, is unchanged.
	for fn, plain := range map[string]string{
		"VO+Fn+ArrowLeft": "VO+Home", "VO+Fn+ArrowRight": "VO+End",
		"VO+Fn+ArrowUp": "VO+PageUp", "VO+Fn+ArrowDown": "VO+PageDown",
		"VO+Shift+Fn+ArrowLeft": "VO+Shift+Home", "VO+Shift+Fn+ArrowRight": "VO+Shift+End",
		"VO+Shift+Fn+ArrowDown": "VO+Shift+PageDown", "VO+Shift+Fn+ArrowUp": "VO+Shift+PageUp",
		"VO+Command+Fn+ArrowLeft": "VO+Command+Home", "VO+Fn+Command+ArrowRight": "VO+Command+End",
		"VO+Command+Fn+ArrowDown": "VO+Command+PageDown", "VO+Command+Fn+ArrowUp": "VO+Command+PageUp",
		"VO+Fn+3": "VO+Fn+3", "VO+Fn+Tab": "VO+Fn+Tab", "Fn+ArrowLeft": "Home",
	} {
		got, want := voFnArrow(parseKey(fn)), parseKey(plain)
		if got != want {
			t.Errorf("voFnArrow(%s) = %+v, want %+v", fn, got, want)
		}
		if !want.vo {
			continue
		}
		if g, w := voGestureID(got), voGestureID(want); g != w {
			t.Errorf("%s: gesture %q, want %s's %q", fn, g, plain, w)
		}
		if g, w := voPhysicalKey(got), voPhysicalKey(want); g != w {
			t.Errorf("%s: physical key %q, want %s's %q", fn, g, plain, w)
		}
		if g, w := voCommandDoc(parseKey(fn)), voCommandDoc(want); g != w {
			t.Errorf("voCommandDoc(%s) = %q, want %s's %q", fn, g, plain, w)
		}
	}
	// Keyboard help describes them in Apple's words.
	for in, want := range map[string]string{
		// Multiple selection, in Apple's words; VO-Fn-Command-F4 keeps its own.
		"VO+Shift+R":        "Open the image recognition menu",
		"VO+Command+Return": "Start multiple selection in a list or table, and select each item",
		"VO+Command+Enter":  "Start multiple selection in a list or table, and select each item",
		"VO+Command+F4":     "Deselect all items except the one in the VoiceOver cursor",
		"VO+Fn+Command+F4":  "Move the keyboard focus to the VoiceOver cursor",
		"VO+Shift+PageDown": "Read the next paragraph", "VO+Shift+PageUp": "Read the previous paragraph",
		"VO+Shift+A":      "Select all text in the VoiceOver cursor",
		"VO+Command+Home": "Move to the top of a window, the first item in the Dock, or the first item on your desktop, depending on your location", "VO+Command+End": "Move to the lower-right corner of a window, the last item in the Dock, or the last item on your desktop, depending on your location",
		"VO+Home": "Move to the top of the area (such as a window or text area) where the VoiceOver cursor is located, scrolling if necessary", "VO+End": "Move to the bottom of the area (such as a window or text area) where the VoiceOver cursor is located, scrolling if necessary",
		"VO+Shift+Home": "Move to the top of the visible area (such as a window or text area) where the VoiceOver cursor is located", "VO+Shift+End": "Move to the bottom of the visible area (such as a window or text area) where the VoiceOver cursor is located",
		"VO+Fn+Command+F3": "Hear the dimensions of the current item and the section of the screen where it's located",
		"VO+Command+Fn+3":  "Hear the dimensions of the current item and the section of the screen where it's located",
		"VO+Command+=":     "Turn the grouping of items within a table on or off", "VO+Command+Equal": "Turn the grouping of items within a table on or off",
		"VO+Fn+F5": "Hear a description of the item under the pointer, including the item's current state, such as whether a checkbox is selected, or the percent value of a slider", "VO+Fn+5": "Hear a description of the item under the pointer, including the item's current state, such as whether a checkbox is selected, or the percent value of a slider",
		"VO+Shift+Fn+F5":         "Move the VoiceOver cursor to the mouse pointer",
		"VO+Fn+Command+F5":       "Move the mouse pointer to the VoiceOver cursor",
		"VO+Command+Shift+Space": "Perform a sticky mouse down or mouse up",
		"VO+|":                   "Jump to the sort button in a column header",
		"VO+Slash":               "Create a custom label", "VO+/": "Create a custom label",
		// Hot spots, in any of the ways a caller may write the number key,
		// and the window spot keys.
		"VO+Shift+1": "Set or remove a hot spot", "VO+!": "Set or remove a hot spot", "VO+Shift+Digit1": "Set or remove a hot spot",
		"VO+0": "Jump to a hot spot", "VO+Digit9": "Jump to a hot spot",
		"VO+Command+5":       "Hear a description of a hot spot",
		"VO+Command+Shift+7": "Toggles watching a hot spot for changes", "VO+Command+&": "Toggles watching a hot spot for changes",
		"VO+Shift+X": "Open the Hot Spot Chooser",
		// Activities (cpvokys07); VO-X-X is the double press's.
		"VO+X": "Open the Activity Chooser", "VO+x": "Open the Activity Chooser",
		"VO+}": "Move to the next hot spot", "VO+Shift+]": "Move to the next hot spot", "VO+Shift+BracketLeft": "Move to the previous hot spot",
		"VO+]":           "Move to the next window spot (automatically created spots and spots you created)",
		"VO+BracketLeft": "Move to the previous window spot (automatically created spots and spots you created)",
		"VO+Command+]":   "Move to the next window spot (only spots you created)",
		"VO+Fn+3":        "Hear a description of the item in the VoiceOver cursor, including the item's current state, such as whether a checkbox is selected, or the percent value of a slider",
		// The general commands that change only the screen, and VO-Clear
		// (a Mac keypad's Clear key, whose code is NumLock).
		"VO+Shift+Fn+F11":   "Turn the screen curtain on or off",
		"VO+Fn+Command+F11": "Temporarily hide or show the VoiceOver cursor and the caption or braille panels",
		"VO+Fn+Command+F10": "Hide or show the caption panel only", "VO+Command+Fn+0": "Hide or show the caption panel only",
		"VO+Shift+Fn+F10":  "Resize or move the caption panel",
		"VO+Fn+Command+F9": "Hide or show the braille panel only",
		"VO+Shift+Fn+F9":   "Resize or move the braille panel", "VO+Shift+Fn+9": "Resize or move the braille panel",
		"VO+Fn+F10": "Tile visuals", "VO+Fn+0": "Tile visuals",
		"VO+Clear":   "Turn the option to control VoiceOver with NumPad keys on or off (only if your keyboard has a Clear key)",
		"VO+NumLock": "Turn the option to control VoiceOver with NumPad keys on or off (only if your keyboard has a Clear key)",
		// VO-Y, Braille Keyboard Input (macOS 26, vo1caec52b00).
		"VO+Y": "Turn Braille Keyboard Input on or off", "VO+y": "Turn Braille Keyboard Input on or off",
	} {
		if got := voCommandDoc(parseKey(in)); got != want {
			t.Errorf("voCommandDoc(%s) = %q, want %q", in, got, want)
		}
	}
	// Each of those is in the Commands menu under General, and does its
	// command: VoiceOver says nothing, the result says what changed. The
	// screen curtain key and the three-finger triple-tap share one flag,
	// apart from NVDA's screen curtain.
	general := map[string]bool{}
	for _, c := range voAllCommands() {
		if c.category == "General" {
			general[c.key] = true
		}
	}
	va := &announcer{vo: &voState{}}
	for s, want := range map[string]string{
		"VO+Fn+Command+F11": "changes only what is shown on the screen",
		"VO+Fn+Command+F10": "changes only what is shown on the screen",
		"VO+Shift+Fn+F10":   "changes only what is shown on the screen",
		"VO+Fn+Command+F9":  "changes only what is shown on the screen",
		"VO+Shift+Fn+F9":    "changes only what is shown on the screen",
		"VO+Fn+F10":         "changes only what is shown on the screen",
		"VO+Fn+0":           "changes only what is shown on the screen",
	} {
		msg, ok := voVisualKey(va, parseKey(s))
		if !ok || !strings.Contains(msg, want) || !strings.Contains(msg, voCommandDoc(parseKey(s))) || !strings.Contains(msg, "VoiceOver said nothing") {
			t.Errorf("voVisualKey(%s) = %q, %v", s, msg, ok)
		}
		if strings.HasPrefix(s, "VO+Fn") && !strings.Contains(s, "+0") && !strings.HasPrefix(msg, s+" (") {
			t.Errorf("voVisualKey(%s) names the key as %q", s, msg)
		}
	}
	for _, s := range []string{"VO+Shift+Fn+F11", "VO+Fn+Command+F11", "VO+Fn+Command+F10", "VO+Shift+Fn+F10", "VO+Fn+Command+F9", "VO+Shift+Fn+F9", "VO+Fn+F10", "VO+Clear", "VO+Y"} {
		if !general[s] {
			t.Errorf("%s isn't in the Commands menu under General", s)
		}
	}
	if msg, ok := voVisualKey(va, parseKey("VO+Shift+Fn+F11")); !ok || !va.vo.curtain || !strings.Contains(msg, "screen curtain is on now") || !strings.Contains(msg, "no audible effect") {
		t.Errorf("VO+Shift+Fn+F11: %q, %v, curtain %v", msg, ok, va.vo.curtain)
	}
	if msg, err := voTrackpadDo(va, action.VOGestureThreeFingerTripleTap, voTrackpadCommands[action.VOGestureThreeFingerTripleTap], false, voPauseTap{}); err != nil || msg == nil || va.vo.curtain || !strings.Contains(*msg, "screen curtain is off now") {
		t.Errorf("the three-finger triple-tap after VO+Shift+Fn+F11: %v, %v, curtain %v", msg, err, va.vo.curtain)
	}
	if msg, ok := voVisualKey(va, parseKey("VO+Shift+Fn+F11")); !ok || !va.vo.curtain || !strings.Contains(msg, "on now") {
		t.Errorf("VO+Shift+Fn+F11 again: %q, %v", msg, ok)
	}
	if msg, ok := voVisualKey(va, parseKey("VO+Shift+Fn+F11")); !ok || va.vo.curtain || !strings.Contains(msg, "off now") {
		t.Errorf("VO+Shift+Fn+F11 a third time: %q, %v", msg, ok)
	}
	for _, s := range []string{"VO+Shift+F11", "VO+Fn+F11", "VO+Fn+F9", "VO+Fn+Command+F7", "VO+Shift+Fn+F3", "NVDA+Control+Escape"} {
		if msg, ok := voVisualKey(va, parseKey(s)); ok {
			t.Errorf("voVisualKey(%s) = %q", s, msg)
		}
	}
	if len(va.said) != 0 || va.nvda != nil {
		t.Errorf("the keys said %+v, NVDA %+v", va.said, va.nvda)
	}
	// VO-Clear (VO+NumLock, the Clear key's code, too) turns NumPad
	// Commander on and off, saying so (vonumpad.go); NVDA hears nothing.
	for i, s := range []string{"VO+Clear", "VO+NumLock", "VO+NumLock", "VO+Clear"} {
		on := i%2 == 0
		word, want := voWords["numPadOff"], "NumPad Commander off"
		if on {
			word, want = voWords["numPadOn"], "NumPad Commander on"
		}
		va.said = nil
		msg, ok := voVisualKey(va, parseKey(s))
		if !ok || va.vo.numPad != on || !strings.Contains(msg, voCommandDoc(parseKey(s))) || !strings.Contains(msg, "reached neither the page nor NVDA") {
			t.Errorf("voVisualKey(%s) = %q, %v; NumPad Commander %v, want %v", s, msg, ok, va.vo.numPad, on)
		}
		if word != want || len(va.said) != 1 || va.said[0].Text != want || !va.said[0].VoiceOver || va.said[0].NVDA {
			t.Errorf("%s said %+v, want %q", s, va.said, want)
		}
	}
	va.said = nil
	if va.nvda != nil {
		t.Errorf("VO+Clear reached NVDA: %+v", va.nvda)
	}
	// VO-Y turns Braille Keyboard Input on and off, saying so (vobraille.go);
	// NVDA hears nothing.
	for i, s := range []string{"VO+Y", "VO+y"} {
		va.said = nil
		msg, ok := voVisualKey(va, parseKey(s))
		want := []string{voWords["brailleOn"], "Braille keyboard input on"}
		if i == 1 {
			want = []string{voWords["brailleOff"], "Braille keyboard input off"}
		}
		if !ok || va.vo.braille != (i == 0) || !strings.Contains(msg, voCommandDoc(parseKey(s))) || !strings.Contains(msg, "reached neither the page nor NVDA") {
			t.Errorf("voVisualKey(%s) = %q, %v; Braille Keyboard Input %v", s, msg, ok, va.vo.braille)
		}
		if want[0] != want[1] || len(va.said) != 1 || va.said[0].Text != want[1] || !va.said[0].VoiceOver || va.said[0].NVDA {
			t.Errorf("%s said %+v, want %q", s, va.said, want[1])
		}
	}
	va.said = nil
	if va.nvda != nil {
		t.Errorf("VO+Y reached NVDA: %+v", va.nvda)
	}
	// The keys a slider or text field VoiceOver interacts with takes are in
	// the Commands menu under Interaction and Text too (Apple's words);
	// keyboard help still says their navigation command.
	for _, want := range []voCommand{
		{"VO+ArrowUp", "Interaction", "Increase the setting of a slider or stepper"},
		{"VO+ArrowLeft", "Interaction", "Decrease the setting of a slider or stepper"},
		{"VO+ArrowRight", "Text", "Read the next word"},
		{"VO+ArrowLeft", "Text", "Read the previous word"},
		{"VO+ArrowDown", "Text", "Read the next line"},
		{"VO+ArrowUp", "Text", "Read the previous line"},
		{"VO+Return", "Text", "Start and stop text selection in a text field"},
		{"VO+L", "Text", "Read the line in the VoiceOver cursor"},
		{"VO+W", "Text", "Read the word in the VoiceOver cursor"},
		{"VO+C", "Text", "Read the character in the VoiceOver cursor"},
		{"VO+Shift+Home", "Text", "Move to the first visible word"},
		{"VO+Shift+End", "Text", "Move to the last visible word"},
		{"VO+Home", "Text", "Move to the beginning of text, scrolling if necessary"},
		{"VO+End", "Text", "Move to the end of text, scrolling if necessary"},
		// The commands Apple's tables list that the simulation already did,
		// and the keys moved to Apple's categories, in Apple's words.
		{"VO+W+W", "Text", "Spell the word at the cursor alphabetically"},
		{"VO+W+W+W", "Text", "Spell the word at the cursor phonetically"},
		{"VO+C+C", "Text", "Read the character at the cursor phonetically"},
		{"VO+Fn+F3+F3", "Text", "Read the total number of lines and the number of visible lines"},
		{"VO+Shift+Space+Space", "Interaction", "Double-click the mouse"},
		{"VO+Shift+L", "Interaction", "Describe an image or photo"},
		{"VO+Shift+R", "Interaction", "Open the image recognition menu"},
		{"VO+R", "Interaction", "Read the row header in a table"},
		{"VO+R+R", "Interaction", "Read the contents of a table row from the location of the VoiceOver cursor to the end of the row"},
		{"VO+C", "Interaction", "Read the column header in a table"},
		{"VO+C+C", "Interaction", "Read the contents of a table column from the location of the VoiceOver cursor to the bottom of the column"},
		{"VO+Shift+T", "Interaction", "Read row and column numbers in a table"},
		{"VO+Shift+T+T", "Interaction", "Read the number of columns and rows (the dimensions) in a table"},
		{"VO+Command+Backslash", "Interaction", "Jump to the parent level of the current cell"},
		{"VO+Shift+ArrowRight", "Interaction", "Navigate without automatically interacting with a group on a webpage"},
		{"VO+~", "Interaction", "Resize a window"},
		{"VO+`", "Interaction", "Move a window"},
		{"VO+Command+~", "Interaction", "Resize an object"},
		{"VO+Command+`", "Interaction", "Move an object"},
		{"VO+Fn+F7+F7", "General", "Read the battery status of your Mac"},
		{"VO+Fn+F7+F7+F7", "General", "Read the network status of your Mac"},
		{"VO+Command+Shift+}", "Navigation", "Create a window spot"},
		{"VO+Command+Shift+{", "Navigation", "Remove a window spot"},
		{"VO+Command+]", "Navigation", "Move to the next window spot (only spots you created)"},
		{"VO+Command+[", "Navigation", "Move to the previous window spot (only spots you created)"},
		{"VO+A", "Web", "Read from the current location on a webpage to the end of the page"},
		{"VO+Shift+|", "Web", "Read webpage statistics"},
		{"VO+B", "Web", "Read from the beginning of a webpage to the current location"},
		{"VO+Command+Y", "Web", "Move to the next column"},
		{"VO+Command+Shift+Y", "Web", "Move to the previous column"},
		{"VO+Q", "General", "Turn single-key Quick Nav on or off"},
		{"VO+Q", "Web", "Turn single-key Quick Nav on or off"},
	} {
		if !slices.Contains(voAllCommands(), want) {
			t.Errorf("the Commands menu lacks %+v", want)
		}
	}
	// Apple's navigation table (cpvokys04) doesn't list the column commands.
	for _, c := range voAllCommands() {
		if c.category == "Navigation" && (c.key == "VO+Command+Y" || c.key == "VO+Command+Shift+Y") {
			t.Errorf("the Commands menu lists %+v under Navigation", c)
		}
	}
	// A User command set naming VO+Q's description runs General's entry, the first.
	if got, ok := voCommandNamed("Turn single-key Quick Nav on or off"); !ok || got.category != "General" {
		t.Errorf("voCommandNamed(VO+Q's description) = %+v, %v; want General's entry", got, ok)
	}
	if got := voCommandDoc(parseKey("VO+ArrowDown")); got != "Move the VoiceOver cursor down" {
		t.Errorf("voCommandDoc(VO+ArrowDown) = %q, want its navigation command", got)
	}
	if got := voCommandDoc(parseKey("VO+Home")); got != "Move to the top of the area (such as a window or text area) where the VoiceOver cursor is located, scrolling if necessary" {
		t.Errorf("voCommandDoc(VO+Home) = %q, want its navigation command", got)
	}
	if got := voCommandDoc(parseKey("VO+W")); got != "Read the current word" {
		t.Errorf("voCommandDoc(VO+W) = %q, want its navigation command", got)
	}
	// On a table cell VO-C, VO-R and VO-Shift-T (and pressed twice) are
	// Apple's interaction table's commands; off one VO-C and VO-C-C are the
	// character's, VO-R and VO-Shift-T, which do nothing else, still the
	// table's.
	for _, c := range []struct {
		key          string
		in, off      string
		pressedTwice bool
	}{
		{"VO+C", "Read the column header in a table", "Read the current character", false},
		{"VO+R", "Read the row header in a table", "Read the row header in a table", false},
		{"VO+Shift+T", "Read row and column numbers in a table", "Read row and column numbers in a table", false},
		{"VO+C+C", "Read the contents of a table column from the location of the VoiceOver cursor to the bottom of the column", "Read the character at the cursor phonetically", true},
		{"VO+R+R", "Read the contents of a table row from the location of the VoiceOver cursor to the end of the row", "Read the contents of a table row from the location of the VoiceOver cursor to the end of the row", true},
		{"VO+Shift+T+T", "Read the number of columns and rows (the dimensions) in a table", "Read the number of columns and rows (the dimensions) in a table", true},
		// On an outline row (voCursorOnTableKey) VO-Command-Backslash is the
		// tables page's, elsewhere the Finder's parent folder.
		{"VO+Command+Backslash", "Jump to the parent level of the current cell", "Jump back to a parent folder", false},
		{`VO+Command+\`, "Jump to the parent level of the current cell", "Jump back to a parent folder", false},
	} {
		in, off := voCommandDocIn(parseKey(c.key), true), voCommandDocIn(parseKey(c.key), false)
		if c.pressedTwice {
			ic, iok := voDoubleCommandIn(c.key, true)
			oc, ook := voDoubleCommandIn(c.key, false)
			in, off = ic.desc, oc.desc
			if !iok || !ook {
				t.Errorf("%s: no double command", c.key)
			}
		}
		if in != c.in || off != c.off {
			t.Errorf("%s: on a cell %q, off %q; want %q, %q", c.key, in, off, c.in, c.off)
		}
	}
	// The commands Apple's tables list the simulation already did, pressed
	// once, twice or three times however written.
	for s, want := range map[string]string{
		"VO+W+W":               "Spell the word at the cursor alphabetically",
		"VO+w+w+w":             "Spell the word at the cursor phonetically",
		"VO+Fn+F3+F3":          "Read the total number of lines and the number of visible lines",
		"VO+Fn+3+3":            "Read the total number of lines and the number of visible lines",
		"VO+Shift+Space+Space": "Double-click the mouse",
		"VO+Fn+F7+F7":          "Read the battery status of your Mac",
		"VO+Fn+7+7+7":          "Read the network status of your Mac",
	} {
		if c, ok := voDoubleCommand(s); !ok || c.desc != want {
			t.Errorf("voDoubleCommand(%s) = %+v, %v; want %q", s, c, ok, want)
		}
	}
	if c, _ := voDoubleCommand("VO+Fn+F7+F7+F7"); voPresses(c.key) != 3 {
		t.Errorf("VO+Fn+F7+F7+F7 is %+v", c)
	}
	for s, want := range map[string]string{
		"VO+Shift+I": "Read webpage statistics", "VO+Shift+|": "Read webpage statistics",
		"VO+Shift+U": "Read a link address (URL)", "VO+U": "Open the VoiceOver rotor",
		"VO+Shift+ArrowRight": "Navigate without automatically interacting with a group on a webpage",
		"VO+Shift+ArrowLeft":  "Navigate without automatically interacting with a group on a webpage",
		"VO+J":                "Jump to a linked item (for example, from a message in the Mail messages list to the message preview)",
		"VO+Command+[":        "Move to the previous window spot (only spots you created)",
		"VO+Command+Shift+{":  "Remove a window spot",
	} {
		if got := voCommandDoc(parseKey(s)); got != want {
			t.Errorf("voCommandDoc(%s) = %q, want %q", s, got, want)
		}
	}
	// The words a text field is read by: word segments with a letter or
	// digit, as VO+W finds them.
	if got, want := voWordSpans([]rune("Hi, there 42.\n")), [][2]int{{0, 2}, {4, 9}, {10, 12}}; !reflect.DeepEqual(got, want) {
		t.Errorf("voWordSpans = %v, want %v", got, want)
	}
	if k := parseKey("NVDA+z"); k.vo {
		t.Error("NVDA+z parsed as a VO key")
	}
	// The web spot keys, in any of the ways a caller may write them.
	for in, want := range map[string]string{
		"VO+Command+]": "]", "VO+Command+[": "[", "VO+Command+Shift+}": "}", "VO+Command+Shift+{": "{",
		"VO+Command+}": "}", "VO+Command+Shift+]": "}", "VO+Command+BracketRight": "]",
		"VO+Command+Shift+BracketLeft": "{", "VO+Command+N": "",
	} {
		if got := voBracket(parseKey(in)); got != want {
			t.Errorf("voBracket(%s) = %q, want %q", in, got, want)
		}
	}
	// The hot spot number keys: a digit, Playwright's DigitN, or the
	// character Shift gives it (Shift then implied); Fn with a digit is a
	// function key.
	for _, c := range []struct {
		in           string
		digit        int
		shift, found bool
	}{
		{"VO+1", 1, false, true}, {"VO+Shift+0", 0, true, true}, {"VO+Command+Digit5", 5, false, true},
		{"VO+@", 2, true, true}, {"VO+Command+)", 0, true, true},
		{"VO+Fn+3", 0, false, false}, {"VO+X", 0, false, false}, {"VO+F3", 0, false, false},
	} {
		d, shift, ok := voHotSpotDigit(parseKey(c.in))
		if d != c.digit || shift != c.shift || ok != c.found {
			t.Errorf("voHotSpotDigit(%s) = %d, %v, %v; want %d, %v, %v", c.in, d, shift, ok, c.digit, c.shift, c.found)
		}
	}
	if len(voHotSpotCommands()) != 40 {
		t.Errorf("%d hot spot commands, want 4 for each of 10 numbers", len(voHotSpotCommands()))
	}
	// VO+V's Verbosity rotor: ArrowRight / ArrowLeft say a list and its
	// setting, ArrowUp / ArrowDown each setting, Space selects (the rotor
	// staying open), Escape closes.
	if k := parseKey("VO+V"); !k.vo || voGestureID(k) != "vo+v" || voPhysicalKey(k) != "Control+Alt+v" {
		t.Errorf("VO+V: vo %v, gesture %q, physical %q", k.vo, voGestureID(k), voPhysicalKey(k))
	}
	a := &announcer{vo: &voState{}}
	m := &voMenu{verbosity: true}
	a.vo.menu = m
	voShowVerbosity(a, m)
	press := func(key string) []string {
		from := len(a.said)
		voVerbosityKey(a, parseKey(key))
		var got []string
		for _, it := range a.said[from:] {
			if !it.VoiceOver || it.NVDA {
				t.Errorf("%s: %q not VoiceOver's alone", key, it.Text)
			}
			got = append(got, it.Text)
		}
		return got
	}
	if got := a.said; len(got) != 2 || got[0].Text != "Verbosity" || got[1].Text != "High" {
		t.Errorf("opening said %v, want Verbosity, High", got)
	}
	for _, c := range []struct {
		key  string
		want []string
	}{
		// The default speech verbosity first: High, Medium, Low.
		{"ArrowUp", nil}, // the first setting
		{"ArrowDown", []string{"Medium"}},
		{"ArrowDown", []string{"Low"}},
		{"ArrowDown", nil}, // the last setting
		{"Space", []string{"Low"}},
		{"ArrowRight", []string{"Punctuation", "Some"}},
		{"ArrowRight", []string{"Typing Echo", "Characters and Words"}},
		{"ArrowDown", []string{"Words"}},
		{"ArrowDown", []string{"Characters"}},
		{"ArrowDown", []string{"Nothing"}},
		{"ArrowDown", nil}, // the last setting
		{"ArrowUp", []string{"Characters"}},
		{"ArrowUp", []string{"Words"}},
		{"Space", []string{"Words"}},
		{"ArrowLeft", []string{"Punctuation", "Some"}},
		{"ArrowLeft", []string{"Verbosity", "Low"}},
		// Back from the first list: the six of votext.go, the last first.
		{"ArrowLeft", []string{"Numbers", "Words"}},
		{"ArrowDown", []string{"Digits"}},
		{"Space", []string{"Digits"}},
		{"ArrowLeft", []string{"Misspelled Words", "Do Nothing"}},
		{"ArrowDown", []string{"Play Tone"}},
		{"ArrowDown", []string{"Speak Attributes"}},
		{"Space", []string{"Speak Attributes"}},
		{"ArrowLeft", []string{"Moving the Cursor", "Speak Text the Cursor Passes"}},
		{"ArrowDown", []string{"Speak Text to the Right of the Cursor"}},
		{"ArrowDown", nil},
		{"Space", []string{"Speak Text to the Right of the Cursor"}},
		{"ArrowLeft", []string{"Line Indentation", "Do Nothing"}},
		{"ArrowUp", []string{"Play Level Tone"}},
		{"ArrowUp", []string{"Speak Level"}},
		{"Space", []string{"Speak Level"}},
		{"ArrowLeft", []string{"Repeated Spaces", "Do Nothing"}},
		{"ArrowUp", []string{"Play Tone"}},
		{"ArrowUp", []string{"Speak Count"}},
		{"Space", []string{"Speak Count"}},
		{"ArrowLeft", []string{"Repeated Punctuation", "Always"}},
		{"ArrowDown", []string{"With a Count"}},
		{"Space", []string{"With a Count"}},
		{"ArrowLeft", []string{"Links", "Speak"}},
		{"ArrowDown", []string{"Change Pitch"}},
		{"ArrowDown", []string{"Play Tone"}},
		{"ArrowDown", []string{"Do Nothing"}},
		{"Enter", []string{"Do Nothing"}},
		{"ArrowLeft", []string{"Deleting Text", "Change Pitch"}},
		{"ArrowLeft", []string{"Capitals", "Change Pitch"}},
		{"ArrowDown", []string{"Play Tone"}},
		{"ArrowDown", []string{"Speak Cap"}},
		{"Space", []string{"Speak Cap"}},
		{"ArrowLeft", []string{"Text Attributes", "Do Nothing"}},
		{"ArrowDown", []string{"Play Tone"}},
		{"Space", []string{"Play Tone"}},
		{"ArrowLeft", []string{"Typing Echo", "Words"}},
		{"h", nil},
	} {
		if got := press(c.key); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s said %q, want %q", c.key, got, c.want)
		}
	}
	if a.vo.menu == nil {
		t.Fatal("the Verbosity rotor closed before Escape")
	}
	want := voTextSettings{speech: preset.VoiceOverSpeechVerbosityLow, typing: preset.VoiceOverTypingWords, links: preset.VoiceOverLinksDoNothing, capitals: preset.VoiceOverCapitalsSpeakCap, attributes: preset.VoiceOverTextAttributesPlayTone,
		numbers: preset.VoiceOverNumbersDigits, misspelled: preset.VoiceOverMisspelledSpeak, cursor: preset.VoiceOverMovingCursorRight,
		indentation: preset.VoiceOverIndentationLevel, repeatedSpaces: preset.VoiceOverRepeatedSpacesCount, repeatedPunct: preset.VoiceOverRepeatedPunctuationCount}
	if !reflect.DeepEqual(a.voText, want) {
		t.Errorf("settings %+v, want %+v", a.voText, want)
	}
	if press("Escape"); a.vo.menu != nil || a.vo.verbosity != "Typing Echo" {
		t.Errorf("Escape: menu %v, list used last %q", a.vo.menu, a.vo.verbosity)
	}
	a.vo.menu = m
	if press("Fn+Tab"); a.vo.menu != nil {
		t.Error("Fn+Tab didn't close the Verbosity rotor")
	}
	// Custom punctuation groups follow None in the Punctuation list; one
	// selected is the setting, and one set by the preset is said as current.
	a.voText = voTextSettings{punctGroups: voTestGroups}
	m = &voMenu{verbosity: true, list: 1} // Punctuation
	a.vo.menu = m
	voShowVerbosity(a, m)
	for _, c := range []struct {
		key  string
		want []string
	}{
		{"ArrowDown", []string{"None"}},
		{"ArrowDown", []string{"Code"}},
		{"ArrowDown", []string{"Email"}},
		{"ArrowDown", []string{"Quiet"}},
		{"ArrowDown", nil}, // the last setting
		{"ArrowUp", []string{"Email"}},
		{"Space", []string{"Email"}},
	} {
		if got := press(c.key); !reflect.DeepEqual(got, c.want) {
			t.Errorf("groups: %s said %q, want %q", c.key, got, c.want)
		}
	}
	if a.voText.punctuation != "Email" {
		t.Errorf("groups: punctuation %q, want Email", a.voText.punctuation)
	}
	press("Escape")
	from := len(a.said)
	a.vo.menu = m
	voShowVerbosity(a, m)
	if got := a.said[from:]; len(got) != 2 || got[0].Text != "Punctuation" || got[1].Text != "Email" {
		t.Errorf("groups: reopening said %+v, want Punctuation, Email", got)
	}
	press("Escape")

	// Keyboard help (VO+K): each key's name, and a VO key's command, in
	// any of the ways a caller may write the key.
	for _, c := range []struct{ key, name, doc string }{
		{"VO+ArrowRight", "Control-Option-Right Arrow", "Move the VoiceOver cursor to the right"},
		{"VO+Shift+ArrowDown", "Control-Option-Shift-Down Arrow", "Start interacting with an item"},
		{"VO+Enter", "Control-Option-Return", "Select a menu or list item"},
		{"VO+Command+Enter", "Control-Option-Command-Return", "Start multiple selection in a list or table, and select each item"},
		{"VO+Command+F4", "Control-Option-Command-F4", "Deselect all items except the one in the VoiceOver cursor"},
		{"VO+Command+H", "Control-Option-Command-H", "Find the next heading"},
		{"VO+Command+Shift+K", "Control-Option-Shift-Command-K", "Find the previous color change"},
		{"VO+Command+}", "Control-Option-Command-Right Brace", "Create a window spot"},
		{"VO+Command+/", "Control-Option-Command-Slash", "Read additional content, when available"},
		{"VO+T", "Control-Option-T", "Speak text attributes"},
		{"VO+Shift+T", "Control-Option-Shift-T", "Read row and column numbers in a table"},
		{"VO+Fn+3", "Control-Option-Fn-3", "Hear a description of the item in the VoiceOver cursor, including the item's current state, such as whether a checkbox is selected, or the percent value of a slider"},
		{"VO+Fn+ArrowLeft", "Control-Option-Fn-Left Arrow", "Move to the top of the area (such as a window or text area) where the VoiceOver cursor is located, scrolling if necessary"},
		{"VO+Shift+Fn+ArrowRight", "Control-Option-Shift-Fn-Right Arrow", "Move to the bottom of the visible area (such as a window or text area) where the VoiceOver cursor is located"},
		{"VO+Command+Fn+ArrowLeft", "Control-Option-Command-Fn-Left Arrow", "Move to the top of a window, the first item in the Dock, or the first item on your desktop, depending on your location"},
		{"VO+Shift+Fn+ArrowDown", "Control-Option-Shift-Fn-Down Arrow", "Read the next paragraph"},
		{"VO+K", "Control-Option-K", "Start keyboard help"},
		{"VO+H", "Control-Option-H", "Open the VoiceOver Help menu"},
		{"VO+Shift+F", "Control-Option-Shift-F", "Open the Find Commands menu"},
		{"VO+N", "Control-Option-N", "Open the Notifications menu"},
		{"VO+;", "Control-Option-Semicolon", "Lock and unlock the VoiceOver modifier"},
		{"VO+Semicolon", "Control-Option-Semicolon", "Lock and unlock the VoiceOver modifier"},
		{"VO+Command+Shift+Z", "Control-Option-Shift-Command-Z", ""},
		// Drag and drop (vo14056): VO-Less Than / Greater Than are
		// Shift-Comma / Shift-Period.
		{"VO+Comma", "Control-Option-Comma", "Mark an item for drag and drop"},
		{"VO+,", "Control-Option-Comma", "Mark an item for drag and drop"},
		{"VO+Period", "Control-Option-Period", "Drop the marked item on the cursor location"},
		{"VO+.", "Control-Option-Period", "Drop the marked item on the cursor location"},
		{"VO+<", "Control-Option-Less Than", "Drop the marked item in front of the cursor location"},
		{"VO+Shift+Comma", "Control-Option-Shift-Comma", "Drop the marked item in front of the cursor location"},
		{"VO+>", "Control-Option-Greater Than", "Drop the marked item after the cursor location"},
		{"VO+Shift+Period", "Control-Option-Shift-Period", "Drop the marked item after the cursor location"},
		{"VO+Command+Comma", "Control-Option-Command-Comma", ""},
		{"ArrowRight", "Right Arrow", ""},
		{"Control+a", "Control-A", ""},
	} {
		k := parseKey(c.key)
		if got := voKeyName(k); got != c.name {
			t.Errorf("voKeyName(%s) = %q, want %q", c.key, got, c.name)
		}
		if got := voCommandDoc(k); got != c.doc {
			t.Errorf("voCommandDoc(%s) = %q, want %q", c.key, got, c.doc)
		}
	}
	// Every command in the table is a VO key with its own description, and
	// the Commands menu lists each under one of Apple's categories. A key
	// listed again (another command while interacting with a control) is so
	// under another category, and keyboard help says its first.
	seen := map[string]bool{}
	first := map[string]bool{}
	doubles := map[string]bool{}
	unbound := 0
	for _, c := range voAllCommands() {
		if c.key == "" {
			// Apple binds no key to Move to Next / Previous Section
			// (vo35709, under Navigation), Drop Marked Item (vo14056,
			// under Interaction), the Read All fast forward and rewind
			// (vo2706, under Text), Toggle announcements for web region
			// (vo27972) or Toggle Web Navigation DOM or Group (vo2711,
			// vo28035; under Web): the Commands menu lists them under
			// their categories, by their descriptions alone, in that order.
			want := []voCommand{{"", "Navigation", "Move to Next Section"}, {"", "Navigation", "Move to Previous Section"}, {"", "Interaction", "Drop Marked Item"},
				{"", "Text", "Fast forward during Read All"}, {"", "Text", "Rewind during Read All"}, {"", "Web", "Toggle announcements for web region"}, {"", "Web", "Toggle Web Navigation DOM or Group"}}
			unbound++
			if unbound > len(want) || c != want[unbound-1] {
				t.Errorf("unbound command %+v", c)
			}
			if it := voCommandItem(c); it.text != c.desc || it.key != "" {
				t.Errorf("unbound command's item %+v", it)
			}
			continue
		}
		if _, double := voDoubleOf(c.key); double {
			// A key pressed twice: its own command, never its single press's.
			if c.key == "VO+H+H" && !voDoubleH(c.key) {
				t.Error("VO+H+H isn't VO-H-H")
			}
			// A table command (VO-C-C) is the key's on a table cell.
			if got, ok := voDoubleCommandIn(c.key, voTableCommands[c.desc]); !ok || got != c {
				t.Errorf("voDoubleCommand(%s) = %+v, %v", c.key, got, ok)
			}
			if voCommandDoc(parseKey(c.key)) == c.desc {
				t.Errorf("%s: keyboard help gives the double press's command for one press", c.key)
			}
			doubles[c.key] = true
			continue
		}
		id := voCommandID(parseKey(c.key))
		if k := parseKey(c.key); !k.vo || (!first[id] && voCommandDoc(k) != c.desc) {
			t.Errorf("%s: vo %v, doc %q, want %q", c.key, k.vo, voCommandDoc(k), c.desc)
		}
		first[id] = true
		if seen[id+" "+c.category] {
			t.Errorf("%s: bound twice under %s", c.key, c.category)
		} else {
			seen[id+" "+c.category] = true
		}
		if !slices.Contains(voCommandCategories, c.category) {
			t.Errorf("%s: category %q", c.key, c.category)
		}
	}
	if unbound != 7 {
		t.Errorf("%d commands without a key, want Move to Next / Previous Section, Drop Marked Item, Fast forward / Rewind during Read All, Toggle announcements for web region and Toggle Web Navigation DOM or Group alone", unbound)
	}
	if len(voFindCommands()) != 2*len(voFindKeys) {
		t.Errorf("the Find Commands menu has %d commands, want %d", len(voFindCommands()), 2*len(voFindKeys))
	}
	if !voDoubleH("vo+h+h") || voDoubleH("VO+H") {
		t.Error("voDoubleH")
	}
	for _, k := range []string{"VO+H+H", "VO+Fn+F1+F1", "VO+Fn+F2+F2", "VO+Fn+Command+F2+F2", "VO+Fn+Command+F3+F3", "VO+Fn+F4+F4", "VO+Fn+F5+F5", "VO+Fn+F5+F5+F5", "VO+M+M", "VO+X+X",
		"VO+Fn+F7+F7", "VO+Fn+F7+F7+F7", "VO+W+W", "VO+W+W+W", "VO+C+C", "VO+Fn+F3+F3", "VO+Shift+Space+Space", "VO+R+R", "VO+Shift+T+T"} {
		if !doubles[k] {
			t.Errorf("the Commands menu lacks %s", k)
		}
	}
	// A double written another way is the same command; a key that isn't one,
	// or a double the table has no command for, is none.
	if c, ok := voDoubleCommand("VO+Command+Fn+2+2"); !ok || c.key != "VO+Fn+Command+F2+F2" {
		t.Errorf("voDoubleCommand(VO+Command+Fn+2+2) = %+v, %v", c, ok)
	}
	for _, s := range []string{"VO+Fn+F2", "VO+Fn+F6+F6", "VO+Fn+F5+F5+F5+F5", "VO+Fn+F4+F4+F4", "VO+Command++", "VO+M"} {
		if c, ok := voDoubleCommand(s); ok {
			t.Errorf("voDoubleCommand(%s) = %+v", s, c)
		}
	}
	// The Orientation category follows Apple's orientation table (cpvokys03),
	// in its order; VO-Fn-F7 stays a general command.
	var orientation []string
	for _, c := range voAllCommands() {
		if c.category == "Orientation" {
			orientation = append(orientation, c.key)
		}
	}
	if want := []string{"VO+Fn+F1", "VO+Fn+F1+F1", "VO+Fn+F2", "VO+Fn+F2+F2", "VO+Fn+Command+F2", "VO+Fn+Command+F2+F2",
		"VO+Fn+F3", "VO+Fn+Command+F3", "VO+Fn+Command+F3+F3", "VO+Fn+F4", "VO+Fn+F4+F4", "VO+Fn+F5", "VO+Fn+F5+F5", "VO+Fn+F5+F5+F5", "VO+Fn+F6", "VO+A", "VO+Shift+W", "VO+Z", "VO+Shift+C", "VO+Shift+Z"}; !reflect.DeepEqual(orientation, want) {
		t.Errorf("Orientation %q, want %q", orientation, want)
	}
	if !slices.Contains(voCommandCategories, "Orientation") {
		t.Error("the Commands menu has no Orientation category")
	}
	if !slices.Contains(voAllCommands(), voCommand{"VO+Fn+F7", "General", "Read the current date and time"}) {
		t.Error("VO+Fn+F7 left General")
	}
	// Every key that leaves the browser has Apple's description.
	for k := range voOSKeys {
		if voCommandDoc(parseKey(k)) == "" {
			t.Errorf("%s: no description", k)
		}
	}
	// VO-Shift-R opens the image recognition menu (macOS 27): its name and
	// first item; ArrowDown moves; Screen Description and Ask About Image
	// aren't simulated, say nothing and close the menu.
	for _, c := range []struct {
		downs int
		want  string
	}{{1, "Screen Description isn't simulated"}, {2, "Ask About Image isn't simulated"}} {
		ra := &announcer{vo: &voState{}}
		if ok, msg, err := voOpenRecognition(ra); !ok || err != nil || msg == nil || !strings.Contains(*msg, "opened its image recognition menu (3 items") {
			t.Fatalf("voOpenRecognition: %v, %v, %v", ok, msg, err)
		}
		if got := saidTexts(ra.said); !reflect.DeepEqual(got, []string{"Image Recognition", "Image Description"}) {
			t.Errorf("VO+Shift+R said %q", got)
		}
		if got := voMenuName(ra.vo.menu); got != "VoiceOver's image recognition menu" {
			t.Errorf("voMenuName = %q", got)
		}
		ra.said = nil
		for range c.downs {
			if _, err := voMenuKey(ra, parseKey("ArrowDown")); err != nil {
				t.Fatal(err)
			}
		}
		if got := saidTexts(ra.said); len(got) != c.downs || got[0] != "Screen Description" || got[len(got)-1] != voWords[voRecognitionItems[c.downs]] {
			t.Errorf("ArrowDown ×%d said %q", c.downs, got)
		}
		ra.said = nil
		msg, err := voMenuKey(ra, parseKey("Enter"))
		if err != nil || ra.vo.menu != nil || !strings.Contains(msg, c.want) || !strings.Contains(msg, "Apple Intelligence") || len(ra.said) != 0 {
			t.Errorf("Enter on item %d: %q, %v, menu %v, said %+v", c.downs+1, msg, err, ra.vo.menu, ra.said)
		}
	}
	// VoiceOver Utility's Commands > Quick Nav options (voquicknav.go).
	// "Left and right arrow keys": the default toggles arrow-key Quick Nav,
	// saying "Quick Nav on" / "Quick Nav off", as before.
	lr := func(v preset.VoiceOverQuickNavLeftRight, arrows, single, tone bool) *announcer {
		return &announcer{vo: &voState{arrows: arrows, single: single}, voQuickNav: voQuickNavSettings{leftRight: v, tone: tone}}
	}
	lrPress := func(a *announcer) (bool, string) {
		a.said = nil
		ok, msg, err := voQuickNavKey(a, parseKey("ArrowLeft+ArrowRight"), "Left+Right")
		if err != nil {
			t.Fatal(err)
		}
		if msg == nil {
			return ok, ""
		}
		return ok, *msg
	}
	for _, v := range []preset.VoiceOverQuickNavLeftRight{"", preset.VoiceOverLeftRightArrow} {
		a := lr(v, false, true, false)
		if ok, msg := lrPress(a); !ok || !a.vo.arrows || !a.vo.single || !strings.HasPrefix(msg, "VoiceOver turned arrow-key Quick Nav on") ||
			!reflect.DeepEqual(saidTexts(a.said), []string{"Quick Nav on"}) || !a.said[0].Own {
			t.Errorf("Left+Right at %q: %v %q, arrows %v single %v, said %+v", v, ok, msg, a.vo.arrows, a.vo.single, a.said)
		}
		if ok, msg := lrPress(a); !ok || a.vo.arrows || !a.vo.single || msg != "VoiceOver turned arrow-key Quick Nav off: the arrow keys reach the page again." ||
			!reflect.DeepEqual(saidTexts(a.said), []string{"Quick Nav off"}) {
			t.Errorf("Left+Right again at %q: %v %q, said %+v", v, ok, msg, a.said)
		}
	}
	// "single" toggles single-key Quick Nav, as VO+Q does, arrow-key Quick
	// Nav left alone.
	sa := lr(preset.VoiceOverLeftRightSingle, true, false, false)
	if ok, msg := lrPress(sa); !ok || !sa.vo.arrows || !sa.vo.single || !strings.HasPrefix(msg, "VoiceOver turned single-key Quick Nav on") ||
		!reflect.DeepEqual(saidTexts(sa.said), []string{"Single-Key Quick Nav on"}) {
		t.Errorf("Left+Right at single: %v %q, arrows %v single %v, said %+v", ok, msg, sa.vo.arrows, sa.vo.single, sa.said)
	}
	if ok, _ := lrPress(sa); !ok || sa.vo.single || !sa.vo.arrows || !reflect.DeepEqual(saidTexts(sa.said), []string{"Single-Key Quick Nav off"}) {
		t.Errorf("Left+Right again at single: single %v, said %+v", sa.vo.single, sa.said)
	}
	// "both" turns both on together, and both off while either is on.
	ba := lr(preset.VoiceOverLeftRightBoth, false, false, false)
	if ok, msg := lrPress(ba); !ok || !ba.vo.arrows || !ba.vo.single || !strings.Contains(msg, "arrow-key and single-key Quick Nav on") ||
		!reflect.DeepEqual(saidTexts(ba.said), []string{"Quick Nav on"}) {
		t.Errorf("Left+Right at both: %v %q, said %+v", ok, msg, ba.said)
	}
	ba.vo.single = false
	if ok, msg := lrPress(ba); !ok || ba.vo.arrows || ba.vo.single || !strings.Contains(msg, "arrow-key and single-key Quick Nav off") ||
		!reflect.DeepEqual(saidTexts(ba.said), []string{"Quick Nav off"}) {
		t.Errorf("Left+Right at both, arrows on: %v %q, said %+v", ok, msg, ba.said)
	}
	// "nothing": with arrow-key Quick Nav off the arrows reach the page;
	// with it on they are its keys, which have no command together.
	na := lr(preset.VoiceOverLeftRightNothing, false, true, false)
	if ok, msg := lrPress(na); ok || msg != "" || na.vo.arrows || !na.vo.single || len(na.said) != 0 {
		t.Errorf("Left+Right at nothing: %v %q, arrows %v, said %+v", ok, msg, na.vo.arrows, na.said)
	}
	na.vo.arrows = true
	if ok, msg := lrPress(na); !ok || msg != "VoiceOver does nothing with these arrows together." || !na.vo.arrows || len(na.said) != 0 {
		t.Errorf("Left+Right at nothing, arrow-key Quick Nav on: %v %q, said %+v", ok, msg, na.said)
	}
	// The Commands menu's and keyboard help's Left+Right follows it.
	for v, want := range map[preset.VoiceOverQuickNavLeftRight]string{
		"": "Turn arrow-key Quick Nav on or off", preset.VoiceOverLeftRightSingle: "Turn single-key Quick Nav on or off",
		preset.VoiceOverLeftRightBoth: "Turn arrow-key and single-key Quick Nav on or off", preset.VoiceOverLeftRightNothing: "",
	} {
		a := lr(v, true, false, false)
		if got := voQuickNavDoc(a, parseKey("ArrowLeft+ArrowRight"), "Left+Right"); got != want {
			t.Errorf("keyboard help on Left+Right at %q: %q, want %q", v, got, want)
		}
		if got := voQuickNavDoc(a, parseKey("ArrowDown+ArrowUp"), "Down+Up"); got != "Perform the default action on the item in the VoiceOver cursor" {
			t.Errorf("keyboard help on Up+Down at %q: %q", v, got)
		}
	}
	// "When toggling Quick Nav" at Play Tone: VO+Q, VO+Shift+Q and
	// Left+Right play the tones in place of the words; they are sounds,
	// which "Mute sound effects" mutes.
	ta := lr("", false, false, true)
	voToggleSingle(ta)
	voToggleArrows(ta)
	lrPress(ta)
	voToggleSingle(ta)
	if got := saidTexts(ta.said); !reflect.DeepEqual(got, []string{"(sound: quick nav off)", "(sound: quick nav off)"}) {
		t.Errorf("toggling Quick Nav with the tone: said %q", got)
	}
	ta.said = nil
	msg := voToggleSingle(ta)
	if got := ta.said; len(got) != 1 || got[0].Text != voWords["quickNavOnTone"] || got[0].Own || !voSoundEffect(got[0]) ||
		!strings.HasPrefix(msg, "VoiceOver turned single-key Quick Nav on") || len(muteVoiceOverSounds(got)) != 0 {
		t.Errorf("VO+Q with the tone: %q, said %+v", msg, got)
	}
	// "Always allow typing in text fields": on (the default), single-key
	// Quick Nav leaves a focused text field's characters to it; off, they
	// are Quick Nav's there too, unless VoiceOver is interacting with the
	// field. Arrows and Chrome's own fields are unaffected.
	editable := &preset.FocusedElement{NodeID: 7, Role: ptrStr("textbox")}
	editable.Editable = true
	fpage := &fakePage{url: "http://x/form"}
	for _, c := range []struct {
		name        string
		off, interx bool
		types       bool
	}{
		{"typing always allowed", false, false, true},
		{"typing not always allowed", true, false, false},
		{"typing not always allowed, interacting", true, true, true},
	} {
		a := &announcer{last: editable, page: fpage, vo: &voState{single: true}, voQuickNav: voQuickNavSettings{typingOff: c.off}}
		if c.interx {
			cur := voCursorOf(a)
			cur.item, cur.control, cur.backend = "5", "5", 7
		}
		if got := voTypesInField(a); got != c.types {
			t.Errorf("%s: field takes the letters %v, want %v", c.name, got, c.types)
		}
		if got := voQuickNavDoc(a, parseKey("h"), "") != ""; got == c.types {
			t.Errorf("%s: keyboard help describes h as Quick Nav's: %v", c.name, got)
		}
	}
	if voTypesInField(&announcer{last: &preset.FocusedElement{Role: ptrStr("button")}, vo: &voState{single: true}, voQuickNav: voQuickNavSettings{typingOff: true}}) {
		t.Error("voTypesInField on a button")
	}
	if !voTypesInField(&announcer{nvda: &nvdaState{omnibox: &omnibox{}}, vo: &voState{single: true}, voQuickNav: voQuickNavSettings{typingOff: true}}) {
		t.Error("typing not always allowed: Chrome's address bar no longer takes the letters")
	}
	off := &announcer{vo: &voState{}, voQuickNav: voQuickNavSettings{typingOff: true}}
	wantText := "VoiceOver turned single-key Quick Nav on: unless NVDA's browse mode takes them, letters (b next button, h heading, 1-6 heading level, l link, w landmark, r text field, c form control, i image, s static text, …; with Shift, the previous one) are VoiceOver's, in a text field too unless VoiceOver is interacting with it (VO+Shift+ArrowDown; typing isn't always allowed in text fields here) and don't reach the page; in a role=\"application\" they still do, unless VoiceOver always allows keyboard commands to navigate websites."
	if got := voToggleSingle(off); got != wantText {
		t.Errorf("voToggleSingle with typing not always allowed:\n got %q\nwant %q", got, wantText)
	}
}

// saidTexts is the text of each announcement in said.
func saidTexts(said []preset.Announcement) []string {
	var out []string
	for _, s := range said {
		out = append(out, s.Text)
	}
	return out
}

// The Commands menu lists Quick Nav's arrow-key and single-key commands
// under Quick Nav, after General, only while that Quick Nav is on (Apple's
// vo27943); each is a key Quick Nav takes, never a VO key.
func TestVoiceOverQuickNavCommands(t *testing.T) {
	if got := voQuickNavCommands(false, false); len(got) != 0 {
		t.Errorf("Quick Nav off: %+v", got)
	}
	if cats := voCommandsCategories(false, false); slices.Contains(cats, voQuickNavCategory) || !reflect.DeepEqual(cats, voCommandCategories) {
		t.Errorf("Quick Nav off: categories %q", cats)
	}
	for _, on := range [][2]bool{{true, false}, {false, true}, {true, true}} {
		if cats := voCommandsCategories(on[0], on[1]); len(cats) != len(voCommandCategories)+1 || cats[0] != "General" || cats[1] != voQuickNavCategory {
			t.Errorf("Quick Nav %v: categories %q", on, cats)
		}
	}
	if slices.Contains(voCommandCategories, voQuickNavCategory) {
		t.Error("voCommandsCategories changed voCommandCategories")
	}
	texts := func(cs []voCommand) []string {
		var out []string
		for _, c := range cs {
			if c.category != voQuickNavCategory {
				t.Errorf("%s: category %q", c.key, c.category)
			}
			k := parseKey(c.key)
			if k.vo || (arrowChord(c.key) == "" && !voQuickNavArrow(k) && !k.isChar()) {
				t.Errorf("%s: not a Quick Nav key", c.key)
			}
			out = append(out, voCommandItem(c).text)
		}
		return out
	}
	arrows := texts(voQuickNavCommands(true, false))
	for _, want := range []string{"Move around the screen, Right Arrow", "Move to next item without interacting with groups, Shift-Right Arrow",
		"Perform the default action on the item in the VoiceOver cursor, Down Arrow-Up Arrow", "Start interacting with an item, Right Arrow-Down Arrow",
		"Stop interacting with an item, Left Arrow-Down Arrow", "Go to the previous category, Left Arrow-Up Arrow",
		"Go to the next category, Right Arrow-Up Arrow", "Navigate items in the current category, Down Arrow", "Navigate items in the current category, Up Arrow"} {
		if !slices.Contains(arrows, want) {
			t.Errorf("arrow-key Quick Nav lacks %q: %q", want, arrows)
		}
	}
	if slices.ContainsFunc(arrows, func(s string) bool { return strings.HasPrefix(s, "Find ") }) {
		t.Errorf("arrow-key Quick Nav alone lists single keys: %q", arrows)
	}
	single := texts(voQuickNavCommands(false, true))
	for _, want := range []string{"Find the next heading, H", "Find the previous heading, Shift-H", "Find the next button, B",
		"Find the previous button, Shift-B", "Find the next landmark, W", "Find the next link, L", "Find the next color change, K",
		"Find the next item of the same type, M", "Find the previous item of the same type, Shift-M",
		"Find the next heading level 1, 1", "Find the previous heading level 6, Shift-6"} {
		if !slices.Contains(single, want) {
			t.Errorf("single-key Quick Nav lacks %q: %q", want, single)
		}
	}
	// M is single-key Quick Nav's item of the same type; VO+Command+M stays
	// the find command's heading of the same level.
	if slices.Contains(single, "Find the next heading of the same level, M") {
		t.Errorf("single-key Quick Nav's M is heading of the same level: %q", single)
	}
	if !slices.ContainsFunc(voFindCommands(), func(c voCommand) bool {
		return c.key == "VO+Command+M" && c.desc == "Find the next heading of the same level"
	}) {
		t.Errorf("VO+Command+M isn't heading of the same level: %+v", voFindCommands())
	}
	letters := map[string]bool{}
	for l := range voFindKeys {
		letters[l] = true
	}
	for l := range voSingleKeys {
		letters[l] = true
	}
	if want := 2 * (len(letters) + 6); len(single) != want { // each letter and heading level, next and previous
		t.Errorf("single-key Quick Nav has %d commands, want %d", len(single), want)
	}
	if slices.Contains(single, "Move around the screen, Right Arrow") {
		t.Error("single-key Quick Nav alone lists the arrows")
	}
	// "Left and right arrow keys" words ArrowLeft+ArrowRight's entry, and
	// "do nothing" leaves it out; the default keeps it as it was.
	for v, want := range map[preset.VoiceOverQuickNavLeftRight]string{
		"":                               "Turn arrow-key Quick Nav on or off, Left Arrow-Right Arrow",
		preset.VoiceOverLeftRightArrow:   "Turn arrow-key Quick Nav on or off, Left Arrow-Right Arrow",
		preset.VoiceOverLeftRightSingle:  "Turn single-key Quick Nav on or off, Left Arrow-Right Arrow",
		preset.VoiceOverLeftRightBoth:    "Turn arrow-key and single-key Quick Nav on or off, Left Arrow-Right Arrow",
		preset.VoiceOverLeftRightNothing: "",
	} {
		got := texts(voQuickNavCommandsFor(&announcer{voQuickNav: voQuickNavSettings{leftRight: v}}, true, true))
		has := slices.ContainsFunc(got, func(s string) bool { return strings.HasSuffix(s, ", Left Arrow-Right Arrow") })
		if want == "" && has || want != "" && !slices.Contains(got, want) {
			t.Errorf("Left and right arrow keys %q: Commands menu %q, want %q", v, got, want)
		}
		if want := len(voQuickNavCommands(true, true)); len(got) != want && v != preset.VoiceOverLeftRightNothing || v == preset.VoiceOverLeftRightNothing && len(got) != want-1 {
			t.Errorf("Left and right arrow keys %q: %d commands, built-in %d", v, len(got), want)
		}
	}
	if voQuickNavID(parseKey("!")) != voQuickNavID(parseKey("Shift+1")) || voQuickNavID(parseKey("H")) != voQuickNavID(parseKey("Shift+h")) {
		t.Error("voQuickNavID")
	}
}

// The window and app orientation commands and the keys that leave the
// browser, with keyboard help (VO+K) describing each in Apple's words, in
// any of the ways a caller may write the key.
func TestVoiceOverKeysOrientation(t *testing.T) {
	for _, c := range []struct{ key, id, name, doc string }{
		{"VO+Fn+F1", "vo+fn+f1", "Control-Option-Fn-F1", "Hear a summary of open apps"},
		{"VO+Fn+1", "vo+fn+f1", "Control-Option-Fn-1", "Hear a summary of open apps"},
		{"VO+Fn+F2", "vo+fn+f2", "Control-Option-Fn-F2", "Hear a summary of the current window"},
		{"VO+Fn+Command+F2", "vo+fn+cmd+f2", "Control-Option-Command-Fn-F2", "Hear the dimensions of the current window and the section of the screen where it's located"},
		{"VO+Command+Fn+2", "vo+fn+cmd+f2", "Control-Option-Command-Fn-2", "Hear the dimensions of the current window and the section of the screen where it's located"},
		{"VO+Shift+Fn+F2", "vo+fn+shift+f2", "Control-Option-Shift-Fn-F2", "Move the window containing the VoiceOver cursor to the front, making it the active window"},
		{"VO+Shift+Z", "vo+shift+z", "Control-Option-Shift-Z", "Save the last spoken phrase and the crash log to a file on the desktop for troubleshooting"},
		{"VO+Command+Escape", "vo+cmd+escape", "Control-Option-Command-Escape", "Close the current window or the selected desktop in Mission Control"},
		// The window and object keys (cpvokys07): Tilde is Shift-Grave Accent.
		{"VO+~", "vo+~", "Control-Option-Tilde", "Resize a window"},
		{"VO+Shift+`", "vo+shift+`", "Control-Option-Shift-Grave Accent", "Resize a window"},
		{"VO+Shift+Backquote", "vo+shift+backquote", "Control-Option-Shift-Grave Accent", "Resize a window"},
		{"VO+`", "vo+`", "Control-Option-Grave Accent", "Move a window"},
		{"VO+Backquote", "vo+backquote", "Control-Option-Grave Accent", "Move a window"},
		{"VO+Command+~", "vo+cmd+~", "Control-Option-Command-Tilde", "Resize an object"},
		{"VO+Command+Shift+`", "vo+shift+cmd+`", "Control-Option-Shift-Command-Grave Accent", "Resize an object"},
		{"VO+Command+`", "vo+cmd+`", "Control-Option-Command-Grave Accent", "Move an object"},
		{"VO+D", "vo+d", "Control-Option-D", "Move to the Dock"},
		{"VO+Shift+D", "vo+shift+d", "Control-Option-Shift-D", "Move to the desktop"},
		{"VO+M", "vo+m", "Control-Option-M", "Move to the menu bar"},
		{"VO+O", "vo+o", "Control-Option-O", "Open or close Notification Center"},
		{"VO+Shift+O", "vo+shift+o", "Control-Option-Shift-O", "Open or close Control Center"},
		{"VO+Shift+J", "vo+shift+j", "Control-Option-Shift-J", "Jump from the current location to any displayed input method or auto correction panel, and then jump back to the original location"},
		{"VO+Command+Backslash", "vo+cmd+backslash", "Control-Option-Command-Backslash", "Jump back to a parent folder"},
		{`VO+Command+\`, `vo+cmd+\`, "Control-Option-Command-Backslash", "Jump back to a parent folder"},
		{"VO+Shift+K", "vo+shift+k", "Control-Option-Shift-K", "Turn the option to control VoiceOver with Option keys on or off"},
		{"VO+Fn+F8", "vo+fn+f8", "Control-Option-Fn-F8", "Open VoiceOver Utility"},
		{"VO+Fn+8", "vo+fn+f8", "Control-Option-Fn-8", "Open VoiceOver Utility"},
		{"VO+Fn+Command+F8", "vo+fn+cmd+f8", "Control-Option-Command-Fn-F8", "Open the VoiceOver Tutorial"},
		{"VO+?", "vo+?", "Control-Option-Question Mark", "Open the VoiceOver User Guide"},
		{"VO+Shift+Slash", "vo+shift+slash", "Control-Option-Shift-Slash", "Open the VoiceOver User Guide"},
		{"VO+Shift+/", "vo+shift+/", "Control-Option-Shift-Slash", "Open the VoiceOver User Guide"},
	} {
		k := parseKey(c.key)
		if !k.vo || k.nvda {
			t.Errorf("%s: vo %v, nvda %v", c.key, k.vo, k.nvda)
		}
		if got := voGestureID(k); got != c.id {
			t.Errorf("%s: gesture %q, want %q", c.key, got, c.id)
		}
		if got := voKeyName(k); got != c.name {
			t.Errorf("voKeyName(%s) = %q, want %q", c.key, got, c.name)
		}
		if got := voCommandDoc(k); got != c.doc {
			t.Errorf("voCommandDoc(%s) = %q, want %q", c.key, got, c.doc)
		}
	}
	// VO+Slash keeps its own command; VO+Command+Slash too.
	if got := voCommandDoc(parseKey("VO+Slash")); got != "Create a custom label" {
		t.Errorf("voCommandDoc(VO+Slash) = %q", got)
	}
	if got := voCommandDoc(parseKey("VO+Command+Slash")); got != "Read additional content, when available" {
		t.Errorf("voCommandDoc(VO+Command+Slash) = %q", got)
	}

	// The keys that leave the browser say nothing; their result says so. VO-M
	// moves to Chrome's menu bar instead (vomenubar.go), and pressed again
	// goes to the status menus.
	a := &announcer{vo: &voState{}}
	for _, s := range []string{"VO+D", "VO+Shift+D", "VO+O", "VO+Shift+O", "VO+Shift+J", "VO+Command+Backslash", "VO+Fn+F8", "VO+Fn+8", "VO+Fn+Command+F8", "VO+?", "VO+Shift+Slash"} {
		k := parseKey(s)
		voCountRepeat(voCursorOf(a), k)
		msg, ok := voOSKey(a, k)
		if !ok || !strings.Contains(msg, "out of the browser") || !strings.Contains(msg, "isn't simulated") || !strings.Contains(msg, voCommandDoc(k)) {
			t.Errorf("voOSKey(%s) = %q, %v", s, msg, ok)
		}
		resetCursorRepeats(a)
	}
	voCountRepeat(voCursorOf(a), parseKey("VO+M"))
	if msg, ok := voOSKey(a, parseKey("VO+M")); !ok || !strings.Contains(msg, "moved to the menu bar") || a.vo.chromeMenu == nil || a.vo.chromeMenu.kind != ctxMenuBar {
		t.Errorf("VO+M: %q, %v, menu %v", msg, ok, a.vo.chromeMenu)
	}
	if got, want := voSaid(a), []string{"menu bar", "Apple", "menu bar item"}; !slices.Equal(got, want) {
		t.Errorf("VO+M said %q, want %q", got, want)
	}
	a.vo.chromeMenu, a.said = nil, nil
	voCountRepeat(voCursorOf(a), parseKey("VO+M"))
	if msg, ok := voOSKey(a, parseKey("VO+M")); !ok || !strings.Contains(msg, "status menus") || a.vo.chromeMenu != nil || len(a.said) != 0 {
		t.Errorf("VO+M twice: %q, %v", msg, ok)
	}
	resetCursorRepeats(a)
	// VO+Shift+K turns Option-key commands on or off (vocommands.go).
	for _, s := range []string{"VO+Fn+F2", "VO+Shift+Fn+F2", "VO+Shift+Z", "VO+Slash", "VO+Shift+M", "VO+J", "VO+Shift+K"} {
		if msg, ok := voOSKey(a, parseKey(s)); ok {
			t.Errorf("voOSKey(%s) = %q", s, msg)
		}
	}
	// VO+Command+Escape would close Chrome's only window (not simulated).
	if msg, ok, err := voOrientationKey(a, parseKey("VO+Command+Escape")); !ok || err != nil || msg == nil ||
		!strings.Contains(*msg, `VO+Command+Escape ("Close the current window or the selected desktop in Mission Control") would close Chrome's only window, ending the session, which isn't simulated`) ||
		!strings.Contains(*msg, "didn't reach the page or NVDA") {
		t.Errorf("voOrientationKey(VO+Command+Escape) = %v, %v, %v", msg, ok, err)
	}
	// Resizing or moving the window or an object isn't simulated either,
	// however the key is written.
	for in, want := range map[string]string{
		"VO+~":               `VO+~ ("Resize a window"): resizing Chrome's window by VoiceOver isn't simulated, so VoiceOver said nothing and its cursor stayed`,
		"VO+Shift+Backquote": `VO+~ ("Resize a window"): resizing Chrome's window by VoiceOver isn't simulated`,
		"VO+`":               `VO+` + "`" + ` ("Move a window"): moving Chrome's window by VoiceOver isn't simulated`,
		"VO+Command+~":       `VO+Command+~ ("Resize an object"): resizing an object by VoiceOver isn't simulated`,
		"VO+Command+`":       `VO+Command+` + "`" + ` ("Move an object"): moving an object by VoiceOver isn't simulated`,
	} {
		if msg, ok, err := voOrientationKey(a, parseKey(in)); !ok || err != nil || msg == nil ||
			!strings.Contains(*msg, want) || !strings.Contains(*msg, "didn't reach the page or NVDA") {
			t.Errorf("voOrientationKey(%s) = %v, %v, %v", in, msg, ok, err)
		}
	}
	if len(a.said) != 0 {
		t.Errorf("the keys said %+v", a.said)
	}
	// The window's count, one or more.
	if got := voWindowCount(1); got != "1 window" {
		t.Errorf("voWindowCount(1) = %q", got)
	}
	if got := voWindowCount(3); got != "3 windows" {
		t.Errorf("voWindowCount(3) = %q", got)
	}
	// Lengths in "Speak size and position in": inches by default (72 points
	// to the inch), millimetres (25.4 to the inch) or points, rounded to
	// two decimals (millimeters one, points whole), zeros trimmed, singular for 1.
	for _, c := range []struct {
		units preset.VoiceOverSizeUnits
		pt    float64
		want  string
	}{
		{"", 144, "2 inches"}, {"", 72, "1 inch"}, {"", 100, "1.39 inches"}, {"", 28, "0.39 inches"}, {"", 20, "0.28 inches"}, {"", 0, "0 inches"}, {"", 360, "5 inches"},
		{preset.VoiceOverSizeInches, 216, "3 inches"},
		{preset.VoiceOverSizeMillimeters, 200, "70.6 millimeters"}, {preset.VoiceOverSizeMillimeters, 3, "1.1 millimeters"}, {preset.VoiceOverSizeMillimeters, 72, "25.4 millimeters"}, {preset.VoiceOverSizeMillimeters, 4.8, "1.7 millimeters"},
		{preset.VoiceOverSizePoints, 199.6, "200 points"}, {preset.VoiceOverSizePoints, 1, "1 point"}, {preset.VoiceOverSizePoints, 0, "0 points"},
	} {
		u := &announcer{voAnnounce: voAnnounceSettings{sizeUnits: c.units}}
		if got := voLength(u, c.pt); got != c.want {
			t.Errorf("voLength(%q, %v) = %q, want %q", c.units, c.pt, got, c.want)
		}
	}
	u := &announcer{}
	if got, want := fmt.Sprintf(voWords["itemSize"], voLength(u, 216), voLength(u, 72)), "width 3 inches, height 1 inch"; got != want {
		t.Errorf("item size %q, want %q", got, want)
	}
	if got, want := fmt.Sprintf(voWords["pointerAt"], voLength(u, 144), voLength(u, 360)), "x 2 inches, y 5 inches"; got != want {
		t.Errorf("pointer %q, want %q", got, want)
	}
	if got, want := fmt.Sprintf(voWords["insertionPoint"], voLength(u, 144), voLength(u, 360), "edit text"), "Insertion point is 2 inches right, 5 inches down from top-left corner of edit text"; got != want {
		t.Errorf("insertion point %q, want Apple's %q", got, want)
	}
	// The Window and Application Choosers: named in results, typing filters,
	// Return keeps the window, saying nothing.
	m := &voMenu{chooser: true, system: true, lists: []voList{{name: "Window Chooser", items: []voItem{{node: -1, text: "VO Keys", name: "VO Keys"}}}}}
	a.vo.menu = m
	voFilter(m)
	if got := voMenuName(m); got != "VoiceOver's Window Chooser" {
		t.Errorf("voMenuName = %q", got)
	}
	if msg := voTypeRune(a, m, voMenuName(m), "z"); m.sel >= 0 || !strings.Contains(msg, "no item matches") {
		t.Errorf("typing z: %q, selection %d", msg, m.sel)
	}
	if _, err := voMenuKey(a, parseKey("Backspace")); err != nil || m.sel != 0 || len(a.said) != 1 || a.said[0].Text != "VO Keys" {
		t.Errorf("Backspace: %v, selection %d, said %+v", err, m.sel, a.said)
	}
	a.said = nil
	msg, err := voMenuKey(a, parseKey("Enter"))
	if err != nil || a.vo.menu != nil || !strings.Contains(msg, `"VO Keys" is the active one already`) {
		t.Errorf("Enter: %q, %v, menu %v", msg, err, a.vo.menu)
	}
	if len(a.said) != 0 {
		t.Errorf("Enter said %+v", a.said)
	}
	app := &voMenu{chooser: true, system: true, lists: []voList{{name: "Application Chooser"}}}
	if got := voMenuName(app); got != "VoiceOver's Application Chooser" {
		t.Errorf("voMenuName = %q", got)
	}
}

// resetCursorRepeats forgets a's last VO key, as another action does.
func resetCursorRepeats(a *announcer) {
	cur := voCursorOf(a)
	cur.lastKey, cur.repeats = "", 0
}

// VO-Shift-I's statistics are the webpage summary: every rotor list with
// items, in the rotor's order.
func TestVoPageStatistics(t *testing.T) {
	lists := []voList{
		{name: "Headings", items: make([]voItem, 3)}, {name: "Links", items: make([]voItem, 12)},
		{name: "Window Spots", items: make([]voItem, 9)}, {name: "Form Controls", items: make([]voItem, 2)}, {name: "Tables"},
		{name: "Landmarks", items: make([]voItem, 4)},
		{name: "Web Spots", items: make([]voItem, 1)}, {name: "Static Text", items: make([]voItem, 5)},
		{name: "Checkboxes", items: make([]voItem, 2)},
	}
	if got, want := voPageSummary("Shop", lists), "The Shop page has 3 headers 12 links 9 window spots 2 form controls 4 landmarks 1 web spot 5 static text 2 checkboxes"; got != want {
		t.Errorf("statistics %q, want %q", got, want)
	}
	empty := []voList{{name: "Headings"}, {name: "Links"}, {name: "Tables"}}
	if got, want := voPageSummary("Shop", empty), "The Shop page has"; got != want {
		t.Errorf("statistics of nothing %q, want %q", got, want)
	}
	if got := voPageSummary("Shop", nil); got != "" {
		t.Errorf("statistics with no rotor lists %q, want nothing", got)
	}
	// Every list has its words.
	for _, name := range preset.VoiceOverRotorListsAll() {
		if _, ok := voSummaryWords[name]; !ok {
			t.Errorf("no summary words for %s", name)
		}
	}
}

// The rotor shows the Web Rotor setting's lists, in its order (the default
// without one), and every list it may name has a definition.
func TestVoRotorEnabled(t *testing.T) {
	if got := voRotorEnabled(nil); !slices.Equal(got, preset.VoiceOverRotorDefault()) {
		t.Errorf("default rotor %q", got)
	}
	for _, l := range preset.VoiceOverRotorDefault() {
		if l == preset.VoiceOverRotorImages || l == preset.VoiceOverRotorVisitedLinks || l == preset.VoiceOverRotorLiveRegions {
			t.Errorf("%q is on by default", l)
		}
	}
	// Live Regions can be chosen (Apple doesn't say whether it is on by
	// default: left out of the default list).
	if !slices.Contains(preset.VoiceOverRotorListsAll(), preset.VoiceOverRotorLiveRegions) {
		t.Error("Live Regions can't be chosen")
	}
	set := []preset.VoiceOverRotorList{preset.VoiceOverRotorImages, preset.VoiceOverRotorHeadings}
	if got := voRotorEnabled(&announcer{voWeb: voWebSettings{rotor: set}}); !slices.Equal(got, set) {
		t.Errorf("rotor set to %q: %q", set, got)
	}
	for _, l := range preset.VoiceOverRotorListsAll() {
		if def, ok := voRotorLists[l]; !ok || def.name != l || (def.match == nil && def.node == nil) == !def.text || (def.node == nil && def.item != nil) {
			t.Errorf("list %q: definition %+v", l, def)
		}
	}
	// Headings stays first and Window Spots sits just after Links (Apple's
	// summary example: "52 links 8 window spots 1 form control"); they hold
	// the user's web spots, Window Spots in the page's order.
	if d := preset.VoiceOverRotorDefault(); d[0] != preset.VoiceOverRotorHeadings || slices.Index(d, preset.VoiceOverRotorWindowSpots) != slices.Index(d, preset.VoiceOverRotorLinks)+1 {
		t.Errorf("default rotor %q, want Headings first and Window Spots just after Links", d)
	}
	if s := voRotorLists[preset.VoiceOverRotorWindowSpots].spots; s != voSpotsInOrder {
		t.Errorf("Window Spots holds the web spots %v, want in the page's order", s)
	}
	if s := voRotorLists[preset.VoiceOverRotorWebSpots].spots; s != voSpotsFirst {
		t.Errorf("Web Spots holds the web spots %v, want first", s)
	}
	// Non-Visited Links mirrors Visited Links; Auto Web Spots is the auto web
	// spots alone; Lines is a text list, one item per drawn line.
	nonVisited := voRotorLists[preset.VoiceOverRotorNonVisitedLinks].match
	visited := preset.BrowseField{Role: "link"}
	visited.Visited = true
	if !nonVisited(preset.BrowseField{Role: "link"}) || nonVisited(visited) || nonVisited(preset.BrowseField{Role: "button"}) {
		t.Error("Non-Visited Links doesn't match the links not visited alone")
	}
	auto := voRotorLists[preset.VoiceOverRotorAutoWebSpots]
	if auto.spots != voNoSpots || !auto.match(preset.BrowseField{Role: "heading"}) || auto.match(preset.BrowseField{Role: "link"}) {
		t.Errorf("Auto Web Spots %+v, want the auto web spots without the user's", auto)
	}
	if l := voRotorLists[preset.VoiceOverRotorLines]; !l.text || !l.lines {
		t.Errorf("Lines %+v, want a text list by line", l)
	}
	// Headings, Links, Landmarks and Form Controls match as Chromium's
	// heading, link, landmark and control search predicates.
	field := func(role, name string) preset.BrowseField { return preset.BrowseField{Role: role, Name: name} }
	headings := voRotorLists[preset.VoiceOverRotorHeadings].match
	if !headings(field("heading", "")) || !headings(field("doc-subtitle", "")) || headings(field("paragraph", "")) {
		t.Error("Headings doesn't match ui::IsHeading")
	}
	links := voRotorLists[preset.VoiceOverRotorLinks].match
	for _, r := range []string{"link", "doc-backlink", "doc-biblioref", "doc-glossref", "doc-noteref"} {
		if !links(field(r, "")) {
			t.Errorf("Links doesn't list a %s", r)
		}
	}
	if links(field("button", "")) || nonVisited(field("doc-noteref", "")) {
		t.Error("Links lists a button, or Non-Visited Links a doc-noteref")
	}
	landmarks := voRotorLists[preset.VoiceOverRotorLandmarks].match
	for _, f := range []preset.BrowseField{field("application", ""), field("article", ""), field("form", ""), field("region", "News"), field("banner", ""), field("main", "")} {
		if !landmarks(f) {
			t.Errorf("Landmarks doesn't list %+v", f)
		}
	}
	for _, f := range []preset.BrowseField{field("region", ""), field("sectionheader", ""), field("group", "Tools")} {
		if landmarks(f) {
			t.Errorf("Landmarks lists %+v", f)
		}
	}
	// The cursor's landmarks and the auto web spots keep a form with a name alone.
	if voLandmark(field("form", "")) || voLandmark(field("article", "")) || voAutoWebSpot(field("form", "")) {
		t.Error("an unnamed form or an article is a landmark to the cursor")
	}
	controls := voRotorLists[preset.VoiceOverRotorFormControls]
	node := func(f preset.BrowseField, focusable bool) vbufNode {
		var ax cdpAXNode
		if focusable {
			ax = withAXProp(t, ax, "focusable", true)
		}
		return vbufNode{field: f, ax: ax}
	}
	color := field("button", "")
	color.ChromeRole = "ColorWell"
	buf := &vbuf{nodes: []vbufNode{
		node(field("tab", ""), false), node(field("menuitem", ""), false), node(field("scrollbar", ""), false),
		node(field("tree", ""), false), node(field("treeitem", ""), false), node(field("treegrid", ""), false),
		node(color, false), node(field("generic", ""), true), node(field("heading", ""), true),
		node(field("generic", ""), false), node(field("link", ""), true), node(field("doc-noteref", ""), true),
		node(field("iframe", ""), true), node(field("RootWebArea", ""), true), node(field("paragraph", ""), false),
	}}
	for n := range buf.nodes {
		if got, want := voRotorMatches(buf, n, controls), n < 9; got != want {
			t.Errorf("Form Controls lists %+v (focusable %v): %v, want %v", buf.nodes[n].field, axBool(buf.nodes[n].ax, "focusable"), got, want)
		}
	}
	// Lists and Images, which VO+Command+X and G match with, are Chromium's
	// IsList and IsImageOrVideo; single-key B is the Buttons list's test
	// (AccessibilityButtonPredicate), a switch included.
	chrome := func(role, chromeRole string) preset.BrowseField {
		return preset.BrowseField{Role: role, ChromeRole: chromeRole}
	}
	lists := voRotorLists[preset.VoiceOverRotorLists].match
	for _, f := range []preset.BrowseField{field("list", ""), field("listbox", ""), field("doc-bibliography", ""), chrome("", "DescriptionList")} {
		if !lists(f) || !voIsList(f) {
			t.Errorf("Lists doesn't list %+v", f)
		}
	}
	if lists(field("listitem", "")) {
		t.Error("Lists lists a list item")
	}
	for _, f := range []preset.BrowseField{field("image", ""), chrome("generic", "Video"), chrome("generic", "Canvas"), chrome("", voSvgRole)} {
		if !voGraphic(f) || !voRotorLists[preset.VoiceOverRotorImages].match(f) {
			t.Errorf("Images doesn't list %+v", f)
		}
	}
	buttons := voRotorLists[preset.VoiceOverRotorButtons].match
	for _, r := range []string{"button", "switch"} {
		if !voSingleKeys["b"].match(field(r, "")) || !buttons(field(r, "")) {
			t.Errorf("single-key B or Buttons doesn't find a %s", r)
		}
	}
	if voSingleKeys["b"].match(field("checkbox", "")) {
		t.Error("single-key B finds a checkbox")
	}
	for _, l := range []preset.VoiceOverRotorList{preset.VoiceOverRotorNonVisitedLinks, preset.VoiceOverRotorAutoWebSpots, preset.VoiceOverRotorLines} {
		if slices.Contains(preset.VoiceOverRotorDefault(), l) {
			t.Errorf("%q is on by default", l)
		}
	}
}

// VO+Command+B, I and U match as Chrome's text style predicates
// (HasTextStyle): each item the cursor stops on whose own style has the
// flag, an element (a bold heading) from its computed style, text from its
// formatting, each of two adjacent bold runs too; not an element or text the
// cursor doesn't stop on (a heading's own text), nor one without the style.
func TestVoHasTextStyle(t *testing.T) {
	nodes := []cdpAXNode{
		axn("1", "", "RootWebArea", true, "", "2", "3", "7", "9"),
		axn("2", "1", "paragraph", false, "", "21"),
		axn("21", "2", "StaticText", true, "Plain start"),
		axn("3", "1", "heading", false, "Mid", "31"),
		axn("31", "3", "StaticText", true, "Mid"),
		axn("7", "1", "paragraph", false, "", "71", "72", "73", "74"),
		axn("71", "7", "StaticText", true, "One"),
		axn("72", "7", "StaticText", true, " "),
		axn("73", "7", "StaticText", true, "Two"),
		axn("74", "7", "StaticText", true, "soft"),
		axn("9", "1", "link", false, "Go", "91"),
		axn("91", "9", "StaticText", true, "Go"),
	}
	id := map[string]int{}
	for i := range nodes {
		nodes[i].BackendNodeID = i + 1
		id[nodes[i].NodeID] = i + 1
	}
	bold, italic, under := preset.TextFormat{Bold: true}, preset.TextFormat{Italic: true}, preset.TextFormat{Underline: true}
	formats := map[int]preset.TextFormat{
		id["21"]: {}, id["31"]: bold, id["71"]: bold, id["72"]: bold, id["73"]: bold, id["74"]: italic, id["91"]: under,
	}
	els := map[int]preset.TextFormat{id["2"]: {}, id["3"]: bold, id["7"]: {}, id["9"]: under}
	for k, f := range formats { // a text node's style is its parent's, from the same reader
		els[k] = f
	}
	buf := vbufFromNodesFor(nodes, pageDOM{formats: formats}, nil, false, true)
	found := func(name string) []string {
		var out []string
		for _, n := range buf.order {
			if voHasTextStyle(buf, els, n, name) {
				out = append(out, voBufText(buf, n))
			}
		}
		return out
	}
	for name, want := range map[string][]string{"b": {"Mid", "One", "Two"}, "i": {"soft"}, "u": {"Go"}} {
		if got := found(name); !slices.Equal(got, want) {
			t.Errorf("VO+Command+%s finds %q, want %q", strings.ToUpper(name), got, want)
		}
	}
	// Without the styles (the reader failed), nothing is found.
	if got := slices.DeleteFunc(slices.Clone(buf.order), func(n int) bool { return !voHasTextStyle(buf, nil, n, "b") }); len(got) != 0 {
		t.Errorf("without styles, bold finds %d items, want none", len(got))
	}
	// NVDA's buffer keeps its text formats alone: no element has one.
	for i, vn := range vbufFromNodes(nodes, pageDOM{formats: formats}, nil).nodes {
		if vn.format != nil && vn.internal != "StaticText" {
			t.Errorf("NVDA's node %d (%s) has a format", i, vn.ax.NodeID)
		}
	}
}

// The active aria-modal dialog confines VoiceOver: its tree (voConfineTree)
// keeps the dialog's subtree and the nodes around it, so the cursor's walk
// and locate reach nothing behind it; its buffers (pageDOM.voModal, voScope)
// start at the dialog and confine the find commands (voStop) and the rotor
// (voReaches). With no dialog, or in NVDA's buffer, nothing is confined.
func TestVoModalScope(t *testing.T) {
	nodes := []cdpAXNode{
		axn("1", "", "RootWebArea", false, "Modal", "2", "5"),
		axn("2", "1", "main", false, "", "3", "4"),
		axn("3", "2", "heading", false, "Home", "31"),
		axn("31", "3", "StaticText", true, "Home"),
		axn("4", "2", "button", false, "Open"),
		axn("5", "1", "main", false, "Page", "6"),
		axn("6", "5", "dialog", false, "Settings", "7", "8"),
		axn("7", "6", "heading", false, "Options", "71"),
		axn("71", "7", "StaticText", true, "Options"),
		axn("8", "6", "button", false, "Close"),
	}
	id := map[string]int{}
	for i := range nodes {
		nodes[i].BackendNodeID = i + 1
		id[nodes[i].NodeID] = i + 1
	}
	names := func(tr *voTree, items []int) []string {
		var out []string
		for _, n := range items {
			out = append(out, tr.nodes[n].name)
		}
		return out
	}
	whole := voTreeOf(nodes)
	if got := names(whole, voFlat(whole, whole.root, nil)); !slices.Contains(got, "Open") || !slices.Contains(got, "Close") {
		t.Errorf("unconfined walk %q, want the whole page", got)
	}
	tr := voTreeOf(nodes)
	voConfineTree(tr, -1) // none: unchanged
	if got, want := names(tr, voFlat(tr, tr.root, nil)), names(whole, voFlat(whole, whole.root, nil)); !slices.Equal(got, want) {
		t.Errorf("no dialog: walk %q, want %q", got, want)
	}
	voConfineTree(tr, tr.byBackend[id["6"]])
	if got, want := names(tr, voFlat(tr, tr.root, nil)), []string{"Settings", "Options", "Close"}; !slices.Equal(got, want) {
		t.Errorf("confined walk %q, want %q", got, want)
	}
	if !tr.nodes[tr.byBackend[id["5"]]].ignored {
		t.Error("the landmark around the dialog is still an item")
	}
	if it, _ := voLocate(tr, tr.byBackend[id["4"]]); it >= 0 {
		t.Errorf("Open behind the dialog located as item %d", it)
	}
	if it, _ := voLocate(tr, tr.byBackend[id["8"]]); it != tr.byBackend[id["8"]] {
		t.Errorf("Close in the dialog located as item %d", it)
	}

	buf := vbufFromNodesFor(nodes, pageDOM{}, nil, false, true)
	home, options := buf.byBackend[id["3"]], buf.byBackend[id["7"]]
	if voScope(buf) != -1 || !voStop(buf, home) || !voReaches(buf, home, voScope(buf)) {
		t.Errorf("no dialog: scope %d, Home not reached", voScope(buf))
	}
	if voScope(vbufFromNodesFor(nodes, pageDOM{voModal: 999}, nil, false, true)) != -1 {
		t.Error("a dialog not in the buffer scoped it")
	}
	// Focus on none of it (as on the body once focus is lost, which keeps
	// the dialog active): the buffer still starts at the dialog.
	buf = vbufFromNodesFor(nodes, pageDOM{voModal: id["6"]}, nil, false, true)
	if dlg := buf.byBackend[id["6"]]; voScope(buf) != dlg || buf.root != dlg {
		t.Errorf("scope %d, root %d, want the dialog %d", voScope(buf), buf.root, dlg)
	}
	if voStop(buf, home) || voReaches(buf, home, voScope(buf)) {
		t.Error("Home behind the dialog reached")
	}
	if !voStop(buf, options) || !voReaches(buf, options, voScope(buf)) {
		t.Error("Options in the dialog not reached")
	}
	// NVDA's buffer has no scope: browse mode reads behind the dialog.
	if nvda := vbufFromNodes(nodes, pageDOM{voModal: id["6"]}, nil); voScope(nvda) != -1 || nvda.root != 0 {
		t.Errorf("NVDA's buffer scoped to %d, root %d", voScope(nvda), nvda.root)
	}
}

// Opening the rotor or changing its list says "<Name> menu" and the selected
// item, or "No items in", "<Name> menu" for an empty list (VoiceOver's "No
// items in, Articles menu.").
func TestVoRotorMenuSpeech(t *testing.T) {
	m := &voMenu{lists: []voList{{name: "Headings", items: []voItem{{text: "Welcome heading level 1"}}}, {name: "Articles"}}}
	voFilter(m)
	if got, want := voRotorMenuSpeech(m), []string{"Headings menu", "Welcome heading level 1"}; !slices.Equal(got, want) {
		t.Errorf("Headings: %q, want %q", got, want)
	}
	m.list = 1
	voFilter(m)
	if got, want := voRotorMenuSpeech(m), []string{"No items in", "Articles menu"}; !slices.Equal(got, want) {
		t.Errorf("empty Articles: %q, want %q", got, want)
	}
}

// In the rotor menus, VO-Shift-U speaks the selected item's internet
// address (Apple's mchlp2719: "To hear an item's internet address, if
// applicable, press VO-Shift-U"), from a link around it too, and VO-Shift-H
// its help tag; neither moves the selection or closes the menu, and with
// no link, no help tag or no item selected nothing is said. The Item
// Chooser keeps ignoring them.
func TestVoRotorMenuItemKeys(t *testing.T) {
	var link cdpAXNode
	if err := json.Unmarshal([]byte(`{"role":{"value":"link"},"name":{"value":"About"},"properties":[{"name":"url","value":{"value":"http://x.test/about"}}]}`), &link); err != nil {
		t.Fatal(err)
	}
	buf := &vbuf{nodes: []vbufNode{
		{ax: link, parent: -1, children: []int{1}, field: preset.BrowseField{Role: "link"}},
		{parent: 0, internal: "StaticText"},
		{parent: -1, field: preset.BrowseField{Role: "heading"}},
	}}
	m := &voMenu{buf: buf, lists: []voList{
		{name: "Links", items: []voItem{{node: 1, text: "About link"}, {node: 0, text: "About link"}}},
		{name: "Headings", items: []voItem{{node: 2, text: "Welcome heading level 1"}}},
		{name: "Articles"},
	}}
	a := &announcer{vo: &voState{}}
	a.vo.menu = m
	voFilter(m)
	press := func(k string) string {
		t.Helper()
		a.said = nil
		msg, err := voMenuKey(a, parseKey(k))
		if err != nil {
			t.Fatalf("%s: %v", k, err)
		}
		if a.vo.menu != m {
			t.Errorf("%s closed the menu", k)
		}
		return msg
	}
	said := func() []string {
		var out []string
		for _, s := range a.said {
			out = append(out, s.Text)
		}
		return out
	}
	for _, sel := range []int{0, 1} {
		m.sel = sel
		msg := press("VO+Shift+U")
		if got := said(); !reflect.DeepEqual(got, []string{"http: slash slash x.test slash about"}) || m.sel != sel || !strings.Contains(msg, "VoiceOver's rotor") || !strings.Contains(msg, "internet address") {
			t.Errorf("VO+Shift+U on item %d: said %q, selection %d, %q", sel, got, m.sel, msg)
		}
	}
	m.list, m.sel = 1, 0
	voFilter(m)
	if msg := press("VO+Shift+U"); len(a.said) != 0 || m.sel != 0 || !strings.Contains(msg, "the selected item isn't a link") {
		t.Errorf("VO+Shift+U on a heading: said %+v, %q", a.said, msg)
	}
	if msg := press("VO+Shift+H"); len(a.said) != 0 || m.sel != 0 || !strings.Contains(msg, "no help tag") {
		t.Errorf("VO+Shift+H with no help tag: said %+v, %q", a.said, msg)
	}
	m.list = 2
	voFilter(m)
	for _, k := range []string{"VO+Shift+U", "VO+Shift+H"} {
		if msg := press(k); len(a.said) != 0 || !strings.Contains(msg, "no item selected") {
			t.Errorf("%s in an empty list: said %+v, %q", k, a.said, msg)
		}
	}
	// Not VO-Shift-U: Command added, or the Item Chooser.
	m.list = 0
	voFilter(m)
	if msg := press("VO+Shift+Command+U"); len(a.said) != 0 || !strings.Contains(msg, "does nothing there") {
		t.Errorf("VO+Shift+Command+U: said %+v, %q", a.said, msg)
	}
	chooser := &voMenu{chooser: true, buf: buf, lists: []voList{{name: "Item Chooser", items: []voItem{{node: 1, text: "About link"}}}}}
	a.vo.menu, m = chooser, chooser
	voFilter(chooser)
	if msg := press("VO+Shift+U"); len(a.said) != 0 || !strings.Contains(msg, "does nothing there") {
		t.Errorf("VO+Shift+U in the Item Chooser: said %+v, %q", a.said, msg)
	}
}

// A heading search finding nothing off a heading says "Heading not found"
// (voFindNone); the other kinds, and the heading levels, keep the sound.
func TestVoNoneWords(t *testing.T) {
	if got := voNoneWords(voFindKeys["h"].what); got != "Heading not found" {
		t.Errorf("voNoneWords(heading) = %q", got)
	}
	for name := range voFindKeys {
		if voFindNone[name] != (name == "h") {
			t.Errorf("voFindNone[%q] = %v", name, voFindNone[name])
		}
	}
}

// The Actions menu lists Chromium's actions for an element, in its order:
// Press for a clickable one, Decrement / Increment for a slider or spin
// button, Show menu for a pop-up button or a <select>.
func TestVoActionsOf(t *testing.T) {
	menu := "menu"
	closeAct := []preset.AXAction{{Name: "Close", NodeID: 7}}
	twoActs := []preset.AXAction{{Name: "Close", NodeID: 7}, {Name: "Pin", NodeID: 8}}
	for _, c := range []struct {
		role     string
		isSelect bool
		fe       *preset.FocusedElement
		want     []voAction
	}{
		{"button", false, nil, []voAction{voPressAction}},
		{"link", false, nil, []voAction{voPressAction}},
		{"DisclosureTriangle", false, nil, []voAction{voPressAction}},
		{"button", false, &preset.FocusedElement{AXState: preset.AXState{HasPopup: &menu}}, []voAction{voPressAction, voShowMenuAction}},
		{"combobox", true, nil, []voAction{voPressAction, voShowMenuAction}},
		{"combobox", false, nil, []voAction{voPressAction}},
		{"slider", false, nil, []voAction{voDecrementAction, voIncrementAction}},
		{"spinbutton", false, nil, []voAction{voPressAction, voDecrementAction, voIncrementAction}},
		{"heading", false, nil, nil},
		{"StaticText", false, nil, nil},
		{"button", false, &preset.FocusedElement{AXState: preset.AXState{Ignored: true}}, nil},
		// A <div onclick>: Press from Chromium's IsClickable, not its role.
		{"generic", false, &preset.FocusedElement{VoiceOverClickable: true}, []voAction{voPressAction}},
		{"heading", false, &preset.FocusedElement{VoiceOverClickable: true}, []voAction{voPressAction}},
		{"slider", false, &preset.FocusedElement{VoiceOverClickable: true}, []voAction{voPressAction, voDecrementAction, voIncrementAction}},
		{"generic", false, &preset.FocusedElement{}, nil},
		{"generic", false, &preset.FocusedElement{VoiceOverClickable: true, AXState: preset.AXState{Ignored: true}}, nil},
		// aria-actions targets (Chromium's custom actions on macOS): one
		// each, after the standard actions.
		{"tab", false, &preset.FocusedElement{AXState: preset.AXState{Actions: closeAct}}, []voAction{voPressAction, voCustomAction}},
		{"heading", false, &preset.FocusedElement{AXState: preset.AXState{Actions: twoActs}}, []voAction{voCustomAction, voCustomAction}},
		{"button", false, &preset.FocusedElement{AXState: preset.AXState{HasPopup: &menu, Actions: closeAct}}, []voAction{voPressAction, voShowMenuAction, voCustomAction}},
		{"slider", false, &preset.FocusedElement{AXState: preset.AXState{Actions: closeAct}}, []voAction{voDecrementAction, voIncrementAction, voCustomAction}},
		{"tab", false, &preset.FocusedElement{AXState: preset.AXState{Ignored: true, Actions: closeAct}}, nil},
	} {
		if got := voActionsOf(c.role, c.isSelect, c.fe); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s (select %v): %q, want %q", c.role, c.isSelect, got, c.want)
		}
	}
	// VO-Shift-M presses (AXShowMenu as the default action) exactly what
	// lists Show menu: a <select>, disabled too (Chromium's IsClickable
	// falls back to its role), and a pop-up button; aria-haspopup=false, an
	// ARIA or editable combo box and anything else get the context menu.
	off := "false"
	for _, c := range []struct {
		what     string
		role     string
		isSelect bool
		fe       *preset.FocusedElement
		want     bool
	}{
		{"<select>", "combobox", true, &preset.FocusedElement{}, true},
		{"disabled <select>", "combobox", true, &preset.FocusedElement{AXState: preset.AXState{Disabled: true}}, true},
		{"button aria-haspopup=menu", "button", false, &preset.FocusedElement{AXState: preset.AXState{HasPopup: &menu}}, true},
		{"PopUpButton", "PopUpButton", false, nil, true},
		{"button aria-haspopup=false", "button", false, &preset.FocusedElement{AXState: preset.AXState{HasPopup: &off}}, false},
		{"role=combobox", "combobox", false, &preset.FocusedElement{AXState: preset.AXState{HasPopup: &menu}}, false},
		{"plain button", "button", false, &preset.FocusedElement{}, false},
		{"link", "link", false, nil, false},
		{"ignored <select>", "combobox", true, &preset.FocusedElement{AXState: preset.AXState{Ignored: true}}, false},
	} {
		if got := voShowsMenuByPress(c.role, c.isSelect, c.fe); got != c.want {
			t.Errorf("voShowsMenuByPress(%s) = %v, want %v", c.what, got, c.want)
		}
	}
	for _, act := range []voAction{voPressAction, voDecrementAction, voIncrementAction, voShowMenuAction} {
		if voWords[string(act)] == "" {
			t.Errorf("no words for %q", act)
		}
	}
	// The menu's items: the standard actions in voWords, a custom action
	// named by its target, done to it.
	fe := &preset.FocusedElement{AXState: preset.AXState{Actions: twoActs}}
	items, targets := voActionItems(voActionsOf("tab", false, fe), fe)
	var texts []string
	for _, it := range items {
		texts = append(texts, it.text)
	}
	if !reflect.DeepEqual(texts, []string{"Press", "Close", "Pin"}) || !reflect.DeepEqual(targets, []int{0, 7, 8}) {
		t.Errorf("voActionItems = %q, %v", texts, targets)
	}
}

// VoiceOver's last speech is its own utterance's text, never NVDA's
// alone, nor its sounds.
func TestRememberVoiceOverSpeech(t *testing.T) {
	var vo voState
	rememberVoiceOverSpeech(&vo, []preset.Announcement{{Text: "Agree", VoiceOver: true, NVDA: true}, {Text: "check box", NVDA: true}, {Text: "checkbox", VoiceOver: true}})
	if len(vo.lastItems) != 2 || vo.lastItems[0].Own {
		t.Errorf("lastItems = %+v", vo.lastItems)
	}
	rememberVoiceOverSpeech(&vo, []preset.Announcement{{Text: "To click, press", VoiceOver: true, Own: true}})
	if len(vo.lastItems) != 1 || !vo.lastItems[0].Own {
		t.Errorf("Own lost in lastItems = %+v", vo.lastItems)
	}
	rememberVoiceOverSpeech(&vo, []preset.Announcement{{Text: "Agree", VoiceOver: true, NVDA: true}, {Text: "checkbox", VoiceOver: true}})
	rememberVoiceOverSpeech(&vo, []preset.Announcement{{Text: "Only NVDA", NVDA: true}})
	rememberVoiceOverSpeech(&vo, []preset.Announcement{{Text: "(sound: x)", VoiceOver: true}})
	// VoiceOver's own sounds are not speech: never the last phrase VO+Z
	// repeats nor what VO+Shift+C copies.
	for _, s := range []string{voSoundNotFound, voSoundBoundary, voSoundInteract, voSoundStopInteracting} {
		rememberVoiceOverSpeech(&vo, []preset.Announcement{{Text: s, VoiceOver: true}})
	}
	if got := vo.lastSpeech; len(got) != 2 || got[0] != "Agree" || got[1] != "checkbox" {
		t.Errorf("last speech %q", got)
	}
}

// VoiceOver's webpage summary is worded as Apple's example: "The Apple -
// Accessibility page has 14 headers 52 links 8 window spots 1 form control".
func TestVoPageSummary(t *testing.T) {
	for _, c := range []struct {
		headings, links int
		want            string
	}{
		{0, 0, "The Apple - Accessibility page has 8 window spots 1 form control"},
		{1, 1, "The Apple - Accessibility page has 1 header 1 link 8 window spots 1 form control"},
		{14, 52, "The Apple - Accessibility page has 14 headers 52 links 8 window spots 1 form control"},
	} {
		// The lists are the default rotor's, in its order.
		counts := map[preset.VoiceOverRotorList]int{preset.VoiceOverRotorHeadings: c.headings, preset.VoiceOverRotorLinks: c.links,
			preset.VoiceOverRotorWindowSpots: 8, preset.VoiceOverRotorFormControls: 1}
		var lists []voList
		for _, l := range preset.VoiceOverRotorDefault() {
			lists = append(lists, voList{name: string(l), items: make([]voItem, counts[l])})
		}
		if got := voPageSummary("Apple - Accessibility", lists); got != c.want {
			t.Errorf("%d headings, %d links: %q, want %q", c.headings, c.links, got, c.want)
		}
	}
	// Only the lists the rotor includes are counted (Apple: "The items you
	// include in the VoiceOver rotor determine the details VoiceOver speaks
	// in the webpage summary"), in its order.
	if got, want := voPageSummary("Shop", []voList{{name: "Images", items: make([]voItem, 4)}, {name: "Links", items: make([]voItem, 1)}}), "The Shop page has 4 images 1 link"; got != want {
		t.Errorf("summary of Images and Links %q, want %q", got, want)
	}
}

// VoiceOver cutting itself off marks its speech, not its sounds, in the
// batch; NVDA's items are left alone.
func TestCutOffVOSkipsSounds(t *testing.T) {
	a := &announcer{batching: true, said: []preset.Announcement{
		{Text: "Apples", VoiceOver: true},
		{Text: voSoundBoundary, VoiceOver: true},
		{Text: "Apples", NVDA: true},
		{Text: voSoundAlert, VoiceOver: true},
	}}
	cutOffVO(a, 0, len(a.said))
	if !a.said[0].VoiceOverCutOff || a.said[1].VoiceOverCutOff || a.said[2].VoiceOverCutOff || a.said[3].VoiceOverCutOff {
		t.Errorf("cut off %+v", a.said)
	}
}

// "Mute sound effects" leaves VoiceOver's sounds (a boundary, not found or
// alert sound, a Play Tone tone, alone or standing in its text) out of the feed;
// off, they stay. VoiceOver's speech and NVDA's sounds and beeps stay
// either way.
func TestMuteVOSounds(t *testing.T) {
	items := func() []preset.Announcement {
		return []preset.Announcement{
			{Text: voSoundBoundary, VoiceOver: true},
			{Text: "Apples", VoiceOver: true},
			{Text: voSoundNotFound, VoiceOver: true},
			{Text: voSoundAlert, VoiceOver: true},
			{Text: "Saved", VoiceOver: true},
			{Text: voStatusTone, VoiceOver: true},
			{Text: voLinkTone + " Home", VoiceOver: true},
			{Text: "(sound: progress beep 40%)", NVDA: true},
			{Text: "(beep)", NVDA: true},
		}
	}
	vo := func(said []preset.Announcement) []string {
		var out []string
		for _, it := range said {
			if it.VoiceOver {
				out = append(out, it.Text)
			}
		}
		return out
	}
	nvda := func(said []preset.Announcement) []string {
		var out []string
		for _, it := range said {
			if it.NVDA {
				out = append(out, it.Text)
			}
		}
		return out
	}
	wantNVDA := []string{"(sound: progress beep 40%)", "(beep)"}

	a := &announcer{}
	off := appendSaid(a, items()...)
	if got := vo(off); !slices.Contains(got, voSoundBoundary) || !slices.Contains(got, voSoundNotFound) || !slices.Contains(got, voSoundAlert) ||
		!slices.Contains(got, voStatusTone) || !slices.Contains(got, voLinkTone) || !slices.Contains(got, "Apples") {
		t.Errorf("unmuted VoiceOver said %q, want its sounds and tones", got)
	}
	if got := nvda(off); !slices.Equal(got, wantNVDA) {
		t.Errorf("unmuted NVDA said %q, want %q", got, wantNVDA)
	}

	a = &announcer{voMuteSounds: true}
	on := appendSaid(a, items()...)
	got := vo(on)
	for _, s := range got {
		if strings.HasPrefix(s, "(sound: ") {
			t.Errorf("muted VoiceOver said %q, want no sounds: %q", s, got)
		}
	}
	if !slices.Contains(got, "Apples") || !slices.ContainsFunc(got, func(s string) bool { return strings.Contains(s, "Home") }) {
		t.Errorf("muted VoiceOver said %q, want its speech", got)
	}
	if got := nvda(on); !slices.Equal(got, wantNVDA) {
		t.Errorf("muted NVDA said %q, want %q", got, wantNVDA)
	}
	// A sound both readers have stays NVDA's alone.
	if got := muteVoiceOverSounds([]preset.Announcement{{Text: "(sound: x)", VoiceOver: true, NVDA: true}}); len(got) != 1 || got[0].VoiceOver || !got[0].NVDA {
		t.Errorf("shared sound muted to %+v", got)
	}
	// The help tag notification is speech, not a sound: muting keeps it.
	tag := preset.Announcement{Text: preset.VoiceOverHelpTagNotification, VoiceOver: true, Own: true}
	if got := muteVoiceOverSounds([]preset.Announcement{tag}); !slices.Equal(got, []preset.Announcement{tag}) {
		t.Errorf("help tag notification muted to %+v", got)
	}
}

// voTreeIDs are the ids of tr's nodes ns.
func voTreeIDs(tr *voTree, ns []int) []string {
	var out []string
	for _, n := range ns {
		out = append(out, tr.nodes[n].id)
	}
	return out
}

// Multiple selection: the item VO-Command-Return selects and its list or
// table; starting turns tracking off, stopping restores what it was; Escape
// and Fn-Tab stop it.
func TestVoMultiSelect(t *testing.T) {
	// 0 web area > 1 list box > 2 option > 3 text; 0 > 4 table > 5 row > 6
	// cell > 7 text; 0 > 8 paragraph > 9 text.
	tr := &voTree{nodes: []voNode{
		{role: "RootWebArea", parent: -1}, {role: "listbox", parent: 0}, {role: "option", parent: 1}, {role: "StaticText", parent: 2},
		{role: "table", parent: 0}, {role: "row", parent: 4}, {role: "cell", parent: 5}, {role: "StaticText", parent: 6},
		{role: "paragraph", parent: 0}, {role: "StaticText", parent: 8},
	}}
	for _, c := range []struct{ el, item, container int }{
		{2, 2, 1}, {3, 2, 1}, {6, 6, 4}, {5, 5, 4}, {9, -1, -1}, {1, -1, -1},
	} {
		if it, ct := voMultiItem(tr, c.el); it != c.item || ct != c.container {
			t.Errorf("voMultiItem(%d) = %d, %d; want %d, %d", c.el, it, ct, c.item, c.container)
		}
	}
	// a list box's option is selectable; a plain list's item or table's cell only with a selected state
	if !voMultiSelectable(tr, 2, 1) || voMultiSelectable(tr, 6, 4) {
		t.Error("voMultiSelectable: plain cell")
	}
	tr.nodes[6].selectable = true
	if !voMultiSelectable(tr, 6, 4) {
		t.Error("voMultiSelectable: cell with a selected state")
	}
	if !voWithin(tr, 3, 1) || voWithin(tr, 1, 1) || voWithin(tr, 9, 1) {
		t.Error("voWithin")
	}
	for _, was := range []bool{false, true} {
		cur := &voCursor{untracked: was}
		voStartMultiSelect(cur, "lb")
		voStartMultiSelect(cur, "lb") // again: still what it was before the first
		if cur.multi != "lb" || !cur.untracked {
			t.Errorf("started (tracking off before: %v): multi %q, untracked %v", was, cur.multi, cur.untracked)
		}
		if !voStopMultiSelect(cur) || cur.multi != "" || cur.untracked != was {
			t.Errorf("stopped (tracking off before: %v): multi %q, untracked %v", was, cur.multi, cur.untracked)
		}
		if voStopMultiSelect(cur) {
			t.Error("stopped twice")
		}
	}
	for in, want := range map[string]bool{
		"Escape": true, "Fn+Tab": true, "Tab": false, "Shift+Escape": false, "VO+Escape": false, "Control+Escape": false,
	} {
		if got := voMultiStopKey(parseKey(in)); got != want {
			t.Errorf("voMultiStopKey(%s) = %v, want %v", in, got, want)
		}
	}
}

// VoiceOver's past searches: most recent first, an earlier entry of the
// same text (any case) dropped, voFindHistoryMax kept.
func TestVoFindHistory(t *testing.T) {
	var h []string
	for _, s := range []string{"one", "two", "three", "TWO"} {
		h = voAddFindHistory(h, s)
	}
	if want := []string{"TWO", "three", "one"}; !slices.Equal(h, want) {
		t.Errorf("history %q, want %q", h, want)
	}
	var long []string
	for i := range voFindHistoryMax + 5 {
		long = voAddFindHistory(long, strconv.Itoa(i))
	}
	if len(long) != voFindHistoryMax || long[0] != strconv.Itoa(voFindHistoryMax+4) || long[len(long)-1] != "5" {
		t.Errorf("capped history %q", long)
	}
	// Stepping: ArrowUp from the field's own text (-1) to the most recent,
	// on to older ones; past either end it stays.
	for _, c := range []struct {
		at    int
		older bool
		want  int
		ok    bool
	}{
		{-1, true, 0, true}, {0, true, 1, true}, {2, true, 2, false},
		{2, false, 1, true}, {0, false, 0, false}, {-1, false, -1, false},
	} {
		if got, ok := voFindHistoryStep(h, c.at, c.older); got != c.want || ok != c.ok {
			t.Errorf("step from %d (older %v): %d %v, want %d %v", c.at, c.older, got, ok, c.want, c.ok)
		}
	}
	if _, ok := voFindHistoryStep(nil, -1, true); ok {
		t.Error("stepping an empty history moved")
	}
	// Deleting: the entry goes, the history passed in is kept.
	if got := voDeleteFindHistory(h, 1); !slices.Equal(got, []string{"TWO", "one"}) || !slices.Equal(h, []string{"TWO", "three", "one"}) {
		t.Errorf("deleting three: %q (history %q)", got, h)
	}
	if got := voDeleteFindHistory(h, 0); !slices.Equal(got, []string{"three", "one"}) {
		t.Errorf("deleting the most recent: %q", got)
	}
	if got := voDeleteFindHistory(h, 2); !slices.Equal(got, []string{"TWO", "three"}) {
		t.Errorf("deleting the oldest: %q", got)
	}
	for _, at := range []int{-1, 3} {
		if got := voDeleteFindHistory(h, at); !slices.Equal(got, h) {
			t.Errorf("deleting %d: %q", at, got)
		}
	}
}

// VoiceOver's Find field echoes typing and deleting as a text field does,
// and steps through its own past searches, apart from NVDA's.
func TestVoFindFieldKeys(t *testing.T) {
	a := &announcer{vo: &voState{findOpen: true, findAt: -1, findHistory: []string{"two", "one"}}}
	press := func(key string) []string {
		from := len(a.said)
		voFindFieldKey(a, parseKey(key))
		var got []string
		for _, it := range a.said[from:] {
			if !it.VoiceOver || it.NVDA {
				t.Errorf("%s: %q not VoiceOver's alone", key, it.Text)
			}
			got = append(got, it.Text)
		}
		return got
	}
	for _, c := range []struct {
		key   string
		want  []string
		field string
	}{
		{"a", []string{"a"}, "a"},
		{"Shift+B", []string{"(higher pitch)", "B"}, "aB"}, // a capital by pitch, the default
		{"Space", []string{"aB"}, "aB "},
		{"Backspace", []string{"(lower pitch)", "space"}, "aB"},
		{"ArrowDown", []string{voSoundBoundary}, "aB"},
		{"ArrowUp", []string{"two"}, "two"},
		{"ArrowUp", []string{"one"}, "one"},
		{"ArrowUp", []string{voSoundBoundary}, "one"},
		{"Meta+Backspace", []string{"(lower pitch)", "one"}, ""}, // deletes "one": the field as it opened
		{"ArrowDown", []string{voSoundBoundary}, ""},
		{"ArrowUp", []string{"two"}, "two"},
		{"Command+Backspace", []string{"(lower pitch)", "two"}, ""},
		{"ArrowUp", []string{voSoundBoundary}, ""},
		{"Meta+Backspace", nil, ""}, // nothing shown
	} {
		if got := voUnmarked(press(c.key)); !slices.Equal(got, c.want) || a.vo.findField != c.field {
			t.Errorf("%s: said %q, field %q; want %q, %q", c.key, got, a.vo.findField, c.want, c.field)
		}
	}
	if len(a.vo.findHistory) != 0 {
		t.Errorf("history %q after deleting both", a.vo.findHistory)
	}
	// VO-Up / Down Arrow step through past searches as the plain arrows do
	// (Apple: "While finding text, cycle through search item history").
	a = &announcer{vo: &voState{findOpen: true, findAt: -1, findHistory: []string{"two", "one"}}}
	for _, c := range []struct {
		key   string
		want  []string
		field string
	}{
		{"VO+ArrowDown", []string{voSoundBoundary}, ""},
		{"VO+ArrowUp", []string{"two"}, "two"},
		{"VO+ArrowUp", []string{"one"}, "one"},
		{"VO+ArrowUp", []string{voSoundBoundary}, "one"},
		{"VO+ArrowDown", []string{"two"}, "two"},
		{"ArrowUp", []string{"one"}, "one"},
		{"VO+ArrowDown", []string{"two"}, "two"},
		{"VO+ArrowDown", []string{voSoundBoundary}, "two"},
		{"Command+Backspace", []string{"(lower pitch)", "two"}, ""},
	} {
		if got := voUnmarked(press(c.key)); !slices.Equal(got, c.want) || a.vo.findField != c.field || !a.vo.findOpen {
			t.Errorf("%s: said %q, field %q, open %v; want %q, %q", c.key, got, a.vo.findField, a.vo.findOpen, c.want, c.field)
		}
	}
	if !slices.Equal(a.vo.findHistory, []string{"one"}) {
		t.Errorf("history %q after deleting two", a.vo.findHistory)
	}
	for key, want := range map[string]bool{
		"VO+ArrowUp": true, "VO+ArrowDown": true, "ArrowUp": false, "VO+Shift+ArrowUp": false,
		"VO+Command+ArrowDown": false, "VO+Fn+ArrowUp": false, "VO+ArrowLeft": false, "CapsLock+ArrowUp": false,
	} {
		if got := voFindHistoryArrow(parseKey(key)); got != want {
			t.Errorf("voFindHistoryArrow(%s) = %v, want %v", key, got, want)
		}
	}
	// Command keys are the text field's own, not typing or history steps;
	// Command-Delete on typed text clears it.
	a = &announcer{vo: &voState{findOpen: true, findAt: -1, findHistory: []string{"two"}, findField: "ab"}}
	for _, key := range []string{"Fn+Backspace", "Fn+ArrowUp", "Fn+Escape", "Command+a", "Command+ArrowUp", "Command+Escape", "Command+Enter"} {
		if got := press(key); len(got) != 0 || a.vo.findField != "ab" || a.vo.findAt != -1 || !a.vo.findOpen {
			t.Errorf("%s: said %q, field %q, at %d, open %v", key, got, a.vo.findField, a.vo.findAt, a.vo.findOpen)
		}
	}
	if got := press("Command+Backspace"); len(got) == 0 || a.vo.findField != "" || len(a.vo.findHistory) != 1 {
		t.Errorf("Command+Backspace on typed text: said %q, field %q, history %q", got, a.vo.findField, a.vo.findHistory)
	}
	// Characters only (no words), and Nothing.
	a.vo.findField = ""
	a.voText.typing = preset.VoiceOverTypingCharacters
	if got := press("a"); !slices.Equal(got, []string{"a"}) {
		t.Errorf("Characters: %q", got)
	}
	if got := press("Space"); !slices.Equal(got, []string{"space"}) {
		t.Errorf("Characters, space: %q", got)
	}
	a.voText.typing = preset.VoiceOverTypingNothing
	if got := press("b"); len(got) != 0 {
		t.Errorf("Nothing: %q", got)
	}
	// Deleting Text at Speak: VoiceOver's "deleting" before the deleted
	// text, as in a page field.
	a.vo.findField = "abc"
	a.voText.deleting = preset.VoiceOverDeletingSpeak
	if got := press("Backspace"); !slices.Equal(got, []string{"deleting", "c"}) {
		t.Errorf("Deleting at Speak: %q", got)
	}
	a.voText.deleting = ""
	// Escape keeps the search VO-G finds again.
	a.vo.find = "two"
	press("Escape")
	if a.vo.findOpen || a.vo.find != "two" {
		t.Errorf("Escape: open %v, last search %q", a.vo.findOpen, a.vo.find)
	}
}

func TestVoSoundPhrase(t *testing.T) {
	if got := voSoundPhrase(&announcer{}, "plays", "says nothing"); got != "plays" {
		t.Errorf("unmuted: %q", got)
	}
	if got := voSoundPhrase(&announcer{voMuteSounds: true}, "plays", "says nothing"); got != "says nothing" {
		t.Errorf("muted: %q", got)
	}
}

// VoiceOver's Speech > Pronunciation substitutions: whole words, by case
// unless Ignore Case, a symbol wherever it is; the longest entry wins
// where two start together, and a substitution isn't matched again.
func TestVoiceOverPronounce(t *testing.T) {
	prons := []preset.VoiceOverPronunciation{
		{Text: "FAQ", Substitution: "frequently asked questions"},
		{Text: "wifi", Substitution: "why fye", IgnoreCase: true},
		{Text: "&", Substitution: "and"},
		{Text: ":-)", Substitution: "smiley"},
		{Text: "AI", Substitution: "A I"},
		{Text: "AI Act", Substitution: "the A I act"},
		{Text: "A", Substitution: "ay"}, // not matched in "A I"
	}
	for _, c := range []struct{ text, want string }{
		{"Read the FAQ now.", "Read the frequently asked questions now."},
		{"FAQs and faq", "FAQs and faq"}, // a whole word, by case
		{"(FAQ)", "(frequently asked questions)"},
		{"Free WiFi, wifi, WIFI", "Free why fye, why fye, why fye"},
		{"Tom & Jerry", "Tom and Jerry"},
		{"R&D", "R and D"}, // a symbol set off by spaces
		{"Thanks :-)", "Thanks smiley"},
		{"The AI Act on AI", "The the A I act on A I"},
		{"MAIL", "MAIL"},
		{"", ""},
	} {
		if got := voPronounce(c.text, prons); got != c.want {
			t.Errorf("%q: got %q, want %q", c.text, got, c.want)
		}
	}
	if got := voPronounce("Read the FAQ", nil); got != "Read the FAQ" {
		t.Errorf("none: %q", got)
	}
}

// The substitutions change the page's text VoiceOver reads (VoiceOverText)
// before its punctuation level, after the sounds in it are split off; its
// own wording (role words, hints, counts, the date), sounds and voice
// changes stay as they are, and NVDA's items don't change.
func TestSpeakVoiceOverPronunciations(t *testing.T) {
	s := voTextSettings{punctuation: preset.VoiceOverPunctuationAll, pronunciations: []preset.VoiceOverPronunciation{
		{Text: "&", Substitution: "and"},
		{Text: "FAQ", Substitution: "frequently asked questions"},
		{Text: "heading", Substitution: "title"},
		{Text: "tone", Substitution: "note"},
		{Text: "Sunday", Substitution: "Sun"},
	}}
	got := speakVoiceOverSymbols("", []preset.Announcement{
		{Text: "Tom & Jerry's FAQ", VoiceOver: true, VoiceOverText: true},
		{Text: "heading level 1", VoiceOver: true},
		{Text: "FAQ", VoiceOver: true, NVDA: true, VoiceOverText: true},
		{Text: voMisspelledTone + " tone deaf", VoiceOver: true, VoiceOverText: true},
		{Text: "To read the heading, press Control-Option-Space.", VoiceOver: true, Own: true},
		{Text: "Sunday, December 6, 2026 at 3:45 PM", VoiceOver: true},
	}, s)
	want := []preset.Announcement{
		{Text: "Tom and Jerry apostrophe s frequently asked questions", VoiceOver: true},
		{Text: "heading level 1", VoiceOver: true},
		{Text: "frequently asked questions", VoiceOver: true},
		{Text: "FAQ", NVDA: true, VoiceOverText: true},
		{Text: voMisspelledTone, VoiceOver: true},
		{Text: "note deaf", VoiceOver: true},
		{Text: "To read the heading, press Control-Option-Space.", VoiceOver: true, Own: true},
		{Text: "Sunday comma December 6 comma 2026 at 3 colon 45 PM", VoiceOver: true},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v\nwant %+v", got, want)
	}
	// Without substitutions the page's text is as before.
	if got := speakVoiceOverSymbols("", []preset.Announcement{{Text: "FAQ", VoiceOver: true, VoiceOverText: true}}, voTextSettings{}); len(got) != 1 || got[0].Text != "FAQ" {
		t.Errorf("none: %+v", got)
	}
	// NVDA alone: unchanged.
	nvda := []preset.Announcement{{Text: "Tom & Jerry", NVDA: true}}
	if got := speakVoiceOverSymbols("", nvda, s); !reflect.DeepEqual(got, nvda) {
		t.Errorf("NVDA's item changed: %+v", got)
	}
}

// The page's text is marked (voPageMark) where VoiceOver reads it: sayVO
// sets VoiceOverText on it, in its language or none; a field's echo marks
// its text, never a single character's name or VoiceOver's words.
func TestVoiceOverPageTextMarks(t *testing.T) {
	a := &announcer{voDetectLangsOff: true}
	sayVO(a, "bullet", voPageMark, "Apples", langItem(""), "1 of 2", voPageMark+"fr", "Pommes", langItem(""), langItem("de"), "Äpfel")
	for i, want := range []bool{false, true, false, true, false} {
		if a.said[i].VoiceOverText != want {
			t.Errorf("%q: VoiceOverText %v, want %v", a.said[i].Text, a.said[i].VoiceOverText, want)
		}
	}
	if a.said[3].VoiceOverLang != "fr" || a.said[1].VoiceOverLang != "" {
		t.Errorf("languages: %+v", a.said)
	}

	if voMarksText(a) {
		t.Error("marks text without Detect Languages or substitutions")
	}
	if got := voEchoInText(a, []string{"hi"}, "hi "); !reflect.DeepEqual(got, []string{"hi"}) {
		t.Errorf("echo without substitutions: %q", got)
	}
	a.voText.pronunciations = []preset.VoiceOverPronunciation{{Text: "hi", Substitution: "hello"}}
	if !voMarksText(a) {
		t.Error("doesn't mark text with substitutions")
	}
	for _, c := range []struct {
		echo   []string
		before string
		want   []string
	}{
		{[]string{"hi"}, "hi ", []string{voPageMark, "hi", langItem("")}},
		{[]string{"h"}, "h", []string{"h"}},
		{[]string{"cap H"}, "H", []string{"cap H"}},
		{[]string{"there", "period"}, "hi there.", []string{voPageMark, "there", langItem(""), "period"}},
		{[]string{"hi there", "selected"}, "hi there", []string{voPageMark, "hi there", langItem(""), "selected"}},
		{[]string{"blank"}, "blank\n\nx", []string{"blank"}},
	} {
		if got := voEchoInText(a, c.echo, c.before, c.before); !reflect.DeepEqual(got, c.want) {
			t.Errorf("echo %q in %q: %q, want %q", c.echo, c.before, got, c.want)
		}
	}
}

// VO+Command+Shift+arrows are VoiceOver's speech settings rotor: Left /
// Right cycle through the settings, the first press of a hold on the one
// adjusted last (Rate before any), Up / Down change it within 0-100, a
// limit playing the boundary sound; NVDA hears none of it, and its synth
// settings ring is untouched.
func TestVoiceOverSpeechRotor(t *testing.T) {
	a := &announcer{vo: &voState{}, nvda: &nvdaState{}}
	press := func(key string) ([]string, string) {
		k := parseKey(key)
		if a.vo != nil {
			a.vo.speech.ran = false // as voiceOverKey does
		}
		from := len(a.said)
		ok, msg, err := voKeyCommand(a, k)
		voSpeechRelease(a)
		if !ok || err != nil || msg == nil {
			t.Fatalf("%s: %v, %v, %v", key, ok, msg, err)
		}
		var got []string
		for _, it := range a.said[from:] {
			if !it.VoiceOver || it.NVDA {
				t.Errorf("%s: %q not VoiceOver's alone", key, it.Text)
			}
			got = append(got, it.Text)
		}
		return got, *msg
	}
	for _, c := range []struct {
		key    string
		want   []string
		result string
	}{
		{"VO+Command+Shift+ArrowRight", []string{"Rate 50 percent"}, "speech settings rotor is on Rate"},
		{"VO+Command+Shift+ArrowRight", []string{"Pitch 50 percent"}, "on Pitch"},
		{"VO+Command+Shift+ArrowRight", []string{"Volume 50 percent"}, "on Volume"},
		{"VO+Command+Shift+ArrowRight", []string{"Intonation 50 percent"}, "on Intonation"},
		{"VO+Command+Shift+ArrowRight", []string{"Voice Samantha"}, "on Voice"}, // round the ring
		{"VO+Command+Shift+ArrowLeft", []string{"Intonation 50 percent"}, "on Intonation"},
		{"VO+Command+Shift+ArrowLeft", []string{"Volume 50 percent"}, "on Volume"},
		{"VO+Command+Shift+ArrowLeft", []string{"Pitch 50 percent"}, "on Pitch"},
		{"VO+Command+Shift+ArrowUp", []string{"60 percent"}, "speech text is unaffected"},
		{"VO+Command+Shift+ArrowUp", []string{"70 percent"}, "Pitch changed to 70 percent"},
		{"VO+Command+Shift+ArrowUp", []string{"80 percent"}, ""},
		{"VO+Command+Shift+ArrowUp", []string{"90 percent"}, ""},
		{"VO+Command+Shift+ArrowUp", []string{"100 percent"}, ""},
		{"VO+Command+Shift+ArrowUp", []string{voSoundBoundary}, "at its limit"},
		{"VO+Command+Shift+ArrowLeft", []string{"Rate 50 percent"}, "on Rate"},
		{"VO+Command+Shift+ArrowLeft", []string{"Voice Samantha"}, "on Voice"},
		{"VO+Command+Shift+ArrowDown", []string{voSoundBoundary}, "at its limit"}, // the only voice
		{"VO+Command+Shift+ArrowUp", []string{voSoundBoundary}, "at its limit"},
		// Another key lets go: the next press starts at Pitch, adjusted last.
		{"VO+Command+ArrowRight", nil, ""},
		{"VO+Command+Shift+ArrowRight", []string{"Pitch 100 percent"}, "on Pitch"},
		{"VO+Command+Shift+ArrowLeft", []string{"Rate 50 percent"}, "on Rate"},
		{"VO+Command+Shift+ArrowDown", []string{"40 percent"}, "Rate changed to 40 percent"},
		{"VO+Shift+N", nil, ""},
		{"VO+Command+Shift+ArrowLeft", []string{"Rate 40 percent"}, "on Rate"},
		{"VO+Command+Shift+ArrowDown", []string{"30 percent"}, ""},
		{"VO+Command+Shift+ArrowDown", []string{"20 percent"}, ""},
		{"VO+Command+Shift+ArrowDown", []string{"10 percent"}, ""},
		{"VO+Command+Shift+ArrowDown", []string{"0 percent"}, ""},
		{"VO+Command+Shift+ArrowDown", []string{voSoundBoundary}, "at its limit"},
	} {
		if !voSpeechArrow(parseKey(c.key)) {
			// Not the speech rotor's key: only let go of the hold.
			if a.vo != nil {
				a.vo.speech.ran = false
			}
			voSpeechRelease(a)
			continue
		}
		got, result := press(c.key)
		if !slices.Equal(got, c.want) || !strings.Contains(result, c.result) {
			t.Errorf("%s: VoiceOver %q, result %q; want %q, %q", c.key, got, result, c.want, c.result)
		}
	}
	// NVDA's synth settings ring is apart, still at its defaults.
	if r := ringNow(a.nvda); a.nvda.ring.set || r != defaultRing() {
		t.Errorf("NVDA's ring %+v", r)
	}
	// VO+Command+arrows without Shift stay the web rotor's.
	for _, key := range []string{"VO+Command+ArrowRight", "VO+Command+ArrowDown", "VO+Shift+ArrowRight", "NVDA+Control+ArrowRight"} {
		if voSpeechArrow(parseKey(key)) {
			t.Errorf("%s taken as the speech rotor's", key)
		}
	}
	if voCommandDoc(parseKey("VO+Command+Shift+ArrowLeft")) != "Cycle through speech settings (such as voice, rate, or pitch) in the rotor" ||
		voCommandDoc(parseKey("VO+Command+Shift+ArrowDown")) != "Increase or decrease the current speech setting (such as voice, rate, or pitch) in the rotor" {
		t.Error("keyboard help doesn't describe the speech rotor's keys")
	}
}

// Chrome's image annotation (voimage.go): per frame, the first image in
// document order that qualifies takes the eligible slot for good, every
// other one is silently eligible. An image doesn't qualify below 16x16,
// with alt="", without a src, in a document whose origin isn't http,
// https, file or data (an opaque one has none), with a name that isn't
// trivial, or ignored. A link or document that holds exactly one such
// image, within three levels, has its status too, so VoiceOver reads it
// with the prompt; the image stays one whatever holds it.
func TestVoImageAnnotations(t *testing.T) {
	for name, want := range map[string]bool{
		"": true, "  ": true, "the": true, "The image": true, "ab": true, "Logo": true, "a1b": true,
		"Mon Tuesday": true, "Image of the Logo": true,
		"IMG_2041.jpg": false, "Graphic": false, "Which": false, "Red apple": false, "cat": false, "photo of a dog": false,
	} {
		if got := voImageNameTrivial(name); got != want {
			t.Errorf("voImageNameTrivial(%q) = %v, want %v", name, got, want)
		}
	}
	nodes := []cdpAXNode{
		voAXNode("1", "RootWebArea", true, "Shop", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "f1"),
		voAXNode("2", "heading", false, "Welcome"),
		voAXNode("3", "image", false, ""),          // 10x10: too small
		voAXNode("4", "image", false, ""),          // alt=""
		voAXNode("5", "image", false, "Red apple"), // named
		voAXNode("6", "image", false, "the"),       // the first eligible
		voAXNode("7", "image", false, ""),          // later: silently eligible
		voAXNode("8", "image", false, ""),          // no src
		voAXNode("9", "link", false, "", "9i"),     // a link holding only an image
		voAXNode("10", "link", false, "Home", "10i"),
		voAXNode("11", "image", false, ""), // ignored
		voAXNode("12", "img", false, ""),   // 16x16: just big enough
		voAXNode("9i", "image", false, ""),
		voAXNode("10i", "image", false, ""), // in a link named by aria-label: still an image of its own
		voAXNode("f1", "Iframe", true, "", "f1:1"),
		voAXNode("f1:1", "RootWebArea", true, "", "f1:2", "f1:3"),
		voAXNode("f1:2", "image", false, ""), // another frame: its own first
		voAXNode("f1:3", "image", false, ""),
	}
	for i := range nodes {
		nodes[i].BackendNodeID = 100 + i
	}
	nodes[10].Ignored = true // "11"
	tr := voTreeOf(nodes)
	tr.nodes[tr.byID["10"]].nameFrom = "aria-label"
	data := map[string]voImageFacts{}
	facts := func(ids []int) map[int]voImageFacts {
		out := map[int]voImageFacts{}
		for _, backend := range ids {
			id := tr.nodes[tr.byBackend[backend]].id
			f := voImageFacts{Src: "http://x/a.png", Width: 20, Height: 20, Origin: "http://x"}
			switch id {
			case "3":
				f.Width, f.Height = 10, 10
			case "4":
				f.EmptyAlt = true
			case "8":
				f.Src = ""
			case "12":
				f.Width, f.Height = 16, 16
			}
			if o, ok := data[id]; ok {
				f = o
			}
			out[backend] = f
		}
		return out
	}
	statuses := func(tr *voTree, facts func([]int) map[int]voImageFacts, slots map[int]int) map[string]preset.VoiceOverImageAnnotation {
		got := map[string]preset.VoiceOverImageAnnotation{}
		for i, st := range voImageAnnotationsOf(tr, facts, slots) {
			got[tr.nodes[i].id] = st
		}
		return got
	}
	slots := map[int]int{}
	e, s := preset.VoiceOverImageEligible, preset.VoiceOverImageSilentlyEligible
	want := map[string]preset.VoiceOverImageAnnotation{
		"6": e, "7": s, "9": s, "9i": s, "10i": s, "12": s, "f1:2": e, "f1:3": s,
	}
	if got := statuses(tr, facts, slots); !reflect.DeepEqual(got, want) {
		t.Errorf("statuses = %v, want %v", got, want)
	}
	// The slot is kept: the first image gets alt text, and no other takes
	// its place.
	tr.nodes[tr.byID["6"]].name = "Red apple"
	delete(want, "6")
	if got := statuses(tr, facts, slots); !reflect.DeepEqual(got, want) {
		t.Errorf("after the first image got alt text: %v, want %v", got, want)
	}
	tr.nodes[tr.byID["6"]].name = "the"
	// Only an opaque origin (data:, a sandboxed frame), or an unknown
	// scheme: none.
	for _, o := range []string{"null", "", "about:blank", "chrome://x"} {
		if voImageFactsOK(voImageFacts{Src: "a.png", Width: 16, Height: 16, Origin: o}) {
			t.Errorf("origin %q: eligible, want not", o)
		}
	}
	for _, o := range []string{"https://x", "http://x:8080", "file://"} {
		if !voImageFactsOK(voImageFacts{Src: "a.png", Width: 16, Height: 16, Origin: o}) {
			t.Errorf("origin %q: not eligible, want eligible", o)
		}
	}
	// A document's only image: the document has its status too, titled or
	// not; a second image in reach, or text of a named node, keeps it from.
	one := func(title string, more ...cdpAXNode) *voTree {
		ns := []cdpAXNode{voAXNode("1", "RootWebArea", true, title, "2"), voAXNode("2", "image", false, "")}
		ns[0].ChildIDs = append(ns[0].ChildIDs, func() (ids []string) {
			for _, m := range more {
				ids = append(ids, m.NodeID)
			}
			return
		}()...)
		ns = append(ns, more...)
		for i := range ns {
			ns[i].BackendNodeID = 5 + i
		}
		return voTreeOf(ns)
	}
	okFacts := func(ids []int) map[int]voImageFacts {
		out := map[int]voImageFacts{}
		for _, id := range ids {
			out[id] = voImageFacts{Src: "a.png", Width: 20, Height: 20, Origin: "http://x"}
		}
		return out
	}
	for _, title := range []string{"Photo", ""} {
		if got := statuses(one(title), okFacts, map[int]int{}); !reflect.DeepEqual(got, map[string]preset.VoiceOverImageAnnotation{"1": e, "2": e}) {
			t.Errorf("only image, document titled %q: %v, want the document and the image eligible", title, got)
		}
	}
	if got := statuses(one("", voAXNode("3", "StaticText", false, "Hello")), okFacts, map[int]int{}); !reflect.DeepEqual(got, map[string]preset.VoiceOverImageAnnotation{"2": e}) {
		t.Errorf("image and text: %v, want the image alone", got)
	}
	// Three levels: an image 4 levels down isn't the document's.
	deep := voTreeOf([]cdpAXNode{voAXNode("1", "RootWebArea", true, "", "a"), voAXNode("a", "group", false, "", "b"), voAXNode("b", "group", false, "", "c"), voAXNode("c", "group", false, "", "d"), voAXNode("d", "image", false, "")})
	for i := range deep.nodes {
		deep.nodes[i].backend = 5 + i
	}
	if got := statuses(deep, okFacts, map[int]int{}); !reflect.DeepEqual(got, map[string]preset.VoiceOverImageAnnotation{"d": e}) {
		t.Errorf("image too deep: %v, want the image alone", got)
	}
	// The tree: an eligible image's name has the prompt, so the cursor no
	// longer skips it under With Descriptions; a silently eligible one is
	// still skipped.
	slots = map[int]int{}
	for i, st := range voImageAnnotationsOf(tr, facts, slots) {
		tr.nodes[i].image, tr.nodes[i].name = st, preset.VoiceOverImageName(tr.nodes[i].name, st)
	}
	if voImageSkipped(tr, tr.nodes[tr.byID["6"]]) || !voImageSkipped(tr, tr.nodes[tr.byID["7"]]) || !voImageSkipped(tr, tr.nodes[tr.byID["3"]]) {
		t.Error("With Descriptions: want the eligible image an item, the silently eligible and the small one skipped")
	}
	// With a URL (Blink's kUrl: an <img>'s src), Chrome hands VoiceOver the
	// URL tail as its description, so With Descriptions lands on it too.
	withURL := tr.nodes[tr.byID["7"]]
	withURL.url = "http://x/img/b.png"
	if voImageSkipped(tr, withURL) {
		t.Error("With Descriptions: want an unnamed image with a URL an item")
	}
	fe := voImageOf(tr, tr.byID["7"], &preset.FocusedElement{Role: strPtr("image"), Name: strPtr("")})
	if fe.VoiceOverImageAnnotation != s || derefString(fe.Name) != "" {
		t.Errorf("silently eligible element: %d %q", fe.VoiceOverImageAnnotation, derefString(fe.Name))
	}
	orig := &preset.FocusedElement{Role: strPtr("image"), Name: strPtr("")}
	if fe := voImageOf(tr, tr.byID["9i"], orig); fe == orig || derefString(orig.Name) != "" {
		t.Error("voImageOf changed the element NVDA reads")
	}
}

// TestNVDAImageAnnotations covers Chrome's image annotation as Chrome on
// Windows gives it to NVDA (nvdaAnnotateNodesWith): the status and the
// prompt in the name as VoiceOver gets them, a link included (GetName looks
// at the status alone), and the role description "Unlabeled graphic" on an
// image alone (GetRoleDescriptionFromImageAnnotationStatusOrFromAttribute),
// so a link stays a link. NVDA's buffer then renders an eligible image by
// its name, not a URL, and speaks the role text; a button holding only such
// an image reads it, as NVDA with Chrome does.
func TestNVDAImageAnnotations(t *testing.T) {
	page := func() []cdpAXNode {
		nodes := []cdpAXNode{
			axn("1", "", "RootWebArea", true, "", "2", "4", "6", "7"),
			axn("2", "1", "link", false, "", "3"), // a link holding only an image
			axn("3", "2", "image", false, ""),     // the first: eligible
			axn("4", "1", "button", false, "", "5"),
			axn("5", "4", "image", false, "the"), // silently eligible, trivially named
			axn("6", "1", "image", false, ""),    // silently eligible, not rendered
			axn("7", "1", "SvgRoot", true, ""),   // not kImage: no role description
		}
		for i := range nodes {
			nodes[i].BackendNodeID = i + 1
		}
		return nodes
	}
	facts := func(ids []int) map[int]voImageFacts {
		out := map[int]voImageFacts{}
		for _, id := range ids {
			out[id] = voImageFacts{Src: "http://x/a.png", Width: 20, Height: 20, Origin: "http://x"}
		}
		return out
	}
	prompt := preset.VoiceOverImageName("", preset.VoiceOverImageEligible)
	nodes := page()
	nvdaAnnotateNodesWith(nil, nodes, facts, map[int]int{})
	e, s := preset.VoiceOverImageEligible, preset.VoiceOverImageSilentlyEligible
	for _, c := range []struct {
		i    int
		st   preset.VoiceOverImageAnnotation
		name string
		role string
	}{
		{1, e, prompt, ""}, // the link: the prompt, still a link
		{2, e, prompt, "Unlabeled graphic"},
		{3, preset.VoiceOverImageNone, "", ""}, // a button doesn't take its image's status
		{4, s, "the", "Unlabeled graphic"},
		{5, s, "", "Unlabeled graphic"},
		{6, s, "", ""},
	} {
		n := nodes[c.i]
		name := ""
		if n.Name != nil {
			name = n.Name.Value
		}
		if n.image != c.st || name != c.name || n.imageRole != c.role {
			t.Errorf("node %s = %d %q %q, want %d %q %q", n.NodeID, n.image, name, n.imageRole, c.st, c.name, c.role)
		}
	}
	buf := vbufFromNodes(nodes, pageDOM{}, nil)
	img := buf.nodes[2].field
	if img.VoiceOverImageAnnotation != e || derefString(img.RoleDescription) != "Unlabeled graphic" || img.Name != prompt {
		t.Errorf("image field = %d %q %q", img.VoiceOverImageAnnotation, derefString(img.RoleDescription), img.Name)
	}
	if got, want := preset.NVDABrowseEnter(nil, nil, buf.nodes[1].field, preset.BrowseCaret), []string{"link", "Unlabeled graphic", prompt}; !reflect.DeepEqual(got, want) {
		t.Errorf("link by line = %q, want %q", got, want)
	}
	if got, want := preset.NVDABrowseEnter(nil, nil, buf.nodes[3].field, preset.BrowseCaret), []string{"button", "Unlabeled graphic", "the"}; !reflect.DeepEqual(got, want) {
		t.Errorf("button by line = %q, want %q", got, want)
	}
	if got, want := preset.NVDABrowseEnter(nil, nil, buf.nodes[3].field, preset.BrowseQuickNav), []string{"the", "Unlabeled graphic", "button"}; !reflect.DeepEqual(got, want) {
		t.Errorf("button by quick navigation = %q, want %q", got, want)
	}
	// Chrome's language: its Windows role and its prompt.
	nodes = page()
	nvdaAnnotateNodesWith(testVoiceOverLocale(t, "de"), nodes, facts, map[int]int{})
	if got := nodes[2].Name.Value; got != "OPEN THE MENU" || nodes[2].imageRole != "WINDOWS IMAGE" {
		t.Errorf("image in a locale = %q %q, want OPEN THE MENU, WINDOWS IMAGE", got, nodes[2].imageRole)
	}
}

// TestVoImageSnapshotDecode decodes a recorded DOMSnapshot.captureSnapshot
// reply, whose frameId is an index into strings (a number), so the snapshot
// path can't fail silently.
func TestVoImageSnapshotDecode(t *testing.T) {
	const reply = `{"documents":[{"documentURL":0,"title":1,"frameId":3,
"nodes":{"nodeName":[4,5],"backendNodeId":[10,11],
"attributes":[[],[6,7,8,9]],"currentSourceURL":{"index":[1],"value":[7]}},
"layout":{"nodeIndex":[1],"bounds":[[0,0,20,20]]}}],
"strings":["http://x/","t","F1","F1","html","img","src","/a.png","alt",""]}`
	var snap voSnapshotReply
	if err := json.Unmarshal([]byte(reply), &snap); err != nil {
		t.Fatal(err)
	}
	got := voImageSnapshotFacts(snap, map[string]string{"F1": "http://x"})
	want := voImageFacts{Src: "/a.png", EmptyAlt: true, Width: 20, Height: 20, Origin: "http://x"}
	if len(got) != 1 || got[11] != want {
		t.Fatalf("got %+v, want {11: %+v}", got, want)
	}
}

// Sounds Help lists each sound VoiceOver plays once, named and explained,
// and no NVDA sound.
func TestVoHelpSoundsList(t *testing.T) {
	seen := map[string]bool{}
	for _, s := range voSoundsHelpSounds {
		word := voWords[s.word]
		if !strings.HasPrefix(s.sound, "(sound: ") || seen[s.sound] || !strings.Contains(word, ": ") {
			t.Errorf("Sounds Help item %q (%q): want a new VoiceOver sound and \"name: what it marks\"", word, s.sound)
		}
		seen[s.sound] = true
	}
	for _, s := range []string{voSoundNotFound, voSoundBlank, voSoundBoundary, voSoundWrap, voSoundInteract, voSoundStopInteracting, voSoundSecureCharacter, voSoundAlert, voSoundRotor, voAttributeTone, voProgressTone, voStatusTone, voRowsTone, voLinkTone, voDeleteTone, voCapitalTone, voMisspelledTone, voSpacesTone, voWords["pageLoadingTone"], voWords["quickNavOnTone"], voWords["quickNavOffTone"]} {
		if !seen[s] {
			t.Errorf("Sounds Help lacks %q", s)
		}
	}
	for _, s := range []string{"(sound: browse mode)", "(sound: focus mode)", nvdaDefaultBeep} {
		if seen[s] {
			t.Errorf("Sounds Help lists NVDA's %q", s)
		}
	}
}

// menuOpenedCDP answers, for voMenuOpened, the reads of the one element it
// has: a menu named Actions (backendDOMNodeId 20); any other read gives
// nothing.
type menuOpenedCDP struct{ playwright.CDPSession }

func (menuOpenedCDP) Send(method string, params map[string]any) (any, error) {
	switch method {
	case "DOM.resolveNode":
		if params["backendNodeId"] == 20 {
			return map[string]any{"object": map[string]any{"objectId": "menu"}}, nil
		}
	case "Runtime.callFunctionOn":
		if params["objectId"] == "menu" && params["functionDeclaration"] == focusedElementJS {
			return map[string]any{"result": map[string]any{"value": map[string]any{"role": "menu", "name": "Actions"}}}, nil
		}
	case "Accessibility.getPartialAXTree":
		if params["objectId"] == "menu" && params["fetchRelatives"] == false {
			return map[string]any{"nodes": []any{map[string]any{
				"nodeId": "3", "backendDOMNodeId": 20,
				"role": map[string]any{"type": "role", "value": "menu"},
				"name": map[string]any{"value": "Actions"},
			}}}, nil
		}
	}
	return map[string]any{}, nil // nothing more to read
}

// AXMenuOpened (a menu shown without focus, menustart.go) moves the
// VoiceOver cursor onto the menu and says it as the cursor says a menu, in
// VoiceOver's feed alone, its hint waiting for the pause, cutting off what
// VoiceOver was still saying in the batch; focus stays as it was. A menu the
// tree doesn't reach (pruned around an aria-modal dialog) gives nothing.
func TestVoMenuOpened(t *testing.T) {
	menuTree := func() *voTree {
		menu := voAXNode("3", "menu", false, "Actions", "4", "5")
		menu.BackendNodeID = 20
		button := voAXNode("2", "button", false, "Open", "2t")
		button.BackendNodeID = 10
		first := voAXNode("4", "menuitem", false, "Copy", "4t")
		first.BackendNodeID = 21
		return voTreeOf([]cdpAXNode{
			voAXNode("1", "RootWebArea", true, "Menus", "2", "3"),
			button, menu, first,
			voAXNode("5", "menuitem", false, "Paste", "5t"),
			voAXNode("2t", "StaticText", true, "Open"),
			voAXNode("4t", "StaticText", true, "Copy"),
			voAXNode("5t", "StaticText", true, "Paste"),
		})
	}
	focused := &preset.FocusedElement{Role: ptrStr("button"), Name: ptrStr("Open"), NodeID: 10}
	a := &announcer{vo: &voState{}, cdp: menuOpenedCDP{}, last: focused, batching: true}
	a.said = []preset.Announcement{{Text: "Open", VoiceOver: true, NVDA: true}, {Text: "button", VoiceOver: true}}
	cur := voCursorOf(a)
	cur.item, cur.backend, cur.focus = "2", 10, 10
	tr := menuTree()
	tr.locale = voLocaleOf(a) // as buildVoTree sets it
	voMenuOpened(a, tr, 20)
	if cur.item != "3" || cur.backend != 20 || cur.focus != 0 {
		t.Errorf("cursor item %q backend %d focus %d, want the menu (3, 20) and no focus to follow", cur.item, cur.backend, cur.focus)
	}
	if got, want := preset.VoiceOverSaid(a.said[2:]), []string{"Actions", "menu"}; !reflect.DeepEqual(got, want) {
		t.Errorf("VoiceOver said %q, want %q", got, want)
	}
	if got := preset.NVDASaid(a.said[2:]); len(got) != 0 {
		t.Errorf("NVDA said %q, want nothing", got)
	}
	for i, it := range a.said {
		if want := i < 2; it.VoiceOverCutOff != want {
			t.Errorf("%q: VoiceOver cut off %v, want %v", it.Text, it.VoiceOverCutOff, want)
		}
	}
	if want := []string{"You are currently on a menu.", "To enter this menu, press Control-Option-Shift-Down Arrow."}; !reflect.DeepEqual(a.hint, want) {
		t.Errorf("hint %q, want %q", a.hint, want)
	}
	if a.last != focused || voFocused(a) != focused {
		t.Errorf("focus moved: last %+v", a.last)
	}

	// The menu pruned from VoiceOver's tree (outside the active aria-modal
	// dialog, here the button): nothing said, the cursor where it was.
	b := &announcer{vo: &voState{}, cdp: menuOpenedCDP{}, batching: true}
	bc := voCursorOf(b)
	bc.item, bc.backend = "2", 10
	pruned := menuTree()
	voConfineTree(pruned, pruned.byBackend[10])
	voMenuOpened(b, pruned, 20)
	if len(b.said) != 0 || b.hint != nil || bc.item != "2" {
		t.Errorf("menu outside the modal dialog: said %+v, hint %q, cursor on %q", b.said, b.hint, bc.item)
	}
}

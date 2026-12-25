package session

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
)

// NVDA+F1 logs the navigator object's devInfo and opens NVDA's Log Viewer
// on it: the window's title, the focused read-only multi-line edit, then
// the entry's header line at the caret. The arrows read its lines, Escape
// closes it and focus speech comes back as from NVDA's other windows.
// Pressed on a button, a link and a text field, each with its own info.
func TestE2ENVDADevInfo(t *testing.T) {
	e2e(t)
	saved := clock
	clock = func() time.Time { return time.Date(2026, 12, 2, 15, 4, 59, 123e6, time.Local) }
	t.Cleanup(func() { clock = saved })
	b := openAnnouncing(t, pageServer(t, `<!doctype html><title>Dev</title>
<p><button id="save" class="primary">Save</button> <button id="more" aria-haspopup="dialog" aria-expanded="false">More actions</button> <button id="file" aria-haspopup="menu">File</button></p>
<p><a href="#end" target="_self">Jump</a></p>
<p><label for="who">Name</label> <input id="who" name="who" required></p>
<p><input type="checkbox" id="cb"></p>
<table role="treegrid" aria-label="Files" id="tg" tabindex="-1"><tr role="row" id="src" tabindex="-1" aria-level="1" aria-expanded="true"><td role="gridcell">src</td></tr></table>
<div role="progressbar" aria-label="Loading" id="busy" tabindex="-1"></div>
<img id="plan" tabindex="-1" alt="Floor plan" usemap="#m" width="100" height="100" src="data:image/gif;base64,R0lGODlhAQABAIAAAAAAAP///yH5BAEAAAAALAAAAAABAAEAAAIBRAA7"><map name="m"><area shape="rect" coords="0,0,50,50" href="#end" alt="Kitchen"></map>
<canvas id="cv" tabindex="0" aria-label="Chart"></canvas> <canvas id="cvf" tabindex="0" aria-label="Plot"><p>Fallback</p></canvas>
<p id="end">End</p>`), "/")
	browseStep(t, b, nvdaMode(action.NVDAModeFocus))
	type check struct {
		focus string
		want  []string // lines the log text must have
	}
	for _, c := range []check{
		{"#save", []string{
			"name: 'Save'", "role: BUTTON", "states: FOCUSED, FOCUSABLE", "isFocusable: True", "hasFocus: True",
			"Python object: <NVDAObjects.IAccessible.ia2Web.Ia2Web object at 0x000001F2C3D4E5F0>",
			"value: ''", "IAccessible accRole: ROLE_SYSTEM_PUSHBUTTON",
			"IAccessible accState: STATE_SYSTEM_FOCUSED, STATE_SYSTEM_FOCUSABLE, STATE_SYSTEM_VALID (1048580)",
			"IAccessible2 role: ROLE_SYSTEM_PUSHBUTTON", "IAccessible2 states: IA2_STATE_OPAQUE (1024)",
			"IAccessible2 attributes: 'display:inline-block;tag:button;name-from:contents;class:primary;id:save;'",
			"IAccessible2 relations: ",
		}},
		// A button with a dialog popup stays Chromium's kButton
		// (ButtonRoleType); any other popup makes it kPopUpButton.
		{"#more", []string{
			"name: 'More actions'", "role: BUTTON", "IAccessible accRole: ROLE_SYSTEM_PUSHBUTTON",
		}},
		{"#file", []string{
			"name: 'File'", "role: MENUBUTTON", "IAccessible accRole: ROLE_SYSTEM_BUTTONMENU",
		}},
		{"a", []string{
			"name: 'Jump'", "role: LINK", "states: FOCUSED, LINKED, FOCUSABLE, INTERNAL_LINK",
			"IAccessible accRole: ROLE_SYSTEM_LINK",
			"IAccessible accState: STATE_SYSTEM_FOCUSED, STATE_SYSTEM_FOCUSABLE, STATE_SYSTEM_LINKED, STATE_SYSTEM_VALID (5242884)",
			"IAccessible2 attributes: 'display:inline;tag:a;name-from:contents;link-target:_self;'",
		}},
		{"#cb", []string{
			"role: CHECKBOX", "IAccessible2 attributes: 'display:inline-block;tag:input;checkable:true;id:cb;'",
		}},
		// A treegrid is ia2Web's Treegrid, a TABLE; its row a TREEVIEWITEM
		// (Chromium's ROLE_SYSTEM_OUTLINE, ROLE_SYSTEM_OUTLINEITEM).
		{"#tg", []string{
			"name: 'Files'", "role: TABLE", "Python object: <NVDAObjects.IAccessible.ia2Web.Treegrid object at 0x000001F2C3D4E5F0>",
			"IAccessible accRole: ROLE_SYSTEM_OUTLINE",
		}},
		{"#src", []string{
			"name: 'src'", "role: TREEVIEWITEM", "IAccessible accRole: ROLE_SYSTEM_OUTLINEITEM",
		}},
		// A progress bar with no value: Chromium's STATE_SYSTEM_MIXED, a
		// BUSY_INDICATOR (transformRoleStates), INDETERMINATE.
		{"#busy", []string{
			"name: 'Loading'", "role: BUSY_INDICATOR", "IAccessible accRole: ROLE_SYSTEM_PROGRESSBAR",
		}},
		// An <img> with a <map>: IA2_ROLE_IMAGE_MAP, NVDA's IMAGEMAP.
		{"#plan", []string{
			"name: 'Floor plan'", "role: IMAGEMAP", "IAccessible accRole: ROLE_SYSTEM_GRAPHIC", "IAccessible2 role: IA2_ROLE_IMAGE_MAP",
		}},
		// A <canvas>: ROLE_SYSTEM_GRAPHIC, NVDA's GRAPHIC; with fallback
		// content IA2_ROLE_CANVAS, NVDA's CANVAS.
		{"#cv", []string{
			"name: 'Chart'", "role: GRAPHIC", "IAccessible2 role: ROLE_SYSTEM_GRAPHIC",
		}},
		{"#cvf", []string{
			"name: 'Plot'", "role: CANVAS", "IAccessible2 role: IA2_ROLE_CANVAS",
		}},
		{"#who", []string{
			"name: 'Name'", "role: EDITABLETEXT", "states: FOCUSED, REQUIRED, FOCUSABLE, EDITABLE",
			"Python object: <NVDAObjects.IAccessible.chromium.Editor object at 0x000001F2C3D4E5F0>",
			"TextInfo: <class 'NVDAObjects.IAccessible.chromium.EditorTextInfo'>",
			"IAccessible accRole: ROLE_SYSTEM_TEXT",
			"IAccessible2 states: IA2_STATE_EDITABLE, IA2_STATE_OPAQUE, IA2_STATE_REQUIRED, IA2_STATE_SELECTABLE_TEXT, IA2_STATE_SINGLE_LINE (15368)",
			"IAccessible2 attributes: 'display:inline-block;tag:input;name-from:related-element;explicit-name:true;id:who;html-input-name:who;text-model:a1;text-input-type:text;'",
			"IAccessible2 relations: labelledBy * 1",
		}},
	} {
		if err := b.active.Focus(c.focus); err != nil {
			t.Fatal(err)
		}
		browseStep(t, b)
		nvda, vo, results := browseStep(t, b, press("NVDA+F1"))
		if len(nvda) < 5 || !reflect.DeepEqual(nvda[:4], []string{"NVDA Log Viewer", "edit", "read only", "multi line"}) || !strings.HasPrefix(nvda[4], "INFO") || len(vo) != 0 {
			t.Errorf("%s: NVDA+F1: NVDA %q, VoiceOver %q", c.focus, nvda, vo)
		}
		if len(results) != 1 || !strings.Contains(results[0], "Log Viewer") {
			t.Errorf("%s: NVDA+F1: results %q", c.focus, results)
		}
		m := b.nvda.message
		if m == nil || !m.logViewer {
			t.Fatalf("%s: no Log Viewer open", c.focus)
		}
		if want := "INFO - globalCommands.GlobalCommands.script_navigatorObject_devInfo (15:04:59.123) - MainThread (7316):"; m.lines[0] != want {
			t.Errorf("%s: header %q, want %q", c.focus, m.lines[0], want)
		}
		if m.lines[1] != "Developer info for navigator object:" {
			t.Errorf("%s: second line %q", c.focus, m.lines[1])
		}
		for _, w := range c.want {
			found := false
			for _, l := range m.lines {
				found = found || l == w
			}
			if !found {
				t.Errorf("%s: no line %q in\n%s", c.focus, w, m.text)
			}
		}
		// The arrows read the lines; Escape closes the window, back on the
		// focused element.
		if nvda, _, _ := browseStep(t, b, press("ArrowDown")); len(nvda) != 1 || !strings.HasPrefix(nvda[0], "Developer info") {
			t.Errorf("%s: ArrowDown: NVDA %q", c.focus, nvda)
		}
		if nvda, _, _ := browseStep(t, b, press("ArrowUp"), press("ArrowUp")); len(nvda) != 2 || nvda[0] != nvda[1] || !strings.HasPrefix(nvda[0], "INFO") {
			t.Errorf("%s: ArrowUp twice: NVDA %q", c.focus, nvda)
		}
		if nvda, _, _ := browseStep(t, b, press("Control+End")); !reflect.DeepEqual(nvda, []string{"blank"}) {
			t.Errorf("%s: Control+End: NVDA %q", c.focus, nvda)
		}
		// The edit's caret keys, with NVDA's editable text echo: the
		// character at the caret, the word, "blank" at a line's end; Shift
		// selects, Control+C copies with nothing said (the edit's own copy).
		rest := "globalCommands.GlobalCommands.script_navigatorObject_devInfo (15:04:59.123) - MainThread (7316):"
		// As NVDA speaks it (camel case split, the dots by their symbol).
		spoken := "global Commands dot Global Commands dot script navigator Object dev Info (15:04:59.123) - Main Thread (7316):"
		for _, s := range []struct {
			key  string
			want []string
		}{
			{"Control+Home", []string{"INFO - " + spoken}},
			{"ArrowRight", []string{"(higher pitch)", "N"}},
			{"End", []string{"blank"}},
			{"Home", []string{"(higher pitch)", "I"}},
			{"Control+ArrowRight", []string{"dash"}},
			{"Control+ArrowRight", []string{"global Commands dot Global Commands dot script navigator Object dev Info"}},
			{"Shift+End", []string{spoken + " selected"}},
			{"Control+c", nil},
			{"NVDA+Shift+ArrowUp", []string{spoken + " selected"}},
			{"ArrowLeft", []string{"g", spoken + " unselected"}},
			{"Shift+ArrowDown", []string{spoken + " Develop selected"}},
			{"Control+End", []string{"blank", spoken + " Develop unselected"}},
		} {
			nvda, vo, results := browseStep(t, b, press(s.key))
			if len(nvda)+len(s.want) > 0 && !reflect.DeepEqual(nvda, s.want) || len(vo) != 0 {
				t.Errorf("%s: %s: NVDA %q (VoiceOver %q), want %q", c.focus, s.key, nvda, vo, s.want)
			}
			if len(results) != 1 || strings.Contains(results[0], "isn't simulated") {
				t.Errorf("%s: %s: results %q", c.focus, s.key, results)
			}
		}
		if got := b.nvda.clipboard; got != rest {
			t.Errorf("%s: Control+C copied %q, want %q", c.focus, got, rest)
		}
		nvda, _, results = browseStep(t, b, press("Escape"))
		if b.nvda.message != nil || len(nvda) == 0 || !strings.Contains(results[0], "closed its Log Viewer") {
			t.Errorf("%s: Escape: NVDA %q, results %q", c.focus, nvda, results)
		}
		if focused, _ := b.active.Evaluate(`(sel) => document.activeElement === document.querySelector(sel)`, c.focus); focused != true {
			t.Errorf("%s: focus moved", c.focus)
		}
	}
}

// In browse mode the navigator object follows the cursor (a heading);
// moved to the document, it is NVDA's chromium.Document, its accValue the page's URL, its
// value None. Escape goes back to the document as from NVDA's other
// windows; on-demand speech mode silences the window's speech.
func TestE2ENVDADevInfoDocument(t *testing.T) {
	e2e(t)
	srv := pageServer(t, `<!doctype html><title>Dev</title><h1>Top</h1><p>Text</p>`)
	b := openAnnouncing(t, srv, "/")
	browseStep(t, b, nvdaMode(action.NVDAModeBrowse), press("Control+Home"))
	// The navigator follows the browse mode cursor: the heading.
	browseStep(t, b, press("NVDA+F1"))
	if m := b.nvda.message; m == nil || !strings.Contains(m.text, "\nrole: HEADING\n") || !strings.Contains(m.text, "\nIAccessible2 role: IA2_ROLE_HEADING\n") ||
		!strings.Contains(m.text, "\nIAccessible2 attributes: 'display:block;tag:h1;level:1;name-from:contents;'\n") || !strings.Contains(m.text, "\nIAccessible accState:  (0)\n") {
		t.Errorf("NVDA+F1 on the heading: %+v", m)
	}
	browseStep(t, b, press("Escape"), press("NVDA+Numpad8")) // the navigator to the document
	nvda, vo, _ := browseStep(t, b, press("NVDA+F1"))
	if len(nvda) != 5 || nvda[0] != "NVDA Log Viewer" || len(vo) != 0 {
		t.Errorf("NVDA+F1: NVDA %q, VoiceOver %q", nvda, vo)
	}
	m := b.nvda.message
	if m == nil {
		t.Fatal("no Log Viewer")
	}
	for _, w := range []string{"name: 'Dev'", "role: DOCUMENT", "value: None", "IAccessible accValue: " + pyRepr(srv.URL+"/"),
		"Python object: <NVDAObjects.IAccessible.chromium.Document object at 0x000001F2C3D4E5F0>",
		"IAccessible accRole: ROLE_SYSTEM_DOCUMENT", "IAccessible2 attributes: 'tag:#document;name-from:related-element;explicit-name:true;'"} {
		if !strings.Contains(m.text, w+"\n") {
			t.Errorf("no line %q in\n%s", w, m.text)
		}
	}
	if nvda, _, _ := browseStep(t, b, press("Escape")); len(nvda) < 3 || nvda[0] != "Dev" || nvda[1] != "document" {
		t.Errorf("Escape: NVDA %q", nvda)
	}
	if NVDAMode(b) != action.NVDAModeBrowse {
		t.Errorf("mode %q after Escape", NVDAMode(b))
	}
	browseStep(t, b, press("NVDA+s")) // on-demand
	if nvda, _, results := browseStep(t, b, press("NVDA+F1")); len(nvda) != 0 || b.nvda.message == nil || len(results) != 1 {
		t.Errorf("NVDA+F1 on demand: NVDA %q, results %q", nvda, results)
	}
	if nvda, _, _ := browseStep(t, b, press("NVDA+ArrowUp")); len(nvda) != 1 || !strings.HasPrefix(nvda[0], "INFO") {
		t.Errorf("NVDA+ArrowUp on demand: NVDA %q", nvda)
	}
	browseStep(t, b, press("Escape"))
	if nvda, _, results := browseStep(t, b, press("NVDA+Control+Shift+F1")); len(nvda) != 0 || len(results) != 1 || !strings.Contains(results[0], "not simulated") {
		t.Errorf("NVDA+Control+Shift+F1: NVDA %q, results %q", nvda, results)
	}
}

package session

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// Python's repr of a string, as NVDA's devInfo prints names and values.
func TestPyRepr(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"Save", "'Save'"},
		{"it's", `"it's"`},
		{`say "it's"`, `'say "it\'s"'`},
		{"a\\b\nc\td", `'a\\b\nc\td'`},
		{"no break", `'no\xa0break'`},
		{"café", "'café'"},
	} {
		if got := pyRepr(c.in); got != c.want {
			t.Errorf("pyRepr(%q) = %s, want %s", c.in, got, c.want)
		}
	}
	long := strings.Repeat("x", 260)
	if got := formatLongDevInfo(&long); got != "'"+strings.Repeat("x", 250)+"' (truncated)" {
		t.Errorf("formatLongDevInfo(260 x) = %s", got)
	}
	if got := formatLongDevInfo(nil); got != "None" {
		t.Errorf("formatLongDevInfo(nil) = %s", got)
	}
	if got := sanitizeIA2(`a:b,c=d;e\f`); got != `a\:b\,c\=d\;e\\f` {
		t.Errorf("sanitizeIA2 = %s", got)
	}
}

// devInfo's lines for a focused toggle button, in NVDA's field names and
// order: NVDAObject's, the app module's, Window's, IAccessible's; the
// states mapped as NVDA maps Chrome's (a toggle button's checkable state
// dropped, as chromium.ToggleButton does), accState listing
// STATE_SYSTEM_VALID with any state set.
func TestDevInfoLines(t *testing.T) {
	name := "Bold"
	value := ""
	o := &devInfoObject{
		name: &name, role: "TOGGLEBUTTON", value: &value, location: &[4]int{120, 340, 80, 24},
		pyClass: classToggleButton, appVersion: "139.0.7258.5",
		accRole: "ROLE_SYSTEM_PUSHBUTTON", accState: msaaFocused | msaaPressed | msaaFocusable,
		ia2Role: "IA2_ROLE_TOGGLE_BUTTON", ia2State: ia2Opaque,
		attributes: "display:inline-block;tag:button;name-from:contents;",
		relations:  []devInfoRelation{{"controllerFor", 1}, {"labelFor", 2}},
		uniqueID:   -42,
	}
	want := []string{
		"name: 'Bold'",
		"role: TOGGLEBUTTON",
		"processID: 7412",
		"roleText: None",
		"states: FOCUSED, PRESSED, FOCUSABLE",
		"isFocusable: True",
		"hasFocus: True",
		"Python object: <NVDAObjects.IAccessible.chromium.ToggleButton object at 0x000001F2C3D4E5F0>",
		"Python class mro: (<class 'NVDAObjects.IAccessible.chromium.ToggleButton'>, <class 'NVDAObjects.IAccessible.ia2Web.Ia2Web'>, <class 'NVDAObjects.IAccessible.IAccessible'>, <class 'NVDAObjects.window.Window'>, <class 'NVDAObjects.NVDAObject'>, <class 'documentBase.TextContainerObject'>, <class 'baseObject.ScriptableObject'>, <class 'baseObject.AutoPropertyObject'>, <class 'garbageHandler.TrackedObject'>, <class 'object'>)",
		"description: None",
		"location: RectLTWH(left=120, top=340, width=80, height=24)",
		"value: ''",
		"TextInfo: <class 'NVDAObjects.IAccessible.IA2TextTextInfo'>",
		"appModule: AppModule(appModuleHandler, appName='chrome', processID=7412)",
		"appModule.productName: 'Google Chrome'",
		"appModule.productVersion: '139.0.7258.5'",
		"appModule.helperLocalBindingHandle: c_long(1923456)",
		"appModule.appArchitecture: 'AMD64'",
		"windowHandle: 1312346",
		"windowClassName: 'Chrome_RenderWidgetHostHWND'",
		"windowControlID: 1159264",
		"windowStyle: 1445986304",
		"extendedWindowStyle: 32",
		"windowThreadID: 11592",
		"windowText: 'Chrome Legacy Window'",
		"displayText: ''",
		"IAccessibleObject: <POINTER(IAccessible2) ptr=0x1f2c3d4e600 at 1f2c3e0a1c0>",
		"IAccessibleChildID: 0",
		"IAccessible event parameters: windowHandle=1312346, objectID=-4, childID=-42",
		"IAccessible accName: 'Bold'",
		"IAccessible accRole: ROLE_SYSTEM_PUSHBUTTON",
		"IAccessible accState: STATE_SYSTEM_FOCUSED, STATE_SYSTEM_PRESSED, STATE_SYSTEM_FOCUSABLE, STATE_SYSTEM_VALID (1048588)",
		"IAccessible accDescription: None",
		"IAccessible accValue: ''",
		"IAccessible2 windowHandle: 1312346",
		"IAccessible2 uniqueID: -42",
		"IAccessible2 role: IA2_ROLE_TOGGLE_BUTTON",
		"IAccessible2 states: IA2_STATE_OPAQUE (1024)",
		"IAccessible2 attributes: 'display:inline-block;tag:button;name-from:contents;'",
		"IAccessible2 relations: controllerFor * 1, labelFor * 2",
	}
	got := devInfoLines(o)
	if !reflect.DeepEqual(got, want) {
		for i := range max(len(got), len(want)) {
			var g, w string
			if i < len(got) {
				g = got[i]
			}
			if i < len(want) {
				w = want[i]
			}
			if g != w {
				t.Errorf("line %d: got %q, want %q", i, g, w)
			}
		}
	}
	entry := devInfoLogEntry("12:34:56.789", got[:2])
	if want := "INFO - globalCommands.GlobalCommands.script_navigatorObject_devInfo (12:34:56.789) - MainThread (7316):\nDeveloper info for navigator object:\nname: 'Bold'\nrole: TOGGLEBUTTON\n"; entry != want {
		t.Errorf("devInfoLogEntry = %q, want %q", entry, want)
	}

	// A treegrid: ia2Web's Treegrid overlay, role TABLE (Chromium's
	// ROLE_SYSTEM_OUTLINE); its row a TREEVIEWITEM (ROLE_SYSTEM_OUTLINEITEM).
	files, src := "Files", "src"
	treegrid, row := "treegrid", "row"
	tg := devInfoLines(&devInfoObject{name: &files, role: preset.NVDARoleName(&preset.FocusedElement{Role: &treegrid}),
		pyClass: classTreegrid, accRole: "ROLE_SYSTEM_OUTLINE"})
	if tg[1] != "role: TABLE" || !strings.HasPrefix(tg[8], "Python class mro: (<class 'NVDAObjects.IAccessible.ia2Web.Treegrid'>, <class 'NVDAObjects.IAccessible.ia2Web.Ia2Web'>,") {
		t.Errorf("treegrid: %q, %q", tg[1], tg[8])
	}
	r := devInfoLines(&devInfoObject{name: &src, role: preset.NVDARoleName(&preset.FocusedElement{Role: &row, InTreeGrid: true}),
		accRole: "ROLE_SYSTEM_OUTLINEITEM"})
	if r[1] != "role: TREEVIEWITEM" {
		t.Errorf("treegrid row: %q", r[1])
	}
	if got := preset.NVDARoleName(&preset.FocusedElement{Role: &row, Context: []preset.ContextItem{{Role: "table"}}}); got != "TABLEROW" {
		t.Errorf("table row: %q, want TABLEROW", got)
	}

	// A progress bar with no value is a BUSY_INDICATOR (transformRoleStates),
	// with one a PROGRESSBAR; an image with a map an IMAGEMAP; a <dd> a
	// GROUPING.
	bar, forty, image, dd := "progressbar", "40", "image", "definition"
	for _, c := range []struct {
		fe   *preset.FocusedElement
		want string
	}{
		{&preset.FocusedElement{Role: &bar}, "BUSY_INDICATOR"},
		{&preset.FocusedElement{Role: &bar, Value: &forty}, "PROGRESSBAR"},
		{&preset.FocusedElement{Role: &image, AXState: preset.AXState{ImageMap: true}}, "IMAGEMAP"},
		{&preset.FocusedElement{Role: &image}, "GRAPHIC"},
		{&preset.FocusedElement{Role: &dd}, "GROUPING"},
	} {
		if got := preset.NVDARoleName(c.fe); got != c.want {
			t.Errorf("NVDARoleName(%s) = %q, want %q", *c.fe.Role, got, c.want)
		}
	}

	// ARIA DPUB roles and captions: Chromium's MSAA and IA2 roles
	// (MSAARole, ComputeIA2Role), and NVDA's role from them
	// (IAccessibleHandler); its "IAccessible2 role" line is the MSAA role
	// when there is no IA2 role. A <figcaption>, with no ARIA role, by its
	// Chromium role.
	for _, c := range []struct {
		key, chromeRole         string
		msaa, ia2Line, nvdaRole string
	}{
		{"doc-noteref", "", "ROLE_SYSTEM_LINK", "ROLE_SYSTEM_LINK", "LINK"},
		{"doc-backlink", "", "ROLE_SYSTEM_LINK", "ROLE_SYSTEM_LINK", "LINK"},
		{"doc-biblioref", "", "ROLE_SYSTEM_LINK", "ROLE_SYSTEM_LINK", "LINK"},
		{"doc-glossref", "", "ROLE_SYSTEM_LINK", "ROLE_SYSTEM_LINK", "LINK"},
		{"doc-biblioentry", "", "ROLE_SYSTEM_LISTITEM", "ROLE_SYSTEM_LISTITEM", "LISTITEM"},
		{"doc-endnote", "", "ROLE_SYSTEM_LISTITEM", "ROLE_SYSTEM_LISTITEM", "LISTITEM"},
		{"doc-footnote", "", "ROLE_SYSTEM_LISTITEM", "IA2_ROLE_FOOTNOTE", "FOOTNOTE"},
		{"doc-pagebreak", "", "ROLE_SYSTEM_SEPARATOR", "ROLE_SYSTEM_SEPARATOR", "SEPARATOR"},
		{"doc-cover", "", "ROLE_SYSTEM_GRAPHIC", "ROLE_SYSTEM_GRAPHIC", "GRAPHIC"},
		{"doc-subtitle", "", "ROLE_SYSTEM_GROUPING", "IA2_ROLE_HEADING", "HEADING"},
		{"doc-tip", "", "ROLE_SYSTEM_GROUPING", "IA2_ROLE_NOTE", "NOTE"},
		{"doc-notice", "", "ROLE_SYSTEM_GROUPING", "IA2_ROLE_NOTE", "NOTE"},
		{"doc-pagefooter", "", "ROLE_SYSTEM_GROUPING", "IA2_ROLE_FOOTER", "FOOTER"},
		{"doc-pageheader", "", "ROLE_SYSTEM_GROUPING", "IA2_ROLE_HEADER", "HEADER"},
		{"doc-chapter", "", "ROLE_SYSTEM_GROUPING", "IA2_ROLE_LANDMARK", "LANDMARK"},
		{"doc-toc", "", "ROLE_SYSTEM_GROUPING", "IA2_ROLE_LANDMARK", "LANDMARK"},
		{"doc-abstract", "", "ROLE_SYSTEM_GROUPING", "IA2_ROLE_SECTION", ""},
		{"caption", "", "ROLE_SYSTEM_GROUPING", "IA2_ROLE_CAPTION", "CAPTION"},
		{"Figcaption", "Figcaption", "ROLE_SYSTEM_GROUPING", "IA2_ROLE_CAPTION", "CAPTION"},
	} {
		r, ok := chromiumRoles[c.key]
		if !ok {
			t.Errorf("chromiumRoles has no %s", c.key)
			continue
		}
		lines := devInfoLines(&devInfoObject{accRole: r.msaa, ia2Role: r.ia2})
		if !slices.Contains(lines, "IAccessible accRole: "+c.msaa) || !slices.Contains(lines, "IAccessible2 role: "+c.ia2Line) {
			t.Errorf("%s: %q, want accRole %s, IAccessible2 role %s", c.key, lines, c.msaa, c.ia2Line)
		}
		fe := &preset.FocusedElement{ChromeRole: c.chromeRole}
		if c.chromeRole == "" {
			fe.Role = &c.key
		}
		if got := preset.NVDARoleName(fe); got != c.nvdaRole {
			t.Errorf("NVDARoleName(%s) = %q, want %q", c.key, got, c.nvdaRole)
		}
	}
	for _, key := range []string{"link", "doc-noteref", "doc-backlink", "doc-biblioref", "doc-glossref"} {
		if !chromiumLink(key) {
			t.Errorf("chromiumLink(%s) = false, want true (ui::IsLink)", key)
		}
	}
	if chromiumLink("doc-biblioentry") {
		t.Error("chromiumLink(doc-biblioentry) = true")
	}
	// xml-roles for a landmark with no role attribute: every form's, named
	// or not; a named region's, not an unnamed one's.
	for _, c := range []struct{ key, name, want string }{
		{"form", "", "form"}, {"form", "Prefs", "form"}, {"main", "", "main"},
		{"region", "", ""}, {"region", "News", "region"}, {"group", "", ""},
	} {
		if got := landmarkXMLRoles(c.key, c.name); got != c.want {
			t.Errorf("landmarkXMLRoles(%q, %q) = %q, want %q", c.key, c.name, got, c.want)
		}
	}
}

// NVDA's states from Chrome's: MIXED is HALFCHECKED (CHECKED dropped), a
// progress bar's INDETERMINATE; READONLY drops EDITABLE but in a list;
// HASPOPUP becomes its kind, and goes with AUTOCOMPLETE; a link into its
// own page is an INTERNAL_LINK; the IA2 attribute sort sorts.
func TestDevInfoStates(t *testing.T) {
	for _, c := range []struct {
		name string
		o    devInfoObject
		want []string
	}{
		{"mixed check box", devInfoObject{role: "CHECKBOX", accState: msaaMixed | msaaChecked | msaaFocusable, ia2State: ia2Checkable}, []string{"HALFCHECKED", "FOCUSABLE", "CHECKABLE"}},
		{"indeterminate progress bar", devInfoObject{role: "PROGRESSBAR", accState: msaaMixed | msaaReadOnly}, []string{"READONLY", "INDETERMINATE"}},
		{"busy indicator", devInfoObject{role: "BUSY_INDICATOR", accState: msaaMixed | msaaReadOnly}, []string{"READONLY", "INDETERMINATE"}},
		{"read-only field", devInfoObject{role: "EDITABLETEXT", accState: msaaReadOnly | msaaFocusable, ia2State: ia2Editable}, []string{"READONLY", "FOCUSABLE"}},
		{"list", devInfoObject{role: "LIST", accState: msaaReadOnly, ia2State: ia2Editable}, []string{"READONLY", "EDITABLE"}},
		{"listbox popup", devInfoObject{role: "COMBOBOX", accState: msaaHasPopup | msaaCollapsed, haspopup: "listbox"}, []string{"COLLAPSED", "HASPOPUP_LIST"}},
		{"menu popup", devInfoObject{role: "MENUBUTTON", accState: msaaHasPopup, haspopup: "menu"}, []string{"HASPOPUP"}},
		{"autocomplete", devInfoObject{role: "COMBOBOX", accState: msaaHasPopup, ia2State: ia2Autocompletion, haspopup: "listbox"}, []string{"AUTOCOMPLETE"}},
		{"same-page link", devInfoObject{role: "LINK", accState: msaaLinked | msaaTraversed, linkInPage: true}, []string{"VISITED", "LINKED", "INTERNAL_LINK"}},
		{"sorted header", devInfoObject{role: "TABLECOLUMNHEADER", sort: "descending"}, []string{"SORTED_DESCENDING"}},
		{"toggle button", devInfoObject{role: "TOGGLEBUTTON", accState: msaaPressed | msaaFocusable, ia2State: ia2Checkable, pyClass: classToggleButton}, []string{"PRESSED", "FOCUSABLE"}},
		{"checked switch", devInfoObject{role: "SWITCH", accState: msaaFocused | msaaPressed | msaaChecked | msaaFocusable, ia2State: ia2Checkable, pyClass: classSwitch}, []string{"FOCUSED", "FOCUSABLE", "ON"}},
		{"grid cell", devInfoObject{role: "TABLECELL", gridcell: true}, []string{"FOCUSABLE"}},
	} {
		if got := devInfoStates(&c.o); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: states %q, want %q", c.name, got, c.want)
		}
	}
}

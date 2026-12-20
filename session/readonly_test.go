package session

import "testing"

// domReadOnly works out Blink's read-only restriction: a read-only
// <textarea> or text-field <input> whatever its role, else aria-readonly on
// a role that supports it and isn't contenteditable, never when disabled.
func TestDOMReadOnly(t *testing.T) {
	s := func(v string) *string { return &v }
	for _, c := range []struct {
		name       string
		role       string
		chromeRole string
		disabled   bool
		inputType  string
		d          readOnlyDOM
		want       bool
	}{
		{"search", "searchbox", "", false, "search", readOnlyDOM{Tag: "input", ReadOnlyAttr: true}, true},
		{"number", "spinbutton", "", false, "number", readOnlyDOM{Tag: "input", ReadOnlyAttr: true}, true},
		{"email", "textbox", "", false, "email", readOnlyDOM{Tag: "input", ReadOnlyAttr: true}, true},
		{"no type", "textbox", "", false, "", readOnlyDOM{Tag: "input", ReadOnlyAttr: true}, true},
		{"unknown type", "textbox", "", false, "bogus", readOnlyDOM{Tag: "input", ReadOnlyAttr: true}, true},
		{"textarea", "textbox", "", false, "", readOnlyDOM{Tag: "textarea", ReadOnlyAttr: true}, true},
		{"native beats aria false", "searchbox", "", false, "search", readOnlyDOM{Tag: "input", ReadOnlyAttr: true, AriaReadOnly: s("false")}, true},
		{"date", "textbox", "Date", false, "date", readOnlyDOM{Tag: "input", ReadOnlyAttr: true}, false},
		{"checkbox input", "checkbox", "", false, "checkbox", readOnlyDOM{Tag: "input", ReadOnlyAttr: true}, false},
		{"readonly on a div", "generic", "", false, "", readOnlyDOM{Tag: "div", ReadOnlyAttr: true}, false},
		{"disabled", "searchbox", "", true, "search", readOnlyDOM{Tag: "input", ReadOnlyAttr: true}, false},
		{"aria checkbox", "checkbox", "", false, "", readOnlyDOM{Tag: "div", AriaReadOnly: s("true")}, true},
		{"aria any value", "slider", "", false, "", readOnlyDOM{Tag: "div", AriaReadOnly: s("yes")}, true},
		{"aria false", "checkbox", "", false, "", readOnlyDOM{Tag: "div", AriaReadOnly: s("false")}, false},
		{"aria FALSE", "checkbox", "", false, "", readOnlyDOM{Tag: "div", AriaReadOnly: s("FALSE")}, false},
		{"aria empty", "checkbox", "", false, "", readOnlyDOM{Tag: "div", AriaReadOnly: s("")}, false},
		{"aria undefined", "checkbox", "", false, "", readOnlyDOM{Tag: "div", AriaReadOnly: s("undefined")}, false},
		{"aria disabled", "checkbox", "", true, "", readOnlyDOM{Tag: "div", AriaReadOnly: s("true")}, false},
		{"aria button", "button", "", false, "", readOnlyDOM{Tag: "button", AriaReadOnly: s("true")}, false},
		{"aria tab", "tab", "", false, "", readOnlyDOM{Tag: "div", AriaReadOnly: s("true")}, false},
		{"aria tree", "tree", "", false, "", readOnlyDOM{Tag: "ul", AriaReadOnly: s("true")}, false},
		{"aria listbox", "listbox", "", false, "", readOnlyDOM{Tag: "div", AriaReadOnly: s("true")}, true},
		{"aria colour input", "button", "ColorWell", false, "color", readOnlyDOM{Tag: "input", AriaReadOnly: s("true")}, true},
		{"aria contenteditable", "textbox", "", false, "", readOnlyDOM{Tag: "div", AriaReadOnly: s("true"), ContentEditable: s("")}, false},
		{"aria plaintext-only", "textbox", "", false, "", readOnlyDOM{Tag: "div", AriaReadOnly: s("true"), ContentEditable: s("plaintext-only")}, false},
		{"aria contenteditable false", "textbox", "", false, "", readOnlyDOM{Tag: "div", AriaReadOnly: s("true"), ContentEditable: s("false")}, true},
		{"none", "searchbox", "", false, "search", readOnlyDOM{Tag: "input"}, false},
	} {
		role := &c.role
		if got := domReadOnly(role, c.chromeRole, c.disabled, c.inputType, c.d); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
	if domReadOnly(nil, "", false, "", readOnlyDOM{AriaReadOnly: s("true")}) {
		t.Error("no role: read only")
	}
}

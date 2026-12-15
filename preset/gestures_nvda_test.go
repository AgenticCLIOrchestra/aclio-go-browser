package preset

import (
	"strings"
	"testing"
)

// NVDAScripts, NVDA's scripts as its Input Gestures dialog lists them: each
// name once, each with a category and a description, no gesture bound twice;
// the factory key a binding stands for.
func TestNVDAScripts(t *testing.T) {
	names := map[string]bool{}
	gestures := map[string]string{}
	for _, s := range NVDAScripts {
		if names[s.Name] {
			t.Errorf("%s listed twice", s.Name)
		}
		names[s.Name] = true
		if s.Category == "" || strings.TrimSpace(s.Doc) == "" || s.Class == "" {
			t.Errorf("%s: class %q, category %q, description %q", s.Name, s.Class, s.Category, s.Doc)
		}
		for _, g := range s.Gestures {
			id := NormalizeNVDAGesture(g)
			if other, ok := gestures[id]; ok {
				t.Errorf("%s is %s's and %s's", g, other, s.Name)
			}
			gestures[id] = s.Name
		}
	}
	// Every global script the simulation runs by name is listed, with the
	// same description.
	for _, script := range NVDAGlobalScripts {
		s, ok := NVDAScriptNamed(script)
		if !ok {
			t.Errorf("%s isn't listed", script)
			continue
		}
		if s.Doc != NVDAGlobalScriptDoc(script) {
			t.Errorf("%s: description %q, want %q", script, s.Doc, NVDAGlobalScriptDoc(script))
		}
	}
	for _, c := range []struct {
		script, key string
		laptop, ok  bool
	}{
		{"dateTime", "NVDA+f12", false, true},
		{"activateInputGesturesDialog", "", false, false},
		{"nextHeading", "h", false, true},
	} {
		s, _ := NVDAScriptNamed(c.script)
		if key, laptop, ok := NVDAScriptFactoryKey(s); key != c.key || laptop != c.laptop || ok != c.ok {
			t.Errorf("NVDAScriptFactoryKey(%s) = %q, %v, %v", c.script, key, laptop, ok)
		}
	}
	if s, ok := NVDAFactoryScriptFor("kb:F12+NVDA"); !ok || s.Name != "dateTime" {
		t.Errorf("NVDAFactoryScriptFor(kb:F12+NVDA) = %s, %v", s.Name, ok)
	}
	if s, ok := NVDAScriptNamed("activateInputGesturesDialog"); !ok || s.Doc != "Shows the NVDA input gestures dialog" || s.Category != "Configuration" {
		t.Errorf("activateInputGesturesDialog: %+v", s)
	}
}

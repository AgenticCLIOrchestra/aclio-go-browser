package agent

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	aclio "github.com/agenticcliorchestra/aclio-go"
	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
	"github.com/agenticcliorchestra/aclio-go/jsonschema"
)

// schemaPresets are the presets whose response schemas are pinned: the
// built-ins, and one with every action, nvdaChangeMode's modes narrowed and
// selector targeting only.
func schemaPresets() map[string]preset.Preset {
	modes := preset.Full()
	modes.Name = "modes"
	modes.Actions = append(modes.Actions, action.TypeNVDAChangeMode)
	modes.Perceive.Focused = true
	modes.Targeting = action.Targeting{Selector: true}
	modes.NVDAModes = []action.NVDAMode{action.NVDAModeFocus, action.NVDAModeBrowse}
	return map[string]preset.Preset{
		"default": preset.Default(), "full": preset.Full(), "blind": preset.Blind(), "motor": preset.Motor(), "modes": modes,
	}
}

// The Claude dialect's response schema is the one sent before dialects
// (aclio-go v0.20.0), byte for byte.
func TestResponseSchemaClaudePinned(t *testing.T) {
	for name, p := range schemaPresets() {
		s, err := ResponseSchema(p, jsonschema.DialectClaude)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		got, _ := json.MarshalIndent(s, "", "  ")
		want, err := os.ReadFile(filepath.Join("testdata", "response_schema_claude_"+name+".golden.json"))
		if err != nil {
			t.Fatal(err)
		}
		if string(got)+"\n" != string(want) {
			t.Errorf("%s: Claude response schema changed:\n%s", name, got)
		}
	}
}

// The strict dialect's response schema passes CheckStrict, requires every
// property, and offers one envelope per allowed action, its type fixed, with
// the preset's targeting and NVDA modes.
func TestResponseSchemaStrict(t *testing.T) {
	if aclio.SchemaDialect(aclio.Codex) != jsonschema.DialectOpenAIStrict || aclio.SchemaDialect(aclio.Claude) != jsonschema.DialectClaude {
		t.Fatal("unexpected provider dialects")
	}
	for name, p := range schemaPresets() {
		s, err := ResponseSchema(p, jsonschema.DialectOpenAIStrict)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		raw, _ := json.Marshal(s)
		if err := jsonschema.CheckStrict(raw); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		var root map[string]any
		_ = json.Unmarshal(raw, &root)
		props := root["properties"].(map[string]any)
		if !reflect.DeepEqual(props["answer"].(map[string]any)["type"], []any{"string", "null"}) ||
			props["taskComplete"].(map[string]any)["type"] != "boolean" {
			t.Errorf("%s: taskComplete / answer = %v", name, props)
		}
		actions := props["actions"].(map[string]any)["anyOf"].([]any)
		if len(actions) != 2 || actions[1].(map[string]any)["type"] != "null" {
			t.Fatalf("%s: actions isn't nullable: %v", name, actions)
		}
		variants := actions[0].(map[string]any)["items"].(map[string]any)["anyOf"].([]any)
		if len(variants) != len(p.Actions) {
			t.Fatalf("%s: %d variants for %d actions", name, len(variants), len(p.Actions))
		}
		for i, v := range variants {
			vprops := v.(map[string]any)["properties"].(map[string]any)
			typ := vprops["type"].(map[string]any)["enum"]
			if !reflect.DeepEqual(typ, []any{string(p.Actions[i])}) {
				t.Errorf("%s: variant %d type = %v, want [%s]", name, i, typ, p.Actions[i])
			}
			data := vprops["data"].(map[string]any)
			checkStrictTarget(t, name, p.Actions[i], data, p.Targeting)
			if p.Actions[i] == action.TypeNVDAChangeMode {
				want := []any{}
				for _, m := range preset.AllowedNVDAModes(p) {
					want = append(want, string(m))
				}
				want = append(want, nil)
				if got := data["properties"].(map[string]any)["mode"].(map[string]any)["enum"]; !reflect.DeepEqual(got, want) {
					t.Errorf("%s: mode enum = %v, want %v", name, got, want)
				}
			}
		}
	}
}

// checkStrictTarget checks that a strict variant's data offers exactly the
// target kinds targeting allows, and no target with neither.
func checkStrictTarget(t *testing.T, name string, typ action.Type, data map[string]any, targeting action.Targeting) {
	t.Helper()
	props := data["properties"].(map[string]any)
	required := data["required"].([]any)
	target, ok := props["target"].(map[string]any)
	if !targeting.Selector && !targeting.Point {
		if ok || slices.Contains(required, any("target")) {
			t.Errorf("%s: %s has a target with no targeting: %v", name, typ, data)
		}
		return
	}
	if !ok {
		return // the action takes no target
	}
	if variants, ok := target["anyOf"].([]any); ok {
		target = variants[0].(map[string]any)
	}
	var kinds []string
	for k := range target["properties"].(map[string]any) {
		kinds = append(kinds, k)
	}
	var want []string
	if targeting.Point {
		want = append(want, "point")
	}
	if targeting.Selector {
		want = append(want, "selector")
	}
	slices.Sort(kinds)
	if !slices.Equal(kinds, want) || len(target["required"].([]any)) != len(want) {
		t.Errorf("%s: %s target = %v, want kinds %v", name, typ, target, want)
	}
}

// A strict answer, every optional field null, decodes as the Claude answer
// leaving them out does, and passes preset.Check the same.
func TestResponseStrictDecode(t *testing.T) {
	p := schemaPresets()["modes"]
	strict := `{"taskComplete":false,"answer":null,"actions":[
		{"type":"click","data":{"target":{"selector":"#go","point":null}}},
		{"type":"type","data":{"text":"hi","target":null}},
		{"type":"scroll","data":{"deltaX":null,"deltaY":120}},
		{"type":"nvdaChangeMode","data":{"mode":null}},
		{"type":"screenshot","data":{"name":"page","fullPage":null,"target":null}},
		{"type":"tabOpen","data":{}}]}`
	claude := `{"taskComplete":false,"actions":[
		{"type":"click","data":{"target":{"selector":"#go"}}},
		{"type":"type","data":{"text":"hi"}},
		{"type":"scroll","data":{"deltaY":120}},
		{"type":"nvdaChangeMode","data":{}},
		{"type":"screenshot","data":{"name":"page"}},
		{"type":"tabOpen","data":{}}]}`
	var s, c Response
	if err := json.Unmarshal([]byte(strict), &s); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(claude), &c); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(s, c) {
		t.Errorf("strict decodes to %+v, Claude to %+v", s, c)
	}
	for _, a := range s.Actions {
		if err := preset.Check(p, a); err != nil {
			t.Errorf("strict %s refused: %v", a.Type, err)
		}
	}

	var done Response
	if err := json.Unmarshal([]byte(`{"taskComplete":true,"actions":null,"answer":"MANGO-42"}`), &done); err != nil {
		t.Fatal(err)
	}
	if !done.TaskComplete || done.Actions != nil || done.Answer == nil || *done.Answer != "MANGO-42" {
		t.Errorf("done = %+v", done)
	}
}

// The prompt shows the schema the provider is sent.
func TestPrepareSchemaDialect(t *testing.T) {
	dir := t.TempDir()
	for _, prov := range []aclio.Provider{aclio.Claude, aclio.Codex} {
		_, schema, err := prepare(preset.Blind(), preset.State{}, aclio.Request{Provider: prov, Dir: dir})
		if err != nil {
			t.Fatal(err)
		}
		want, _ := ResponseSchema(preset.Blind(), aclio.SchemaDialect(prov))
		b, _ := json.Marshal(want)
		if schema != string(b) {
			t.Errorf("%s: prepared schema isn't its dialect's", prov)
		}
	}
}

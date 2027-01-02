package agent

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"

	aclio "github.com/agenticcliorchestra/aclio-go"
	"github.com/agenticcliorchestra/aclio-go/jsonschema"
	"github.com/agenticcliorchestra/aclio-go/opencode"
)

// rules decodes a permissions or policies value back from the config, as
// opencode would read it.
func rules(t *testing.T, v any) []map[string]string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var out []map[string]string
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func rule(action, resource, effect string) map[string]string {
	return map[string]string{"action": action, "resource": resource, "effect": effect}
}

// opencode gets read and grep only, twice over: permissions (what it offers
// the model) and policies (what no agent can lift); no MCP server, skill,
// user or project configuration, nor sharing.
func TestLockDownOpencode(t *testing.T) {
	caller := &opencode.RunOpts{
		Agent: "plan", Auto: true, TempDir: "/tmp/dbg", StructuredRetries: 4,
		MCPServers: map[string]opencode.MCPServer{"fs": {Command: []string{"fs-mcp"}}},
		Config:     map[string]any{"providers": map[string]any{"proxy": map[string]any{"name": "Proxy"}}},
	}
	loose := false
	env := []string{"OPENAI_API_KEY=k"}
	base := aclio.Request{Provider: aclio.Opencode, Dir: "/abs", OpencodeOpts: caller, Env: env,
		MCPServers: map[string]aclio.MCPServer{"files": {Command: "files-mcp"}}, StrictMCPConfig: &loose}
	got, err := lockDown(base)
	if err != nil {
		t.Fatal(err)
	}
	o := got.OpencodeOpts
	if !o.IgnoreUserConfig || o.Auto || o.MCPServers != nil || got.MCPServers != nil || got.StrictMCPConfig != nil {
		t.Errorf("opts = %+v, request MCP %v %v", o, got.MCPServers, got.StrictMCPConfig)
	}
	if o.Agent != "plan" || o.TempDir != "/tmp/dbg" || o.StructuredRetries != 4 {
		t.Errorf("other extras were dropped: %+v", o)
	}
	if want := []string{"OPENAI_API_KEY=k", "OPENCODE_DISABLE_PROJECT_CONFIG=1", "OPENCODE_CONFIG="}; !slices.Equal(got.Env, want) {
		t.Errorf("Env = %q, want %q", got.Env, want)
	}

	if got := rules(t, o.Config["permissions"]); !reflect.DeepEqual(got, []map[string]string{
		rule("*", "*", "deny"), rule("read", "*", "allow"), rule("grep", "*", "allow"),
	}) {
		t.Errorf("permissions = %v", got)
	}
	if got := rules(t, o.Config["policies"]); !reflect.DeepEqual(got, []map[string]string{
		rule("tool.use", "*", "deny"), rule("tool.use", "read:*", "allow"), rule("tool.use", "grep:*", "allow"),
		rule("mcp.use", "*", "deny"), rule("skill.use", "*", "deny"),
	}) {
		t.Errorf("policies = %v", got)
	}
	if o.Config["share"] != "disabled" || o.Config["providers"] == nil || o.Config["mcp"] != nil {
		t.Errorf("config = %v", o.Config)
	}

	// The caller's options, config map and env are left as they were.
	if !caller.Auto || caller.IgnoreUserConfig || len(caller.MCPServers) != 1 || len(caller.Config) != 1 || caller.Config["policies"] != nil {
		t.Errorf("the caller's OpencodeOpts were modified: %+v", caller)
	}
	if len(env) != 1 || base.MCPServers == nil || loose {
		t.Error("the caller's request was modified")
	}

	// nil OpencodeOpts.
	got, err = lockDown(aclio.Request{Provider: aclio.Opencode, Dir: "/abs"})
	if err != nil || got.OpencodeOpts == nil || !got.OpencodeOpts.IgnoreUserConfig || got.OpencodeOpts.Config["policies"] == nil {
		t.Errorf("nil OpencodeOpts: %+v, %v", got.OpencodeOpts, err)
	}
	if _, err := lockDown(aclio.Request{Provider: aclio.Opencode, Dir: "rel"}); err == nil {
		t.Error("a relative Dir should fail")
	}
}

// An MCP configuration's servers are allowed by name, its tools by action.
func TestLockDownOpencodeMCP(t *testing.T) {
	mcp := map[string]any{"servers": map[string]any{"browser": map[string]any{"type": "local", "command": []string{"/bin/me"}}}}
	got, err := LockDownOpencode(aclio.Request{Provider: aclio.Opencode, Dir: "/abs"}, []string{"read", "browser_act"}, mcp)
	if err != nil {
		t.Fatal(err)
	}
	cfg := got.OpencodeOpts.Config
	if !reflect.DeepEqual(cfg["mcp"], mcp) {
		t.Errorf("mcp = %v", cfg["mcp"])
	}
	if got := rules(t, cfg["policies"]); !reflect.DeepEqual(got, []map[string]string{
		rule("tool.use", "*", "deny"), rule("tool.use", "read:*", "allow"), rule("tool.use", "browser_act:*", "allow"),
		rule("mcp.use", "*", "deny"), rule("skill.use", "*", "deny"), rule("mcp.use", "browser", "allow"),
	}) {
		t.Errorf("policies = %v", got)
	}
}

// Config keys that could give the agent a tool or change its rules are
// refused, naming the key and never the value.
func TestCheckOpencodeConfig(t *testing.T) {
	for _, key := range []string{"permissions", "policies", "agents", "mcp", "plugins", "skills", "commands", "instructions",
		"references", "websearch", "experimental", "shell", "share", "lsp", "formatter", "default_agent", "model"} {
		cfg := map[string]any{"providers": map[string]any{}, key: "s3cret"}
		err := CheckOpencodeConfig(cfg)
		if err == nil || !strings.Contains(err.Error(), `"`+key+`"`) || strings.Contains(err.Error(), "s3cret") {
			t.Errorf("%s: err = %v", key, err)
		}
		if _, err := lockDown(aclio.Request{Provider: aclio.Opencode, Dir: "/abs", OpencodeOpts: &opencode.RunOpts{Config: cfg}}); err == nil {
			t.Errorf("%s: lockDown should fail", key)
		}
	}
	if err := CheckOpencodeConfig(map[string]any{"providers": 1, "identities": 1, "compaction": 1, "tool_output": 1, "timezone": "UTC", "username": "u"}); err != nil {
		t.Errorf("allowed keys: %v", err)
	}
}

// opencode's schema is Claude's dialect: opencode checks it itself.
func TestResponseSchemaOpencode(t *testing.T) {
	if aclio.SchemaDialect(aclio.Opencode) != jsonschema.DialectClaude {
		t.Fatal("opencode's dialect changed; ResponseSchema's docs say Claude's")
	}
}

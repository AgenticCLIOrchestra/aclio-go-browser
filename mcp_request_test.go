package browser

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"testing"

	aclio "github.com/agenticcliorchestra/aclio-go"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
	"github.com/agenticcliorchestra/aclio-go/claude"
	"github.com/agenticcliorchestra/aclio-go/codex"
	"github.com/agenticcliorchestra/aclio-go/opencode"
)

func envOf(m map[string]string) func(string) (string, bool) {
	return func(k string) (string, bool) { v, ok := m[k]; return v, ok }
}

func TestMCPRequestCodex(t *testing.T) {
	caller := &codex.RunOpts{Model: "gpt-x", Sandbox: codex.SandboxDangerFull, TempDir: "/w/debug",
		MCPServers: map[string]codex.MCPServer{"fs": {Command: "fs-server"}},
		Config:     map[string]string{"model_provider": `"proxy"`, "model_providers.proxy.env_key": `"PROXY_KEY"`}}
	strict := false
	base := aclio.Request{Provider: aclio.Codex, Dir: "/w/agent", CodexOpts: caller, JSONSchema: "{}", ResumeID: "old",
		Env:        []string{"TOKEN=x", "LANG=C", "TOKEN=y", "NOEQUALS", "BAD\xff=1", "=v", mcpConfigEnv + "=z"},
		MCPServers: map[string]aclio.MCPServer{"other": {Command: "other"}}, StrictMCPConfig: &strict}
	host := envOf(map[string]string{"DISPLAY": ":0", "PLAYWRIGHT_BROWSERS_PATH": "/pw", "PLAYWRIGHT_DRIVER_PATH": "/d", "PLAYWRIGHT_NODEJS_PATH": "/n", "PLAYWRIGHT_CLI_PATH": "/c", "HOME": "/h"})
	r, err := mcpRequest(base, "the prompt", "/bin/me", []byte(`{"preset":"blind"}`), host)
	if err != nil {
		t.Fatal(err)
	}
	if r.Prompt != "the prompt" || r.JSONSchema != "" || r.ResumeID != "" || r.MCPServers != nil || r.StrictMCPConfig != nil || r.ClaudeOpts != nil {
		t.Errorf("request = %+v", r)
	}
	c := r.CodexOpts
	if !c.IgnoreUserConfig || c.Sandbox != codex.SandboxReadOnly || !c.SkipGitRepoCheck || c.Model != "gpt-x" || c.TempDir != "/w/debug" {
		t.Errorf("codex opts = %+v", c)
	}
	// The caller's Config overrides reach the run (they apply with
	// IgnoreUserConfig), and the caller's map is left as it was.
	if want := map[string]string{"model_provider": `"proxy"`, "model_providers.proxy.env_key": `"PROXY_KEY"`}; !maps.Equal(c.Config, want) || !maps.Equal(caller.Config, want) {
		t.Errorf("Config = %v, the caller's %v", c.Config, caller.Config)
	}
	if len(c.MCPServers) != 1 {
		t.Fatalf("servers = %v", c.MCPServers)
	}
	s := c.MCPServers["browser"]
	if s.Command != "/bin/me" || !slices.Equal(s.Args, []string{mcpServeArg}) || len(s.Env) != 1 || s.Env[mcpConfigEnv] != `{"preset":"blind"}` {
		t.Errorf("server = %+v", s)
	}
	if !slices.Equal(s.EnabledTools, []string{"observe", "act", "finish"}) || s.StartupTimeoutSec != 120 || s.ToolTimeoutSec != 900 {
		t.Errorf("server = %+v", s)
	}
	if want := []string{"DISPLAY", "LANG", "PLAYWRIGHT_BROWSERS_PATH", "PLAYWRIGHT_CLI_PATH", "PLAYWRIGHT_DRIVER_PATH", "PLAYWRIGHT_NODEJS_PATH", "TOKEN"}; !slices.Equal(s.EnvVars, want) {
		t.Errorf("EnvVars = %v, want %v", s.EnvVars, want)
	}
	if caller.Sandbox != codex.SandboxDangerFull || caller.IgnoreUserConfig || caller.SkipGitRepoCheck || len(caller.MCPServers) != 1 || caller.MCPServers["browser"].Command != "" {
		t.Errorf("the caller's CodexOpts were modified: %+v", caller)
	}
	if base.MCPServers == nil || base.StrictMCPConfig == nil {
		t.Error("the caller's request was modified")
	}

	r, err = mcpRequest(aclio.Request{Provider: aclio.Codex}, "p", "/bin/me", nil, envOf(nil))
	if err != nil || r.CodexOpts == nil || r.CodexOpts.MCPServers["browser"].EnvVars != nil {
		t.Errorf("nil CodexOpts, no env: %+v, %v", r.CodexOpts, err)
	}
}

func TestMCPRequestClaude(t *testing.T) {
	caller := &claude.RunOpts{AllowedTools: []string{"Bash"}, TempDir: "/w/debug"}
	base := aclio.Request{Provider: aclio.Claude, Dir: "/w/agent", ClaudeOpts: caller, Env: []string{"A=1"}}
	r, err := mcpRequest(base, "the prompt", "/bin/me", []byte("cfg"), envOf(map[string]string{"DISPLAY": ":0"}))
	if err != nil {
		t.Fatal(err)
	}
	s, ok := r.MCPServers["browser"]
	if !ok || len(r.MCPServers) != 1 || s.Command != "/bin/me" || !slices.Equal(s.Args, []string{mcpServeArg}) || s.Env[mcpConfigEnv] != "cfg" {
		t.Errorf("servers = %+v", r.MCPServers)
	}
	if r.StrictMCPConfig == nil || !*r.StrictMCPConfig || r.CodexOpts != nil {
		t.Errorf("request = %+v", r)
	}
	if !slices.Equal(r.ClaudeOpts.AllowedTools, mcpAllowedTools) || r.ClaudeOpts.TempDir != "/w/debug" {
		t.Errorf("claude opts = %+v", r.ClaudeOpts)
	}
	if want := []string{"A=1", "MCP_TIMEOUT=120000", "MCP_TOOL_TIMEOUT=900000"}; !slices.Equal(r.Env, want) {
		t.Errorf("Env = %v, want %v", r.Env, want)
	}
	if !slices.Equal(caller.AllowedTools, []string{"Bash"}) || len(base.Env) != 1 {
		t.Error("the caller's request was modified")
	}
}

func TestMCPRequestOtherProvider(t *testing.T) {
	if _, err := mcpRequest(aclio.Request{Provider: "gemini"}, "p", "/bin/me", nil, envOf(nil)); err == nil {
		t.Error("gemini: no error")
	}
	if _, err := runMCP(Request{Task: "x", Agent: aclio.Request{Provider: "gemini"}}, preset.Preset{Name: "blind"}, Dirs{Working: t.TempDir()}); err == nil {
		t.Error("runMCP gemini: no error")
	}
}

func TestMCPRequestCodexToolConfig(t *testing.T) {
	base := aclio.Request{Provider: aclio.Codex, Dir: "/w/agent",
		CodexOpts: &codex.RunOpts{Config: map[string]string{"features.web_search_request": "true"}}}
	if _, err := mcpRequest(base, "p", "/bin/me", []byte(`{}`), envOf(nil)); err == nil {
		t.Error("a features.* Config key should fail")
	}
}

// opencode's browser server is its own config entry (timeouts, no Code
// Mode), its configuration in the inherited environment rather than the
// config opencode substitutes in; the tools are read, grep and the browser
// tools, locked down as in turns.
func TestMCPRequestOpencode(t *testing.T) {
	caller := &opencode.RunOpts{Agent: "plan", Auto: true, TempDir: "/w/debug",
		MCPServers: map[string]opencode.MCPServer{"fs": {Command: []string{"fs-server"}}},
		Config:     map[string]any{"providers": map[string]any{"proxy": map[string]any{}}}}
	base := aclio.Request{Provider: aclio.Opencode, Dir: "/w/agent", OpencodeOpts: caller, JSONSchema: "{}", ResumeID: "old",
		Env: []string{"TOKEN=x"}, MCPServers: map[string]aclio.MCPServer{"other": {Command: "other"}}}
	r, err := mcpRequest(base, "the prompt", "/bin/me", []byte(`{"preset":"blind"}`), envOf(nil))
	if err != nil {
		t.Fatal(err)
	}
	if r.Prompt != "the prompt" || r.JSONSchema != "" || r.ResumeID != "" || r.MCPServers != nil || r.ClaudeOpts != nil || r.CodexOpts != nil {
		t.Errorf("request = %+v", r)
	}
	if want := []string{"TOKEN=x", mcpConfigEnv + `={"preset":"blind"}`, "OPENCODE_DISABLE_PROJECT_CONFIG=1", "OPENCODE_CONFIG="}; !slices.Equal(r.Env, want) {
		t.Errorf("Env = %q, want %q", r.Env, want)
	}
	o := r.OpencodeOpts
	if !o.IgnoreUserConfig || o.Auto || o.MCPServers != nil || o.Agent != "plan" || o.TempDir != "/w/debug" || o.Config["providers"] == nil {
		t.Errorf("opencode opts = %+v", o)
	}
	b, err := json.Marshal(o.Config)
	if err != nil {
		t.Fatal(err)
	}
	var cfg struct {
		MCP struct {
			Servers map[string]struct {
				Type     string   `json:"type"`
				Command  []string `json:"command"`
				CodeMode *bool    `json:"codemode"`
			} `json:"servers"`
			Timeout struct{ Startup, Execution int } `json:"timeout"`
		} `json:"mcp"`
		Permissions []map[string]string `json:"permissions"`
		Policies    []map[string]string `json:"policies"`
	}
	if err := json.Unmarshal(b, &cfg); err != nil {
		t.Fatal(err)
	}
	s, ok := cfg.MCP.Servers["browser"]
	if !ok || len(cfg.MCP.Servers) != 1 || s.Type != "local" || !slices.Equal(s.Command, []string{"/bin/me", mcpServeArg}) || s.CodeMode == nil || *s.CodeMode {
		t.Errorf("servers = %+v", cfg.MCP.Servers)
	}
	if cfg.MCP.Timeout.Startup != 120000 || cfg.MCP.Timeout.Execution != 900000 {
		t.Errorf("timeout = %+v", cfg.MCP.Timeout)
	}
	if strings.Contains(string(b), "blind") {
		t.Errorf("the server's configuration is in opencode's config: %s", b)
	}
	var allowed []string
	for _, p := range cfg.Permissions {
		if p["effect"] == "allow" {
			allowed = append(allowed, p["action"])
		}
	}
	if want := []string{"read", "grep", "browser_observe", "browser_act", "browser_finish"}; !slices.Equal(allowed, want) {
		t.Errorf("allowed = %v, want %v", allowed, want)
	}
	if last := cfg.Policies[len(cfg.Policies)-1]; last["action"] != "mcp.use" || last["resource"] != "browser" || last["effect"] != "allow" {
		t.Errorf("policies = %v", cfg.Policies)
	}
	if !caller.Auto || caller.IgnoreUserConfig || len(caller.MCPServers) != 1 || len(caller.Config) != 1 || len(base.Env) != 1 {
		t.Errorf("the caller's request was modified: %+v", caller)
	}

	// A Config key that could give the agent a tool is refused here too.
	base.OpencodeOpts = &opencode.RunOpts{Config: map[string]any{"agents": map[string]any{}}}
	if _, err := mcpRequest(base, "p", "/bin/me", []byte(`{}`), envOf(nil)); err == nil {
		t.Error("an agents Config key should fail")
	}
}

package browser

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	aclio "github.com/agenticcliorchestra/aclio-go"
	"github.com/agenticcliorchestra/aclio-go-browser/agent"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// The MCP handshake and tool list need no browser: the server answers them
// while the browser is still opening.
func TestMCPProtocol(t *testing.T) {
	var out bytes.Buffer
	s := &mcpServer{p: preset.Blind(), out: &out, ready: make(chan struct{})}
	handleMCP(s, []byte(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","capabilities":{},"clientInfo":{"name":"t","version":"1"}}}`))
	handleMCP(s, []byte(`{"jsonrpc":"2.0","method":"notifications/initialized"}`))
	handleMCP(s, []byte(`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`))
	handleMCP(s, []byte(`{"jsonrpc":"2.0","id":3,"method":"resources/list"}`))
	handleMCP(s, []byte(`not json`))
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 4 {
		t.Fatalf("%d replies (the notification gets none):\n%s", len(lines), out.String())
	}
	var init struct {
		ID     int `json:"id"`
		Result struct {
			ProtocolVersion string         `json:"protocolVersion"`
			Capabilities    map[string]any `json:"capabilities"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(lines[0]), &init); err != nil || init.ID != 1 || init.Result.ProtocolVersion != "2025-03-26" || init.Result.Capabilities["tools"] == nil {
		t.Fatalf("initialize: %v %s", err, lines[0])
	}
	var list struct {
		Result struct {
			Tools []struct {
				Name        string         `json:"name"`
				InputSchema map[string]any `json:"inputSchema"`
			} `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(lines[1]), &list); err != nil || len(list.Result.Tools) != 3 {
		t.Fatalf("tools/list: %v %s", err, lines[1])
	}
	names := []string{list.Result.Tools[0].Name, list.Result.Tools[1].Name, list.Result.Tools[2].Name}
	if strings.Join(names, ",") != "observe,act,finish" {
		t.Fatalf("tools %v", names)
	}
	// act's actions are the preset's: Blind offers no click.
	act, _ := json.Marshal(list.Result.Tools[1].InputSchema)
	if !strings.Contains(string(act), `"press"`) || strings.Contains(string(act), `"click"`) {
		t.Fatalf("act schema: %s", act)
	}
	if !strings.Contains(lines[2], `"code":-32601`) || !strings.Contains(lines[3], `"code":-32700`) {
		t.Fatalf("errors: %s / %s", lines[2], lines[3])
	}
}

// A browser that failed to open makes every tool call an error the agent
// sees, not a crash.
func TestMCPToolWithoutBrowser(t *testing.T) {
	s := &mcpServer{p: preset.Default(), ready: make(chan struct{}), openErr: errBoom}
	close(s.ready)
	if _, err := callMCPTool(s, "observe", nil); err == nil || !strings.Contains(err.Error(), "couldn't be opened") {
		t.Fatalf("observe: %v", err)
	}
}

type boom struct{}

func (boom) Error() string { return "boom" }

var errBoom error = boom{}

func TestRenderMCP(t *testing.T) {
	text, err := agent.RenderMCP("", "Find the price", preset.Blind(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"mcp__browser__observe", "mcp__browser__act", "mcp__browser__finish", "Find the price", "VoiceOver"} {
		if !strings.Contains(text, want) {
			t.Errorf("no %q in the MCP prompt", want)
		}
	}
	if strings.Contains(text, "{") && strings.Contains(text, "{task}") {
		t.Error("an unreplaced placeholder")
	}
	if _, err := agent.RenderMCP("no task here", "x", preset.Default(), nil); err == nil {
		t.Error("a template without {task}: no error")
	}
}

func TestModeChecked(t *testing.T) {
	if _, err := checkRequest(Request{Task: "x", Agent: aclio.Request{Provider: aclio.Claude}, Mode: "telepathy"}); err == nil || !strings.Contains(err.Error(), "Mode") {
		t.Fatalf("unknown mode: %v", err)
	}
	if _, err := BuiltinPreset("blind"); err != nil {
		t.Fatal(err)
	}
	if _, err := BuiltinPreset("nope"); err == nil {
		t.Fatal("unknown preset: no error")
	}
}

package browser

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	aclio "github.com/agenticcliorchestra/aclio-go"
	"github.com/agenticcliorchestra/aclio-go-browser/agent"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
	"github.com/agenticcliorchestra/aclio-go/claude"
)

// Mode is how the agent drives the browser.
type Mode string

const (
	// ModeTurns (the zero value) runs the task turn by turn: each turn the
	// agent is shown the page and answers with structured output, a batch
	// of actions, which Run performs before the next turn.
	ModeTurns Mode = ""
	// ModeMCP runs the task as one agent run with the browser tools, an MCP
	// server that owns the browser: the agent observes, acts (a batch of
	// actions, answered with their outcomes and the page state after) and
	// finishes with tool calls. The same presets, checks and page state as
	// ModeTurns. Claude only. The server is the caller's own executable,
	// started again by the CLI: its main must call ServeMCPIfAsked first.
	ModeMCP Mode = "mcp"
)

// mcpServeArg is the argument Run starts the caller's executable with as the
// MCP server, and mcpConfigEnv the variable that carries its mcpConfig.
const (
	mcpServeArg   = "__aclio-go-browser-mcp__"
	mcpConfigEnv  = "ACLIO_GO_BROWSER_MCP"
	mcpServerName = "browser"
	mcpResultFile = "mcp-result.json"
)

// mcpAllowedTools are the agent's tools in ModeMCP: reading its working dir, and
// the browser tools.
var mcpAllowedTools = []string{"Read(./**)", "Grep(./**)", "mcp__browser__observe", "mcp__browser__act", "mcp__browser__finish"}

// ServeMCPIfAsked serves the browser tools when this process was started as
// ModeMCP's MCP server, and reports whether it was; main must then return
// (or exit) without doing anything else. Call it first thing in main of a
// program that runs tasks in ModeMCP. resolve turns the task's preset name
// (Preset.Name) back into the preset; nil means the built-in presets
// (BuiltinPreset).
func ServeMCPIfAsked(resolve func(name string) (preset.Preset, error)) bool {
	if len(os.Args) < 2 || os.Args[1] != mcpServeArg {
		return false
	}
	if resolve == nil {
		resolve = BuiltinPreset
	}
	var cfg mcpConfig
	if err := json.Unmarshal([]byte(os.Getenv(mcpConfigEnv)), &cfg); err != nil {
		fmt.Fprintf(os.Stderr, "aclio-go-browser MCP server: reading its configuration: %v\n", err)
		os.Exit(1)
	}
	p, err := resolve(cfg.Preset)
	if err == nil {
		err = preset.Validate(p)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "aclio-go-browser MCP server: preset %q: %v\n", cfg.Preset, err)
		os.Exit(1)
	}
	// Stdout carries the protocol: anything else printed goes to stderr.
	protocol := os.Stdout
	os.Stdout = os.Stderr
	if err := serveMCP(os.Stdin, protocol, cfg, p); err != nil {
		fmt.Fprintf(os.Stderr, "aclio-go-browser MCP server: %v\n", err)
		os.Exit(1)
	}
	return true
}

// BuiltinPreset is the built-in preset named name (preset.Builtins).
func BuiltinPreset(name string) (preset.Preset, error) {
	for _, p := range preset.Builtins() {
		if p.Name == name {
			return p, nil
		}
	}
	return preset.Preset{}, fmt.Errorf("no built-in preset %q", name)
}

// runMCP does the task in ModeMCP: one Claude run whose browser tools are an
// MCP server (this executable again, see ServeMCPIfAsked) that opens the
// browser, the start URLs and the screen reader as Run does.
func runMCP(req Request, p preset.Preset, dirs Dirs) (Result, error) {
	res := Result{Dirs: dirs}
	if req.Agent.Provider != aclio.Claude {
		return res, errors.New("browser: ModeMCP needs Agent.Provider Claude")
	}
	if p.Name == "" {
		return res, errors.New("browser: ModeMCP needs a named preset: the MCP server finds it by Preset.Name")
	}
	agentDir := filepath.Join(dirs.Working, agentSubdir)
	if err := os.MkdirAll(agentDir, 0o755); err != nil {
		return res, fmt.Errorf("browser: creating the agent dir: %w", err)
	}
	base := agentRequest(req.Agent, agentDir, filepath.Join(dirs.Working, debugSubdir))
	maxActs := req.MaxTurns
	if maxActs == 0 {
		maxActs = DefaultMaxTurns
	}
	resultFile := filepath.Join(dirs.Working, mcpResultFile)
	_ = os.Remove(resultFile)
	cfg, err := json.Marshal(mcpConfig{
		Preset: p.Name, StartURLs: req.StartURLs, Options: req.Options, Dirs: dirs,
		AgentDir: agentDir, DebugDir: debugDir(base), Name: base.Name, MaxActs: maxActs, ResultFile: resultFile,
	})
	if err != nil {
		return res, err
	}
	exe, err := os.Executable()
	if err != nil {
		return res, fmt.Errorf("browser: finding this executable for the MCP server: %w", err)
	}
	text, err := agent.RenderMCP(valueOr(req.MCPPrompt, ""), req.Task, p, nil)
	if err != nil {
		return res, err
	}

	r := base
	r.Prompt = text
	r.JSONSchema = ""
	r.ResumeID = ""
	r.MCPServers = map[string]aclio.MCPServer{mcpServerName: {Command: exe, Args: []string{mcpServeArg}, Env: map[string]string{mcpConfigEnv: string(cfg)}}}
	strict := true
	r.StrictMCPConfig = &strict
	c := claude.RunOpts{}
	if r.ClaudeOpts != nil {
		c = *r.ClaudeOpts
	}
	c.AllowedTools = slices.Clone(mcpAllowedTools)
	c.MCPServers, c.StrictMCPConfig = nil, nil
	r.ClaudeOpts = &c
	// The browser opens before the first tool call, and an act may wait on
	// the page: give the CLI time for both.
	r.Env = append(slices.Clone(r.Env), "MCP_TIMEOUT=120000", "MCP_TOOL_TIMEOUT=900000")

	run, err := aclio.Run(r)
	res.SessionID = run.SessionID
	res.CostUSD = run.CostUSD
	res.InputTokens, res.OutputTokens = run.InputTokens, run.OutputTokens
	var out mcpResult
	if b, rerr := os.ReadFile(resultFile); rerr == nil {
		_ = json.Unmarshal(b, &out)
	}
	res.Turns = out.Acts
	res.Completed, res.Answer = out.Completed, out.Answer
	if err != nil {
		return res, err
	}
	if !res.Completed {
		if out.Acts >= maxActs {
			return res, fmt.Errorf("browser: %w (%d)", ErrTurnLimit, maxActs)
		}
		return res, errors.New("browser: the agent stopped without finishing the task")
	}
	return res, nil
}

package browser

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	aclio "github.com/agenticcliorchestra/aclio-go"
	"github.com/agenticcliorchestra/aclio-go-browser/agent"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
	"github.com/agenticcliorchestra/aclio-go/claude"
	"github.com/agenticcliorchestra/aclio-go/codex"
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
	// ModeTurns. Claude, Codex or opencode. The server is the caller's own
	// executable, started again by the CLI: its main must call
	// ServeMCPIfAsked first.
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

// mcpCodexTools are the browser server's tools Codex gets in ModeMCP (its own
// shell stays in the read-only sandbox).
var mcpCodexTools = []string{"observe", "act", "finish"}

// mcpOpencodeTools are opencode's tools in ModeMCP, as permission actions:
// reading its working dir, and the browser tools, which opencode names
// <server>_<tool>.
var mcpOpencodeTools = append(slices.Clone(agent.OpencodeTools), "browser_observe", "browser_act", "browser_finish")

// mcpHostEnv are the host's variables the browser server may need, passed on
// to it with Codex (which starts it with a cleared environment) when set: a
// display for a headed browser, and where Playwright's driver, its Node.js
// and the browsers are.
var mcpHostEnv = []string{"DISPLAY", "WAYLAND_DISPLAY", "XAUTHORITY", "XDG_RUNTIME_DIR", "DBUS_SESSION_BUS_ADDRESS", "PLAYWRIGHT_BROWSERS_PATH", "PLAYWRIGHT_DRIVER_PATH", "PLAYWRIGHT_NODEJS_PATH", "PLAYWRIGHT_CLI_PATH", "LD_LIBRARY_PATH"}

// The browser opens before the first tool call, and an act may wait on the
// page: the CLI's timeouts for the browser server's startup and tool calls.
const (
	mcpStartupTimeoutSec = 120
	mcpToolTimeoutSec    = 900
)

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

// runMCP does the task in ModeMCP: one Claude, Codex or opencode run whose browser
// tools are an MCP server (this executable again, see ServeMCPIfAsked) that
// opens the browser, the start URLs and the screen reader as Run does.
func runMCP(req Request, p preset.Preset, dirs Dirs) (Result, error) {
	res := Result{Dirs: dirs}
	switch req.Agent.Provider {
	case aclio.Claude, aclio.Codex, aclio.Opencode:
	default:
		return res, errMCPProvider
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

	r, err := mcpRequest(base, text, exe, cfg, os.LookupEnv)
	if err != nil {
		return res, err
	}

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

var errMCPProvider = errors.New("browser: ModeMCP needs Agent.Provider Claude, Codex or Opencode")

// mcpRequest is ModeMCP's agent run: base (from agentRequest) with prompt, and
// the browser server (the executable exe, started with mcpServeArg and cfg)
// as its only MCP server and the browser tools as its only tools. lookupEnv
// reads the host's environment (os.LookupEnv). base's provider extras are
// copied, never modified.
func mcpRequest(base aclio.Request, prompt, exe string, cfg []byte, lookupEnv func(string) (string, bool)) (aclio.Request, error) {
	r := base
	r.Prompt = prompt
	r.JSONSchema = ""
	r.ResumeID = ""
	server := aclio.MCPServer{Command: exe, Args: []string{mcpServeArg}, Env: map[string]string{mcpConfigEnv: string(cfg)}}
	switch r.Provider {
	case aclio.Claude:
		r.MCPServers = map[string]aclio.MCPServer{mcpServerName: server}
		strict := true
		r.StrictMCPConfig = &strict
		c := claude.RunOpts{}
		if r.ClaudeOpts != nil {
			c = *r.ClaudeOpts
		}
		c.AllowedTools = slices.Clone(mcpAllowedTools)
		c.MCPServers, c.StrictMCPConfig = nil, nil
		r.ClaudeOpts = &c
		r.Env = append(slices.Clone(r.Env),
			fmt.Sprintf("MCP_TIMEOUT=%d", mcpStartupTimeoutSec*1000), fmt.Sprintf("MCP_TOOL_TIMEOUT=%d", mcpToolTimeoutSec*1000))
	case aclio.Codex:
		c := codex.RunOpts{}
		if r.CodexOpts != nil {
			c = *r.CodexOpts
		}
		if err := agent.CheckCodexConfig(c.Config); err != nil {
			return aclio.Request{}, err
		}
		// Codex's own server rather than the shared one: its tools can be
		// narrowed and its timeouts set.
		c.MCPServers = map[string]codex.MCPServer{mcpServerName: {
			Command: server.Command, Args: server.Args, Env: server.Env,
			EnvVars:           mcpCodexEnvVars(r.Env, server.Env, lookupEnv),
			EnabledTools:      slices.Clone(mcpCodexTools),
			StartupTimeoutSec: mcpStartupTimeoutSec, ToolTimeoutSec: mcpToolTimeoutSec,
		}}
		// Strict: none of the user's own Codex servers.
		c.IgnoreUserConfig = true
		// As in turns (agent's lockDown): a read-only sandbox, and the
		// working dir is a fresh directory, not a git checkout.
		c.Sandbox = codex.SandboxReadOnly
		c.SkipGitRepoCheck = true
		r.CodexOpts = &c
		r.MCPServers, r.StrictMCPConfig = nil, nil
	case aclio.Opencode:
		// opencode's own server entry rather than the shared one: its
		// timeouts can be set, and Code Mode turned off so the browser tools
		// are offered directly. opencode substitutes {env:...} and
		// {file:...} throughout its configuration, so the server's
		// configuration goes in the environment it inherits from opencode,
		// with Agent.Env and the host's, not in the configuration.
		mcp := map[string]any{
			"servers": map[string]any{mcpServerName: map[string]any{
				"type": "local", "command": []string{exe, mcpServeArg}, "codemode": false,
			}},
			"timeout": map[string]any{"startup": mcpStartupTimeoutSec * 1000, "execution": mcpToolTimeoutSec * 1000},
		}
		r.Env = append(slices.Clone(r.Env), mcpConfigEnv+"="+string(cfg))
		// As in turns (agent's LockDownOpencode): only these tools, in the
		// working dir, with no other MCP server.
		return agent.LockDownOpencode(r, mcpOpencodeTools, mcp)
	default:
		return aclio.Request{}, errMCPProvider
	}
	return r, nil
}

// mcpCodexEnvVars names the variables Codex passes on to the browser server,
// which it starts with a cleared environment (its defaults, such as HOME and
// PATH, and the server's Env): every key of env (Agent.Env, which the server
// inherits on Claude), and those of mcpHostEnv that lookupEnv finds set.
// Sorted, without duplicates. Only the names go on Codex's command line: it
// copies the values from its own environment.
func mcpCodexEnvVars(env []string, serverEnv map[string]string, lookupEnv func(string) (string, bool)) []string {
	var names []string
	for _, kv := range env {
		// As aclio-go's own mapping of Request.Env: skip entries without
		// "=", keys that are not UTF-8, and keys the server's Env sets.
		k, _, ok := strings.Cut(kv, "=")
		if _, set := serverEnv[k]; ok && k != "" && utf8.ValidString(k) && !set {
			names = append(names, k)
		}
	}
	for _, k := range mcpHostEnv {
		if _, ok := lookupEnv(k); ok {
			names = append(names, k)
		}
	}
	slices.Sort(names)
	return slices.Compact(names)
}

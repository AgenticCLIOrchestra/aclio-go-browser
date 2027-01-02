// Package agent runs the agent's side of a browser task, one turn at a time.
// It never touches the browser: each turn it shows the agent the page state
// the caller captured and returns the actions the agent asks for. Performing
// them, and capturing the next state, is the caller's job (see the session
// package).
//
// Every turn function takes a prompt template, and it is required. To use
// ours, pass DefaultInitialPrompt / DefaultSubsequentPrompt:
//
//	turn, err := agent.Initial(agent.InitialRequest{
//	    Prompt:  agent.DefaultInitialPrompt,
//	    Task:    "Find the cheapest flight to Lisbon next Friday",
//	    Preset:  preset.Default(),
//	    State:   state,
//	    Request: aclio.Request{Provider: aclio.Claude, Dir: workDir},
//	})
//
// The agent gets no direct access to anything but its own working directory:
// Claude is allowed only the Read and Grep tools, limited to that directory,
// Codex runs in a read-only sandbox, and opencode gets only its read and grep
// tools, inside that directory (see LockDownOpencode). Whatever else it does
// goes through the actions its preset allows.
package agent

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	aclio "github.com/agenticcliorchestra/aclio-go"
	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
	"github.com/agenticcliorchestra/aclio-go/claude"
	"github.com/agenticcliorchestra/aclio-go/codex"
	"github.com/agenticcliorchestra/aclio-go/jsonschema"
	"github.com/agenticcliorchestra/aclio-go/opencode"
)

// DefaultInitialPrompt is our template for the first turn. It uses every
// initial placeholder.
//
//go:embed INITIAL_PROMPT.md
var DefaultInitialPrompt string

// DefaultSubsequentPrompt is our template for every later turn. It uses every
// subsequent placeholder.
//
//go:embed SUBSEQUENT_PROMPT.md
var DefaultSubsequentPrompt string

// screenReaderGuide explains the screen-reader output and the focused
// element, for a preset that perceives the focused element.
//
//go:embed SCREEN_READER.md
var screenReaderGuide string

// Placeholders a template may use. A template can use any subset; any other
// {lower_snake_case} token in it is an error.
const (
	// Initial turn.
	PlaceholderTask           = "{task}"            // the user's task
	PlaceholderPageState      = "{page_state}"      // the preset's description of the page
	PlaceholderResponseSchema = "{response_schema}" // the JSON schema the agent must answer with
	PlaceholderExamples       = "{examples}"        // examples the preset allows
	PlaceholderArtifacts      = "{artifacts}"       // how to use artifacts; empty if the preset has none
	PlaceholderScreenReader   = "{screen_reader}"   // what the screen readers' output and the focused element mean; empty if the preset doesn't perceive the focused element

	// Subsequent turns (plus PlaceholderPageState).
	PlaceholderPerformedActions = "{performed_actions}" // the last batch, with outcomes
)

// claudeTools are the only tools Claude gets: Read and Grep, both limited to
// its working directory, where each turn's snapshot files are. Grep lets it
// find the part of a large DOM it needs before reading around it.
var claudeTools = []string{"Read(./**)", "Grep(./**)"}

// OpencodeTools are the only opencode tools the agent gets: read and grep,
// the same as Claude's, kept inside its working directory.
var OpencodeTools = []string{"read", "grep"}

// Response is what the agent answers each turn with.
type Response struct {
	// TaskComplete is true once the task is done.
	TaskComplete bool `json:"taskComplete"`
	// Actions to perform next, in order. Empty when TaskComplete.
	Actions []action.Action `json:"actions,omitempty"`
	// Answer is the information the task asked for, set on the final turn.
	Answer *string `json:"answer,omitempty"`
}

// InitialRequest starts a task.
type InitialRequest struct {
	// Prompt is the template. Required; DefaultInitialPrompt is ours.
	Prompt string
	// Task is what the user wants done. Required.
	Task string
	// Preset decides which actions the agent is offered and how the page is
	// described.
	Preset preset.Preset
	// State is the page state the caller captured. Its file paths must be
	// inside Request.Dir, since that is all the agent can read.
	State preset.State
	// Examples shown to the agent. nil means DefaultExamples(); either way
	// only the examples Preset allows are shown. Pass an empty, non-nil slice
	// for none.
	Examples []Example
	// Request carries the provider, its working directory (Dir, required and
	// absolute), model, name, streaming, log writer and provider extras such
	// as ClaudeOpts.TempDir. Prompt, JSONSchema and ResumeID are set by this
	// package, and so are the agent's tools.
	Request aclio.Request
	// Session, when set, runs the turn on this session (see StartSession)
	// instead of a fresh CLI call. Request.Dir must still be the session's
	// working dir, since snapshot paths are made relative to it.
	Session *aclio.Session
}

// SubsequentRequest continues a task with the outcome of the last batch.
type SubsequentRequest struct {
	// Prompt is the template. Required; DefaultSubsequentPrompt is ours.
	Prompt string
	// SessionID continues the conversation. Required without Session:
	// Turn.SessionID from the previous turn.
	SessionID string
	// ResumeTotals, with SessionID (not Session), is the conversation's
	// running cost and token totals: Turn.Result.SessionTotals from the
	// previous turn. A Claude call that resumes a session reports the
	// session's running totals, the earlier turns included; with
	// ResumeTotals, this turn's Result reports its own. nil: the Result is
	// as Claude reports it. Ignored with Session (it reports each turn's own
	// already) and by Codex and opencode.
	ResumeTotals *aclio.Totals
	// Performed is the outcome of the last batch of actions.
	Performed []action.Performed
	// Preset must be the same preset as the first turn's.
	Preset preset.Preset
	// State is the page state after the last batch.
	State preset.State
	// Request as for InitialRequest.
	Request aclio.Request
	// Session, when set, continues the conversation on this session (the one
	// the first turn ran on) instead of resuming SessionID in a fresh CLI
	// call.
	Session *aclio.Session
}

// Turn is one agent turn.
type Turn struct {
	// SessionID continues the conversation in the next SubsequentRequest.
	SessionID string
	// Response is what the agent asked for.
	Response Response
	// Result is the provider's report on the call (cost, tokens, …).
	Result aclio.Result
}

// Initial runs the first turn of a task.
func Initial(req InitialRequest) (Turn, error) {
	text, schema, err := renderInitial(req)
	if err != nil {
		return Turn{}, err
	}
	if req.Session != nil {
		return send(req.Session, text)
	}
	return run(req.Request, text, schema, "", nil)
}

// Subsequent runs a later turn of a task.
func Subsequent(req SubsequentRequest) (Turn, error) {
	if req.SessionID == "" && req.Session == nil {
		return Turn{}, errors.New("agent: SessionID or Session is required")
	}
	text, schema, err := renderSubsequent(req)
	if err != nil {
		return Turn{}, err
	}
	if req.Session != nil {
		return send(req.Session, text)
	}
	return run(req.Request, text, schema, req.SessionID, req.ResumeTotals)
}

// RenderInitial returns the prompt Initial would send, without running
// anything.
func RenderInitial(req InitialRequest) (string, error) {
	text, _, err := renderInitial(req)
	return text, err
}

// RenderSubsequent returns the prompt Subsequent would send, without running
// anything.
func RenderSubsequent(req SubsequentRequest) (string, error) {
	text, _, err := renderSubsequent(req)
	return text, err
}

// ResponseSchema returns the JSON schema of a Response under p, in dialect
// (aclio.SchemaDialect gives a provider's): the actions it may contain are
// p's (see preset.Schema). In jsonschema.DialectClaude only taskComplete is
// required (opencode takes this dialect too). In
// jsonschema.DialectOpenAIStrict (Codex) every property is required, actions
// and answer being nullable instead, and the schema is checked with
// jsonschema.CheckStrict.
func ResponseSchema(p preset.Preset, dialect jsonschema.Dialect) (map[string]any, error) {
	item, err := preset.Schema(p, dialect)
	if err != nil {
		return nil, err
	}
	if dialect != jsonschema.DialectOpenAIStrict {
		return map[string]any{
			"type": "object",
			"properties": map[string]any{
				"taskComplete": map[string]any{"type": "boolean", "description": "true once the task is done"},
				"actions":      map[string]any{"type": "array", "items": item, "description": "the next actions, in order; omit when taskComplete"},
				"answer":       map[string]any{"type": "string", "description": "information the task asked for; only with taskComplete"},
			},
			"required":             []string{"taskComplete"},
			"additionalProperties": false,
		}, nil
	}
	s := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"taskComplete": map[string]any{"type": "boolean", "description": "true once the task is done"},
			"actions": map[string]any{
				"anyOf":       []any{map[string]any{"type": "array", "items": item}, map[string]any{"type": "null"}},
				"description": "the next actions, in order; null when taskComplete",
			},
			"answer": map[string]any{"type": []any{"string", "null"}, "description": "information the task asked for; only with taskComplete, else null"},
		},
		"required":             []string{"taskComplete", "actions", "answer"},
		"additionalProperties": false,
	}
	b, err := json.Marshal(s)
	if err != nil {
		return nil, fmt.Errorf("encoding the response schema: %w", err)
	}
	if err := jsonschema.CheckStrict(b); err != nil {
		return nil, err
	}
	return s, nil
}

func run(base aclio.Request, text, schema, sessionID string, resumeTotals *aclio.Totals) (Turn, error) {
	req, err := lockDown(base)
	if err != nil {
		return Turn{}, err
	}
	req.Prompt = text
	req.JSONSchema = schema
	req.ResumeID = sessionID
	req.ResumeTotals = resumeTotals

	resp, result, err := aclio.RunStructured[Response](req)
	if err != nil {
		return Turn{}, fmt.Errorf("agent: %w", err)
	}
	return Turn{SessionID: result.SessionID, Response: resp, Result: result}, nil
}

// StartSession opens a session for a whole task under preset p: every turn
// runs on it (set InitialRequest.Session / SubsequentRequest.Session), so with
// Claude one CLI process serves the whole task instead of one per turn. base
// is as for InitialRequest.Request; the agent's tools and the response schema
// are fixed here, exactly as for a single turn. Close it with
// aclio.CloseSession.
func StartSession(base aclio.Request, p preset.Preset) (*aclio.Session, error) {
	req, err := lockDown(base)
	if err != nil {
		return nil, err
	}
	if err := preset.Validate(p); err != nil {
		return nil, fmt.Errorf("agent: %w", err)
	}
	s, err := ResponseSchema(p, aclio.SchemaDialect(req.Provider))
	if err != nil {
		return nil, fmt.Errorf("agent: %w", err)
	}
	b, err := json.Marshal(s)
	if err != nil {
		return nil, fmt.Errorf("agent: encoding the response schema: %w", err)
	}
	req.Prompt = ""
	req.JSONSchema = string(b)
	return aclio.StartSession(req)
}

func send(s *aclio.Session, text string) (Turn, error) {
	resp, result, err := aclio.SendStructured[Response](s, text)
	if err != nil {
		return Turn{}, fmt.Errorf("agent: %w", err)
	}
	return Turn{SessionID: result.SessionID, Response: resp, Result: result}, nil
}

// lockDown returns base with the agent's tools fixed, whatever base asked
// for: Claude may only Read and Grep inside its working directory, with no MCP
// server (none of the caller's, and strict, so none of the user's or the
// project's either); Codex runs in a read-only sandbox, with no MCP server
// (none of the caller's, and the user's config.toml isn't loaded, so none of
// the user's either); opencode gets read and grep in its working directory,
// with no MCP server (see LockDownOpencode). Every other provider extra is
// kept. The caller's ClaudeOpts / CodexOpts / OpencodeOpts are copied, never
// modified.
func lockDown(base aclio.Request) (aclio.Request, error) {
	if err := checkDir(base.Dir); err != nil {
		return aclio.Request{}, err
	}
	switch base.Provider {
	case aclio.Claude:
		c := claude.RunOpts{}
		if base.ClaudeOpts != nil {
			c = *base.ClaudeOpts
		}
		c.AllowedTools = slices.Clone(claudeTools)
		// No MCP server, the caller's, the user's or the project's: none is
		// started, and the agent gets no tool beyond Read and Grep.
		c.MCPServers, c.StrictMCPConfig = nil, nil
		base.ClaudeOpts = &c
		strict := true
		base.MCPServers, base.StrictMCPConfig = nil, &strict
	case aclio.Codex:
		c := codex.RunOpts{}
		if base.CodexOpts != nil {
			c = *base.CodexOpts
		}
		if err := CheckCodexConfig(c.Config); err != nil {
			return aclio.Request{}, err
		}
		c.Sandbox = codex.SandboxReadOnly
		// The working dir is usually a fresh directory, not a git checkout.
		c.SkipGitRepoCheck = true
		// No MCP server, the caller's or the user's: the user's
		// ~/.codex/config.toml (its MCP servers too) isn't loaded, and a
		// request's servers are dropped.
		c.IgnoreUserConfig = true
		c.MCPServers = nil
		base.CodexOpts = &c
		base.MCPServers, base.StrictMCPConfig = nil, nil
	case aclio.Opencode:
		return LockDownOpencode(base, OpencodeTools, nil)
	default:
		return aclio.Request{}, fmt.Errorf("agent: unknown provider %q", base.Provider)
	}
	return base, nil
}

// allowedConfigKeys are the first key segments of a Codex Config key a run may
// set: provider, reasoning and retry settings that --ignore-user-config would
// otherwise drop. Anything else is refused, since Codex keeps adding keys
// (agents, plugins, apps, features, ...) that give the agent a tool or an MCP
// server, and the agent's tools are fixed.
var allowedConfigKeys = []string{
	"model_provider", "model_providers", "model_reasoning_effort", "model_reasoning_summary",
	"model_verbosity", "model_context_window", "request_max_retries", "stream_max_retries",
	"stream_idle_timeout_ms",
}

// CheckCodexConfig reports an error for a CodexOpts.Config key whose first
// segment isn't in the allow-list (see allowedConfigKeys). The error names the
// key, never its value.
func CheckCodexConfig(config map[string]string) error {
	for _, key := range slices.Sorted(maps.Keys(config)) {
		first, _, _ := strings.Cut(key, ".")
		if !slices.Contains(allowedConfigKeys, first) {
			return fmt.Errorf("agent: CodexOpts.Config key %q isn't allowed: only %s settings may be given, so the agent's tools stay fixed", key, strings.Join(allowedConfigKeys, ", "))
		}
	}
	return nil
}

// allowedOpencodeConfigKeys are the OpencodeOpts.Config keys a run may set:
// provider, credential and conversation settings. Anything else is refused,
// since most of opencode's other keys (agents, mcp, plugins, skills,
// commands, references, instructions, websearch, experimental, ...) give the
// agent a tool or change its rules, and the agent's tools are fixed.
var allowedOpencodeConfigKeys = []string{"providers", "identities", "compaction", "tool_output", "timezone", "username"}

// CheckOpencodeConfig reports an error for an OpencodeOpts.Config key that
// isn't in the allow-list (see allowedOpencodeConfigKeys). The error names
// the key, never its value.
func CheckOpencodeConfig(config map[string]any) error {
	for _, key := range slices.Sorted(maps.Keys(config)) {
		if !slices.Contains(allowedOpencodeConfigKeys, key) {
			return fmt.Errorf("agent: OpencodeOpts.Config key %q isn't allowed: only %s may be given, so the agent's tools stay fixed", key, strings.Join(allowedOpencodeConfigKeys, ", "))
		}
	}
	return nil
}

// LockDownOpencode returns base (an opencode request) with the agent's tools
// fixed to tools: permission actions such as read, grep or an MCP tool's
// <server>_<tool>. mcp, when not nil, is the run's "mcp" configuration (its
// servers and timeouts); its servers are the only ones allowed. The tools are
// fixed twice over, in the configuration opencode gets
// (OpencodeOpts.Config):
//
//   - permissions deny every action but tools, so opencode offers the model
//     no other tool;
//   - policies deny every tool check but tools, and every MCP server but
//     mcp's, and every skill. A policy outranks an agent's own rules and
//     saved approvals, so no agent (OpencodeOpts.Agent) gets more, and it
//     blocks access outside the working directory (external_directory).
//
// Sharing is disabled, since the agent's prompts carry the pages it sees.
// The user's global configuration (IgnoreUserConfig) and any project's
// (OPENCODE_DISABLE_PROJECT_CONFIG=1, with no OPENCODE_CONFIG file) aren't
// loaded, so their servers, agents and rules don't apply; only the system
// and managed configuration, whose policies can only narrow this further.
// Permission requests are rejected (Auto off). OpencodeOpts.Config may only
// hold the keys CheckOpencodeConfig allows; the request's and
// OpencodeOpts' MCP servers are dropped. Every other extra is kept, and the
// caller's OpencodeOpts and Env are copied, never modified.
func LockDownOpencode(base aclio.Request, tools []string, mcp map[string]any) (aclio.Request, error) {
	if err := checkDir(base.Dir); err != nil {
		return aclio.Request{}, err
	}
	o := opencode.RunOpts{}
	if base.OpencodeOpts != nil {
		o = *base.OpencodeOpts
	}
	if err := CheckOpencodeConfig(o.Config); err != nil {
		return aclio.Request{}, err
	}
	cfg := maps.Clone(o.Config)
	if cfg == nil {
		cfg = map[string]any{}
	}
	permissions := []map[string]string{{"action": "*", "resource": "*", "effect": "deny"}}
	policies := []map[string]string{{"action": "tool.use", "resource": "*", "effect": "deny"}}
	for _, tool := range tools {
		permissions = append(permissions, map[string]string{"action": tool, "resource": "*", "effect": "allow"})
		policies = append(policies, map[string]string{"action": "tool.use", "resource": tool + ":*", "effect": "allow"})
	}
	policies = append(policies,
		map[string]string{"action": "mcp.use", "resource": "*", "effect": "deny"},
		map[string]string{"action": "skill.use", "resource": "*", "effect": "deny"})
	if mcp != nil {
		servers, _ := mcp["servers"].(map[string]any)
		for _, name := range slices.Sorted(maps.Keys(servers)) {
			policies = append(policies, map[string]string{"action": "mcp.use", "resource": name, "effect": "allow"})
		}
		cfg["mcp"] = mcp
	}
	cfg["permissions"] = permissions
	cfg["policies"] = policies
	cfg["share"] = "disabled"
	o.Config = cfg
	o.MCPServers = nil
	o.IgnoreUserConfig = true
	o.Auto = false
	base.OpencodeOpts = &o
	base.MCPServers, base.StrictMCPConfig = nil, nil
	base.Env = append(slices.Clone(base.Env), "OPENCODE_DISABLE_PROJECT_CONFIG=1", "OPENCODE_CONFIG=")
	return base, nil
}

func checkDir(dir string) error {
	if dir == "" || !filepath.IsAbs(dir) {
		return fmt.Errorf("agent: Request.Dir %q must be an absolute path", dir)
	}
	return nil
}

// relativeState rewrites the snapshot paths in st relative to dir, so the
// prompt shows paths the agent can open with its Read tool. A path outside
// dir is an error: the agent couldn't read it.
func relativeState(st preset.State, dir string) (preset.State, error) {
	for _, p := range []*string{&st.ScreenshotPath, &st.DOMPath} {
		if *p == "" {
			continue
		}
		abs, err := filepath.Abs(*p)
		if err != nil {
			return preset.State{}, err
		}
		rel, err := filepath.Rel(dir, abs)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return preset.State{}, fmt.Errorf("agent: snapshot file %q is outside the agent's working dir %q, so the agent can't read it", *p, dir)
		}
		*p = filepath.ToSlash(rel)
	}
	return st, nil
}

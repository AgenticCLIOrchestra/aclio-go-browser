package browser

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"

	aclio "github.com/agenticcliorchestra/aclio-go"
	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/agent"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
	"github.com/agenticcliorchestra/aclio-go-browser/session"
	"github.com/agenticcliorchestra/aclio-go/claude"
	"github.com/agenticcliorchestra/aclio-go/jsonschema"
)

// mcpConfig is what Run hands the MCP server it starts, in mcpConfigEnv: the
// task's browser, where its files go, and the limits. The preset travels by
// name; the server's process resolves it (ServeMCPIfAsked).
type mcpConfig struct {
	Preset     string   `json:"preset"`
	StartURLs  []string `json:"startUrls"`
	Options    Options  `json:"options"`
	Dirs       Dirs     `json:"dirs"`
	AgentDir   string   `json:"agentDir"`
	DebugDir   string   `json:"debugDir"`
	Name       string   `json:"name"`
	MaxActs    int      `json:"maxActs"`
	ResultFile string   `json:"resultFile"`
}

// mcpResult is what the MCP server leaves in mcpConfig.ResultFile for Run:
// whether the agent finished, its answer, and how many acts it made.
type mcpResult struct {
	Completed bool    `json:"completed"`
	Answer    *string `json:"answer,omitempty"`
	Acts      int     `json:"acts"`
}

// MCP's JSON-RPC 2.0 messages, one per line on stdin and stdout.
type rpcMessage struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// mcpProtocolVersions are the MCP protocol versions the server speaks, the
// newest first.
var mcpProtocolVersions = []string{"2025-06-18", "2025-03-26", "2024-11-05"}

// mcpServer owns one browser for one task, and serves the browser tools.
type mcpServer struct {
	cfg   mcpConfig
	p     preset.Preset
	out   io.Writer
	outMu sync.Mutex

	ready   chan struct{} // closed once the browser is open (or failed to)
	b       *session.Browser
	openErr error

	mu       sync.Mutex // one tool call at a time
	n        int        // snapshots taken
	acts     int
	finished bool
	answer   *string
}

// serveMCP serves the browser tools over in and out until in ends (the CLI
// exits) or a signal comes, then closes the browser. The browser opens in
// the background, so the CLI's handshake doesn't wait on it.
func serveMCP(in io.Reader, out io.Writer, cfg mcpConfig, p preset.Preset) error {
	s := &mcpServer{cfg: cfg, p: p, out: out, ready: make(chan struct{})}
	go openMCPBrowser(s)

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGTERM, syscall.SIGINT, syscall.SIGHUP)
	defer signal.Stop(signals)
	lines := make(chan []byte)
	go func() {
		sc := bufio.NewScanner(in)
		sc.Buffer(make([]byte, 0, 1<<20), 64<<20)
		for sc.Scan() {
			lines <- append([]byte(nil), sc.Bytes()...)
		}
		close(lines)
	}()
	for done := false; !done; {
		select {
		case line, ok := <-lines:
			if !ok {
				done = true
				break
			}
			handleMCP(s, line)
		case <-signals:
			done = true
		}
	}
	return closeMCP(s)
}

// openMCPBrowser opens the browser as Run would, opens the start URLs and starts the
// screen reader.
func openMCPBrowser(s *mcpServer) {
	defer close(s.ready)
	opts := sessionOpts(s.cfg.Options, s.p, s.cfg.Dirs)
	b, err := session.Open(opts)
	if err != nil {
		s.openErr = err
		return
	}
	s.b = b
	if err := openStartURLs(b, s.cfg.StartURLs); err != nil {
		s.openErr = err
		return
	}
	s.openErr = startScreenReader(b, s.p)
}

func closeMCP(s *mcpServer) error {
	<-s.ready
	s.mu.Lock()
	defer s.mu.Unlock()
	werr := writeMCPResult(s)
	if s.b == nil {
		return werr
	}
	return errors.Join(werr, session.Close(s.b))
}

func writeMCPResult(s *mcpServer) error {
	if s.cfg.ResultFile == "" {
		return nil
	}
	b, err := json.Marshal(mcpResult{Completed: s.finished, Answer: s.answer, Acts: s.acts})
	if err != nil {
		return err
	}
	return os.WriteFile(s.cfg.ResultFile, b, 0o644)
}

func sendMCP(s *mcpServer, v any) {
	b, err := json.Marshal(v)
	if err != nil {
		return
	}
	s.outMu.Lock()
	defer s.outMu.Unlock()
	_, _ = s.out.Write(append(b, '\n'))
}

func replyMCP(s *mcpServer, id json.RawMessage, result any) {
	sendMCP(s, map[string]any{"jsonrpc": "2.0", "id": id, "result": result})
}

func failMCP(s *mcpServer, id json.RawMessage, code int, msg string) {
	sendMCP(s, map[string]any{"jsonrpc": "2.0", "id": id, "error": rpcError{Code: code, Message: msg}})
}

func handleMCP(s *mcpServer, line []byte) {
	var m rpcMessage
	if err := json.Unmarshal(line, &m); err != nil {
		failMCP(s, json.RawMessage("null"), -32700, "parse error")
		return
	}
	if len(m.ID) == 0 {
		return // a notification (notifications/initialized, cancelled, …)
	}
	switch m.Method {
	case "initialize":
		var params struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		_ = json.Unmarshal(m.Params, &params)
		version := mcpProtocolVersions[0]
		for _, v := range mcpProtocolVersions {
			if v == params.ProtocolVersion {
				version = v
			}
		}
		replyMCP(s, m.ID, map[string]any{
			"protocolVersion": version,
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]any{"name": "aclio-go-browser", "version": "1"},
		})
	case "ping":
		replyMCP(s, m.ID, map[string]any{})
	case "tools/list":
		tools, err := mcpTools(s)
		if err != nil {
			failMCP(s, m.ID, -32603, err.Error())
			return
		}
		replyMCP(s, m.ID, map[string]any{"tools": tools})
	case "tools/call":
		var params struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(m.Params, &params); err != nil {
			failMCP(s, m.ID, -32602, "invalid params")
			return
		}
		text, err := callMCPTool(s, params.Name, params.Arguments)
		if err != nil {
			replyMCP(s, m.ID, map[string]any{"content": []map[string]any{{"type": "text", "text": err.Error()}}, "isError": true})
			return
		}
		replyMCP(s, m.ID, map[string]any{"content": []map[string]any{{"type": "text", "text": text}}})
	default:
		failMCP(s, m.ID, -32601, "method not found: "+m.Method)
	}
}

// mcpTools are the browser tools: observe, act (its actions' schema is the
// preset's, as a turn's, in the Claude dialect on every provider: a tool
// input schema isn't a strict structured output) and finish.
func mcpTools(s *mcpServer) ([]map[string]any, error) {
	item, err := preset.Schema(s.p, jsonschema.DialectClaude)
	if err != nil {
		return nil, err
	}
	return []map[string]any{
		{
			"name":        "observe",
			"description": "The current page state, as the persona perceives it.",
			"inputSchema": map[string]any{"type": "object", "properties": map[string]any{}, "additionalProperties": false},
		},
		{
			"name":        "act",
			"description": "Performs the actions in order and answers with how each went and the page state after them. A failed action stops the batch.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"actions": map[string]any{"type": "array", "items": item, "description": "the actions to perform, in order; empty to wait and look again"},
				},
				"required":             []string{"actions"},
				"additionalProperties": false,
			},
		},
		{
			"name":        "finish",
			"description": "Ends the task, once the user's goal is fully achieved. Give answer when the user asked to find out or produce information.",
			"inputSchema": map[string]any{
				"type":                 "object",
				"properties":           map[string]any{"answer": map[string]any{"type": "string", "description": "the information the task asked for"}},
				"additionalProperties": false,
			},
		},
	}, nil
}

func callMCPTool(s *mcpServer, name string, args json.RawMessage) (string, error) {
	<-s.ready
	if s.openErr != nil {
		return "", fmt.Errorf("the browser couldn't be opened: %v", s.openErr)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.finished {
		return "", errors.New("the task is finished: stop now")
	}
	switch name {
	case "observe":
		st, err := mcpSnapshot(s)
		if err != nil {
			return "", err
		}
		return agent.MCPPageState(s.p, st, s.cfg.AgentDir)
	case "act":
		if s.acts >= s.cfg.MaxActs {
			return "", fmt.Errorf("the limit of %d acts is reached: call finish", s.cfg.MaxActs)
		}
		var in struct {
			Actions []action.Action `json:"actions"`
		}
		if len(args) > 0 {
			if err := json.Unmarshal(args, &in); err != nil {
				return "", fmt.Errorf("invalid actions: %v", err)
			}
		}
		s.acts++
		performed := Perform(s.b, s.p, in.Actions)
		st, err := mcpSnapshot(s)
		if err != nil {
			return "", err
		}
		return agent.MCPActResult(s.p, performed, st, s.cfg.AgentDir)
	case "finish":
		var in struct {
			Answer *string `json:"answer"`
		}
		if len(args) > 0 {
			_ = json.Unmarshal(args, &in)
		}
		s.finished, s.answer = true, in.Answer
		if err := writeMCPResult(s); err != nil {
			return "", err
		}
		return "The task is recorded as done. Stop now.", nil
	}
	return "", fmt.Errorf("unknown tool %q", name)
}

// mcpSnapshot takes the next snapshot as a turn would.
func mcpSnapshot(s *mcpServer) (preset.State, error) {
	s.n++
	r := aclio.Request{Provider: aclio.Claude, Name: s.cfg.Name, ClaudeOpts: &claude.RunOpts{TempDir: s.cfg.DebugDir}}
	return snapshot(s.b, s.p, filepath.Join(s.cfg.AgentDir, turnsSubdir), r, s.n)
}

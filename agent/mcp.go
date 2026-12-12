package agent

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/agenticcliorchestra/aclio-go-browser/action"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
	"github.com/agenticcliorchestra/aclio-go/prompt"
)

// DefaultMCPPrompt is our template for a task driven through the browser
// tools (MCP mode): the agent observes, acts and finishes with tool calls,
// one CLI run for the whole task. It uses {task}, {screen_reader},
// {artifacts} and {examples}.
//
//go:embed MCP_PROMPT.md
var DefaultMCPPrompt string

// RenderMCP renders tmpl (DefaultMCPPrompt when empty) for task under p:
// the prompt of a task driven through the browser tools.
func RenderMCP(tmpl, task string, p preset.Preset, examples []Example) (string, error) {
	if strings.TrimSpace(tmpl) == "" {
		tmpl = DefaultMCPPrompt
	}
	if !strings.Contains(tmpl, PlaceholderTask) {
		return "", fmt.Errorf("agent: the MCP prompt must contain %s, or the agent never sees the task", PlaceholderTask)
	}
	if strings.TrimSpace(task) == "" {
		return "", errors.New("agent: Task is required")
	}
	if err := preset.Validate(p); err != nil {
		return "", fmt.Errorf("agent: %w", err)
	}
	if examples == nil {
		examples = DefaultExamples()
	}
	return render(tmpl, map[string]prompt.Param{
		"task":          prompt.Text(task),
		"examples":      prompt.Text(RenderExamples(ExamplesFor(p, examples))),
		"artifacts":     prompt.Text(artifactsGuide(p)),
		"screen_reader": prompt.Text(screenReaderText(p)),
	})
}

// MCPPageState is what the observe tool answers with: the page state as a
// turn shows it (p.Describe), its file paths relative to dir, the agent's
// working directory.
func MCPPageState(p preset.Preset, st preset.State, dir string) (string, error) {
	if err := checkDir(dir); err != nil {
		return "", err
	}
	rel, err := relativeState(st, dir)
	if err != nil {
		return "", err
	}
	return "The page state now:\n\n" + p.Describe(rel), nil
}

// MCPActResult is what the act tool answers with: how each action went, as
// a turn's performed_actions, then the page state after them.
func MCPActResult(p preset.Preset, performed []action.Performed, st preset.State, dir string) (string, error) {
	if performed == nil {
		performed = []action.Performed{}
	}
	b, err := json.MarshalIndent(performed, "", "  ")
	if err != nil {
		return "", err
	}
	state, err := MCPPageState(p, st, dir)
	if err != nil {
		return "", err
	}
	return "The actions, each annotated with how it went:\n\n" + string(b) + "\n\n" + state, nil
}

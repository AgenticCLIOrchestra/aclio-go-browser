package browser

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	aclio "github.com/agenticcliorchestra/aclio-go"
)

// Turn mode on Codex: each turn's response schema is the strict dialect
// Codex's --output-schema accepts, each turn resumes the thread, and the
// turns' tokens add up. Revealing the code takes an action, so the task runs
// over several turns.
func TestE2ETurnsCodex(t *testing.T) {
	mcpE2E(t, "codex", "ACLIO_BROWSER_CODEX_E2E")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, mcpE2EPage)
	}))
	t.Cleanup(srv.Close)
	dir := t.TempDir()
	res, err := Run(Request{
		Mode:      ModeTurns,
		Task:      "Reveal the access code on this page and tell me what it is.",
		StartURLs: []string{srv.URL},
		MaxTurns:  10,
		Agent:     aclio.Request{Provider: aclio.Codex, Model: os.Getenv("ACLIO_BROWSER_CODEX_MODEL")},
		Options:   Options{WorkingDir: &dir},
	})
	if err != nil {
		t.Fatalf("Run: %v (result %+v)", err, res)
	}
	if !res.Completed || res.Answer == nil || !strings.Contains(*res.Answer, "MANGO-42") {
		t.Errorf("result = %+v", res)
	}
	if res.Turns < 2 || res.SessionID == "" || res.InputTokens <= 0 || res.OutputTokens <= 0 {
		t.Errorf("turns %d, session %q, tokens %d in / %d out: want several turns on one thread, tokens summed",
			res.Turns, res.SessionID, res.InputTokens, res.OutputTokens)
	}
}

// Turn mode on opencode: each turn's reply is checked against the response
// schema by aclio-go (opencode has no schema flag), each turn resumes the
// session, and the turns' tokens add up.
func TestE2ETurnsOpencode(t *testing.T) {
	mcpE2E(t, "opencode", "ACLIO_BROWSER_OPENCODE_E2E")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, mcpE2EPage)
	}))
	t.Cleanup(srv.Close)
	dir := t.TempDir()
	res, err := Run(Request{
		Mode:      ModeTurns,
		Task:      "Reveal the access code on this page and tell me what it is.",
		StartURLs: []string{srv.URL},
		MaxTurns:  10,
		Agent:     aclio.Request{Provider: aclio.Opencode, Model: os.Getenv("ACLIO_BROWSER_OPENCODE_MODEL")},
		Options:   Options{WorkingDir: &dir},
	})
	if err != nil {
		t.Fatalf("Run: %v (result %+v)", err, res)
	}
	if !res.Completed || res.Answer == nil || !strings.Contains(*res.Answer, "MANGO-42") {
		t.Errorf("result = %+v", res)
	}
	if res.Turns < 2 || res.SessionID == "" || res.InputTokens <= 0 || res.OutputTokens <= 0 {
		t.Errorf("turns %d, session %q, tokens %d in / %d out: want several turns on one session, tokens summed",
			res.Turns, res.SessionID, res.InputTokens, res.OutputTokens)
	}
}

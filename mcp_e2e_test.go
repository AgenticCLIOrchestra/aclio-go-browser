package browser

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"

	aclio "github.com/agenticcliorchestra/aclio-go"
)

// ModeMCP's end-to-end tests run a real agent CLI, which starts this test
// binary again as the browser server: TestMain serves it.
func TestMain(m *testing.M) {
	if ServeMCPIfAsked(nil) {
		return
	}
	os.Exit(m.Run())
}

// mcpE2E skips unless ACLIO_BROWSER_E2E is set (real browsers), the cli is
// installed, and env (the agent's login, and the cost of a run) is set too.
func mcpE2E(t *testing.T, cli, env string) {
	t.Helper()
	if os.Getenv("ACLIO_BROWSER_E2E") == "" {
		t.Skip("set ACLIO_BROWSER_E2E=1 to drive real browsers (needs browserinstall.Ensure)")
	}
	if os.Getenv(env) == "" {
		t.Skipf("set %s=1 to run a real %s agent (needs its login, and costs a run)", env, cli)
	}
	if _, err := exec.LookPath(cli); err != nil {
		t.Skipf("no %s CLI: %v", cli, err)
	}
}

const mcpE2EPage = `<!doctype html>
<title>Access code</title>
<h1>Access code</h1>
<button id="reveal" onclick="document.getElementById('code').hidden = false">Reveal the code</button>
<p id="code" hidden>The access code is MANGO-42.</p>`

func TestE2EModeMCPCodex(t *testing.T) {
	mcpE2E(t, "codex", "ACLIO_BROWSER_CODEX_E2E")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, mcpE2EPage)
	}))
	t.Cleanup(srv.Close)
	dir := t.TempDir()
	res, err := Run(Request{
		Mode:      ModeMCP,
		Task:      "Reveal the access code on this page and tell me what it is.",
		StartURLs: []string{srv.URL},
		MaxTurns:  10,
		Agent:     aclio.Request{Provider: aclio.Codex, Model: os.Getenv("ACLIO_BROWSER_CODEX_MODEL")},
		Options:   Options{WorkingDir: &dir},
	})
	if err != nil {
		t.Fatalf("Run: %v (result %+v)", err, res)
	}
	if !res.Completed || res.Answer == nil || !strings.Contains(*res.Answer, "MANGO-42") || res.Turns < 1 {
		t.Errorf("result = %+v", res)
	}
}

func TestE2EModeMCPOpencode(t *testing.T) {
	mcpE2E(t, "opencode", "ACLIO_BROWSER_OPENCODE_E2E")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, mcpE2EPage)
	}))
	t.Cleanup(srv.Close)
	dir := t.TempDir()
	res, err := Run(Request{
		Mode:      ModeMCP,
		Task:      "Reveal the access code on this page and tell me what it is.",
		StartURLs: []string{srv.URL},
		MaxTurns:  10,
		Agent:     aclio.Request{Provider: aclio.Opencode, Model: os.Getenv("ACLIO_BROWSER_OPENCODE_MODEL")},
		Options:   Options{WorkingDir: &dir},
	})
	if err != nil {
		t.Fatalf("Run: %v (result %+v)", err, res)
	}
	if !res.Completed || res.Answer == nil || !strings.Contains(*res.Answer, "MANGO-42") || res.Turns < 1 {
		t.Errorf("result = %+v", res)
	}
}

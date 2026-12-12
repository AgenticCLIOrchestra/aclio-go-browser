//go:build unix

package agent

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	aclio "github.com/agenticcliorchestra/aclio-go"
	"github.com/agenticcliorchestra/aclio-go-browser/preset"
)

// fakeClaude puts a `claude` first on PATH that answers each stream-json user
// message with a result whose structured_output is taskComplete only from the
// second turn, and records its argv in args.txt.
func fakeClaude(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	script := `#!/bin/sh
printf '%s\n' "$@" >> '` + dir + `/args.txt'
n=0
while IFS= read -r line; do
  case "$line" in *'"type":"user"'*)
    n=$((n+1))
    done=false; [ $n -ge 2 ] && done=true
    printf '{"type":"result","subtype":"success","session_id":"conv","total_cost_usd":0.0%d,"usage":{"input_tokens":1,"output_tokens":1},"structured_output":{"taskComplete":%s}}\n' "$n" "$done" ;;
  esac
done
`
	if err := os.WriteFile(filepath.Join(dir, "claude"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return dir
}

// Both turns of a task run on one session: one CLI process, locked-down
// tools and the preset's schema, with no SessionID needed for the second.
func TestTurnsOnOneSession(t *testing.T) {
	cli := fakeClaude(t)
	req := initial(t, preset.Default())
	req.Request.LogWriter = io.Discard

	sess, err := StartSession(req.Request, req.Preset)
	if err != nil {
		t.Fatal(err)
	}
	defer aclio.CloseSession(sess)

	req.Session = sess
	turn, err := Initial(req)
	if err != nil || turn.Response.TaskComplete {
		t.Fatalf("initial: %+v, %v", turn, err)
	}
	turn, err = Subsequent(SubsequentRequest{
		Prompt:  DefaultSubsequentPrompt,
		Preset:  req.Preset,
		State:   req.State,
		Request: req.Request,
		Session: sess,
	})
	if err != nil || !turn.Response.TaskComplete || turn.SessionID != "conv" {
		t.Fatalf("subsequent: %+v, %v", turn, err)
	}

	args, _ := os.ReadFile(filepath.Join(cli, "args.txt"))
	a := string(args)
	if strings.Count(a, "--input-format\n") != 1 {
		t.Errorf("want one CLI process, args:\n%s", a)
	}
	if !strings.Contains(a, "--allowedTools\nRead(./**)\n") || !strings.Contains(a, `"taskComplete"`) {
		t.Errorf("tools or schema missing, args:\n%s", a)
	}
}

func TestStartSessionChecks(t *testing.T) {
	req := initial(t, preset.Default())
	r := req.Request
	r.Dir = "relative"
	if _, err := StartSession(r, req.Preset); err == nil {
		t.Error("relative dir should fail")
	}
	if _, err := StartSession(req.Request, preset.Preset{}); err == nil {
		t.Error("invalid preset should fail")
	}
}

// fakeOneShotClaude puts a `claude` first on PATH that answers one-shot
// calls as the real CLI does: a call resuming the session (--resume) reports
// the session's running totals, the earlier call included. The first call
// costs 0.01 with 10 input and 2 output tokens; the second 0.02 more, 5 and 1.
func fakeOneShotClaude(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	script := `#!/bin/sh
cat > /dev/null
case " $* " in
  *" --resume "*) printf '%s\n' '{"type":"result","subtype":"success","session_id":"conv","total_cost_usd":0.03,"usage":{"input_tokens":15,"output_tokens":3},"structured_output":{"taskComplete":true}}' ;;
  *) printf '%s\n' '{"type":"result","subtype":"success","session_id":"conv","total_cost_usd":0.01,"usage":{"input_tokens":10,"output_tokens":2},"structured_output":{"taskComplete":false}}' ;;
esac
`
	if err := os.WriteFile(filepath.Join(dir, "claude"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// A later turn that resumes the conversation in a fresh call reports its own
// cost and tokens when given the previous turn's session totals, not the
// session's running totals.
func TestSubsequentResumeTotals(t *testing.T) {
	fakeOneShotClaude(t)
	req := initial(t, preset.Default())
	req.Request.LogWriter = io.Discard

	first, err := Initial(req)
	if err != nil || first.Response.TaskComplete {
		t.Fatalf("initial: %+v, %v", first, err)
	}
	sub := SubsequentRequest{
		Prompt:    DefaultSubsequentPrompt,
		SessionID: first.SessionID,
		Preset:    req.Preset,
		State:     req.State,
		Request:   req.Request,
	}
	// Without the totals: as Claude reports it, the session's running totals.
	turn, err := Subsequent(sub)
	if err != nil || turn.Result.CostUSD != 0.03 || turn.Result.InputTokens != 15 {
		t.Fatalf("without totals: %+v, %v", turn.Result, err)
	}
	sub.ResumeTotals = &first.Result.SessionTotals
	turn, err = Subsequent(sub)
	if err != nil || !turn.Response.TaskComplete {
		t.Fatalf("with totals: %+v, %v", turn, err)
	}
	if r := turn.Result; r.CostUSD < 0.0199 || r.CostUSD > 0.0201 || r.InputTokens != 5 || r.OutputTokens != 1 {
		t.Fatalf("this turn's own: %+v", r)
	}
	if s := turn.Result.SessionTotals; s.CostUSD != 0.03 || s.InputTokens != 15 || s.OutputTokens != 3 {
		t.Fatalf("session totals: %+v", s)
	}
}

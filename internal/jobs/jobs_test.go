package jobs

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fake is a stand-in for the claude tool: it records its arguments and behaves as FAKE_MODE says.
func fake(t *testing.T) (claude, argsFile string) {
	t.Helper()
	d := t.TempDir()
	argsFile = filepath.Join(d, "args.txt")
	claude = filepath.Join(d, "claude")
	script := `#!/bin/sh
printf '%s\n' "$@" > "` + argsFile + `"
case "$FAKE_MODE" in
sleep) sleep 30 ;;
fail) echo "boom" >&2; exit 1 ;;
*)
echo '{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Write","input":{"file_path":".fitting-room/mockups/home.html"}}]}}'
echo '{"type":"result","result":"All done.","total_cost_usd":0.12,"is_error":false}'
;;
esac
`
	if err := os.WriteFile(claude, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return claude, argsFile
}

func wait(t *testing.T, r *Runner, want string) Job {
	t.Helper()
	for i := 0; i < 200; i++ {
		if j := r.Current(); j != nil && j.Status == want {
			return *j
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("job never reached %q: %+v", want, r.Current())
	return Job{}
}

func TestJobRunsAndReportsActivityResultAndCost(t *testing.T) {
	claude, argsFile := fake(t)
	r := &Runner{Project: t.TempDir(), Claude: claude}
	if _, err := r.Start(Request{Kind: "redesign", Screen: "home", Style: "taste-skill"}); err != nil {
		t.Fatal(err)
	}
	j := wait(t, r, "done")
	if j.Summary != "All done." || j.CostUSD != 0.12 || !strings.Contains(j.Activity, "mockups/home.html") {
		t.Fatalf("job not folded from the stream: %+v", j)
	}
	args, _ := os.ReadFile(argsFile)
	for _, want := range []string{"/fitting-room:design screen home taste-skill", "Write(.fitting-room/**)", "Bash(fitting-room:*)", "stream-json"} {
		if !strings.Contains(string(args), want) {
			t.Errorf("claude was not given %q:\n%s", want, args)
		}
	}
	for _, line := range strings.Split(string(args), "\n") {
		if line == "Write" || line == "Edit" || line == "Bash" {
			t.Errorf("a redesign must not get unrestricted %s", line)
		}
	}
	if got := r.Recent(5); len(got) != 1 || got[0].Status != "done" {
		t.Errorf("job not saved: %+v", got)
	}
}

func TestOneJobAtATimeTheOthersWaitTheirTurn(t *testing.T) {
	claude, _ := fake(t)
	t.Setenv("FAKE_MODE", "sleep")
	r := &Runner{Project: t.TempDir(), Claude: claude}
	first, err := r.Start(Request{Kind: "read"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.Start(Request{Kind: "read"}); err != ErrBusy {
		t.Fatalf("the same job twice must be refused, got %v", err)
	}
	second, err := r.Start(Request{Kind: "suggest"})
	if err != nil || second.Status != "queued" {
		t.Fatalf("a different job waits: %+v %v", second, err)
	}
	third, _ := r.Start(Request{Kind: "overview"})
	if err := r.Cancel(third.ID); err != nil || len(r.Waiting()) != 1 {
		t.Fatalf("a waiting job can be taken out: %v %+v", err, r.Waiting())
	}
	if err := r.Cancel(first.ID); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 200 && r.Current().Kind != "suggest"; i++ {
		time.Sleep(25 * time.Millisecond)
	}
	if j := r.Current(); j.Kind != "suggest" || j.Status != "running" || len(r.Waiting()) != 0 {
		t.Fatalf("the waiting job starts when the first ends: %+v", j)
	}
	r.Cancel(r.Current().ID)
	wait(t, r, "cancelled")
}

func TestFailureIsReported(t *testing.T) {
	claude, _ := fake(t)
	t.Setenv("FAKE_MODE", "fail")
	r := &Runner{Project: t.TempDir(), Claude: claude}
	r.Start(Request{Kind: "recheck"})
	if j := wait(t, r, "failed"); j.Err == "" {
		t.Fatalf("a failed job must say why: %+v", j)
	}
}

func TestRequestsAreValidated(t *testing.T) {
	claude, argsFile := fake(t)
	r := &Runner{Project: t.TempDir(), Claude: claude}
	for _, q := range []Request{
		{Kind: "rm-rf"},
		{Kind: "redesign", Screen: "../../etc"},
		{Kind: "redesign", Screen: "home; rm -rf ~"},
		{Kind: "redesign", Style: "not-a-style"},
		{Kind: "apply"}, // not confirmed
	} {
		if _, err := r.Start(q); err == nil {
			t.Errorf("%+v must be refused", q)
		}
	}
	if _, err := os.Stat(argsFile); err == nil {
		t.Error("a refused request must not start claude")
	}
}

func TestApplyNeedsConfirmAndMayEditTheProject(t *testing.T) {
	claude, argsFile := fake(t)
	r := &Runner{Project: t.TempDir(), Claude: claude}
	if _, err := r.Start(Request{Kind: "apply", Confirm: true}); err != nil {
		t.Fatal(err)
	}
	wait(t, r, "done")
	args, _ := os.ReadFile(argsFile)
	if !strings.Contains("\n"+string(args), "\nWrite\n") || !strings.Contains(string(args), "Bash(git:*)") {
		t.Errorf("an apply needs to edit the project and use git:\n%s", args)
	}
}

func TestMissingClaudeIsSaidClearly(t *testing.T) {
	r := &Runner{Project: t.TempDir(), Claude: ""}
	t.Setenv("PATH", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	if _, err := r.Start(Request{Kind: "recheck"}); err != ErrNoClaude {
		t.Skipf("claude exists in a fallback location here: %v", err)
	}
}

func TestScanAndOverviewAreJobs(t *testing.T) {
	claude, argsFile := fake(t)
	r := &Runner{Project: t.TempDir(), Claude: claude}
	for kind, want := range map[string]string{"scan": "/fitting-room:fitting-room", "overview": "/fitting-room:capture-app"} {
		if _, err := r.Start(Request{Kind: kind}); err != nil {
			t.Fatal(err)
		}
		wait(t, r, "done")
		if args, _ := os.ReadFile(argsFile); !strings.Contains(string(args), want) {
			t.Errorf("%s did not run %s:\n%s", kind, want, args)
		}
	}
}

func TestEveryJobIsToldItRunsInsideTheBoard(t *testing.T) {
	claude, argsFile := fake(t)
	r := &Runner{Project: t.TempDir(), Claude: claude}
	for _, k := range []string{"redesign", "understand", "read", "recheck", "suggest", "scan", "overview"} {
		if _, err := r.Start(Request{Kind: k}); err != nil {
			t.Fatal(k, err)
		}
		wait(t, r, "done")
		args, _ := os.ReadFile(argsFile)
		if !strings.Contains(string(args), "do not start, stop or restart the board") {
			t.Errorf("%s must be told not to touch the board:\n%s", k, args)
		}
	}
	if _, err := r.Start(Request{Kind: "apply", Confirm: true}); err != nil {
		t.Fatal(err)
	}
	wait(t, r, "done")
	if args, _ := os.ReadFile(argsFile); !strings.Contains(string(args), "do not start, stop or restart the board") {
		t.Errorf("apply must be told not to touch the board:\n%s", args)
	}
}

func TestCaptureAnywayTellsClaudeToForce(t *testing.T) {
	title, text, _, err := prompt(t.TempDir(), Request{Kind: "recapture"})
	if err != nil || title != "Capture anyway" || !strings.Contains(text, "--force") {
		t.Fatalf("%q %q %v", title, text, err)
	}
}

func TestReworkJobOnlyReworksThePoints(t *testing.T) {
	title, text, _, err := prompt(t.TempDir(), Request{Kind: "rework"})
	if err != nil || title != "Rework the points" || !strings.Contains(text, "C4") || !strings.Contains(text, "do not capture again") {
		t.Fatalf("%q %q %v", title, text, err)
	}
}

func TestACaptureWithNothingChangedIsSkippedWithoutClaude(t *testing.T) {
	d := t.TempDir()
	os.MkdirAll(filepath.Join(d, ".fitting-room"), 0o755)
	au := filepath.Join(d, ".fitting-room", "audit.json")
	os.WriteFile(au, []byte("{}"), 0o644)
	old := time.Now().Add(-time.Hour)
	os.Chtimes(au, old, old)
	r := &Runner{Project: d, Claude: "/nonexistent/claude"} // would fail if it tried to run
	j, err := r.Start(Request{Kind: "recheck"})
	if err != nil || !j.Skipped || j.Status != "done" || j.CostUSD != 0 || !strings.Contains(j.Summary, "no new screenshots") {
		t.Fatalf("%+v %v", j, err)
	}
}

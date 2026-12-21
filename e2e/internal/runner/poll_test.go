package runner

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	execpkg "github.com/aliyun/elastic-compute-control-cli/e2e/internal/exec"
	"github.com/aliyun/elastic-compute-control-cli/e2e/internal/report"
	"github.com/aliyun/elastic-compute-control-cli/e2e/internal/scenario"
)

func writePollFixture(t *testing.T, script, caseYAML string) (dir, fake, statePath string) {
	t.Helper()
	dir = t.TempDir()
	fake = filepath.Join(dir, "ecctl")
	if err := os.WriteFile(fake, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	casesDir := filepath.Join(dir, "cases", "acr")
	if err := os.MkdirAll(casesDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(casesDir, "repository.yaml"), []byte(caseYAML), 0o644); err != nil {
		t.Fatal(err)
	}
	statePath = filepath.Join(dir, "calls.count")
	t.Setenv("FAKE_STATE", statePath)
	return dir, fake, statePath
}

func pollFakeCalls(t *testing.T, statePath string) int {
	t.Helper()
	data, err := os.ReadFile(statePath)
	if os.IsNotExist(err) {
		return 0
	}
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, line := range strings.Fields(string(data)) {
		if line != "" {
			count++
		}
	}
	return count
}

const pollCountingFakeHeader = `#!/usr/bin/env bash
count=0
if [[ -f "$FAKE_STATE" ]]; then count=$(tail -n 1 "$FAKE_STATE"); fi
count=$((count+1))
echo "$count" >> "$FAKE_STATE"
`

const pollDeletingThenNotFoundFake = pollCountingFakeHeader + `
if (( count <= 2 )); then
  echo '{"repository":{"id":"crr-1","repo_status":"DELETING"}}'
  exit 0
fi
echo '{"error":{"kind":"not_found","code":"REPO_NOT_EXIST","message":"repository does not exist"}}'
exit 4
`

const pollAlwaysDeletingFake = pollCountingFakeHeader + `
echo '{"repository":{"id":"crr-1","repo_status":"DELETING"}}'
exit 0
`

const pollAlwaysNotFoundFake = pollCountingFakeHeader + `
echo '{"error":{"kind":"not_found","code":"REPO_NOT_EXIST","message":"repository does not exist"}}'
exit 4
`

func pollCaseYAML(poll string) string {
	return `
resource: acr/repository
steps:
  - name: deleted repository is absent
    run: ecctl acr repository get crr-1 --instance cri-1
    exit: 4
` + poll + `
    expect:
      $.error.kind: { eq: not_found }
`
}

func runPollCase(t *testing.T, dir, fake string) report.Step {
	t.Helper()
	run, err := Run(context.Background(), Options{
		CasesDir:    filepath.Join(dir, "cases"),
		InputsDir:   filepath.Join(dir, "inputs"),
		RunName:     "ecctl-e2e-poll-test",
		RunID:       "poll",
		EcctlBin:    fake,
		StepTimeout: 30 * time.Second,
	})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if len(run.Cases) != 1 || len(run.Cases[0].Steps) != 1 {
		t.Fatalf("unexpected report: %+v", run.Cases)
	}
	return run.Cases[0].Steps[0]
}

func TestPollPassesOnFirstAttemptWithoutExtraCalls(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake uses a bash script")
	}
	dir, fake, statePath := writePollFixture(t, pollAlwaysNotFoundFake, pollCaseYAML("    poll:\n      interval: 50ms\n      timeout: 200ms\n"))
	step := runPollCase(t, dir, fake)
	if step.Status != report.StatusPass {
		t.Fatalf("status = %q, want pass: %+v", step.Status, step)
	}
	if calls := pollFakeCalls(t, statePath); calls != 1 {
		t.Fatalf("calls = %d, want 1", calls)
	}
	if step.PollAttempts != 0 {
		t.Fatalf("poll_attempts = %d, want omitted on first-attempt pass", step.PollAttempts)
	}
}

func TestPollPassesAfterDeletingToNotFoundTransition(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake uses a bash script")
	}
	dir, fake, statePath := writePollFixture(t, pollDeletingThenNotFoundFake, pollCaseYAML("    poll:\n      interval: 50ms\n      timeout: 2s\n"))
	step := runPollCase(t, dir, fake)
	if step.Status != report.StatusPass {
		t.Fatalf("status = %q, want pass: %+v", step.Status, step)
	}
	if calls := pollFakeCalls(t, statePath); calls != 3 {
		t.Fatalf("calls = %d, want 3", calls)
	}
	if step.PollAttempts != 3 {
		t.Fatalf("poll_attempts = %d, want 3", step.PollAttempts)
	}
	if step.Exit != 4 || !strings.Contains(step.Stdout, "not_found") {
		t.Fatalf("report must carry the final successful attempt: %+v", step)
	}
}

func TestPollTimeoutReportsLastAttemptAndCount(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake uses a bash script")
	}
	dir, fake, statePath := writePollFixture(t, pollAlwaysDeletingFake, pollCaseYAML("    poll:\n      interval: 50ms\n      timeout: 150ms\n"))
	step := runPollCase(t, dir, fake)
	if step.Status != report.StatusFail {
		t.Fatalf("status = %q, want fail: %+v", step.Status, step)
	}
	if calls := pollFakeCalls(t, statePath); calls != 4 {
		t.Fatalf("calls = %d, want bounded 4 (floor(150ms/50ms)+1)", calls)
	}
	if step.PollAttempts != 4 {
		t.Fatalf("poll_attempts = %d, want 4", step.PollAttempts)
	}
	if !strings.Contains(step.Error, "poll exhausted after 4 attempts") {
		t.Fatalf("error = %q, want exhaustion diagnostics", step.Error)
	}
	if step.Exit != 0 || !strings.Contains(step.Stdout, "DELETING") {
		t.Fatalf("report must carry the last attempt's diagnostics: %+v", step)
	}
}

func TestStepWithoutPollKeepsSingleExecution(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake uses a bash script")
	}
	dir, fake, statePath := writePollFixture(t, pollAlwaysDeletingFake, pollCaseYAML(""))
	step := runPollCase(t, dir, fake)
	if step.Status != report.StatusFail {
		t.Fatalf("status = %q, want fail: %+v", step.Status, step)
	}
	if calls := pollFakeCalls(t, statePath); calls != 1 {
		t.Fatalf("calls = %d, want 1 without poll", calls)
	}
	if step.PollAttempts != 0 || strings.Contains(step.Error, "poll") {
		t.Fatalf("no-poll step must keep the legacy report: %+v", step)
	}
}

func TestPollInvalidBudgetFailsBeforeExecution(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake uses a bash script")
	}
	dir, fake, statePath := writePollFixture(t, pollAlwaysNotFoundFake, pollCaseYAML("    poll:\n      interval: soon\n      timeout: 60s\n"))
	step := runPollCase(t, dir, fake)
	if step.Status != report.StatusError {
		t.Fatalf("status = %q, want error: %+v", step.Status, step)
	}
	if !strings.Contains(step.Error, "poll.interval") {
		t.Fatalf("error = %q, want poll.interval diagnostics", step.Error)
	}
	if calls := pollFakeCalls(t, statePath); calls != 0 {
		t.Fatalf("calls = %d, want 0 before a valid budget", calls)
	}
}

func TestPollCancelledContextReportsCancelledNotExhausted(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake uses a bash script")
	}
	dir, fake, _ := writePollFixture(t, pollAlwaysDeletingFake, pollCaseYAML("    poll:\n      interval: 50ms\n      timeout: 5s\n"))
	suites, err := scenario.LoadDir(filepath.Join(dir, "cases"))
	if err != nil || len(suites) != 1 || len(suites[0].Steps) != 1 {
		t.Fatalf("load poll fixture: %v %+v", err, suites)
	}
	step := suites[0].Steps[0]
	for _, tc := range []struct {
		name    string
		context func() (context.Context, context.CancelFunc)
		reason  string
	}{
		{"cancelled", func() (context.Context, context.CancelFunc) {
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			return ctx, cancel
		}, "context canceled"},
		{"deadline exceeded", func() (context.Context, context.CancelFunc) {
			return context.WithTimeout(context.Background(), time.Nanosecond)
		}, "context deadline exceeded"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := tc.context()
			defer cancel()
			cfg := execpkg.Config{Bin: fake, Region: "cn-test"}
			cl := newCleanup(map[string]execpkg.Config{"primary": cfg}, newOperationRuntime(1), true, "", report.CleanupJournal{}, func(string, ...any) {})
			var scope []*cleanupItem
			sr, ok := runStepWithPoll(ctx, Options{Logf: func(string, ...any) {}}, cfg, cl, &scope, map[string]any{}, step, 30*time.Second)
			if ok {
				t.Fatalf("cancelled poll unexpectedly passed: %+v", sr)
			}
			if !strings.Contains(sr.Error, "poll cancelled after 1 attempts (interval 50ms, timeout 5s)") || !strings.Contains(sr.Error, tc.reason) {
				t.Fatalf("error = %q, want cancellation diagnostics", sr.Error)
			}
			if strings.Contains(sr.Error, "poll exhausted") {
				t.Fatalf("error = %q, must not report exhaustion on cancellation", sr.Error)
			}
			if sr.PollAttempts != 1 {
				t.Fatalf("poll_attempts = %d, want 1", sr.PollAttempts)
			}
		})
	}
}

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

const pollLogsEmptyPage = `{"build_record_logs":[],"pagination":{"page":1,"page_size":0,"total":0}}`

const pollLogsNonEmptyPage = `{"build_record_logs":[{"line_number":1,"message":"step 1/1 : FROM scratch"}],"pagination":{"page":1,"page_size":1,"total":1}}`

const pollLogsEmptyThenNonEmptyFake = pollCountingFakeHeader + `
if (( count <= 1 )); then
  echo '` + pollLogsEmptyPage + `'
  exit 0
fi
echo '` + pollLogsNonEmptyPage + `'
exit 0
`

const pollLogsAlwaysEmptyFake = pollCountingFakeHeader + `
echo '` + pollLogsEmptyPage + `'
exit 0
`

const pollLogsNonEmptyFake = pollCountingFakeHeader + `
echo '` + pollLogsNonEmptyPage + `'
exit 0
`

const pollLogsEmptyThenErrorFake = pollCountingFakeHeader + `
if (( count <= 1 )); then
  echo '` + pollLogsEmptyPage + `'
  exit 0
fi
echo '{"error":{"kind":"internal","code":"InternalError","message":"service failure"}}'
exit 1
`

const pollLogsErrorFirstFake = pollCountingFakeHeader + `
echo '{"error":{"kind":"internal","code":"InternalError","message":"service failure"}}'
exit 1
`

const pollLogsEmptyThenMalformedFake = pollCountingFakeHeader + `
if (( count <= 1 )); then
  echo '` + pollLogsEmptyPage + `'
  exit 0
fi
echo '{"build_record_logs":"not-an-array","pagination":{"page":1,"page_size":0,"total":0}}'
exit 0
`

const pollLogsEmptyThenMissingFieldsFake = pollCountingFakeHeader + `
if (( count <= 1 )); then
  echo '` + pollLogsEmptyPage + `'
  exit 0
fi
echo '{}'
exit 0
`

const pollLogsEmptyWithNegativeTotalFake = pollCountingFakeHeader + `
echo '{"build_record_logs":[],"pagination":{"page":1,"page_size":0,"total":-1}}'
exit 0
`

// The counterexamples below return a structurally inconsistent first page and
// a valid page afterward. The inconsistency must stop the poll on the first
// attempt instead of being tolerated into a later success.
const pollLogsRowsMismatchThenNonEmptyFake = pollCountingFakeHeader + `
if (( count <= 1 )); then
  echo '{"build_record_logs":[],"pagination":{"page":1,"page_size":1,"total":1}}'
  exit 0
fi
echo '` + pollLogsNonEmptyPage + `'
exit 0
`

const pollLogsNegativePageSizeThenNonEmptyFake = pollCountingFakeHeader + `
if (( count <= 1 )); then
  echo '{"build_record_logs":[],"pagination":{"page":1,"page_size":-1,"total":0}}'
  exit 0
fi
echo '` + pollLogsNonEmptyPage + `'
exit 0
`

const pollLogsNonEmptyRowsZeroPageSizeThenNonEmptyFake = pollCountingFakeHeader + `
if (( count <= 1 )); then
  echo '{"build_record_logs":[{"line_number":1,"message":"step 1/1 : FROM scratch"}],"pagination":{"page":1,"page_size":0,"total":1}}'
  exit 0
fi
echo '` + pollLogsNonEmptyPage + `'
exit 0
`

func pollLogsCaseYAML(poll string) string {
	return `
resource: acr/build-record
steps:
  - name: read build logs
    run: ecctl acr repository build-record logs 01A2 --instance cri-1 --offset 0
` + poll + `
    expect:
      $.build_record_logs: {type: array}
      $.pagination.page: {type: integer}
      $.pagination.page_size: {type: integer, ge: 0}
      $.pagination.total: {type: integer, ge: 0}
    assert:
      - 'len($.build_record_logs) >= $.pagination.page_size && len($.build_record_logs) <= $.pagination.page_size'
      - '$.pagination.page_size >= 1'
`
}

const pollLogsToleratePolicy = `    poll:
      interval: 50ms
      timeout: 2s
      tolerate:
        - '$.pagination.page_size >= 1'
`

func TestPollToleratePassesAfterEmptyToNonEmptyTransition(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake uses a bash script")
	}
	dir, fake, statePath := writePollFixture(t, pollLogsEmptyThenNonEmptyFake, pollLogsCaseYAML(pollLogsToleratePolicy))
	step := runPollCase(t, dir, fake)
	if step.Status != report.StatusPass {
		t.Fatalf("status = %q, want pass: %+v", step.Status, step)
	}
	if calls := pollFakeCalls(t, statePath); calls != 2 {
		t.Fatalf("calls = %d, want 2", calls)
	}
	if step.PollAttempts != 2 {
		t.Fatalf("poll_attempts = %d, want 2", step.PollAttempts)
	}
	if step.Exit != 0 || !strings.Contains(step.Stdout, "FROM scratch") {
		t.Fatalf("report must carry the final non-empty attempt: %+v", step)
	}
}

func TestPollTolerateValidFirstReadPassesWithoutExtraCalls(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake uses a bash script")
	}
	dir, fake, statePath := writePollFixture(t, pollLogsNonEmptyFake, pollLogsCaseYAML(pollLogsToleratePolicy))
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

func TestPollToleratePersistentEmptyPageExhaustsAndFails(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake uses a bash script")
	}
	policy := `    poll:
      interval: 50ms
      timeout: 150ms
      tolerate:
        - '$.pagination.page_size >= 1'
`
	dir, fake, statePath := writePollFixture(t, pollLogsAlwaysEmptyFake, pollLogsCaseYAML(policy))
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
	if step.Exit != 0 || !strings.Contains(step.Stdout, `"page_size":0`) {
		t.Fatalf("report must carry the last empty attempt's diagnostics: %+v", step)
	}
}

func TestPollTolerateRealErrorStopsImmediately(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake uses a bash script")
	}
	for _, tc := range []struct {
		name      string
		script    string
		wantCalls int
	}{
		{"error after tolerated empty page", pollLogsEmptyThenErrorFake, 2},
		{"error on first attempt", pollLogsErrorFirstFake, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir, fake, statePath := writePollFixture(t, tc.script, pollLogsCaseYAML(pollLogsToleratePolicy))
			step := runPollCase(t, dir, fake)
			if step.Status != report.StatusFail {
				t.Fatalf("status = %q, want fail: %+v", step.Status, step)
			}
			if calls := pollFakeCalls(t, statePath); calls != tc.wantCalls {
				t.Fatalf("calls = %d, want %d without retrying a real error", calls, tc.wantCalls)
			}
			if step.PollAttempts != tc.wantCalls {
				t.Fatalf("poll_attempts = %d, want %d", step.PollAttempts, tc.wantCalls)
			}
			if !strings.Contains(step.Error, "poll stopped") || !strings.Contains(step.Error, "poll.tolerate") {
				t.Fatalf("error = %q, want immediate-stop diagnostics", step.Error)
			}
			if strings.Contains(step.Error, "poll exhausted") {
				t.Fatalf("error = %q, must not report exhaustion on an immediate stop", step.Error)
			}
			if step.Exit != 1 {
				t.Fatalf("report must carry the failing attempt: %+v", step)
			}
		})
	}
}

func TestPollTolerateStructuralAnomalyStopsImmediately(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake uses a bash script")
	}
	for _, tc := range []struct {
		name   string
		script string
	}{
		{"wrong field type", pollLogsEmptyThenMalformedFake},
		{"missing fields", pollLogsEmptyThenMissingFieldsFake},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir, fake, statePath := writePollFixture(t, tc.script, pollLogsCaseYAML(pollLogsToleratePolicy))
			step := runPollCase(t, dir, fake)
			if step.Status != report.StatusFail {
				t.Fatalf("status = %q, want fail: %+v", step.Status, step)
			}
			if calls := pollFakeCalls(t, statePath); calls != 2 {
				t.Fatalf("calls = %d, want 2 without retrying a structural anomaly", calls)
			}
			if !strings.Contains(step.Error, "poll stopped") || !strings.Contains(step.Error, "poll.tolerate") {
				t.Fatalf("error = %q, want immediate-stop diagnostics", step.Error)
			}
			if step.Exit != 0 {
				t.Fatalf("structural anomaly attempt must keep exit 0: %+v", step)
			}
		})
	}
}

func TestPollTolerateNonToleratedCheckFailureStopsImmediately(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake uses a bash script")
	}
	dir, fake, statePath := writePollFixture(t, pollLogsEmptyWithNegativeTotalFake, pollLogsCaseYAML(pollLogsToleratePolicy))
	step := runPollCase(t, dir, fake)
	if step.Status != report.StatusFail {
		t.Fatalf("status = %q, want fail: %+v", step.Status, step)
	}
	if calls := pollFakeCalls(t, statePath); calls != 1 {
		t.Fatalf("calls = %d, want 1: a non-tolerated check must not retry", calls)
	}
	if !strings.Contains(step.Error, "poll stopped") || !strings.Contains(step.Error, "poll.tolerate") {
		t.Fatalf("error = %q, want immediate-stop diagnostics", step.Error)
	}
}

// A page whose row count disagrees with page_size is structurally inconsistent:
// pagination numbers cannot stand in for log lines, and the anomaly must never
// be treated as a normal empty page or retried into a later valid page.
func TestPollTolerateLogsRowCountMismatchStopsImmediately(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake uses a bash script")
	}
	for _, tc := range []struct {
		name   string
		script string
	}{
		{"empty rows with page_size 1", pollLogsRowsMismatchThenNonEmptyFake},
		{"negative page_size", pollLogsNegativePageSizeThenNonEmptyFake},
		{"non-empty rows with page_size 0", pollLogsNonEmptyRowsZeroPageSizeThenNonEmptyFake},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir, fake, statePath := writePollFixture(t, tc.script, pollLogsCaseYAML(pollLogsToleratePolicy))
			step := runPollCase(t, dir, fake)
			if step.Status != report.StatusFail {
				t.Fatalf("status = %q, want fail: %+v", step.Status, step)
			}
			if calls := pollFakeCalls(t, statePath); calls != 1 {
				t.Fatalf("calls = %d, want 1: an inconsistent page must stop without retrying", calls)
			}
			if step.PollAttempts != 1 {
				t.Fatalf("poll_attempts = %d, want 1", step.PollAttempts)
			}
			if !strings.Contains(step.Error, "poll stopped") || !strings.Contains(step.Error, "poll.tolerate") {
				t.Fatalf("error = %q, want immediate-stop diagnostics", step.Error)
			}
			if strings.Contains(step.Error, "poll exhausted") {
				t.Fatalf("error = %q, must not report exhaustion on an immediate stop", step.Error)
			}
			if step.Exit != 0 {
				t.Fatalf("inconsistent page attempt must keep exit 0: %+v", step)
			}
		})
	}
}

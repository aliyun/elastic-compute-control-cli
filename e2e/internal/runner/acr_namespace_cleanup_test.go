package runner

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	execpkg "github.com/aliyun/elastic-compute-control-cli/e2e/internal/exec"
	"github.com/aliyun/elastic-compute-control-cli/e2e/internal/report"
	"github.com/aliyun/elastic-compute-control-cli/e2e/internal/scenario"
)

func acrNamespaceConflictResult() execpkg.Result {
	return execpkg.Result{Started: true, Exit: 2, JSON: map[string]any{
		"error": map[string]any{"code": "CloudAPIError", "kind": "service"},
		"actions": []any{map[string]any{
			"action_name": "DeleteNamespace",
			"code":        "REPO_OPERATION_IN_PROGRESS",
			"request_id":  "req-conflict",
		}},
	}}
}

func acrNamespaceCleanupFixture(t *testing.T, teardown, createCommand string, withJournal bool) (*cleanup, []*cleanupItem, string, *int) {
	t.Helper()
	dir := canonicalCleanupTestDir(t)
	journal := ""
	if withJournal {
		journal = filepath.Join(dir, "cleanup.json")
	}
	cfg := execpkg.Config{Bin: "ecctl-test", Region: "cn-hangzhou"}
	cl := newCleanup(map[string]execpkg.Config{"primary": cfg}, newOperationRuntime(1), false, journal,
		report.CleanupJournal{RunID: "run", ExecutionID: "exec", Surface: "public"}, func(string, ...any) {})
	cl.runResourcePrefix = "251live"
	calls := 0
	cl.runCommand = func(context.Context, execpkg.Config, string) execpkg.Result {
		calls++
		return acrNamespaceConflictResult()
	}
	var scope []*cleanupItem
	if err := cl.push(&scope, "acr/build-record", teardown, "primary", nil); err != nil {
		t.Fatal(err)
	}
	if createCommand != "" {
		name, _, ok := acrNamespaceCreateTarget(createCommand)
		if !ok {
			t.Fatalf("invalid create command %q", createCommand)
		}
		st := scenario.Step{At: "$.namespace", Capture: map[string]string{"namespace_name": "name"}}
		res := execpkg.Result{Started: true, Exit: 0, JSON: map[string]any{"namespace": map[string]any{"name": name}}}
		cl.recordACRNamespaceCreate("acr/build-record", map[string]any{}, createCommand, res, st)
	}
	return cl, scope, journal, &calls
}

func withZeroCleanupRetryDelays(t *testing.T) {
	t.Helper()
	previous := cleanupRetryDelays
	cleanupRetryDelays = []time.Duration{0, 0, 0, 0, 0}
	t.Cleanup(func() { cleanupRetryDelays = previous })
}

func TestACRNamespaceDeleteRepoOperationConflictRetries(t *testing.T) {
	withZeroCleanupRetryDelays(t)
	const teardown = "ecctl acr namespace delete 251live-ns --instance cri-bound --force"
	const create = "ecctl acr namespace create --instance cri-bound --name 251live-ns --auto-create-repo=false"
	for _, tc := range []struct {
		name string
		next execpkg.Result
	}{
		{name: "success", next: execpkg.Result{Started: true, Exit: 0, JSON: map[string]any{"deleted": true}}},
		{name: "absent", next: execpkg.Result{Started: true, Exit: exitNotFound}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cl, scope, journal, calls := acrNamespaceCleanupFixture(t, teardown, create, true)
			cl.runCommand = func(context.Context, execpkg.Config, string) execpkg.Result {
				*calls++
				if *calls == 1 {
					return acrNamespaceConflictResult()
				}
				return tc.next
			}
			failures := cl.runCleanup(scope, false)
			if len(failures) != 0 {
				t.Fatalf("bounded retry must succeed: %v", failures)
			}
			if *calls != 2 {
				t.Fatalf("calls = %d, want 2 (one conflict + one readback)", *calls)
			}
			if !scope[0].done {
				t.Fatalf("item not done after successful retry")
			}
			if entries := readJournalEntries(t, journal); len(entries) != 0 {
				t.Fatalf("journal entry not retired after retry: %+v", entries)
			}
		})
	}
}

func TestACRNamespaceDeleteRepoOperationConflictBound(t *testing.T) {
	withZeroCleanupRetryDelays(t)
	const teardown = "ecctl acr namespace delete 251live-ns --instance cri-bound --force"
	const create = "ecctl acr namespace create --instance cri-bound --name 251live-ns --auto-create-repo=false"
	cl, scope, journal, calls := acrNamespaceCleanupFixture(t, teardown, create, true)
	failures := cl.runCleanup(scope, false)
	if len(failures) != 1 {
		t.Fatalf("persistent conflict must hard-fail after the bound: %v", failures)
	}
	if *calls != 1+len(cleanupRetryDelays) {
		t.Fatalf("calls = %d, want %d", *calls, 1+len(cleanupRetryDelays))
	}
	if entries := readJournalEntries(t, journal); len(entries) != 1 {
		t.Fatalf("journal entry must survive a hard failure: %+v", entries)
	}
}

func TestACRNamespaceDeleteRepoOperationConflictCounterExamples(t *testing.T) {
	withZeroCleanupRetryDelays(t)
	const create = "ecctl acr namespace create --instance cri-bound --name 251live-ns --auto-create-repo=false"
	for _, tc := range []struct {
		name        string
		teardown    string
		create      string
		withJournal bool
		result      execpkg.Result
	}{
		{
			name:        "other command same code",
			teardown:    "ecctl acr repository delete crr-1 --instance cri-bound --force",
			create:      create,
			withJournal: true,
			result:      acrNamespaceConflictResult(),
		},
		{
			name:        "ecs command same code",
			teardown:    "ecctl ecs instance delete i-1 --force",
			create:      create,
			withJournal: true,
			result:      acrNamespaceConflictResult(),
		},
		{
			name:        "message only",
			teardown:    "ecctl acr namespace delete 251live-ns --instance cri-bound --force",
			create:      create,
			withJournal: true,
			result: execpkg.Result{Started: true, Exit: 2,
				Stdout: "REPO_OPERATION_IN_PROGRESS",
				JSON: map[string]any{"actions": []any{map[string]any{
					"action_name": "DeleteNamespace", "code": "CloudAPIError",
				}}}},
		},
		{
			name:        "wrong code",
			teardown:    "ecctl acr namespace delete 251live-ns --instance cri-bound --force",
			create:      create,
			withJournal: true,
			result: execpkg.Result{Started: true, Exit: 2, JSON: map[string]any{"actions": []any{map[string]any{
				"action_name": "DeleteNamespace", "code": "NAMESPACE_NOT_EXIST",
			}}}},
		},
		{
			name:        "no journal",
			teardown:    "ecctl acr namespace delete 251live-ns --instance cri-bound --force",
			create:      create,
			withJournal: false,
			result:      acrNamespaceConflictResult(),
		},
		{
			name:        "no create evidence",
			teardown:    "ecctl acr namespace delete 251live-ns --instance cri-bound --force",
			create:      "",
			withJournal: true,
			result:      acrNamespaceConflictResult(),
		},
		{
			name:        "namespace not run scoped",
			teardown:    "ecctl acr namespace delete other-ns --instance cri-bound --force",
			create:      "ecctl acr namespace create --instance cri-bound --name other-ns --auto-create-repo=false",
			withJournal: true,
			result:      acrNamespaceConflictResult(),
		},
		{
			name:        "instance mismatch",
			teardown:    "ecctl acr namespace delete 251live-ns --instance cri-other --force",
			create:      create,
			withJournal: true,
			result:      acrNamespaceConflictResult(),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cl, scope, journal, calls := acrNamespaceCleanupFixture(t, tc.teardown, tc.create, tc.withJournal)
			cl.runCommand = func(context.Context, execpkg.Config, string) execpkg.Result {
				*calls++
				return tc.result
			}
			failures := cl.runCleanup(scope, false)
			if len(failures) != 1 {
				t.Fatalf("counter-example must hard-fail without the new retry: %v", failures)
			}
			if *calls != 1 {
				t.Fatalf("calls = %d, want 1 (no new retry)", *calls)
			}
			if tc.withJournal {
				if entries := readJournalEntries(t, journal); len(entries) != 1 {
					t.Fatalf("journal entry must survive: %+v", entries)
				}
			}
		})
	}
}

func TestACRNamespaceDeleteSuccessAndAbsentDoNotRetry(t *testing.T) {
	withZeroCleanupRetryDelays(t)
	const teardown = "ecctl acr namespace delete 251live-ns --instance cri-bound --force"
	const create = "ecctl acr namespace create --instance cri-bound --name 251live-ns --auto-create-repo=false"
	for _, exit := range []int{0, exitNotFound} {
		cl, scope, _, calls := acrNamespaceCleanupFixture(t, teardown, create, true)
		cl.runCommand = func(context.Context, execpkg.Config, string) execpkg.Result {
			*calls++
			return execpkg.Result{Started: true, Exit: exit}
		}
		failures := cl.runCleanup(scope, false)
		if len(failures) != 0 || *calls != 1 {
			t.Fatalf("exit %d must not retry: failures=%v calls=%d", exit, failures, *calls)
		}
	}
}

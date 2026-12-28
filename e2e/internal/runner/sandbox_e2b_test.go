package runner

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	execpkg "github.com/aliyun/elastic-compute-control-cli/e2e/internal/exec"
	"github.com/aliyun/elastic-compute-control-cli/e2e/internal/report"
	"github.com/aliyun/elastic-compute-control-cli/e2e/internal/scenario"
)

func TestSandboxE2BKeyOnlyReachesOwnedStepsAndCleanup(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake CLI uses a shell script")
	}
	dir := canonicalCleanupTestDir(t)
	bin := filepath.Join(dir, "ecctl")
	writeOwnedTeamBinaryPinFake(t, dir, bin)
	configureQuotaProfileFixture(t, dir)
	t.Setenv("E2B_API_KEY", "ambient")
	t.Setenv("E2B_API_URL", "https://example.invalid")
	t.Setenv("E2B_DOMAIN", "example.invalid")
	t.Setenv("ECCTL_SANDBOX_BACKEND", "acs")
	t.Setenv("ECCTL_SANDBOX_CA_FILE", "untrusted")
	original, err := os.ReadFile(bin)
	if err != nil {
		t.Fatal(err)
	}
	const extra = `case "$*" in
  *"sandbox api-key create"*)
    [[ "$*" == *"--show-value"* && "$*" == *"--team-id team-owned"* ]] || exit 95
    echo '{"api_key":{"id":"key-owned","team_id":"team-owned","status":"active","api_key_value":"private-test-value"}}'
    echo "private-test-value" >&2
    exit 0;;
  *"sandbox create"*|*"sandbox delete"*|*"sandbox template get tpl-owned"*)
    [[ "$E2B_API_KEY" == private-test-value && -z "$E2B_API_URL$E2B_DOMAIN$ECCTL_SANDBOX_CA_FILE" && "$ECCTL_SANDBOX_BACKEND" == fc ]] || exit 96
    case "$*" in
      *"sandbox create"*) echo '{"sandbox":{"id":"sbx-owned"}}';;
      *"sandbox delete"*) echo '{"deleted":true}';;
      *) echo '{"template":{"id":"tpl-owned"}}';;
    esac
    exit 0;;
esac
[[ "$E2B_API_KEY" != private-test-value ]] || exit 97
if [[ "$*" == *"sandbox api-key delete"* ]]; then echo '{"deleted":true}'; exit 0; fi
`
	script := strings.Replace(string(original), "name=\"\"; desc=", extra+"name=\"\"; desc=", 1)
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	journal := filepath.Join(dir, "cleanup-journal.json")
	suite := ownedTeamBinaryPinSuite("sandbox/sandbox", true)
	suite.SandboxE2B = true
	suite.Steps = append(suite.Steps,
		scenario.Step{Name: "key", Run: "ecctl sandbox api-key create --name {{.resource_prefix}}-e2b-key --team-id {{.team_id}} --output=json", At: "$.api_key", Capture: map[string]string{"api_key_id": "id"}, Teardown: "ecctl sandbox api-key delete {{.api_key_id}} --timeout 5m --output=json"},
		scenario.Step{Name: "read", Run: "ecctl sandbox template get tpl-owned"},
		scenario.Step{Name: "create", Run: "ecctl sandbox create --template tpl-owned", At: "$.sandbox", Capture: map[string]string{"sandbox_id": "id"}, Teardown: "ecctl sandbox delete {{.sandbox_id}}"},
		// Deliberate failure exercises the same finalizers used after a failed fork.
		scenario.Step{Name: "assert failure", Run: "ecctl sandbox template get tpl-owned", Assert: []string{`$.template.id == "wrong"`}},
	)
	run, err := Run(context.Background(), ownedTeamBinaryPinOptions(dir, bin, journal, suite, false))
	if err != nil || len(run.Cases) != 1 || len(run.Cases[0].Steps) != 5 || run.Summary.Failed != 1 {
		t.Fatalf("did not reach expected failure: %v %+v", err, run)
	}
	body, _ := json.Marshal(run)
	log, _ := os.ReadFile(filepath.Join(dir, "calls"))
	stored, _ := os.ReadFile(journal)
	if strings.Contains(string(body)+string(log)+string(stored), "private-test-value") || os.Getenv("E2B_API_KEY") != "ambient" {
		t.Fatal("leaked fixture key")
	}
	if len(quotaJournal(t, journal).Entries) != 0 {
		t.Fatalf("automatic cleanup left resources pending: %s", run.Cases[0].Error)
	}
	last := -1
	for _, action := range []string{"sandbox delete sbx-owned", "sandbox api-key delete key-owned", "sandbox team delete team-owned"} {
		pos := strings.Index(string(log), action)
		if pos <= last {
			t.Fatalf("missing or out-of-order %s: %s", action, log)
		}
		last = pos
	}
}

func TestSandboxE2BRejectsUnownedOrMissingKey(t *testing.T) {
	c := &cleanup{runCommand: func(context.Context, execpkg.Config, string) execpkg.Result {
		t.Fatal("launched a command without fixture ownership")
		return execpkg.Result{}
	}}
	key := &sandboxE2B{}
	cfg := execpkg.Config{Region: "cn-hangzhou"}
	for _, cmd := range []string{"ecctl sandbox create --template tpl", "ecctl sandbox template delete tpl", "ecctl sandbox api-key create --name sample-e2b-key --team-id foreign --output=json"} {
		if r := key.run(context.Background(), c, cfg, cmd, nil); r.Err == nil {
			t.Errorf("accepted %s", cmd)
		}
	}
}

func TestSandboxE2BPrivateKeyFailure(t *testing.T) {
	for _, tc := range []struct {
		name, team, value string
		exit              int
		keepID            bool
	}{
		{"missing value", "owned", "", 0, true},
		{"wrong team", "another", "private-test-value", 0, false},
		{"command failed", "owned", "private-test-value", 1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := &cleanup{runCommand: func(context.Context, execpkg.Config, string) execpkg.Result {
				return execpkg.Result{Exit: tc.exit, Stdout: "private-test-value", Stderr: "private-test-value",
					JSON: map[string]any{"api_key": map[string]any{"id": "key-owned", "team_id": tc.team, "status": "active", "api_key_value": tc.value}}}
			}}
			key := &sandboxE2B{}
			res := key.issue(context.Background(), c, execpkg.Config{}, "ecctl sandbox api-key create", "owned")
			doc, _ := json.Marshal(res.JSON)
			if key.key != "" || res.Err == nil || strings.Contains(res.Stdout+res.Stderr+string(doc)+res.Err.Error(), "private-test-value") {
				t.Fatal("accepted or exposed an invalid private key response")
			}
			if strings.Contains(string(doc), "key-owned") != tc.keepID {
				t.Fatal("only confirmed owned key IDs may enter cleanup")
			}
		})
	}
}

func TestSandboxE2BFailedDeleteRetainsKeyForRetry(t *testing.T) {
	cfg := execpkg.Config{Region: "cn-hangzhou"}
	c := newCleanup(map[string]execpkg.Config{"primary": cfg}, newOperationRuntime(1), false, "", report.CleanupJournal{}, func(string, ...any) {})
	var scope []*cleanupItem
	e := &sandboxE2B{key: "private-test-value"}
	const keyDelete = "ecctl sandbox api-key delete key-owned --timeout 5m --output=json"
	const childDelete = "ecctl sandbox template delete tpl-owned"
	for _, cmd := range []string{keyDelete, childDelete} {
		if err := c.pushCaseTeardown(&scope, "case", cmd, "primary", nil, e); err != nil {
			t.Fatal(err)
		}
	}
	var calls []string
	c.runCommand = func(ctx context.Context, cfg execpkg.Config, cmd string) execpkg.Result {
		calls = append(calls, cmd)
		if (cmd == childDelete) != strings.Contains(strings.Join(cfg.Env, "\n"), "E2B_API_KEY=private-test-value") {
			t.Fatal("incorrect credential for cleanup command")
		}
		if len(calls) == 1 {
			return execpkg.Result{Exit: 1, Started: true}
		}
		return execpkg.Result{Exit: 0, Started: true}
	}
	if len(c.runCaseCleanup(scope)) == 0 || len(calls) != 1 || calls[0] != childDelete {
		t.Fatalf("child failure did not protect its key: %v", calls)
	}
	if failures := c.runCaseCleanup(scope); len(failures) != 0 || len(calls) != 3 || calls[1] != childDelete || calls[2] != keyDelete {
		t.Fatalf("cleanup retry: %v %v", calls, failures)
	}
}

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
	"github.com/aliyun/elastic-compute-control-cli/e2e/internal/journalfile"
	"github.com/aliyun/elastic-compute-control-cli/e2e/internal/report"
	"github.com/aliyun/elastic-compute-control-cli/e2e/internal/scenario"
)

func acrTestRun(t *testing.T, script string) (Options, execpkg.Config, *cleanup, string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("fake provider uses shell")
	}
	dir := canonicalCleanupTestDir(t)
	calls := filepath.Join(dir, "calls")
	t.Setenv("ACR_CALLS", calls)
	journal := filepath.Join(dir, "journal.json")
	t.Setenv("ACR_JOURNAL", journal)
	cfg := fixtureWaitFakeBin(t, dir, "#!/bin/sh\necho \"$*\" >> \"$ACR_CALLS\"\n"+script)
	opt := Options{RunID: "acr-test", ExecutionID: "execution-01", Region: cfg.Region, Surface: "public", EcctlBin: cfg.Bin, StepTimeout: 2 * time.Second, CleanupJournal: journal, StackFile: "../../fixtures/stack.yaml", Logf: func(string, ...any) {}}
	cl := newCleanup(map[string]execpkg.Config{"primary": cfg}, newOperationRuntime(1), false, journal, report.CleanupJournal{RunID: opt.RunID, ExecutionID: opt.ExecutionID, Surface: opt.Surface}, opt.Logf)
	return opt, cfg, cl, calls
}

func TestACRPrivateLinkRejectsBeforeDispatch(t *testing.T) {
	opt, _, _, calls := acrTestRun(t, "exit 42")
	suite, err := scenario.Load("../../cases/acr/privatelink-endpoint-lifecycle.yaml")
	if err != nil {
		t.Fatal(err)
	}
	opt.Suites = []*scenario.Suite{suite}
	opt.Region = "cn-hangzhou"
	if _, err := Run(context.Background(), opt); err == nil || !strings.Contains(err.Error(), "cn-beijing") {
		t.Fatalf("wrong region: %v", err)
	}
	opt.Region = "cn-beijing"
	opt.Keep = true
	if _, err := Run(context.Background(), opt); err == nil || !strings.Contains(err.Error(), "automatic cleanup") {
		t.Fatalf("keep: %v", err)
	}
	if _, err := os.Stat(calls); !os.IsNotExist(err) {
		t.Fatal("dispatched a cloud command")
	}
}

func TestACRPrivateLinkStackCleanup(t *testing.T) {
	for _, mode := range []string{"ok", "instance-failed", "timeout", "business-error", "deleting", "retained", "access-denied", "wrong-bucket", "missing-instance"} {
		t.Run(mode, func(t *testing.T) {
			t.Setenv("ACR_MODE", mode)
			opt, cfg, cl, calls := acrTestRun(t, `
case "$*" in
  "acr instance create "*--no-wait*) echo '{"instance":{"id":"cri-a","order_id":"purchase"}}';;
  "acr instance get cri-a "*)
    grep -q 'instance delete cri-a' "$ACR_JOURNAL" || exit 91
    case "$ACR_MODE" in
      instance-failed) echo '{"instance":{"status":"INIT_ERROR"}}';;
      timeout) exec sleep 5;;
      *) echo '{"instance":{"status":"RUNNING"}}';;
    esac;;
  "call cr CreatePrivateLinkEndpointService "*) echo '{"response":{"ServiceId":"creps-a"}}';;
  "call cr GetPrivateLinkEndpointService "*)
    grep -q 'privatelink-endpoint-service delete creps-a --instance cri-a' "$ACR_JOURNAL" || exit 92
    echo '{"response":{"Status":"RUNNING"}}';;
  "acr instance privatelink-endpoint-service delete creps-a --instance cri-a "*)
    if [ "$ACR_MODE" = business-error ]; then echo '{"response":{"IsSuccess":false}}'; else echo '{"deleted":true}'; fi;;
  "acr instance privatelink-endpoint-service get creps-a --instance cri-a "*)
    if [ "$ACR_MODE" = deleting ]; then echo '{"privatelink_endpoint_service":{"status":"DELETING"}}'; exit 0; fi
    echo '{"error":{"kind":"not_found"}}'; exit 4;;
  "acr instance delete cri-a "*--delete-option*default-oss-bucket*)
    status=cleaned; bucket=cri-a-registry
    case "$ACR_MODE" in
      retained) status=retained;;
      wrong-bucket) bucket=other;;
      missing-instance) exit 4;;
      access-denied) echo '{"error":{"code":"DeleteOptionCleanupFailed","detail":"order_id=refund AccessDenied"}}'; exit 2;;
    esac
    echo '{"deleted":true,"id":"cri-a","order_id":"refund","delete_option_results":[{"option":"default-oss-bucket","status":"'"$status"'","bucket":"'"$bucket"'"}]}';;
  *) exit 93;;
esac
`)
			fix, err := loadFixture(opt.StackFile)
			if err != nil {
				t.Fatal(err)
			}
			fix.Provision, err = fix.plan([]string{"acr_privatelink_service"})
			if err != nil {
				t.Fatal(err)
			}
			fix, _ = splitFixtureLifetimes(fix)
			if len(fix.Provision) != 2 || fix.Provision[0].Wait.Timeout != "15m" {
				t.Fatal("paid readiness must outlive a single step")
			}
			for _, ps := range fix.Provision {
				ps.Wait.Interval = "10ms"
				ps.Wait.Timeout = "700ms"
			}
			var scope []*cleanupItem
			sc := report.Case{Name: "stack"}
			failed := provisionStack(context.Background(), opt, cfg, cl, &scope, map[string]any{"resource_prefix": "test"}, map[string]any{}, fix, &sc, nil)
			early := mode == "instance-failed" || mode == "timeout"
			if (len(failed) > 0) != early || (early && len(scope) != 1) {
				t.Fatalf("provision failures=%v scope=%d steps=%+v", failed, len(scope), sc.Steps)
			}
			if mode == "timeout" && !strings.Contains(failed["acr_privatelink_instance"], "wait timeout") {
				t.Fatal(failed)
			}
			if mode == "instance-failed" && (!strings.Contains(failed["acr_privatelink_instance"], "INIT_ERROR") || strings.Contains(failed["acr_privatelink_instance"], "timeout")) {
				t.Fatal(failed)
			}
			failures := cl.run(scope)
			j, _, err := readRunnerJournal(opt.CleanupJournal)
			if err != nil {
				t.Fatal(err)
			}
			want := 0
			switch mode {
			case "business-error", "deleting":
				want = 2
			case "retained", "access-denied", "wrong-bucket", "missing-instance":
				want = 1
			}
			if len(j.Entries) != want || (len(failures) > 0) != (want > 0) {
				t.Fatalf("journal=%+v failures=%v", j, failures)
			}
			if want == 1 && mode != "missing-instance" && !strings.Contains(strings.Join(failures, " "), "order_id") {
				t.Fatalf("lost refund receipt: %v", failures)
			}
			body, _ := os.ReadFile(calls)
			log := string(body)
			refunds := 1
			if want == 2 {
				refunds = 0
			}
			if strings.Count(log, "acr instance create ") != 1 || strings.Count(log, "acr instance delete ") != refunds || (!early && want != 2 && strings.Index(log, "service get creps-a") > strings.Index(log, "instance delete cri-a")) {
				t.Fatal(log)
			}
		})
	}
}

func TestACRPrivateLinkAcceptedEndpoint(t *testing.T) {
	for _, mode := range []string{"failed", "interrupted"} {
		t.Run(mode, func(t *testing.T) {
			t.Setenv("ACR_MODE", mode)
			opt, cfg, cl, calls := acrTestRun(t, `
case "$*" in
  "acr instance privatelink-endpoint create "*--no-wait*)
    echo '{"privatelink_endpoint":{"id":"crep-a","status":"PENDING"},"actions":[{"action_name":"CreatePrivateLinkEndpoint"}]}'
    if [ "$ACR_MODE" = interrupted ]; then echo 'connection reset' >&2; exit 2; fi;;
  "acr instance privatelink-endpoint get crep-a "*)
    grep -q 'delete crep-a --instance cri-a --service creps-a' "$ACR_JOURNAL" || exit 99
    echo '{"privatelink_endpoint":{"id":"crep-a","status":"FAILED"}}';;
  "acr instance privatelink-endpoint delete crep-a --instance cri-a --service creps-a "*) echo '{"deleted":true}';;
  *) exit 98;;
esac
`)
			s, err := scenario.Load("../../cases/acr/privatelink-endpoint-lifecycle.yaml")
			if err != nil {
				t.Fatal(err)
			}
			data := map[string]any{"stack": map[string]any{"vpc": "vpc-a", "security_group": "sg-a", "acr_privatelink_instance": "cri-a", "acr_privatelink_service": "creps-a"}, "ple_zone1": "a", "ple_zone2": "b", "ple_vswitch1": "vsw-a", "ple_vswitch2": "vsw-b", "run_id": opt.RunID}
			var scope []*cleanupItem
			for _, step := range s.Steps {
				if step.Name == "create" {
					sr, ok := runStep(context.Background(), opt, cfg, cl, &scope, data, step, opt.StepTimeout)
					if ok != (mode == "failed") || len(scope) != 1 {
						t.Fatalf("create=%+v scope=%d", sr, len(scope))
					}
				}
				if step.Name == "get" && mode == "failed" {
					if step.Poll == nil {
						t.Fatal("missing read-only readiness poll")
					}
					step.Poll.Timeout = "30ms"
					step.Poll.Interval = "10ms"
					sr, ok := runStepWithPoll(context.Background(), opt, cfg, cl, &scope, data, step, opt.StepTimeout)
					if ok || !strings.Contains(sr.Stdout, "FAILED") {
						t.Fatalf("get=%+v", sr)
					}
				}
			}
			if failures := cl.run(scope); len(failures) != 0 {
				t.Fatal(failures)
			}
			body, _ := os.ReadFile(calls)
			if strings.Count(string(body), "endpoint create ") != 1 || strings.Count(string(body), "endpoint delete crep-a --instance cri-a --service creps-a --region cn-beijing") != 1 {
				t.Fatal(string(body))
			}
		})
	}
}

func TestACRPrivateLinkCleanupScope(t *testing.T) {
	for _, command := range []string{
		"ecctl acr instance delete cri-a --site cn --region ap-southeast-1",
		"ecctl acr instance delete cri-a --site cn",
		"ecctl acr instance delete cri-a --delete-option default-oss-bucket --timeout 10m",
		"ecctl acr instance delete cri-a --site cn --delete-option default-oss-bucket --timeout 10m",
		"ecctl acr instance privatelink-endpoint-service delete creps-a --instance cri-a --force",
	} {
		if journalfile.IsACRRefund(command) || journalfile.IsACRServiceCleanup(command) || journalfile.ValidateACRCleanup(command, "cn-hangzhou") != nil {
			t.Fatal(command)
		}
	}
	for _, command := range []string{
		"ecctl acr instance delete cri-a --site cn --region cn-beijing --timeout 10m --delete-option default-oss-bucket",
		"ecctl acr instance privatelink-endpoint-service delete creps-a --instance cri-a --region cn-beijing --timeout 5m",
		"ecctl acr instance privatelink-endpoint delete crep-a --instance cri-a --service creps-a --region cn-beijing",
	} {
		if err := journalfile.ValidateACRCleanup(command, "cn-beijing"); err != nil {
			t.Fatal(err)
		}
		for _, change := range []string{"--region=cn-hangzhou", "--region=cn-beijing --force", "'--region' cn-shanghai", "--region cn-beijing --region cn-beijing"} {
			if journalfile.ValidateACRCleanup(strings.Replace(command, "--region cn-beijing", change, 1), "cn-beijing") == nil {
				t.Fatal(command, change)
			}
		}
		if journalfile.ValidateACRCleanup(command, "cn-hangzhou") == nil || journalfile.ValidateACRCleanup(command+" --force", "cn-beijing") == nil {
			t.Fatal(command)
		}
	}
	if err := journalfile.ValidateACRCleanup("ecctl acr instance delete cri-a --site cn --region cn-beijing --timeout 10m --delete-option=default-oss-bucket", "cn-beijing"); err == nil {
		t.Fatal("--delete-option= form must keep the exact journal form")
	}
}

func TestACRPrivateLinkNetworkFailurePreventsPurchase(t *testing.T) {
	for _, failed := range []string{"vpc", "security_group"} {
		t.Run(failed, func(t *testing.T) {
			t.Setenv("FAIL_NETWORK", failed)
			opt, _, _, calls := acrTestRun(t, `
case "$*" in
  "vpc create "*)
    if [ "$FAIL_NETWORK" = vpc ]; then exit 2; fi
    echo '{"vpc":{"id":"vpc-a"}}';;
  "ecs sg create "*) exit 2;;
  "vpc delete vpc-a"*) echo '{"deleted":true}';;
  *) exit 90;;
esac
`)
			suite, err := scenario.Load("../../cases/acr/privatelink-endpoint-lifecycle.yaml")
			if err != nil {
				t.Fatal(err)
			}
			opt.Suites = []*scenario.Suite{suite}
			r, err := Run(context.Background(), opt)
			if r == nil || len(r.Cases) == 0 || r.Cases[0].Status != report.StatusFail {
				t.Fatalf("failed network did not fail stack: %+v, err=%v", r, err)
			}
			b, err := os.ReadFile(calls)
			if err != nil {
				t.Fatal(err)
			}
			log := string(b)
			if strings.Count(log, "vpc create ") != 1 || strings.Contains(log, "acr ") || strings.Contains(log, "call cr ") || strings.Contains(log, "vswitch create") {
				t.Fatal(log)
			}
			if failed == "security_group" && (strings.Count(log, "ecs sg create ") != 1 || strings.Count(log, "vpc delete vpc-a") != 1) {
				t.Fatal(log)
			}
			if failed == "vpc" && strings.Contains(log, "sg create") {
				t.Fatal(log)
			}
		})
	}
}

package runner

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	execpkg "github.com/aliyun/elastic-compute-control-cli/e2e/internal/exec"
	"github.com/aliyun/elastic-compute-control-cli/e2e/internal/report"
)

func TestFixtureWaitDurations(t *testing.T) {
	tests := []struct {
		name     string
		interval string
		timeout  string
		wantErr  string
	}{
		{name: "valid", interval: "15s", timeout: "12m"},
		{name: "interval equals timeout", interval: "1m", timeout: "1m"},
		{name: "max timeout", interval: "1s", timeout: "15m"},
		{name: "bad interval", interval: "soon", timeout: "1m", wantErr: "wait.interval"},
		{name: "bad timeout", interval: "1s", timeout: "later", wantErr: "wait.timeout"},
		{name: "zero interval", interval: "0s", timeout: "1m", wantErr: "wait.interval must be positive"},
		{name: "negative interval", interval: "-1s", timeout: "1m", wantErr: "wait.interval must be positive"},
		{name: "interval exceeds timeout", interval: "2m", timeout: "1m", wantErr: "wait.interval must not exceed wait.timeout"},
		{name: "timeout above cap", interval: "1s", timeout: "16m", wantErr: "wait.timeout must not exceed 15m0s"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wait := ProvisionWait{Interval: tt.interval, Timeout: tt.timeout}
			interval, timeout, err := wait.Durations()
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error = %v, want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil || interval <= 0 || timeout < interval || timeout > MaxFixtureWaitTimeout {
				t.Fatalf("durations = %s %s err %v", interval, timeout, err)
			}
		})
	}
}

func TestLoadFixtureValidatesWaitProbe(t *testing.T) {
	tests := []struct {
		name     string
		run      string
		interval string
		timeout  string
		wantErr  string
	}{
		{
			name: "raw get accepted",
			run:  `ecctl call cr GetPrivateLinkEndpointService --request '{"InstanceId":"cri-a","ServiceId":"crpls-a"}' --region cn-beijing --output=json`,
		},
		{
			name: "raw list accepted",
			run:  `ecctl call cr ListPrivateLinkEndpoints --region cn-beijing --output=json`,
		},
		{
			name: "resource get accepted",
			run:  `ecctl acr instance privatelink-endpoint get crep-a --instance cri-a --service crpls-a --output=json`,
		},
		{
			name: "resource list accepted",
			run:  `ecctl acr instance privatelink-endpoint list --instance cri-a --output=json`,
		},
		{
			name:    "unknown singular operation rejected",
			run:     "ecctl call cr ListPrivateLinkEndpoint",
			wantErr: "read-only",
		},
		{
			name:    "raw mutation rejected",
			run:     `ecctl call cr CreatePrivateLinkEndpointService --request '{"InstanceId":"cri-a"}' --region cn-beijing`,
			wantErr: "read-only Get/List/Describe/Query API",
		},
		{
			name:    "resource create rejected",
			run:     `ecctl acr instance privatelink-endpoint create --instance cri-a`,
			wantErr: "read-only get/list command",
		},
		{
			name:    "resource delete rejected",
			run:     `ecctl acr instance privatelink-endpoint delete crep-a --instance cri-a`,
			wantErr: "read-only get/list command",
		},
		{
			name:    "positional get rejected",
			run:     "ecctl acr instance stop get",
			wantErr: "read-only get/list command",
		},
		{
			name:    "dynamic operation rejected",
			run:     "ecctl acr instance {{.action}} get",
			wantErr: "read-only get/list command",
		},
		{
			name:    "non-ecctl rejected",
			run:     `aliyun cr GetPrivateLinkEndpointService`,
			wantErr: "must be an ecctl command",
		},
		{
			name:    "raw call without api rejected",
			run:     `ecctl call cr`,
			wantErr: "must name a raw API",
		},
		{
			name:     "interval above timeout rejected",
			run:      "ecctl call cr GetPrivateLinkEndpointService",
			interval: "2m",
			timeout:  "1m",
			wantErr:  "wait.interval must not exceed wait.timeout",
		},
		{
			name:    "timeout above cap rejected",
			run:     "ecctl call cr GetPrivateLinkEndpointService",
			timeout: "20m",
			wantErr: "wait.timeout must not exceed 15m0s",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.interval == "" {
				tt.interval = "15s"
			}
			if tt.timeout == "" {
				tt.timeout = "12m"
			}
			path := filepath.Join(t.TempDir(), "stack.yaml")
			body := fmt.Sprintf(`
provision:
  - id: service
    resource: cr/privatelink-endpoint-service
    run: ecctl call cr CreatePrivateLinkEndpointService
    wait:
      run: %s
      at: $.response
      field: Status
      equals: RUNNING
      interval: %s
      timeout: %s
`, tt.run, tt.interval, tt.timeout)
			if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
			_, err := loadFixture(path)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error = %v, want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestLoadFixtureWaitRequiresTargetFieldAndValue(t *testing.T) {
	for _, missing := range []string{"field: Status", "equals: RUNNING"} {
		path := filepath.Join(t.TempDir(), "stack.yaml")
		wait := "      at: $.response\n      field: Status\n      equals: RUNNING\n"
		wait = strings.Replace(wait, "      "+missing+"\n", "", 1)
		body := `
provision:
  - id: service
    resource: cr/privatelink-endpoint-service
    run: ecctl call cr CreatePrivateLinkEndpointService
    wait:
      run: ecctl call cr GetPrivateLinkEndpointService
` + wait + `      interval: 15s
      timeout: 12m
`
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := loadFixture(path); err == nil || !strings.Contains(err.Error(), "wait requires field and equals") {
			t.Fatalf("missing %q: error = %v", missing, err)
		}
	}
}

func fixtureWaitFakeBin(t *testing.T, dir, script string) execpkg.Config {
	t.Helper()
	bin := filepath.Join(dir, "ecctl")
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return execpkg.Config{Bin: bin, Region: "cn-beijing"}
}

func TestWaitFixtureReadyPollsUntilTargetValue(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake provider uses a shell script")
	}
	dir := canonicalCleanupTestDir(t)
	calls, count := filepath.Join(dir, "calls"), filepath.Join(dir, "count")
	t.Setenv("FIXTURE_WAIT_CALLS", calls)
	t.Setenv("FIXTURE_WAIT_COUNT", count)
	cfg := fixtureWaitFakeBin(t, dir, `#!/bin/sh
printf '%s\n' "$*" >> "$FIXTURE_WAIT_CALLS"
case "$*" in
  *"call cr GetPrivateLinkEndpointService"*)
    n=$(cat "$FIXTURE_WAIT_COUNT" 2>/dev/null || echo 0)
    n=$((n+1))
    printf '%s' "$n" > "$FIXTURE_WAIT_COUNT"
    if [ "$n" -lt 3 ]; then
      echo '{"response":{"Status":"VERIFYING"}}'
    else
      echo '{"response":{"Status":"RUNNING"}}'
    fi;;
  *) exit 91;;
esac
`)
	step := ProvisionStep{ID: "service", Wait: &ProvisionWait{
		Run:      `ecctl call cr GetPrivateLinkEndpointService --request '{"InstanceId":"{{.instance_id}}","ServiceId":"{{.service_id}}"}' --region cn-beijing --output=json`,
		At:       "$.response",
		Field:    "Status",
		Equals:   "RUNNING",
		Interval: "10ms",
		Timeout:  "5s",
	}}
	data := map[string]any{"instance_id": "cri-wait-test", "service_id": "crpls-wait-test"}
	opt := Options{StepTimeout: 2 * time.Second, Logf: func(string, ...any) {}}
	if err := waitFixtureReady(context.Background(), opt, cfg, step, data); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(calls)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(body)), "\n")
	if len(lines) != 3 {
		t.Fatalf("probe calls = %d, want 3:\n%s", len(lines), body)
	}
	for _, line := range lines {
		if !strings.Contains(line, "GetPrivateLinkEndpointService") || strings.Contains(line, "Create") {
			t.Fatalf("wait re-ran a mutation or wrong command: %s", line)
		}
		if !strings.Contains(line, "cri-wait-test") || !strings.Contains(line, "crpls-wait-test") {
			t.Fatalf("probe did not render captured identities: %s", line)
		}
	}
}

func TestWaitFixtureReadyHonorsContextCancellation(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake provider uses a shell script")
	}
	dir := canonicalCleanupTestDir(t)
	cfg := fixtureWaitFakeBin(t, dir, `#!/bin/sh
echo '{"response":{"Status":"VERIFYING"}}'
`)
	step := ProvisionStep{ID: "service", Wait: &ProvisionWait{
		Run: "ecctl call cr GetPrivateLinkEndpointService", At: "$.response",
		Field: "Status", Equals: "RUNNING", Interval: "10ms", Timeout: "5s",
	}}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	opt := Options{StepTimeout: time.Second, Logf: func(string, ...any) {}}
	err := waitFixtureReady(ctx, opt, cfg, step, map[string]any{})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}
}

func TestProvisionStackWaitTimeoutKeepsTeardownAndSkipsDependents(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake provider uses a shell script")
	}
	dir := canonicalCleanupTestDir(t)
	calls := filepath.Join(dir, "calls")
	t.Setenv("FIXTURE_WAIT_CALLS", calls)
	cfg := fixtureWaitFakeBin(t, dir, `#!/bin/sh
printf '%s\n' "$*" >> "$FIXTURE_WAIT_CALLS"
case "$*" in
  *"call cr CreatePrivateLinkEndpointService"*) echo '{"response":{"ServiceId":"crpls-wait-timeout"}}';;
  *"call cr GetPrivateLinkEndpointService"*) echo '{"response":{"Status":"VERIFYING"}}';;
  *) exit 91;;
esac
`)
	journal := filepath.Join(dir, "journal.json")
	cl := newCleanup(map[string]execpkg.Config{"primary": cfg}, newOperationRuntime(1), false, journal,
		report.CleanupJournal{RunID: "wait-run", ExecutionID: "wait-execution", Surface: "public"}, func(string, ...any) {})
	fixture := &Fixture{Provision: []ProvisionStep{
		{
			ID: "service", Resource: "cr/privatelink-endpoint-service",
			Run:      `ecctl call cr CreatePrivateLinkEndpointService --request '{"InstanceId":"cri-a","ModuleName":"Registry"}' --region cn-beijing --output=json`,
			At:       "$.response",
			Capture:  map[string]string{"service_id": "ServiceId"},
			Teardown: `ecctl call cr DeletePrivateLinkEndpointService --request '{"InstanceId":"cri-a","ServiceId":"{{.service_id}}"}' --region cn-beijing --output=json`,
			Wait: &ProvisionWait{
				Run: `ecctl call cr GetPrivateLinkEndpointService --request '{"InstanceId":"cri-a","ServiceId":"{{.service_id}}"}' --region cn-beijing --output=json`,
				At:  "$.response", Field: "Status", Equals: "RUNNING", Interval: "20ms", Timeout: "100ms",
			},
		},
		{
			ID: "dependent", Resource: "cr/privatelink-endpoint", Needs: []string{"service"},
			Run: `ecctl call cr CreatePrivateLinkEndpoint --request '{"ServiceId":"{{.stack.service_id}}"}' --region cn-beijing --output=json`,
		},
	}}
	opt := Options{StepTimeout: 2 * time.Second, Surface: "public", EcctlBin: cfg.Bin, Region: cfg.Region, Logf: func(string, ...any) {}}
	var scope []*cleanupItem
	sc := report.Case{Name: "shared stack"}
	failures := provisionStack(context.Background(), opt, cfg, cl, &scope, map[string]any{}, map[string]any{}, fixture, &sc, nil)
	if !strings.Contains(failures["service"], "wait timeout") || !strings.Contains(failures["service"], "Status=VERIFYING") {
		t.Fatalf("wait failure = %q, want timeout with last observed status", failures["service"])
	}
	if failures["dependent"] != `dependency "service" failed` {
		t.Fatalf("dependent failure = %q", failures["dependent"])
	}
	body, err := os.ReadFile(calls)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(body), "CreatePrivateLinkEndpointService") != 1 {
		t.Fatalf("create was re-run during wait:\n%s", body)
	}
	if strings.Contains(string(body), "CreatePrivateLinkEndpoint --request") {
		t.Fatalf("dependent step ran after failed wait:\n%s", body)
	}
	if len(scope) != 1 || !strings.Contains(scope[0].cmd, "DeletePrivateLinkEndpointService") || !strings.Contains(scope[0].cmd, "crpls-wait-timeout") {
		t.Fatalf("teardown was not registered before wait: scope=%d", len(scope))
	}
	if sc.Steps[0].Status != report.StatusFail {
		t.Fatalf("wait timeout step status = %s, want fail", sc.Steps[0].Status)
	}
}

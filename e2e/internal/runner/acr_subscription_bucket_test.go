package runner

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	execpkg "github.com/aliyun/elastic-compute-control-cli/e2e/internal/exec"
	"github.com/aliyun/elastic-compute-control-cli/e2e/internal/journalcmd"
	"github.com/aliyun/elastic-compute-control-cli/e2e/internal/report"
	"github.com/aliyun/elastic-compute-control-cli/e2e/internal/scenario"
	"github.com/aliyun/elastic-compute-control-cli/e2e/internal/sweeper"
)

const subscriptionTestFakeBin = `#!/usr/bin/env bash
printf '%s\n' "$*" >> "$FAKE_LOG"
case "$*" in
  *"call sts GetCallerIdentity"*)
    if [ -n "$FAKE_STS_FAIL" ]; then exit 1; fi
    printf '{"response":{"AccountId":"1234567890123456","IdentityType":"RAMUser","UserId":"234567890123456789"}}\n' ;;
  *"call oss ListBuckets"*)
    if [[ "$*" == *'"Marker":"page2"'* ]]; then
      printf '{"response":{"Buckets":{"Bucket":[{"Name":"existing-bucket-2"}]},"Owner":{"ID":"1234567890123456","DisplayName":"test"}}}\n'
    elif [ -n "$FAKE_TRUNCATE" ]; then
      printf '{"response":{"Buckets":{"Bucket":[{"Name":"existing-bucket-1"}]},"IsTruncated":"true"}}\n'
    else
      printf '{"response":{"Buckets":{"Bucket":[{"Name":"existing-bucket-1"}]},"IsTruncated":"true","NextMarker":"page2"}}\n'
    fi ;;
  *"call oss GetBucketInfo"*)
    sleep 1.1
    printf '{"response":{"Bucket":{"Name":"cri-sub123-registry","Location":"oss-cn-hangzhou","CreationDate":"%s","Owner":{"ID":"1234567890123456"}}}}\n' "$(cat "$FAKE_CREATION")" ;;
  *"acr instance create"*)
    date -u +%Y-%m-%dT%H:%M:%SZ > "$FAKE_CREATION"
    printf '{"instance":{"id":"cri-sub123","name":"run-ast","status":"RUNNING"}}\n' ;;
  *"acr instance delete"*)
    printf '{"deleted":true}\n' ;;
  *) printf '{}\n' ;;
esac
`

func writeSubscriptionFakeBin(t *testing.T, dir string) (fake, logPath, creationPath string) {
	t.Helper()
	fake = filepath.Join(dir, "ecctl")
	logPath = filepath.Join(dir, "calls.log")
	creationPath = filepath.Join(dir, "creation")
	if err := os.WriteFile(fake, []byte(subscriptionTestFakeBin), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FAKE_LOG", logPath)
	t.Setenv("FAKE_CREATION", creationPath)
	return fake, logPath, creationPath
}

func TestStripSubscriptionTeardownOption(t *testing.T) {
	const rendered = "ecctl acr instance delete cri-sub123 --site cn --delete-option default-oss-bucket --timeout 30m"
	stripped, audit, err := stripSubscriptionTeardownOption(rendered)
	if err != nil {
		t.Fatal(err)
	}
	if stripped != "ecctl acr instance delete cri-sub123 --site cn --timeout 30m" {
		t.Fatalf("stripped teardown = %q", stripped)
	}
	if audit == nil || !audit.stripped || audit.nodeID != subscriptionInstanceNodeID ||
		audit.declaredOption != defaultOSSBucketDeleteOption || audit.retainedReason != subscriptionBucketRetainedReason {
		t.Fatalf("audit = %+v", audit)
	}
	if err := journalcmd.ValidateDelete(stripped); err != nil {
		t.Fatalf("stripped teardown is not replayable: %v", err)
	}
	if _, _, err := stripSubscriptionTeardownOption("ecctl acr repository delete crr-1 --force"); err == nil {
		t.Fatal("non-instance-delete teardown was accepted")
	}
	if _, _, err := stripSubscriptionTeardownOption("ecctl acr instance delete cri-sub123 --delete-option"); err == nil {
		t.Fatal("dangling delete option was accepted")
	}
	unchanged, noAudit, err := stripSubscriptionTeardownOption("ecctl acr instance delete cri-sub123 --site cn --timeout 30m")
	if err != nil || noAudit != nil || unchanged != "ecctl acr instance delete cri-sub123 --site cn --timeout 30m" {
		t.Fatalf("option-less teardown changed: %q audit=%+v err=%v", unchanged, noAudit, err)
	}
}

func TestSubscriptionEvidenceAndStripBeforeFirstPersist(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake uses a bash script")
	}
	dir := canonicalCleanupTestDir(t)
	journalPath := filepath.Join(dir, "cleanup-journal.json")
	fake, logPath, creationPath := writeSubscriptionFakeBin(t, dir)
	cfg := execpkg.Config{Bin: fake, Region: "cn-hangzhou"}
	cl := newCleanup(map[string]execpkg.Config{"primary": cfg}, nil, true, journalPath,
		report.CleanupJournal{RunID: "run-1", ExecutionID: "execution-1", Surface: "public"},
		func(string, ...any) {})

	windowStart := cl.prepareSubscriptionBucketBaseline(context.Background(), cfg, 30*time.Second)
	// The baseline is durable before any create dispatch.
	body, err := os.ReadFile(journalPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(body), "--delete-option") {
		t.Fatalf("baseline journal carries a delete option: %s", body)
	}
	var persisted report.CleanupJournal
	if err := json.Unmarshal(body, &persisted); err != nil {
		t.Fatal(err)
	}
	if persisted.SubscriptionBucketBaseline == nil || !persisted.SubscriptionBucketBaseline.Complete ||
		len(persisted.SubscriptionBucketBaseline.Buckets) != 2 || persisted.SubscriptionBucketBaseline.PinnedAccountID != "1234567890123456" {
		t.Fatalf("baseline = %+v", persisted.SubscriptionBucketBaseline)
	}

	// Simulate the create capture, then register the stripped teardown.
	if err := os.WriteFile(creationPath, []byte(time.Now().UTC().Format(time.RFC3339)), 0o600); err != nil {
		t.Fatal(err)
	}
	rendered := "ecctl acr instance delete cri-sub123 --site cn --delete-option default-oss-bucket --timeout 30m"
	stripped, audit, err := stripSubscriptionTeardownOption(rendered)
	if err != nil {
		t.Fatal(err)
	}
	var scope []*cleanupItem
	if err := cl.pushStackTeardown(&scope, "stack", stripped, "primary", audit); err != nil {
		t.Fatal(err)
	}
	cl.bindSubscriptionBucket(context.Background(), cfg, "cri-sub123", windowStart, map[string]any{
		subscriptionInstanceNodeID:   "cri-sub123",
		"acr_custom_domain_instance": "cri-cd9",
		"acr_instance_privatelink":   "cri-pls9",
	})

	body, err = os.ReadFile(journalPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(body), "--delete-option") {
		t.Fatalf("durable journal carries a delete option: %s", body)
	}
	var journal report.CleanupJournal
	if err := json.Unmarshal(body, &journal); err != nil {
		t.Fatal(err)
	}
	if len(journal.Entries) != 1 {
		t.Fatalf("entries = %+v", journal.Entries)
	}
	entry := journal.Entries[0]
	if entry.Teardown != "ecctl acr instance delete cri-sub123 --site cn --timeout 30m" ||
		!entry.SubscriptionBucketStripped || entry.SubscriptionBucketDeclaredOption != defaultOSSBucketDeleteOption ||
		entry.SubscriptionBucketRetainedReason != subscriptionBucketRetainedReason || entry.SubscriptionBucketNodeID != subscriptionInstanceNodeID {
		t.Fatalf("entry = %+v", entry)
	}
	anchor := journal.SubscriptionBucketAnchor
	if anchor == nil || anchor.InstanceID != "cri-sub123" || anchor.Bucket != "cri-sub123-registry" ||
		anchor.PinnedCreationDate == "" || anchor.BindingFailureReason != "" || anchor.PinnedAccountID != "1234567890123456" {
		t.Fatalf("anchor = %+v", anchor)
	}
	if journal.StackInstanceNodes["acr_custom_domain_instance"] != "cri-cd9" ||
		journal.StackInstanceNodes["acr_instance_privatelink"] != "cri-pls9" ||
		journal.StackInstanceNodes[subscriptionInstanceNodeID] != "cri-sub123" {
		t.Fatalf("node map = %+v", journal.StackInstanceNodes)
	}

	// Crash recovery: replay reads the stripped entry and never rebuilds the
	// option from the audit fields (design counter-example 17a).
	result, err := sweeper.ReplayJournalWithOptions(context.Background(), journalPath, sweeper.ReplayOptions{
		Config: cfg, RunID: "run-1", Surface: "public", CasesDir: filepath.Join("..", "..", "cases"),
	})
	if err != nil || result == nil || result.Errors != 0 || result.Deleted != 1 {
		t.Fatalf("replay: result=%+v err=%v", result, err)
	}
	calls, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(strings.TrimSpace(string(calls)), "\n") {
		if strings.Contains(line, "--delete-option") || strings.Contains(line, "DeleteObject") || strings.Contains(line, "DeleteBucket") {
			t.Fatalf("replay dispatched a bucket delete: %q", line)
		}
	}
	if !strings.Contains(string(calls), "acr instance delete cri-sub123 --site cn --timeout 30m") {
		t.Fatalf("replay did not dispatch the stripped teardown: %s", calls)
	}
}

func TestSubscriptionBaselineIncompleteFailClosed(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake uses a bash script")
	}
	dir := canonicalCleanupTestDir(t)
	journalPath := filepath.Join(dir, "cleanup-journal.json")
	fake, _, creationPath := writeSubscriptionFakeBin(t, dir)
	t.Setenv("FAKE_TRUNCATE", "1")
	cfg := execpkg.Config{Bin: fake, Region: "cn-hangzhou"}
	cl := newCleanup(map[string]execpkg.Config{"primary": cfg}, nil, true, journalPath,
		report.CleanupJournal{RunID: "run-1", ExecutionID: "execution-1", Surface: "public"},
		func(string, ...any) {})
	windowStart := cl.prepareSubscriptionBucketBaseline(context.Background(), cfg, 30*time.Second)
	if cl.subscriptionBaseline == nil || cl.subscriptionBaseline.Complete || cl.subscriptionBaseline.FailureReason == "" {
		t.Fatalf("truncated baseline was not recorded incomplete: %+v", cl.subscriptionBaseline)
	}
	if err := os.WriteFile(creationPath, []byte(time.Now().UTC().Format(time.RFC3339)), 0o600); err != nil {
		t.Fatal(err)
	}
	cl.bindSubscriptionBucket(context.Background(), cfg, "cri-sub123", windowStart, map[string]any{subscriptionInstanceNodeID: "cri-sub123"})
	if cl.subscriptionAnchor == nil || cl.subscriptionAnchor.BindingFailureReason == "" || cl.subscriptionAnchor.PinnedCreationDate != "" {
		t.Fatalf("incomplete baseline did not block the creation pin: %+v", cl.subscriptionAnchor)
	}
	// The instance anchor still identifies the instance for replay attribution.
	if cl.subscriptionAnchor.InstanceID != "cri-sub123" {
		t.Fatalf("anchor lost the instance binding: %+v", cl.subscriptionAnchor)
	}
}

// TestSubscriptionBindingFailureReasonHonest proves the derived binding reason
// never invents an independent STS failure (design counter-example 29, ninth
// round). An incomplete baseline with a successful pin carries the baseline
// FailureReason and keeps the pinned account; only a genuinely unavailable pin
// reports "trusted STS pin unavailable".
func TestSubscriptionBindingFailureReasonHonest(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake uses a bash script")
	}
	for _, tc := range []struct {
		name         string
		stsFail      bool
		truncate     bool
		wantReason   string
		notReason    string
		wantPinnedID string
	}{
		{
			name:         "incomplete baseline with a successful pin carries the baseline reason",
			truncate:     true,
			wantReason:   "pre-create bucket baseline is incomplete: baseline bucket inventory failed",
			notReason:    "trusted STS pin unavailable",
			wantPinnedID: "1234567890123456",
		},
		{
			name:         "genuinely unavailable pin reports the STS reason",
			stsFail:      true,
			wantReason:   "trusted STS pin unavailable",
			wantPinnedID: "",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := canonicalCleanupTestDir(t)
			fake, _, creationPath := writeSubscriptionFakeBin(t, dir)
			if tc.stsFail {
				t.Setenv("FAKE_STS_FAIL", "1")
			}
			if tc.truncate {
				t.Setenv("FAKE_TRUNCATE", "1")
			}
			cfg := execpkg.Config{Bin: fake, Region: "cn-hangzhou"}
			cl := newCleanup(map[string]execpkg.Config{"primary": cfg}, nil, true, filepath.Join(dir, "journal.json"),
				report.CleanupJournal{RunID: "run-1", ExecutionID: "execution-1", Surface: "public"}, func(string, ...any) {})
			windowStart := cl.prepareSubscriptionBucketBaseline(context.Background(), cfg, 30*time.Second)
			if cl.subscriptionBaseline == nil || cl.subscriptionBaseline.Complete {
				t.Fatalf("baseline should be incomplete: %+v", cl.subscriptionBaseline)
			}
			if err := os.WriteFile(creationPath, []byte(time.Now().UTC().Format(time.RFC3339)), 0o600); err != nil {
				t.Fatal(err)
			}
			cl.bindSubscriptionBucket(context.Background(), cfg, "cri-sub123", windowStart, map[string]any{subscriptionInstanceNodeID: "cri-sub123"})
			anchor := cl.subscriptionAnchor
			if anchor == nil || anchor.BindingFailureReason == "" {
				t.Fatalf("binding failure was not recorded: %+v", anchor)
			}
			if !strings.Contains(anchor.BindingFailureReason, tc.wantReason) {
				t.Fatalf("reason %q does not carry %q", anchor.BindingFailureReason, tc.wantReason)
			}
			if tc.notReason != "" && strings.Contains(anchor.BindingFailureReason, tc.notReason) {
				t.Fatalf("reason %q invents %q", anchor.BindingFailureReason, tc.notReason)
			}
			if anchor.PinnedAccountID != tc.wantPinnedID {
				t.Fatalf("pinned account = %q want %q", anchor.PinnedAccountID, tc.wantPinnedID)
			}
		})
	}
}

func TestSubscriptionCreationDateSameSecondReread(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake uses a bash script")
	}
	for _, tc := range []struct {
		name    string
		script  string
		wantErr bool
	}{
		{
			name: "same-second reread pins the older creation",
			script: `#!/usr/bin/env bash
n=$(cat "$FAKE_COUNT" 2>/dev/null || echo 0); n=$((n+1)); echo "$n" > "$FAKE_COUNT"
if [ "$n" = "1" ]; then cd=$(date -u +%Y-%m-%dT%H:%M:%SZ); else cd=$(cat "$FAKE_CREATION_OLDER"); fi
printf '{"response":{"Bucket":{"Name":"cri-sub123-registry","Location":"oss-cn-hangzhou","CreationDate":"%s","Owner":{"ID":"1234567890123456"}}}}\n' "$cd"
`,
		},
		{
			name: "persistent same-second fails closed",
			script: `#!/usr/bin/env bash
cd=$(date -u +%Y-%m-%dT%H:%M:%SZ)
printf '{"response":{"Bucket":{"Name":"cri-sub123-registry","Location":"oss-cn-hangzhou","CreationDate":"%s","Owner":{"ID":"1234567890123456"}}}}\n' "$cd"
`,
			wantErr: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := canonicalCleanupTestDir(t)
			fake := filepath.Join(dir, "ecctl")
			if err := os.WriteFile(fake, []byte(tc.script), 0o755); err != nil {
				t.Fatal(err)
			}
			t.Setenv("FAKE_COUNT", filepath.Join(dir, "count"))
			// The older creation timestamp is precomputed in Go so the fake
			// never depends on GNU date -d (portable across date implementations).
			olderPath := filepath.Join(dir, "creation-older")
			older := time.Now().UTC().Add(-2 * time.Second).Format(time.RFC3339)
			if err := os.WriteFile(olderPath, []byte(older), 0o600); err != nil {
				t.Fatal(err)
			}
			t.Setenv("FAKE_CREATION_OLDER", olderPath)
			cfg := execpkg.Config{Bin: fake, Region: "cn-hangzhou"}
			cl := newCleanup(map[string]execpkg.Config{"primary": cfg}, nil, true, filepath.Join(dir, "journal.json"),
				report.CleanupJournal{RunID: "run-1", ExecutionID: "execution-1", Surface: "public"}, func(string, ...any) {})
			cl.subscriptionBaseline = &report.SubscriptionBucketBaseline{Complete: true, PinnedAccountID: "1234567890123456"}
			windowStart := time.Now().UTC().Add(-5 * time.Second)
			creation, err := cl.readSubscriptionBucketCreationDate(context.Background(), cfg, "cri-sub123-registry", windowStart)
			if (err != nil) != tc.wantErr {
				t.Fatalf("err=%v wantErr=%v", err, tc.wantErr)
			}
			if !tc.wantErr && creation == "" {
				t.Fatal("creation date was not pinned")
			}
		})
	}
}

func TestSubscriptionStackWiringStripsOption(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake uses a bash script")
	}
	dir := canonicalCleanupTestDir(t)
	journalPath := filepath.Join(dir, "cleanup-journal.json")
	fake, _, _ := writeSubscriptionFakeBin(t, dir)
	run, err := Run(context.Background(), Options{
		StackFile:      filepath.Join("..", "..", "fixtures", "stack.yaml"),
		CleanupJournal: journalPath,
		RunName:        "ecctl-e2e-run-1",
		RunID:          "run-1",
		ExecutionID:    "execution-1",
		Region:         "cn-hangzhou",
		Surface:        "public",
		EcctlBin:       fake,
		StepTimeout:    30 * time.Second,
		Keep:           true,
		Suites: []*scenario.Suite{{
			Surface:  scenario.SurfacePublic,
			Resource: "acr/artifact-subscription-task",
			Path:     "subscription-wiring.yaml",
			Needs:    []string{subscriptionInstanceNodeID},
			Steps: []scenario.Step{{
				Name: "list",
				Run:  "ecctl acr artifact-subscription-task list --instance {{.stack.acr_instance_subscription_task}}",
				At:   "$.tasks",
			}},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if run.Failed() {
		t.Fatalf("run failed: %+v", run.Cases)
	}
	body, err := os.ReadFile(journalPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(body), "--delete-option") {
		t.Fatalf("wired journal carries a delete option: %s", body)
	}
	var journal report.CleanupJournal
	if err := json.Unmarshal(body, &journal); err != nil {
		t.Fatal(err)
	}
	if len(journal.Entries) != 1 || journal.Entries[0].Teardown != "ecctl acr instance delete cri-sub123 --site cn --timeout 30m" || !journal.Entries[0].SubscriptionBucketStripped {
		t.Fatalf("entries = %+v", journal.Entries)
	}
	if journal.SubscriptionBucketAnchor == nil || journal.SubscriptionBucketAnchor.InstanceID != "cri-sub123" || journal.SubscriptionBucketAnchor.PinnedCreationDate == "" {
		t.Fatalf("anchor = %+v", journal.SubscriptionBucketAnchor)
	}
	if journal.StackInstanceNodes[subscriptionInstanceNodeID] != "cri-sub123" {
		t.Fatalf("node map = %+v", journal.StackInstanceNodes)
	}
}

const subscriptionPaginationFakeBin = `#!/usr/bin/env bash
printf '%s\n' "$*" >> "$FAKE_LOG"
case "$*" in
  *"call sts GetCallerIdentity"*)
    printf '{"response":{"AccountId":"1234567890123456","IdentityType":"RAMUser","UserId":"234567890123456789"}}\n' ;;
  *"call oss ListBuckets"*)
    if [[ "$*" == *'"Marker":"page2"'* ]]; then
      printf '{"response":{"Buckets":{"Bucket":[{"Name":"existing-bucket-2"}]},"Owner":{"ID":"1234567890123456","DisplayName":"test"}}}\n'
    elif [ -n "$FAKE_PAGE1_FAIL" ]; then
      exit 1
    else
      printf '%s\n' "$FAKE_PAGE1"
    fi ;;
  *) printf '{}\n' ;;
esac
`

// fullSubscriptionBucketPage renders a ListBuckets page that fills MaxKeys with
// no IsTruncated and no continuation marker: the dropped-truncated-page shape
// that must stay fail-closed (design counter-example 28, ninth round).
func fullSubscriptionBucketPage() string {
	items := make([]string, subscriptionBucketListMaxKeys)
	for index := range items {
		items[index] = fmt.Sprintf(`{"Name":"bucket-%04d"}`, index)
	}
	return `{"response":{"Buckets":{"Bucket":[` + strings.Join(items, ",") + `]},"Owner":{"ID":"1234567890123456"}}}`
}

// TestSubscriptionBaselinePaginationEvidence proves that only a proven final
// page records a complete baseline. The external ossutil output layer drops
// zero-value fields, so a real complete single page (Buckets/Owner only) and a
// real empty list complete through positive count evidence; a full page without
// IsTruncated, malformed or self-contradictory evidence, and page failures stay
// incomplete so residual cleanup remains fail-closed (design counter-example 28).
func TestSubscriptionBaselinePaginationEvidence(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake uses a bash script")
	}
	for _, tc := range []struct {
		name        string
		page1       string
		page1Fail   bool
		wantBuckets []string
		wantErr     bool
	}{
		{
			name:    "missing IsTruncated with NextMarker is not a final page",
			page1:   `{"response":{"Buckets":{"Bucket":[{"Name":"existing-bucket-1"}]},"NextMarker":"page2"}}`,
			wantErr: true,
		},
		{
			name:    "explicit false with NextMarker is contradictory",
			page1:   `{"response":{"Buckets":{"Bucket":[{"Name":"existing-bucket-1"}]},"IsTruncated":"false","NextMarker":"page2"}}`,
			wantErr: true,
		},
		{
			name:    "unrecognized IsTruncated is malformed",
			page1:   `{"response":{"Buckets":{"Bucket":[{"Name":"existing-bucket-1"}]},"IsTruncated":"yes","NextMarker":"page2"}}`,
			wantErr: true,
		},
		{
			name:    "numeric IsTruncated is malformed",
			page1:   `{"response":{"Buckets":{"Bucket":[{"Name":"existing-bucket-1"}]},"IsTruncated":1,"NextMarker":"page2"}}`,
			wantErr: true,
		},
		{
			name:    "truncated without a continuation marker",
			page1:   `{"response":{"Buckets":{"Bucket":[{"Name":"existing-bucket-1"}]},"IsTruncated":"true"}}`,
			wantErr: true,
		},
		{
			name:    "malformed NextMarker",
			page1:   `{"response":{"Buckets":{"Bucket":[{"Name":"existing-bucket-1"}]},"IsTruncated":"true","NextMarker":7}}`,
			wantErr: true,
		},
		{
			name:    "contradictory continuation markers",
			page1:   `{"response":{"Buckets":{"Bucket":[{"Name":"existing-bucket-1"}]},"IsTruncated":"true","NextMarker":"page2","NextContinuationToken":"other"}}`,
			wantErr: true,
		},
		{
			name:      "page failure records an incomplete baseline",
			page1Fail: true,
			wantErr:   true,
		},
		{
			name:        "true empty list with owner evidence and explicit false",
			page1:       `{"response":{"Owner":{"ID":"1234567890123456"},"IsTruncated":"false"}}`,
			wantBuckets: []string{},
		},
		{
			name:        "true empty list with an empty bucket array",
			page1:       `{"response":{"Buckets":{"Bucket":[]},"IsTruncated":false}}`,
			wantBuckets: []string{},
		},
		{
			name:        "explicit false with an empty NextMarker is a final page",
			page1:       `{"response":{"Buckets":{"Bucket":[{"Name":"existing-bucket-1"}]},"IsTruncated":"false","NextMarker":""}}`,
			wantBuckets: []string{"existing-bucket-1"},
		},
		{
			name:        "normal multi-page inventory",
			page1:       `{"response":{"Buckets":{"Bucket":[{"Name":"existing-bucket-1"}]},"IsTruncated":"true","NextMarker":"page2"}}`,
			wantBuckets: []string{"existing-bucket-1", "existing-bucket-2"},
		},
		{
			name:        "real complete single page carries only Buckets and Owner",
			page1:       `{"response":{"Buckets":{"Bucket":[{"Name":"existing-bucket-1"}]},"Owner":{"ID":"1234567890123456","DisplayName":"test"}}}`,
			wantBuckets: []string{"existing-bucket-1"},
		},
		{
			name:        "real empty list without a bucket container or IsTruncated",
			page1:       `{"response":{"Owner":{"ID":"1234567890123456"}}}`,
			wantBuckets: []string{},
		},
		{
			name:    "missing IsTruncated with a full page is fail-closed",
			page1:   fullSubscriptionBucketPage(),
			wantErr: true,
		},
		{
			name:    "missing IsTruncated with a continuation marker is not a final page",
			page1:   `{"response":{"Buckets":{"Bucket":[{"Name":"existing-bucket-1"}]},"Owner":{"ID":"1234567890123456"},"NextMarker":"page2"}}`,
			wantErr: true,
		},
		{
			name:    "Buckets as an array is rejected",
			page1:   `{"response":{"Buckets":[{"Name":"existing-bucket-1"}],"Owner":{"ID":"1234567890123456"}}}`,
			wantErr: true,
		},
		{
			name:    "Buckets as a string is rejected",
			page1:   `{"response":{"Buckets":"oops","Owner":{"ID":"1234567890123456"}}}`,
			wantErr: true,
		},
		{
			name:    "response with only unknown Items is rejected",
			page1:   `{"response":{"Items":[{"Name":"existing-bucket-1"}]}}`,
			wantErr: true,
		},
		{
			name:    "Buckets container with only unknown Items is rejected",
			page1:   `{"response":{"Buckets":{"Items":[{"Name":"existing-bucket-1"}]},"Owner":{"ID":"1234567890123456"}}}`,
			wantErr: true,
		},
		{
			name:    "empty inventory without owner evidence is rejected",
			page1:   `{"response":{"IsTruncated":"false"}}`,
			wantErr: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := canonicalCleanupTestDir(t)
			fake := filepath.Join(dir, "ecctl")
			if err := os.WriteFile(fake, []byte(subscriptionPaginationFakeBin), 0o755); err != nil {
				t.Fatal(err)
			}
			t.Setenv("FAKE_LOG", filepath.Join(dir, "calls.log"))
			t.Setenv("FAKE_PAGE1", tc.page1)
			if tc.page1Fail {
				t.Setenv("FAKE_PAGE1_FAIL", "1")
			}
			cfg := execpkg.Config{Bin: fake, Region: "cn-hangzhou"}
			cl := newCleanup(map[string]execpkg.Config{"primary": cfg}, nil, true, filepath.Join(dir, "journal.json"),
				report.CleanupJournal{RunID: "run-1", ExecutionID: "execution-1", Surface: "public"}, func(string, ...any) {})
			cl.prepareSubscriptionBucketBaseline(context.Background(), cfg, 30*time.Second)
			baseline := cl.subscriptionBaseline
			if baseline == nil {
				t.Fatal("baseline was not recorded")
			}
			if tc.wantErr {
				if baseline.Complete || baseline.FailureReason == "" {
					t.Fatalf("unsafe pagination evidence was recorded complete: %+v", baseline)
				}
				return
			}
			if !baseline.Complete || baseline.FailureReason != "" {
				t.Fatalf("valid pagination evidence was recorded incomplete: %+v", baseline)
			}
			if len(baseline.Buckets) != len(tc.wantBuckets) {
				t.Fatalf("buckets = %v want %v", baseline.Buckets, tc.wantBuckets)
			}
			for index, name := range tc.wantBuckets {
				if baseline.Buckets[index] != name {
					t.Fatalf("buckets = %v want %v", baseline.Buckets, tc.wantBuckets)
				}
			}
		})
	}
}

// TestSubscriptionEmptyInventoryStableDigest proves a legitimate empty bucket
// inventory (owner-only real form, explicit false, empty Bucket array, or empty
// Buckets container) completes the baseline AND records a stable
// InventorySHA256, so the residual cleanup evidence chain keeps a digest even
// when the account has no buckets (maintainer 2026-12-30 repair item 1).
func TestSubscriptionEmptyInventoryStableDigest(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake uses a bash script")
	}
	// sha256 of the empty joined inventory; stable across runs and shapes.
	const emptyDigest = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
	for _, tc := range []struct {
		name  string
		page1 string
	}{
		{name: "owner-only real form", page1: `{"response":{"Owner":{"ID":"1234567890123456"}}}`},
		{name: "owner-only with explicit false", page1: `{"response":{"Owner":{"ID":"1234567890123456"},"IsTruncated":"false"}}`},
		{name: "empty Bucket array", page1: `{"response":{"Buckets":{"Bucket":[]},"Owner":{"ID":"1234567890123456"},"IsTruncated":false}}`},
		{name: "empty Buckets container", page1: `{"response":{"Buckets":{},"Owner":{"ID":"1234567890123456"},"IsTruncated":false}}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := canonicalCleanupTestDir(t)
			fake := filepath.Join(dir, "ecctl")
			if err := os.WriteFile(fake, []byte(subscriptionPaginationFakeBin), 0o755); err != nil {
				t.Fatal(err)
			}
			t.Setenv("FAKE_LOG", filepath.Join(dir, "calls.log"))
			t.Setenv("FAKE_PAGE1", tc.page1)
			cfg := execpkg.Config{Bin: fake, Region: "cn-hangzhou"}
			cl := newCleanup(map[string]execpkg.Config{"primary": cfg}, nil, true, filepath.Join(dir, "journal.json"),
				report.CleanupJournal{RunID: "run-1", ExecutionID: "execution-1", Surface: "public"}, func(string, ...any) {})
			cl.prepareSubscriptionBucketBaseline(context.Background(), cfg, 30*time.Second)
			baseline := cl.subscriptionBaseline
			if baseline == nil || !baseline.Complete || baseline.FailureReason != "" {
				t.Fatalf("legitimate empty inventory was not complete: %+v", baseline)
			}
			if len(baseline.Buckets) != 0 {
				t.Fatalf("empty inventory carried buckets: %v", baseline.Buckets)
			}
			if baseline.InventorySHA256 != emptyDigest {
				t.Fatalf("empty inventory digest = %q want stable %q", baseline.InventorySHA256, emptyDigest)
			}
		})
	}
}

const subscriptionQuotingFakeBin = `#!/usr/bin/env bash
case "$*" in
  *"call sts GetCallerIdentity"*)
    printf '{"response":{"AccountId":"1234567890123456","IdentityType":"RAMUser","UserId":"234567890123456789"}}\n'
    exit 0 ;;
esac
request=""
previous=""
count=0
for arg in "$@"; do
  if [ "$previous" = "--request" ]; then request="$arg"; count=$((count+1)); fi
  previous="$arg"
done
printf '%s\n' "$request" >> "$FAKE_REQUESTS"
[ "$count" -eq 1 ] || exit 1
if [ "$request" = '{"MaxKeys":1000}' ]; then
  printf '%s\n' "$FAKE_PAGE1"
elif [ "$request" = "$FAKE_PAGE2_REQUEST" ]; then
  printf '%s\n' "$FAKE_PAGE2"
else
  exit 1
fi
`

// TestSubscriptionBaselineMarkerShellQuoting proves that a continuation marker
// carrying single quotes and spaces reaches the next ListBuckets page as one
// --request argument with the exact JSON original value (CodeQL
// go/unsafe-quoting, maintainer 2026-12-31 repair). Manual outer quoting closes
// the shell quote early and corrupts the second page request.
func TestSubscriptionBaselineMarkerShellQuoting(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake uses a bash script")
	}
	for _, tc := range []struct {
		name   string
		field  string
		marker string
	}{
		{name: "NextMarker with a single quote and spaces", field: "NextMarker", marker: "page'2 marker"},
		{name: "NextContinuationToken with a single quote and spaces", field: "NextContinuationToken", marker: "token'x y"},
		{name: "marker with consecutive single quotes", field: "NextMarker", marker: "a''b' c"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := canonicalCleanupTestDir(t)
			fake := filepath.Join(dir, "ecctl")
			if err := os.WriteFile(fake, []byte(subscriptionQuotingFakeBin), 0o755); err != nil {
				t.Fatal(err)
			}
			page1, err := json.Marshal(map[string]any{"response": map[string]any{
				"Buckets":     map[string]any{"Bucket": []any{map[string]any{"Name": "existing-bucket-1"}}},
				"IsTruncated": "true",
				tc.field:      tc.marker,
			}})
			if err != nil {
				t.Fatal(err)
			}
			page2Request, err := json.Marshal(map[string]any{"MaxKeys": subscriptionBucketListMaxKeys, "Marker": tc.marker})
			if err != nil {
				t.Fatal(err)
			}
			requestsPath := filepath.Join(dir, "requests.log")
			t.Setenv("FAKE_REQUESTS", requestsPath)
			t.Setenv("FAKE_PAGE1", string(page1))
			t.Setenv("FAKE_PAGE2", `{"response":{"Buckets":{"Bucket":[{"Name":"existing-bucket-2"}]},"Owner":{"ID":"1234567890123456"}}}`)
			t.Setenv("FAKE_PAGE2_REQUEST", string(page2Request))
			cfg := execpkg.Config{Bin: fake, Region: "cn-hangzhou"}
			cl := newCleanup(map[string]execpkg.Config{"primary": cfg}, nil, true, filepath.Join(dir, "journal.json"),
				report.CleanupJournal{RunID: "run-1", ExecutionID: "execution-1", Surface: "public"}, func(string, ...any) {})
			cl.prepareSubscriptionBucketBaseline(context.Background(), cfg, 30*time.Second)
			baseline := cl.subscriptionBaseline
			if baseline == nil || !baseline.Complete || baseline.FailureReason != "" {
				t.Fatalf("quoted marker pagination did not complete: %+v", baseline)
			}
			wantBuckets := []string{"existing-bucket-1", "existing-bucket-2"}
			if len(baseline.Buckets) != len(wantBuckets) {
				t.Fatalf("buckets = %v want %v", baseline.Buckets, wantBuckets)
			}
			for index, name := range wantBuckets {
				if baseline.Buckets[index] != name {
					t.Fatalf("buckets = %v want %v", baseline.Buckets, wantBuckets)
				}
			}
			body, err := os.ReadFile(requestsPath)
			if err != nil {
				t.Fatal(err)
			}
			lines := strings.Split(strings.TrimRight(string(body), "\n"), "\n")
			if len(lines) != 2 {
				t.Fatalf("requests = %q want two single-argument pages", lines)
			}
			if lines[0] != `{"MaxKeys":1000}` {
				t.Fatalf("first page request = %q", lines[0])
			}
			if lines[1] != string(page2Request) {
				t.Fatalf("second page request %q lost the JSON original value %q", lines[1], page2Request)
			}
		})
	}
}

const subscriptionBucketInfoQuotingFakeBin = `#!/usr/bin/env bash
request=""
previous=""
count=0
for arg in "$@"; do
  if [ "$previous" = "--request" ]; then request="$arg"; count=$((count+1)); fi
  previous="$arg"
done
printf '%s\n' "$request" >> "$FAKE_REQUESTS"
[ "$count" -eq 1 ] || exit 1
[ "$request" = "$FAKE_EXPECTED_REQUEST" ] || exit 1
printf '{"response":{"Bucket":{"Name":"%s","Location":"oss-cn-hangzhou","CreationDate":"%s","Owner":{"ID":"1234567890123456"}}}}\n' "$FAKE_BUCKET" "$FAKE_CREATION"
`

// TestSubscriptionBucketInfoRequestShellQuoting proves the GetBucketInfo
// readback carries the bucket value as one --request argument with the exact
// JSON original value even when it contains a single quote and spaces.
func TestSubscriptionBucketInfoRequestShellQuoting(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake uses a bash script")
	}
	dir := canonicalCleanupTestDir(t)
	fake := filepath.Join(dir, "ecctl")
	if err := os.WriteFile(fake, []byte(subscriptionBucketInfoQuotingFakeBin), 0o755); err != nil {
		t.Fatal(err)
	}
	bucket := "cri'odd bucket-registry"
	expected, err := json.Marshal(map[string]any{"Bucket": bucket})
	if err != nil {
		t.Fatal(err)
	}
	requestsPath := filepath.Join(dir, "requests.log")
	t.Setenv("FAKE_REQUESTS", requestsPath)
	t.Setenv("FAKE_EXPECTED_REQUEST", string(expected))
	t.Setenv("FAKE_BUCKET", bucket)
	t.Setenv("FAKE_CREATION", time.Now().UTC().Add(-2*time.Second).Format(time.RFC3339))
	cfg := execpkg.Config{Bin: fake, Region: "cn-hangzhou"}
	cl := newCleanup(map[string]execpkg.Config{"primary": cfg}, nil, true, filepath.Join(dir, "journal.json"),
		report.CleanupJournal{RunID: "run-1", ExecutionID: "execution-1", Surface: "public"}, func(string, ...any) {})
	cl.subscriptionBaseline = &report.SubscriptionBucketBaseline{Complete: true, PinnedAccountID: "1234567890123456"}
	creation, err := cl.readSubscriptionBucketCreationDate(context.Background(), cfg, bucket, time.Now().UTC().Add(-5*time.Second))
	if err != nil {
		t.Fatalf("quoted bucket readback failed: %v", err)
	}
	if creation == "" {
		t.Fatal("creation date was not pinned")
	}
	body, err := os.ReadFile(requestsPath)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimRight(string(body), "\n"), "\n")
	if len(lines) != 1 || lines[0] != string(expected) {
		t.Fatalf("GetBucketInfo request %q lost the JSON original value %q", lines, expected)
	}
}

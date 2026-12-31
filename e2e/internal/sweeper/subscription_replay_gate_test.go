package sweeper

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	execpkg "github.com/aliyun/elastic-compute-control-cli/e2e/internal/exec"
	"github.com/aliyun/elastic-compute-control-cli/e2e/internal/journalcmd"
	"github.com/aliyun/elastic-compute-control-cli/e2e/internal/journalfile"
	"github.com/aliyun/elastic-compute-control-cli/e2e/internal/report"
	"github.com/aliyun/elastic-compute-control-cli/e2e/internal/scenario"
	"github.com/aliyun/elastic-compute-control-cli/e2e/internal/vars"
)

const (
	subTestRunID     = "run-1"
	subTestExecID    = "execution-1"
	subTestAnchorID  = "cri-sub123"
	subTestRegion    = "cn-hangzhou"
	subTestCasesDir  = "../../cases"
	subTestFakeEntry = "ecctl acr instance delete %s --site cn --delete-option default-oss-bucket --timeout 30m"
)

func subTestAnchor() *report.SubscriptionBucketAnchor {
	return &report.SubscriptionBucketAnchor{
		RunID: subTestRunID, ExecutionID: subTestExecID, NodeID: "acr_instance_subscription_task",
		InstanceID: subTestAnchorID, Bucket: subTestAnchorID + "-registry", Region: subTestRegion,
	}
}

func subTestEntry(scope, teardown string) report.Resource {
	return report.Resource{Scope: scope, Teardown: teardown, RegionRole: "primary", Region: subTestRegion, ExecutionID: subTestExecID}
}

// realCaseOptionEntry renders a genuine case YAML's instance-delete teardown
// through the production CaseSlug/ResourcePrefix path, so the gate and the test
// never share hand-written scope or resource constants (design item 21).
func realCaseOptionEntry(t *testing.T, resource, target string) report.Resource {
	t.Helper()
	suites, err := scenario.LoadDir(subTestCasesDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, suite := range suites {
		if suite.Resource != resource {
			continue
		}
		for _, step := range suite.Steps {
			if step.Teardown == "" {
				continue
			}
			_, options, ok, err := journalcmd.ParseInstanceDeleteOption(step.Teardown)
			if err != nil || !ok {
				continue
			}
			hasOption := false
			for _, option := range options {
				if option == "default-oss-bucket" {
					hasOption = true
				}
			}
			if !hasOption {
				continue
			}
			rendered, err := vars.Render(step.Teardown, map[string]any{
				"instance_id":     target,
				"resource_prefix": scenario.ResourcePrefix("ecctl-e2e-" + subTestRunID),
			})
			if err != nil {
				t.Fatal(err)
			}
			return subTestEntry("ecctl-e2e-"+subTestRunID+"-"+scenario.CaseSlug(suite.Resource), rendered)
		}
	}
	t.Fatalf("no delete-option teardown found for resource %q", resource)
	return report.Resource{}
}

func subTestSiblingEntries(instance string) []report.Resource {
	prefix := scenario.ResourcePrefix("ecctl-e2e-" + subTestRunID)
	return []report.Resource{
		subTestEntry("stack", "ecctl acr namespace delete "+prefix+"-ast-ns --instance "+instance),
		subTestEntry("stack", "ecctl acr repository delete crr-sub1 --instance "+instance+" --force"),
		subTestEntry("stack", "ecctl acr rule delete crasr-sub1 --instance "+instance+" --rule-type subscription"),
	}
}

func replaySubscriptionJournal(t *testing.T, journal report.CleanupJournal, casesDir string) (*Result, string, report.CleanupJournal) {
	t.Helper()
	dir := canonicalJournalTestDir(t)
	path := filepath.Join(dir, "cleanup.json")
	logPath := filepath.Join(dir, "dispatch.log")
	fake := filepath.Join(dir, "ecctl")
	script := "#!/usr/bin/env bash\nprintf '%s\\n' \"$*\" >> \"$FAKE_LOG\"\n" +
		"if [ -n \"$FAKE_EXIT4\" ] && [[ \"$*\" == *\"$FAKE_EXIT4\"* ]]; then printf '{\"error\":{\"code\":\"ResourceNotExists\"}}\\n'; exit 4; fi\n" +
		"printf '{\"deleted\":true}\\n'\n"
	if err := os.WriteFile(fake, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FAKE_LOG", logPath)
	journal.Version = 2
	journal.JournalPath = path
	journal.RunID = subTestRunID
	journal.ExecutionID = subTestExecID
	journal.Region = subTestRegion
	journal.RegionRole = "primary"
	journal.Surface = "public"
	journal.EcctlBin = fake
	body, err := json.Marshal(journal)
	if err != nil {
		t.Fatal(err)
	}
	if err := journalfile.WriteDurable(path, body); err != nil {
		t.Fatal(err)
	}
	result, err := ReplayJournalWithOptions(context.Background(), path, ReplayOptions{
		Config: execpkg.Config{Bin: fake, Region: subTestRegion}, RunID: subTestRunID, Surface: "public", CasesDir: casesDir,
	})
	if err != nil {
		t.Fatalf("replay returned error: %v", err)
	}
	dispatched, _ := os.ReadFile(logPath)
	remaining, _, err := readReplayJournal(path)
	if err != nil {
		t.Fatal(err)
	}
	return result, string(dispatched), remaining
}

func assertNoBucketDelete(t *testing.T, dispatched string) {
	t.Helper()
	for _, line := range strings.Split(dispatched, "\n") {
		if strings.Contains(line, "DeleteObject") || strings.Contains(line, "DeleteBucket") {
			t.Fatalf("replay dispatched an OSS bucket delete: %q", line)
		}
		if strings.Contains(line, subTestAnchorID) && strings.Contains(line, "--delete-option") {
			t.Fatalf("replay dispatched a delete option against the subscription anchor: %q", line)
		}
	}
}

// subDispatched reports whether the fake exec log carries an instance delete
// for the target. The log records argv after the binary substitution and the
// runner-appended region, so it never carries the literal "ecctl" prefix.
func subDispatched(dispatched, target string) bool {
	return strings.Contains(dispatched, "acr instance delete "+target+" ")
}

// realCaseScope derives a case run_name from the real YAML through the
// production CaseSlug path, for a case whose teardown does not declare the
// default-oss-bucket option (so its scope must not legitimize an option entry).
func realCaseScope(t *testing.T, resource string) string {
	t.Helper()
	suites, err := scenario.LoadDir(subTestCasesDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, suite := range suites {
		if suite.Resource == resource {
			return "ecctl-e2e-" + subTestRunID + "-" + scenario.CaseSlug(suite.Resource)
		}
	}
	t.Fatalf("resource %q is not a registered case", resource)
	return ""
}

// TestSubscriptionReplayStrictBinding proves that an option-bearing entry is
// isolated (retained, zero dispatch) when its run/region binding is missing or
// conflicts, when its scope is a real case that does not declare the option, or
// when its instance target is not a unique canonical cri- id. Independent
// instance / artifact-build-rule cleanup compatibility is covered separately.
func TestSubscriptionReplayStrictBinding(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake uses a bash script")
	}
	for _, tc := range []struct {
		name   string
		mutate func(entry report.Resource) report.Resource
	}{
		{
			name: "region role differs from the journal",
			mutate: func(entry report.Resource) report.Resource {
				entry.RegionRole = "secondary"
				return entry
			},
		},
		{
			name: "empty region",
			mutate: func(entry report.Resource) report.Resource {
				entry.Region = ""
				return entry
			},
		},
		{
			name: "real scope that does not declare the option",
			mutate: func(entry report.Resource) report.Resource {
				entry.Scope = realCaseScope(t, "acr/namespace")
				return entry
			},
		},
		{
			name: "non-canonical target",
			mutate: func(entry report.Resource) report.Resource {
				entry.Teardown = strings.Replace(entry.Teardown, "cri-independent1", "instance-alias", 1)
				return entry
			},
		},
		{
			name: "extra positional target",
			mutate: func(entry report.Resource) report.Resource {
				entry.Teardown = strings.Replace(entry.Teardown, "cri-independent1", "cri-independent1 cri-extra", 1)
				return entry
			},
		},
		{
			name: "unknown delete-option value",
			mutate: func(entry report.Resource) report.Resource {
				entry.Teardown = strings.Replace(entry.Teardown, "default-oss-bucket", "mystery-option", 1)
				return entry
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			entry := tc.mutate(realCaseOptionEntry(t, "acr/instance", "cri-independent1"))
			journal := report.CleanupJournal{
				SubscriptionBucketAnchor: subTestAnchor(),
				Entries:                  []report.Resource{entry},
			}
			result, dispatched, remaining := replaySubscriptionJournal(t, journal, subTestCasesDir)
			if result.Errors != 1 || result.Deleted != 0 || strings.TrimSpace(dispatched) != "" {
				t.Fatalf("suspicious entry was dispatched: result=%+v dispatched=%q", result, dispatched)
			}
			if len(remaining.Entries) != 1 || remaining.Entries[0].Teardown != entry.Teardown {
				t.Fatalf("suspicious entry was not retained: %+v", remaining.Entries)
			}
			assertNoBucketDelete(t, dispatched)
		})
	}
}

func TestSubscriptionReplayRejectsAnchorTarget(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake uses a bash script")
	}
	for _, scope := range []string{"stack", "ecctl-e2e-run-1-acr-instance", "", "case"} {
		t.Run("scope="+scope, func(t *testing.T) {
			journal := report.CleanupJournal{
				SubscriptionBucketAnchor: subTestAnchor(),
				Entries:                  []report.Resource{subTestEntry(scope, "ecctl acr instance delete "+subTestAnchorID+" --site cn --delete-option default-oss-bucket --timeout 30m")},
			}
			result, dispatched, remaining := replaySubscriptionJournal(t, journal, subTestCasesDir)
			if result.Errors != 1 || result.Deleted != 0 || strings.TrimSpace(dispatched) != "" {
				t.Fatalf("result=%+v dispatched=%q", result, dispatched)
			}
			if len(remaining.Entries) != 1 {
				t.Fatalf("rejected entry was not retained: %+v", remaining.Entries)
			}
			assertNoBucketDelete(t, dispatched)
		})
	}
	t.Run("sibling-derived anchor", func(t *testing.T) {
		entries := append(subTestSiblingEntries(subTestAnchorID),
			subTestEntry("stack", "ecctl acr instance delete "+subTestAnchorID+" --site cn --delete-option default-oss-bucket --timeout 30m"))
		result, dispatched, _ := replaySubscriptionJournal(t, report.CleanupJournal{Entries: entries}, subTestCasesDir)
		// Three siblings dispatch; the anchor-target option entry is rejected.
		if result.Errors != 1 || result.Deleted != 3 {
			t.Fatalf("result=%+v dispatched=%q", result, dispatched)
		}
		assertNoBucketDelete(t, dispatched)
	})
}

func TestSubscriptionReplayMixedJournal(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake uses a bash script")
	}
	independent := realCaseOptionEntry(t, "acr/instance", "cri-independent1")
	journal := report.CleanupJournal{
		SubscriptionBucketAnchor: subTestAnchor(),
		Entries: []report.Resource{
			subTestEntry("stack", "ecctl acr instance delete "+subTestAnchorID+" --site cn --timeout 30m"),
			subTestEntry("stack", "ecctl acr instance delete "+subTestAnchorID+" --site cn --delete-option default-oss-bucket --timeout 30m"),
			independent,
		},
	}
	result, dispatched, remaining := replaySubscriptionJournal(t, journal, subTestCasesDir)
	if result.Errors != 1 || result.Deleted != 2 {
		t.Fatalf("result=%+v dispatched=%q", result, dispatched)
	}
	if !strings.Contains(dispatched, "acr instance delete "+subTestAnchorID+" --site cn --timeout 30m") {
		t.Fatalf("stripped subscription entry did not dispatch: %q", dispatched)
	}
	if !subDispatched(dispatched, "cri-independent1") {
		t.Fatalf("independent case entry did not dispatch: %q", dispatched)
	}
	if len(remaining.Entries) != 1 || !strings.Contains(remaining.Entries[0].Teardown, "--delete-option") {
		t.Fatalf("rejected legacy entry was not retained: %+v", remaining.Entries)
	}
	assertNoBucketDelete(t, dispatched)
}

func TestSubscriptionReplayUnknownAttribution(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake uses a bash script")
	}
	optionCmd := "ecctl acr instance delete cri-other9 --site cn --delete-option default-oss-bucket --timeout 30m"
	for _, tc := range []struct {
		name    string
		journal report.CleanupJournal
	}{
		{
			name: "empty scope",
			journal: report.CleanupJournal{SubscriptionBucketAnchor: subTestAnchor(),
				Entries: []report.Resource{subTestEntry("", optionCmd)}},
		},
		{
			name: "case fallback scope",
			journal: report.CleanupJournal{SubscriptionBucketAnchor: subTestAnchor(),
				Entries: []report.Resource{subTestEntry("case", optionCmd)}},
		},
		{
			name: "forged repository label",
			journal: report.CleanupJournal{SubscriptionBucketAnchor: subTestAnchor(),
				Entries: []report.Resource{subTestEntry("ecctl-e2e-run-1-acr-repository-artifact-build-rule", optionCmd)}},
		},
		{
			name: "incomplete anchor",
			journal: report.CleanupJournal{
				SubscriptionBucketAnchor: &report.SubscriptionBucketAnchor{RunID: subTestRunID, ExecutionID: subTestExecID, NodeID: "acr_instance_subscription_task", Bucket: subTestAnchorID + "-registry"},
				Entries:                  []report.Resource{realCaseOptionEntry(t, "acr/instance", "cri-independent1")},
			},
		},
		{
			name: "conflicting siblings",
			journal: report.CleanupJournal{Entries: append(subTestSiblingEntries(subTestAnchorID),
				subTestEntry("stack", "ecctl acr namespace delete "+scenario.ResourcePrefix("ecctl-e2e-"+subTestRunID)+"-ast-ns --instance cri-conflict9"),
				realCaseOptionEntry(t, "acr/instance", "cri-independent1"))},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, dispatched, _ := replaySubscriptionJournal(t, tc.journal, subTestCasesDir)
			if result.Errors == 0 {
				t.Fatalf("suspicious entry was not isolated: result=%+v dispatched=%q", result, dispatched)
			}
			if strings.Contains(dispatched, "--delete-option") {
				t.Fatalf("a delete-option entry dispatched: %q", dispatched)
			}
			assertNoBucketDelete(t, dispatched)
		})
	}
}

func TestSubscriptionReplayStackAttribution(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake uses a bash script")
	}
	independent := realCaseOptionEntry(t, "acr/artifact-build-rule", "cri-independent2")
	journal := report.CleanupJournal{
		SubscriptionBucketAnchor: subTestAnchor(),
		StackInstanceNodes: map[string]string{
			"acr_instance_subscription_task": subTestAnchorID,
			"acr_custom_domain_instance":     "cri-cd9",
			"acr_instance_privatelink":       "cri-pls9",
			"acr_privatelink_instance":       "cri-pl4",
		},
		Entries: []report.Resource{
			subTestEntry("stack", "ecctl acr instance delete cri-cd9 --site cn --region ap-southeast-1"),
			subTestEntry("stack", "ecctl acr instance delete cri-pls9 --site cn --timeout 30m"),
			subTestEntry("stack", "ecctl acr instance delete "+subTestAnchorID+" --site cn --timeout 30m"),
			subTestEntry("stack", "ecctl acr instance delete cri-pls9 --site cn --delete-option default-oss-bucket --timeout 30m"),
			subTestEntry("stack", "ecctl acr instance delete cri-pl4 --site cn --timeout 10m"),
			subTestEntry("stack", "ecctl acr instance delete cri-pl4 --site cn --delete-option default-oss-bucket --timeout 10m"),
			independent,
		},
	}
	result, dispatched, _ := replaySubscriptionJournal(t, journal, subTestCasesDir)
	if result.Errors != 2 || result.Deleted != 5 {
		t.Fatalf("result=%+v dispatched=%q", result, dispatched)
	}
	if !subDispatched(dispatched, "cri-independent2") {
		t.Fatalf("independent entry was harmed: %q", dispatched)
	}
	assertNoBucketDelete(t, dispatched)
}

// TestSubscriptionReplayFourthStackNode proves compatibility with the canonical
// PrivateLink refund finalizer added by main 3d7b5edf (design counter-example 30,
// ninth round). The canonical --region refund entry is reconciled by the journal
// ACR gate before this gate (Errors+break, zero dispatch); a non-canonical
// option entry without --region targeting the fourth node is isolated here; and
// the existing instance / artifact-build-rule teardowns (no --region) keep their
// independent behavior because the main classifier does not match them.
func TestSubscriptionReplayFourthStackNode(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake uses a bash script")
	}
	t.Run("canonical fourth-node refund is reconciled before replay", func(t *testing.T) {
		canonical := subTestEntry("stack", "ecctl acr instance delete cri-pl4 --site cn --region cn-beijing --timeout 10m --delete-option default-oss-bucket")
		journal := report.CleanupJournal{
			SubscriptionBucketAnchor: subTestAnchor(),
			StackInstanceNodes:       map[string]string{"acr_instance_subscription_task": subTestAnchorID, "acr_privatelink_instance": "cri-pl4"},
			Entries:                  []report.Resource{canonical},
		}
		result, dispatched, remaining := replaySubscriptionJournal(t, journal, subTestCasesDir)
		if result.Errors != 1 || result.Deleted != 0 || strings.TrimSpace(dispatched) != "" {
			t.Fatalf("canonical refund was dispatched: result=%+v dispatched=%q", result, dispatched)
		}
		if len(remaining.Entries) != 1 || remaining.Entries[0].Teardown != canonical.Teardown {
			t.Fatalf("canonical refund was not retained for reconciliation: %+v", remaining.Entries)
		}
		assertNoBucketDelete(t, dispatched)
	})
	t.Run("non-canonical fourth-node option is isolated", func(t *testing.T) {
		independent := realCaseOptionEntry(t, "acr/artifact-build-rule", "cri-independent2")
		nonCanonical := subTestEntry("stack", "ecctl acr instance delete cri-pl4 --site cn --delete-option default-oss-bucket --timeout 10m")
		journal := report.CleanupJournal{
			SubscriptionBucketAnchor: subTestAnchor(),
			StackInstanceNodes:       map[string]string{"acr_instance_subscription_task": subTestAnchorID, "acr_privatelink_instance": "cri-pl4"},
			Entries:                  []report.Resource{nonCanonical, independent},
		}
		result, dispatched, remaining := replaySubscriptionJournal(t, journal, subTestCasesDir)
		if result.Errors != 1 || result.Deleted != 1 {
			t.Fatalf("result=%+v dispatched=%q", result, dispatched)
		}
		if !subDispatched(dispatched, "cri-independent2") {
			t.Fatalf("independent entry was harmed: %q", dispatched)
		}
		if len(remaining.Entries) != 1 || remaining.Entries[0].Teardown != nonCanonical.Teardown {
			t.Fatalf("non-canonical fourth-node option was not retained: %+v", remaining.Entries)
		}
		assertNoBucketDelete(t, dispatched)
	})
	t.Run("independent case teardowns without region keep original behavior", func(t *testing.T) {
		instanceEntry := realCaseOptionEntry(t, "acr/instance", "cri-independent1")
		ruleEntry := realCaseOptionEntry(t, "acr/artifact-build-rule", "cri-independent2")
		journal := report.CleanupJournal{
			SubscriptionBucketAnchor: subTestAnchor(),
			Entries:                  []report.Resource{instanceEntry, ruleEntry},
		}
		result, dispatched, _ := replaySubscriptionJournal(t, journal, subTestCasesDir)
		if result.Errors != 0 || result.Deleted != 2 {
			t.Fatalf("independent teardowns were harmed: result=%+v dispatched=%q", result, dispatched)
		}
		if !subDispatched(dispatched, "cri-independent1") || !subDispatched(dispatched, "cri-independent2") {
			t.Fatalf("independent case entries did not dispatch: %q", dispatched)
		}
	})
}

func TestSubscriptionReplayOldJournalSiblings(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake uses a bash script")
	}
	independent := realCaseOptionEntry(t, "acr/instance", "cri-independent1")
	entries := append(subTestSiblingEntries(subTestAnchorID),
		subTestEntry("stack", "ecctl acr instance delete "+subTestAnchorID+" --site cn --delete-option default-oss-bucket --timeout 30m"),
		independent)
	result, dispatched, _ := replaySubscriptionJournal(t, report.CleanupJournal{Entries: entries}, subTestCasesDir)
	if result.Errors != 1 || result.Deleted != 4 {
		t.Fatalf("result=%+v dispatched=%q", result, dispatched)
	}
	if !subDispatched(dispatched, "cri-independent1") {
		t.Fatalf("independent entry was harmed: %q", dispatched)
	}
	assertNoBucketDelete(t, dispatched)
}

func TestSubscriptionReplayForgedLabel(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake uses a bash script")
	}
	realEntry := realCaseOptionEntry(t, "acr/artifact-build-rule", "cri-independent2")
	journal := report.CleanupJournal{
		SubscriptionBucketAnchor: subTestAnchor(),
		Entries: []report.Resource{
			subTestEntry("ecctl-e2e-run-1-acr-repository-artifact-build-rule", "ecctl acr instance delete cri-other9 --site cn --delete-option default-oss-bucket --timeout 30m"),
			subTestEntry("ecctl-e2e-run-1-acr-repository-artifact-build-rule", "ecctl acr instance delete "+subTestAnchorID+" --site cn --delete-option default-oss-bucket --timeout 30m"),
			realEntry,
		},
	}
	result, dispatched, _ := replaySubscriptionJournal(t, journal, subTestCasesDir)
	if result.Errors != 2 || result.Deleted != 1 {
		t.Fatalf("result=%+v dispatched=%q", result, dispatched)
	}
	if !subDispatched(dispatched, "cri-independent2") {
		t.Fatalf("real label entry was harmed: %q", dispatched)
	}
	assertNoBucketDelete(t, dispatched)
}

func TestSubscriptionReplayRegistryFailure(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake uses a bash script")
	}
	journal := report.CleanupJournal{
		SubscriptionBucketAnchor: subTestAnchor(),
		Entries: []report.Resource{
			subTestEntry("stack", "ecctl acr instance delete "+subTestAnchorID+" --site cn --timeout 30m"),
			realCaseOptionEntry(t, "acr/instance", "cri-independent1"),
		},
	}
	result, dispatched, _ := replaySubscriptionJournal(t, journal, filepath.Join(t.TempDir(), "missing-cases"))
	if result.Errors != 1 || result.Deleted != 1 {
		t.Fatalf("result=%+v dispatched=%q", result, dispatched)
	}
	if strings.Contains(dispatched, "--delete-option") {
		t.Fatalf("delete-option entry dispatched despite registry failure: %q", dispatched)
	}
	if !strings.Contains(dispatched, "acr instance delete "+subTestAnchorID+" --site cn --timeout 30m") {
		t.Fatalf("option-less entry was harmed by registry failure: %q", dispatched)
	}
}

func TestSubscriptionReplayCompatibilityNoSubscription(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake uses a bash script")
	}
	instanceEntry := realCaseOptionEntry(t, "acr/instance", "cri-independent1")
	ruleEntry := realCaseOptionEntry(t, "acr/artifact-build-rule", "cri-independent2")
	journal := report.CleanupJournal{Entries: []report.Resource{instanceEntry, ruleEntry}}
	result, dispatched, _ := replaySubscriptionJournal(t, journal, subTestCasesDir)
	if result.Errors != 0 || result.Deleted != 2 {
		t.Fatalf("result=%+v dispatched=%q", result, dispatched)
	}
	if !subDispatched(dispatched, "cri-independent1") || !subDispatched(dispatched, "cri-independent2") {
		t.Fatalf("independent case entries did not dispatch: %q", dispatched)
	}
}

func TestSubscriptionReplayPerEntrySkip(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake uses a bash script")
	}
	suspicious := subTestEntry("case", "ecctl acr instance delete cri-other9 --site cn --delete-option default-oss-bucket --timeout 30m")
	if err := journalcmd.ValidateDelete(suspicious.Teardown); err != nil {
		t.Fatalf("suspicious entry must pass ValidateDelete so the gate is not a decode rejection: %v", err)
	}
	independent := realCaseOptionEntry(t, "acr/instance", "cri-independent1")
	journal := report.CleanupJournal{SubscriptionBucketAnchor: subTestAnchor(), Entries: []report.Resource{suspicious, independent}}
	result, dispatched, remaining := replaySubscriptionJournal(t, journal, subTestCasesDir)
	if result.Errors != 1 || result.Deleted != 1 {
		t.Fatalf("result=%+v dispatched=%q", result, dispatched)
	}
	if !subDispatched(dispatched, "cri-independent1") {
		t.Fatalf("later independent entry did not dispatch after a skip: %q", dispatched)
	}
	if len(remaining.Entries) != 1 || remaining.Entries[0].Teardown != suspicious.Teardown {
		t.Fatalf("suspicious entry was not retained: %+v", remaining.Entries)
	}
}

func TestSubscriptionReplayReleasedInstanceConverges(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake uses a bash script")
	}
	t.Setenv("FAKE_EXIT4", subTestAnchorID)
	journal := report.CleanupJournal{
		SubscriptionBucketAnchor: subTestAnchor(),
		Entries:                  []report.Resource{subTestEntry("stack", "ecctl acr instance delete "+subTestAnchorID+" --site cn --timeout 30m")},
	}
	result, dispatched, remaining := replaySubscriptionJournal(t, journal, subTestCasesDir)
	if result.Errors != 0 || result.Deleted != 1 || len(remaining.Entries) != 0 {
		t.Fatalf("released-instance replay did not converge: result=%+v remaining=%+v", result, remaining.Entries)
	}
	assertNoBucketDelete(t, dispatched)
}

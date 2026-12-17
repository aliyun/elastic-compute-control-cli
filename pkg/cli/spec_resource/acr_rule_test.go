package spec_resource

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/aliyun/elastic-compute-control-cli/pkg/aliyun"
	"github.com/aliyun/elastic-compute-control-cli/pkg/engine"
	"github.com/aliyun/elastic-compute-control-cli/pkg/spec"
)

func acrRuleCaller(t *testing.T, fake *fakeSpecCaller) func(args ...string) (string, string, int) {
	t.Helper()
	return withCaller(func(_ string, _ string, resource spec.ResourceSpec, _ string, _ func(string) string) (engine.Caller, error) {
		if resource.Product != "acr" || resource.APIProduct != "cr" || resource.Resource != "rule" || resource.Parent != "" {
			t.Fatalf("resource = %s/%s parent=%q, want acr/rule with no parent", resource.Product, resource.Resource, resource.Parent)
		}
		return fake, nil
	})
}

func TestACRRuleHelpExposesTypeSelector(t *testing.T) {
	t.Parallel()
	stdout, stderr, code := runCLI("acr", "rule", "create", "--help")
	if code != 0 {
		t.Fatalf("rule create --help exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	for _, want := range []string{"--rule-type", "--push-type", "--trigger-name", "--scan-scope", "--chain-config", "--source-provider", "--enable-delete-tag", "--sync-scope"} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("create help missing %q:\n%s", want, stdout)
		}
	}
	stdout, stderr, code = runCLI("acr", "rule", "list", "--help")
	if code != 0 {
		t.Fatalf("rule list --help exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	for _, want := range []string{"--rule-type", "--limit", "--page", "--filter"} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("list help missing %q:\n%s", want, stdout)
		}
	}
	if strings.Contains(stdout, "--next-token") {
		t.Fatalf("rule list must not expose --next-token:\n%s", stdout)
	}
}

func TestACRRuleCreateBuildReadsBack(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-create", "BuildRuleId": "crbr-1"},
		{"RequestId": "req-list", "Code": "success", "TotalCount": "1", "BuildRules": []any{map[string]any{
			"BuildRuleId": "crbr-1", "PushType": "GIT_BRANCH", "PushName": "master", "ImageTag": "v1",
		}}},
	}}
	runCLI := acrRuleCaller(t, fake)
	stdout, stderr, code := runCLI("acr", "rule", "create",
		"--region", "cn-beijing", "--instance", "cri-1", "--repository", "crr-1",
		"--rule-type", "build", "--push-type", "GIT_BRANCH", "--push-name", "master", "--image-tag", "v1")
	if code != 0 {
		t.Fatalf("create exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 2 || fake.calls[0].operation != "CreateRepoBuildRule" || fake.calls[1].operation != "ListRepoBuildRule" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	rule, _ := decodeObject(t, stdout)["rule"].(map[string]any)
	if rule == nil || rule["id"] != "crbr-1" || rule["push_type"] != "GIT_BRANCH" {
		t.Fatalf("rule output = %#v; stdout=%s", rule, stdout)
	}
	if rt, _ := decodeObject(t, stdout)["rule_type"].(string); rt != "build" {
		t.Fatalf("rule_type discriminator missing: stdout=%s", stdout)
	}
}

func TestACRRuleCreateTriggerAllWithoutTag(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-create", "TriggerId": "crw-1"},
		{"RequestId": "req-list", "Code": "success", "Triggers": []any{map[string]any{
			"TriggerId": "crw-1", "TriggerName": "t1", "TriggerUrl": "https://example.com/hook", "TriggerType": "ALL",
		}}},
	}}
	runCLI := acrRuleCaller(t, fake)
	stdout, stderr, code := runCLI("acr", "rule", "create",
		"--region", "cn-beijing", "--instance", "cri-1", "--repository", "crr-1",
		"--rule-type", "trigger", "--trigger-name", "t1", "--trigger-url", "https://example.com/hook", "--trigger-type", "ALL")
	if code != 0 {
		t.Fatalf("create exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if _, sent := fake.calls[0].request["TriggerTag"]; sent {
		t.Fatalf("ALL create must not require TriggerTag: %#v", fake.calls[0].request)
	}
	rule, _ := decodeObject(t, stdout)["rule"].(map[string]any)
	if rule == nil || rule["id"] != "crw-1" || rule["trigger_type"] != "ALL" {
		t.Fatalf("rule output = %#v; stdout=%s", rule, stdout)
	}
}

func TestACRRuleCreateBuildRequiresPushFields(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{}
	runCLI := acrRuleCaller(t, fake)
	_, stderr, code := runCLI("acr", "rule", "create",
		"--region", "cn-beijing", "--instance", "cri-1", "--repository", "crr-1",
		"--rule-type", "build", "--push-type", "GIT_BRANCH")
	if code != 1 {
		t.Fatalf("missing push fields exit %d stderr=%s", code, stderr)
	}
	if len(fake.calls) != 0 {
		t.Fatalf("no API call expected before validation: %#v", fake.calls)
	}
}

func TestACRRuleCreateScanReadsBack(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-create", "ScanRuleId": "crscnr-1"},
		{"RequestId": "req-get", "Code": "success", "ScanRule": map[string]any{
			"ScanRuleId": "crscnr-1", "RuleName": "s1", "ScanScope": "INSTANCE", "TriggerType": "MANUAL",
		}},
	}}
	runCLI := acrRuleCaller(t, fake)
	stdout, stderr, code := runCLI("acr", "rule", "create",
		"--region", "cn-beijing", "--instance", "cri-1", "--rule-type", "scan",
		"--rule-name", "s1", "--scan-scope", "INSTANCE", "--trigger-type", "MANUAL", "--repo-tag-filter-pattern", ".*")
	if code != 0 {
		t.Fatalf("create exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 2 || fake.calls[0].operation != "CreateScanRule" || fake.calls[1].operation != "GetScanRule" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	if _, sent := fake.calls[0].request["RuleType"]; sent {
		t.Fatalf("RuleType carrier must be stripped before send: %#v", fake.calls[0].request)
	}
	rule, _ := decodeObject(t, stdout)["rule"].(map[string]any)
	if rule == nil || rule["id"] != "crscnr-1" {
		t.Fatalf("rule output = %#v; stdout=%s", rule, stdout)
	}
}

func TestACRRuleGetBuildCrossPage(t *testing.T) {
	t.Parallel()
	fullPage := make([]any, 0, 100)
	for index := 0; index < 100; index++ {
		fullPage = append(fullPage, map[string]any{"BuildRuleId": fmt.Sprintf("crbr-filler-%d", index)})
	}
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-1", "Code": "success", "BuildRules": fullPage, "TotalCount": "101"},
		{"RequestId": "req-2", "Code": "success", "BuildRules": []any{map[string]any{"BuildRuleId": "crbr-target", "PushType": "GIT_TAG"}}, "TotalCount": "101"},
	}}
	runCLI := acrRuleCaller(t, fake)
	stdout, stderr, code := runCLI("acr", "rule", "get", "crbr-target",
		"--region", "cn-beijing", "--instance", "cri-1", "--repository", "crr-1", "--rule-type", "build")
	if code != 0 {
		t.Fatalf("get exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 2 || fake.calls[1].request["PageNo"] != 2 {
		t.Fatalf("calls = %#v", fake.calls)
	}
	rule, _ := decodeObject(t, stdout)["rule"].(map[string]any)
	if rule == nil || rule["id"] != "crbr-target" {
		t.Fatalf("rule output = %#v; stdout=%s", rule, stdout)
	}
}

func TestACRRuleGetNotFound(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-list", "Code": "success", "BuildRules": []any{}, "TotalCount": "0"},
	}}
	runCLI := acrRuleCaller(t, fake)
	stdout, stderr, code := runCLI("acr", "rule", "get", "crbr-missing",
		"--region", "cn-beijing", "--instance", "cri-1", "--repository", "crr-1", "--rule-type", "build")
	if code != 4 {
		t.Fatalf("get absent exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if errorCode(t, stdout) != "NotFound" {
		t.Fatalf("error code = %s; stdout=%s", errorCode(t, stdout), stdout)
	}
}

func TestACRRuleListBuildPagination(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-list", "Code": "success", "TotalCount": "1", "BuildRules": []any{map[string]any{"BuildRuleId": "crbr-1", "PushType": "GIT_BRANCH"}}},
	}}
	runCLI := acrRuleCaller(t, fake)
	stdout, stderr, code := runCLI("acr", "rule", "list",
		"--region", "cn-beijing", "--instance", "cri-1", "--repository", "crr-1", "--rule-type", "build", "--limit", "30", "--page", "1")
	if code != 0 {
		t.Fatalf("list exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if fake.calls[0].operation != "ListRepoBuildRule" || fake.calls[0].request["PageSize"] != 30 || fake.calls[0].request["PageNo"] != 1 {
		t.Fatalf("call = %#v", fake.calls[0])
	}
	out := decodeObject(t, stdout)
	if total, ok := out["total"].(float64); !ok || total != 1 {
		t.Fatalf("total = %#v; stdout=%s", out["total"], stdout)
	}
	if _, ok := out["pagination"].(map[string]any); !ok {
		t.Fatalf("paginated list must expose pagination: stdout=%s", stdout)
	}
}

func TestACRRuleListTriggerNoTotalOrPagination(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-list", "Code": "success", "Triggers": []any{map[string]any{"TriggerId": "crw-1", "TriggerType": "ALL"}}},
	}}
	runCLI := acrRuleCaller(t, fake)
	stdout, stderr, code := runCLI("acr", "rule", "list",
		"--region", "cn-beijing", "--instance", "cri-1", "--repository", "crr-1", "--rule-type", "trigger")
	if code != 0 {
		t.Fatalf("list exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if _, paged := fake.calls[0].request["PageNo"]; paged {
		t.Fatalf("trigger list must not paginate: %#v", fake.calls[0].request)
	}
	out := decodeObject(t, stdout)
	if _, hasTotal := out["total"]; hasTotal {
		t.Fatalf("trigger list must not fabricate total: %#v", out)
	}
	if _, hasPagination := out["pagination"]; hasPagination {
		t.Fatalf("trigger list must omit pagination: %#v", out)
	}
}

func TestACRRuleUpdateTriggerRequiresNameURLType(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{}
	runCLI := acrRuleCaller(t, fake)
	_, stderr, code := runCLI("acr", "rule", "update", "crw-1",
		"--region", "cn-beijing", "--instance", "cri-1", "--repository", "crr-1",
		"--rule-type", "trigger", "--trigger-name", "t2")
	if code != 1 {
		t.Fatalf("update trigger without url/type exit %d stderr=%s", code, stderr)
	}
	if len(fake.calls) != 0 {
		t.Fatalf("no API call expected: %#v", fake.calls)
	}
}

func TestACRRuleUpdateSyncUnsupported(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{}
	runCLI := acrRuleCaller(t, fake)
	stdout, stderr, code := runCLI("acr", "rule", "update", "crsr-1",
		"--region", "cn-beijing", "--instance", "cri-1", "--rule-type", "sync", "--tag-filter", ".*")
	if code != 1 {
		t.Fatalf("sync update exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 0 {
		t.Fatalf("sync update must not call cloud: %#v", fake.calls)
	}
	if errorCode(t, stdout) != "SyncRuleUpdateUnsupported" {
		t.Fatalf("error code = %s; stdout=%s", errorCode(t, stdout), stdout)
	}
}

type acrRuleInputValidatingCaller struct {
	*fakeSpecCaller
}

func (c acrRuleInputValidatingCaller) ValidateOperation(ctx context.Context, resource, action string, input map[string]any) error {
	validator := &aliyun.OpenAPICaller{Product: "cr", Resource: "rule"}
	return validator.ValidateOperation(ctx, resource, action, input)
}

func TestACRRuleCreateScanRejectsDryRun(t *testing.T) {
	t.Parallel()
	for _, dryRunFlag := range []string{"--dry-run", "--dry-run=false"} {
		t.Run(dryRunFlag, func(t *testing.T) {
			fake := &fakeSpecCaller{}
			runCLI := withCaller(func(_ string, _ string, _ spec.ResourceSpec, _ string, _ func(string) string) (engine.Caller, error) {
				return acrRuleInputValidatingCaller{fakeSpecCaller: fake}, nil
			})
			stdout, stderr, code := runCLI("acr", "rule", "create",
				"--region", "cn-beijing", "--instance", "cri-1", "--rule-type", "scan",
				"--rule-name", "s1", "--scan-scope", "INSTANCE", "--trigger-type", "MANUAL", "--repo-tag-filter-pattern", ".*", dryRunFlag)
			if code != 1 {
				t.Fatalf("scan create %s exit %d stderr=%s stdout=%s", dryRunFlag, code, stderr, stdout)
			}
			if len(fake.calls) != 0 {
				t.Fatalf("scan create %s must not call cloud: %#v", dryRunFlag, fake.calls)
			}
			if errorCode(t, stdout) != "RuleTypeFieldMismatch" {
				t.Fatalf("error code = %s; stdout=%s", errorCode(t, stdout), stdout)
			}
		})
	}
}

func TestACRRuleUpdateScanRejectsDryRun(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{}
	runCLI := withCaller(func(_ string, _ string, _ spec.ResourceSpec, _ string, _ func(string) string) (engine.Caller, error) {
		return acrRuleInputValidatingCaller{fakeSpecCaller: fake}, nil
	})
	stdout, stderr, code := runCLI("acr", "rule", "update", "crscnr-1",
		"--region", "cn-beijing", "--instance", "cri-1", "--rule-type", "scan",
		"--rule-name", "s1", "--scan-scope", "INSTANCE", "--trigger-type", "MANUAL", "--repo-tag-filter-pattern", ".*", "--dry-run")
	if code != 1 {
		t.Fatalf("scan update --dry-run exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 0 {
		t.Fatalf("scan update --dry-run must not call cloud: %#v", fake.calls)
	}
	if errorCode(t, stdout) != "RuleTypeFieldMismatch" {
		t.Fatalf("error code = %s; stdout=%s", errorCode(t, stdout), stdout)
	}
}

func TestACRRuleDeleteRoutesByTypeAndWait(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		ruleType, id, api string
	}{
		{"build", "crbr-1", "DeleteRepoBuildRule"},
		{"trigger", "crw-1", "DeleteRepoTrigger"},
		{"scan", "crscnr-1", "DeleteScanRule"},
		{"sync", "crsr-1", "DeleteRepoSyncRule"},
	} {
		t.Run(tc.ruleType, func(t *testing.T) {
			fake := &fakeSpecCaller{responses: []map[string]any{
				{"RequestId": "req-delete"},
				{"RequestId": "req-absent", "Code": "success", "BuildRules": []any{}, "Triggers": []any{}, "ScanRules": []any{}, "SyncRules": []any{}, "TotalCount": "0"},
			}}
			runCLI := acrRuleCaller(t, fake)
			args := []string{"acr", "rule", "delete", tc.id,
				"--region", "cn-beijing", "--instance", "cri-1", "--rule-type", tc.ruleType, "--no-wait"}
			if tc.ruleType == "build" || tc.ruleType == "trigger" {
				args = append(args, "--repository", "crr-1")
			}
			stdout, stderr, code := runCLI(args...)
			if code != 0 {
				t.Fatalf("delete exit %d stderr=%s stdout=%s", code, stderr, stdout)
			}
			if fake.calls[0].operation != tc.api {
				t.Fatalf("delete call = %#v, want %s", fake.calls[0], tc.api)
			}
			if deleted, _ := decodeObject(t, stdout)["deleted"].(bool); !deleted {
				t.Fatalf("deleted flag missing: stdout=%s", stdout)
			}
		})
	}
}

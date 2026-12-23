package spec_resource

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/aliyun/elastic-compute-control-cli/pkg/aliyun"
	"github.com/aliyun/elastic-compute-control-cli/pkg/engine"
	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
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
func storageDomainRoutingGetResponse(routes ...map[string]any) map[string]any {
	items := make([]any, 0, len(routes))
	for _, route := range routes {
		items = append(items, route)
	}
	return map[string]any{
		"RequestId": "req-get", "Code": "success", "RuleId": "crsdr-1",
		"CreateTime": 1700000000000, "ModifyTime": 1700000000001, "Routes": items,
	}
}

func TestACRRuleCreateStorageDomainRoutingReadsBack(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-create", "RuleId": "crsdr-1"},
		storageDomainRoutingGetResponse(map[string]any{
			"EndpointType": "Internet", "InstanceDomain": "acr.example.com", "StorageDomain": "https://oss.example.com",
		}),
	}}
	runCLI := acrRuleCaller(t, fake)
	stdout, stderr, code := runCLI("acr", "rule", "create",
		"--region", "cn-beijing", "--instance", "cri-1", "--rule-type", "storage-domain-routing",
		"--route", "endpoint-type=Internet,instance-domain=acr.example.com,storage-domain=https://oss.example.com")
	if code != 0 {
		t.Fatalf("create exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 2 || fake.calls[0].operation != "CreateStorageDomainRoutingRule" || fake.calls[1].operation != "GetStorageDomainRoutingRule" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	if _, sent := fake.calls[0].request["RuleType"]; sent {
		t.Fatalf("RuleType carrier must be stripped: %#v", fake.calls[0].request)
	}
	routes, ok := fake.calls[0].request["Routes"].([]any)
	if !ok || len(routes) != 1 {
		t.Fatalf("Routes request = %#v", fake.calls[0].request["Routes"])
	}
	route, _ := routes[0].(map[string]any)
	if route["EndpointType"] != "Internet" || route["InstanceDomain"] != "acr.example.com" || route["StorageDomain"] != "https://oss.example.com" {
		t.Fatalf("route request = %#v", route)
	}
	if fake.calls[1].request["RuleId"] != "crsdr-1" {
		t.Fatalf("readback request = %#v", fake.calls[1].request)
	}
	rule, _ := decodeObject(t, stdout)["rule"].(map[string]any)
	if rule == nil || rule["id"] != "crsdr-1" || rule["instance"] != "cri-1" {
		t.Fatalf("rule output = %#v; stdout=%s", rule, stdout)
	}
	viewRoutes, _ := rule["routes"].([]any)
	if len(viewRoutes) != 1 {
		t.Fatalf("rule routes = %#v; stdout=%s", rule["routes"], stdout)
	}
	viewRoute, _ := viewRoutes[0].(map[string]any)
	if viewRoute["endpoint_type"] != "Internet" || viewRoute["storage_domain"] != "https://oss.example.com" {
		t.Fatalf("route view = %#v", viewRoute)
	}
	if rule["create_time"] != float64(1700000000000) || rule["modified_time"] != float64(1700000000001) {
		t.Fatalf("timestamps = %#v", rule)
	}
}

func TestACRRuleCreateStorageDomainRoutingJSONRoute(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-create", "RuleId": "crsdr-1"},
		storageDomainRoutingGetResponse(map[string]any{
			"EndpointType": "VPC", "InstanceDomain": "acr-vpc.example.com", "StorageDomain": "https://oss-vpc.example.com",
		}),
	}}
	runCLI := acrRuleCaller(t, fake)
	_, stderr, code := runCLI("acr", "rule", "create",
		"--region", "cn-beijing", "--instance", "cri-1", "--rule-type", "storage-domain-routing",
		"--route", `{"endpoint-type":"VPC","instance-domain":"acr-vpc.example.com","storage-domain":"https://oss-vpc.example.com"}`)
	if code != 0 {
		t.Fatalf("create exit %d stderr=%s", code, stderr)
	}
	routes, _ := fake.calls[0].request["Routes"].([]any)
	route, _ := routes[0].(map[string]any)
	if route["EndpointType"] != "VPC" {
		t.Fatalf("route request = %#v", route)
	}
}

func TestACRRuleCreateStorageDomainRoutingPureInputErrors(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		args  []string
		check string
	}{
		{"no route", nil, "MissingParameter"},
		{"duplicate key", []string{
			"--route", "endpoint-type=Internet,instance-domain=acr.example.com,storage-domain=https://oss-a.example.com",
			"--route", "endpoint-type=Internet,instance-domain=acr.example.com,storage-domain=https://oss-b.example.com",
		}, "StorageDomainRouteKeyDuplicate"},
		{"missing field", []string{"--route", "endpoint-type=Internet,instance-domain=acr.example.com"}, "MissingParameter"},
		{"bad enum", []string{"--route", "endpoint-type=Classic,instance-domain=acr.example.com,storage-domain=https://oss.example.com"}, "InvalidParameter"},
		{"foreign field", []string{"--route", "endpoint-type=Internet,instance-domain=acr.example.com,storage-domain=https://oss.example.com", "--sync-scope", "REPO"}, "RuleTypeFieldMismatch"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fake := &fakeSpecCaller{}
			runCLI := withCaller(func(_ string, _ string, _ spec.ResourceSpec, _ string, _ func(string) string) (engine.Caller, error) {
				return acrRuleInputValidatingCaller{fakeSpecCaller: fake}, nil
			})
			args := append([]string{"acr", "rule", "create", "--region", "cn-beijing", "--instance", "cri-1", "--rule-type", "storage-domain-routing"}, tc.args...)
			stdout, stderr, code := runCLI(args...)
			if code != 1 {
				t.Fatalf("create error exit %d stderr=%s stdout=%s", code, stderr, stdout)
			}
			if len(fake.calls) != 0 {
				t.Fatalf("pure input rejection must not call the cloud: %#v", fake.calls)
			}
			if errorCode(t, stdout) != tc.check {
				t.Fatalf("error code = %s, want %s; stdout=%s", errorCode(t, stdout), tc.check, stdout)
			}
			if _, reported := decodeObject(t, stdout)["actions"]; reported {
				t.Fatalf("pure input rejection must not report cloud actions: %s", stdout)
			}
		})
	}
}

func TestACRRuleGetStorageDomainRoutingWithAndWithoutID(t *testing.T) {
	t.Parallel()
	t.Run("explicit id", func(t *testing.T) {
		fake := &fakeSpecCaller{responses: []map[string]any{
			storageDomainRoutingGetResponse(map[string]any{"EndpointType": "Internet", "InstanceDomain": "acr.example.com", "StorageDomain": "https://oss.example.com"}),
		}}
		runCLI := acrRuleCaller(t, fake)
		stdout, stderr, code := runCLI("acr", "rule", "get", "crsdr-1", "--region", "cn-beijing", "--instance", "cri-1", "--rule-type", "storage-domain-routing")
		if code != 0 {
			t.Fatalf("get exit %d stderr=%s stdout=%s", code, stderr, stdout)
		}
		if len(fake.calls) != 1 || fake.calls[0].operation != "GetStorageDomainRoutingRule" || fake.calls[0].request["RuleId"] != "crsdr-1" {
			t.Fatalf("calls = %#v", fake.calls)
		}
		rule, _ := decodeObject(t, stdout)["rule"].(map[string]any)
		if rule == nil || rule["id"] != "crsdr-1" || rule["instance"] != "cri-1" {
			t.Fatalf("rule output = %#v; stdout=%s", rule, stdout)
		}
	})
	t.Run("omitted id reads instance level", func(t *testing.T) {
		fake := &fakeSpecCaller{responses: []map[string]any{
			storageDomainRoutingGetResponse(map[string]any{"EndpointType": "Internet", "InstanceDomain": "acr.example.com", "StorageDomain": "https://oss.example.com"}),
		}}
		runCLI := acrRuleCaller(t, fake)
		stdout, stderr, code := runCLI("acr", "rule", "get", "--region", "cn-beijing", "--instance", "cri-1", "--rule-type", "storage-domain-routing")
		if code != 0 {
			t.Fatalf("get exit %d stderr=%s stdout=%s", code, stderr, stdout)
		}
		if len(fake.calls) != 1 || fake.calls[0].operation != "GetStorageDomainRoutingRule" {
			t.Fatalf("calls = %#v", fake.calls)
		}
		if _, sent := fake.calls[0].request["RuleId"]; sent {
			t.Fatalf("omitted id must not send RuleId: %#v", fake.calls[0].request)
		}
		rule, _ := decodeObject(t, stdout)["rule"].(map[string]any)
		if rule == nil || rule["id"] != "crsdr-1" {
			t.Fatalf("rule output = %#v; stdout=%s", rule, stdout)
		}
	})
	t.Run("other types still require id", func(t *testing.T) {
		fake := &fakeSpecCaller{}
		runCLI := acrRuleCaller(t, fake)
		stdout, stderr, code := runCLI("acr", "rule", "get", "--region", "cn-beijing", "--instance", "cri-1", "--rule-type", "scan")
		if code != 1 {
			t.Fatalf("get without id exit %d stderr=%s stdout=%s", code, stderr, stdout)
		}
		if len(fake.calls) != 0 {
			t.Fatalf("missing id must not call the cloud: %#v", fake.calls)
		}
		if errorCode(t, stdout) != "MissingParameter" {
			t.Fatalf("error code = %s; stdout=%s", errorCode(t, stdout), stdout)
		}
	})
	t.Run("absent rule is not found", func(t *testing.T) {
		fake := &fakeSpecCaller{errors: []error{ecerrors.NotFound("NotFound", "rule not found")}}
		runCLI := acrRuleCaller(t, fake)
		stdout, stderr, code := runCLI("acr", "rule", "get", "crsdr-missing", "--region", "cn-beijing", "--instance", "cri-1", "--rule-type", "storage-domain-routing")
		if code != 4 {
			t.Fatalf("get absent exit %d stderr=%s stdout=%s", code, stderr, stdout)
		}
		if errorCode(t, stdout) != "NotFound" {
			t.Fatalf("error code = %s; stdout=%s", errorCode(t, stdout), stdout)
		}
	})
	t.Run("omitted id empty RuleId still shows routes", func(t *testing.T) {
		response := storageDomainRoutingGetResponse(map[string]any{"EndpointType": "Internet", "InstanceDomain": "acr.example.com", "StorageDomain": "https://oss.example.com"})
		response["RuleId"] = ""
		fake := &fakeSpecCaller{responses: []map[string]any{response}}
		runCLI := acrRuleCaller(t, fake)
		stdout, stderr, code := runCLI("acr", "rule", "get", "--region", "cn-beijing", "--instance", "cri-1", "--rule-type", "storage-domain-routing")
		if code != 0 {
			t.Fatalf("get exit %d stderr=%s stdout=%s", code, stderr, stdout)
		}
		if _, sent := fake.calls[0].request["RuleId"]; sent {
			t.Fatalf("omitted id must not send RuleId: %#v", fake.calls[0].request)
		}
		rule, _ := decodeObject(t, stdout)["rule"].(map[string]any)
		if rule == nil {
			t.Fatalf("rule output missing: stdout=%s", stdout)
		}
		if _, fabricated := rule["id"]; fabricated {
			t.Fatalf("empty RuleId must not fabricate an id: %#v; stdout=%s", rule, stdout)
		}
		viewRoutes, _ := rule["routes"].([]any)
		if len(viewRoutes) != 1 {
			t.Fatalf("routes must still be shown: %#v; stdout=%s", rule["routes"], stdout)
		}
		if rule["instance"] != "cri-1" {
			t.Fatalf("instance view = %#v; stdout=%s", rule, stdout)
		}
	})
	t.Run("omitted id missing RuleId still shows routes", func(t *testing.T) {
		response := storageDomainRoutingGetResponse(map[string]any{"EndpointType": "VPC", "InstanceDomain": "acr-vpc.example.com", "StorageDomain": "https://oss-vpc.example.com"})
		delete(response, "RuleId")
		fake := &fakeSpecCaller{responses: []map[string]any{response}}
		runCLI := acrRuleCaller(t, fake)
		stdout, stderr, code := runCLI("acr", "rule", "get", "--region", "cn-beijing", "--instance", "cri-1", "--rule-type", "storage-domain-routing")
		if code != 0 {
			t.Fatalf("get exit %d stderr=%s stdout=%s", code, stderr, stdout)
		}
		rule, _ := decodeObject(t, stdout)["rule"].(map[string]any)
		if rule == nil {
			t.Fatalf("rule output missing: stdout=%s", stdout)
		}
		if _, fabricated := rule["id"]; fabricated {
			t.Fatalf("missing RuleId must not fabricate an id: %#v; stdout=%s", rule, stdout)
		}
		if viewRoutes, _ := rule["routes"].([]any); len(viewRoutes) != 1 {
			t.Fatalf("routes must still be shown: %#v; stdout=%s", rule["routes"], stdout)
		}
	})
	t.Run("omitted id empty response is not found", func(t *testing.T) {
		fake := &fakeSpecCaller{responses: []map[string]any{
			{"RequestId": "req-get", "Code": "success", "Routes": []any{}},
		}}
		runCLI := acrRuleCaller(t, fake)
		stdout, stderr, code := runCLI("acr", "rule", "get", "--region", "cn-beijing", "--instance", "cri-1", "--rule-type", "storage-domain-routing")
		if code != 4 {
			t.Fatalf("get empty response exit %d stderr=%s stdout=%s", code, stderr, stdout)
		}
		if errorCode(t, stdout) != "NotFound" {
			t.Fatalf("error code = %s; stdout=%s", errorCode(t, stdout), stdout)
		}
	})
	t.Run("explicit id empty RuleId is not found", func(t *testing.T) {
		response := storageDomainRoutingGetResponse(map[string]any{"EndpointType": "Internet", "InstanceDomain": "acr.example.com", "StorageDomain": "https://oss.example.com"})
		response["RuleId"] = ""
		fake := &fakeSpecCaller{responses: []map[string]any{response}}
		runCLI := acrRuleCaller(t, fake)
		stdout, stderr, code := runCLI("acr", "rule", "get", "crsdr-1", "--region", "cn-beijing", "--instance", "cri-1", "--rule-type", "storage-domain-routing")
		if code != 4 {
			t.Fatalf("by-id get with empty RuleId exit %d stderr=%s stdout=%s", code, stderr, stdout)
		}
		if errorCode(t, stdout) != "NotFound" {
			t.Fatalf("error code = %s; stdout=%s", errorCode(t, stdout), stdout)
		}
	})
	t.Run("business failure passes through", func(t *testing.T) {
		fake := &fakeSpecCaller{errors: []error{ecerrors.Service("InternalError", "internal error", false)}}
		runCLI := acrRuleCaller(t, fake)
		stdout, stderr, code := runCLI("acr", "rule", "get", "--region", "cn-beijing", "--instance", "cri-1", "--rule-type", "storage-domain-routing")
		if code != 2 {
			t.Fatalf("business failure exit %d stderr=%s stdout=%s", code, stderr, stdout)
		}
		if errorCode(t, stdout) != "InternalError" {
			t.Fatalf("error code = %s; stdout=%s", errorCode(t, stdout), stdout)
		}
	})
}

func TestACRRuleUpdateStorageDomainRoutingReadModifyWrite(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		storageDomainRoutingGetResponse(
			map[string]any{"EndpointType": "Internet", "InstanceDomain": "acr.example.com", "StorageDomain": "https://oss.example.com"},
			map[string]any{"EndpointType": "VPC", "InstanceDomain": "acr-old-vpc.example.com", "StorageDomain": "https://oss-old.example.com"},
		),
		{"RequestId": "req-update"},
		storageDomainRoutingGetResponse(
			map[string]any{"EndpointType": "Internet", "InstanceDomain": "acr.example.com", "StorageDomain": "https://oss.example.com"},
			map[string]any{"EndpointType": "VPC", "InstanceDomain": "acr-vpc.example.com", "StorageDomain": "https://oss-vpc.example.com"},
		),
	}}
	runCLI := acrRuleCaller(t, fake)
	stdout, stderr, code := runCLI("acr", "rule", "update", "crsdr-1",
		"--region", "cn-beijing", "--instance", "cri-1", "--rule-type", "storage-domain-routing",
		"--route", "+endpoint-type=VPC,instance-domain=acr-vpc.example.com,storage-domain=https://oss-vpc.example.com",
		"--route", "-endpoint-type=VPC,instance-domain=acr-old-vpc.example.com")
	if code != 0 {
		t.Fatalf("update exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 3 || fake.calls[0].operation != "GetStorageDomainRoutingRule" || fake.calls[1].operation != "UpdateStorageDomainRoutingRule" || fake.calls[2].operation != "GetStorageDomainRoutingRule" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	update := fake.calls[1].request
	if update["RuleId"] != "crsdr-1" {
		t.Fatalf("update request = %#v", update)
	}
	for _, carrier := range []string{"RuleType", "RouteChanges"} {
		if _, sent := update[carrier]; sent {
			t.Fatalf("%s carrier must be stripped: %#v", carrier, update)
		}
	}
	routes, _ := update["Routes"].([]any)
	if len(routes) != 2 {
		t.Fatalf("merged routes = %#v", update["Routes"])
	}
	first, _ := routes[0].(map[string]any)
	second, _ := routes[1].(map[string]any)
	if first["InstanceDomain"] != "acr.example.com" || second["InstanceDomain"] != "acr-vpc.example.com" || second["StorageDomain"] != "https://oss-vpc.example.com" {
		t.Fatalf("merged routes = %#v", routes)
	}
	rule, _ := decodeObject(t, stdout)["rule"].(map[string]any)
	if rule == nil || rule["id"] != "crsdr-1" {
		t.Fatalf("rule output = %#v; stdout=%s", rule, stdout)
	}
}

func TestACRRuleUpdateStorageDomainRoutingSuccessActions(t *testing.T) {
	t.Parallel()
	t.Run("success records preflight update and readback", func(t *testing.T) {
		fake := &fakeSpecCaller{responses: []map[string]any{
			storageDomainRoutingGetResponse(map[string]any{"EndpointType": "Internet", "InstanceDomain": "acr.example.com", "StorageDomain": "https://oss.example.com"}),
			{"RequestId": "req-update"},
			storageDomainRoutingGetResponse(
				map[string]any{"EndpointType": "Internet", "InstanceDomain": "acr.example.com", "StorageDomain": "https://oss.example.com"},
				map[string]any{"EndpointType": "VPC", "InstanceDomain": "acr-vpc.example.com", "StorageDomain": "https://oss-vpc.example.com"},
			),
		}}
		runCLI := acrRuleCaller(t, fake)
		stdout, stderr, code := runCLI("acr", "rule", "update", "crsdr-1",
			"--region", "cn-beijing", "--instance", "cri-1", "--rule-type", "storage-domain-routing",
			"--route", "+endpoint-type=VPC,instance-domain=acr-vpc.example.com,storage-domain=https://oss-vpc.example.com")
		if code != 0 {
			t.Fatalf("update exit %d stderr=%s stdout=%s", code, stderr, stdout)
		}
		actions, _ := decodeObject(t, stdout)["actions"].([]any)
		if len(actions) != 3 {
			t.Fatalf("actions = %#v, want preflight Get + Update + readback Get; stdout=%s", actions, stdout)
		}
		want := []struct{ name, requestID string }{
			{"GetStorageDomainRoutingRule", "req-get"},
			{"UpdateStorageDomainRoutingRule", "req-update"},
			{"GetStorageDomainRoutingRule", "req-get"},
		}
		for index, expected := range want {
			action, _ := actions[index].(map[string]any)
			if action["action_name"] != expected.name || action["request_id"] != expected.requestID {
				t.Fatalf("action %d = %#v, want %s request_id=%s; stdout=%s", index, action, expected.name, expected.requestID, stdout)
			}
		}
	})
}

func TestACRRuleUpdateStorageDomainRoutingStateDependentErrors(t *testing.T) {
	t.Parallel()
	t.Run("missing removal key reads once and never writes", func(t *testing.T) {
		fake := &fakeSpecCaller{responses: []map[string]any{
			storageDomainRoutingGetResponse(map[string]any{"EndpointType": "Internet", "InstanceDomain": "acr.example.com", "StorageDomain": "https://oss.example.com"}),
		}}
		runCLI := acrRuleCaller(t, fake)
		stdout, stderr, code := runCLI("acr", "rule", "update", "crsdr-1",
			"--region", "cn-beijing", "--instance", "cri-1", "--rule-type", "storage-domain-routing",
			"--route", "-endpoint-type=VPC,instance-domain=acr-vpc.example.com")
		if code != 1 {
			t.Fatalf("update missing key exit %d stderr=%s stdout=%s", code, stderr, stdout)
		}
		if len(fake.calls) != 1 || fake.calls[0].operation != "GetStorageDomainRoutingRule" {
			t.Fatalf("must read exactly once and never write: %#v", fake.calls)
		}
		if errorCode(t, stdout) != "StorageDomainRouteKeyMissing" {
			t.Fatalf("error code = %s; stdout=%s", errorCode(t, stdout), stdout)
		}
		assertStorageDomainRoutingPreflightOnly(t, stdout)
	})
	t.Run("absent rule reads once and never writes", func(t *testing.T) {
		fake := &fakeSpecCaller{errors: []error{ecerrors.NotFound("NotFound", "rule not found")}}
		runCLI := acrRuleCaller(t, fake)
		stdout, stderr, code := runCLI("acr", "rule", "update", "crsdr-missing",
			"--region", "cn-beijing", "--instance", "cri-1", "--rule-type", "storage-domain-routing",
			"--route", "+endpoint-type=VPC,instance-domain=acr-vpc.example.com,storage-domain=https://oss-vpc.example.com")
		if code != 4 {
			t.Fatalf("update absent rule exit %d stderr=%s stdout=%s", code, stderr, stdout)
		}
		if len(fake.calls) != 1 || fake.calls[0].operation != "GetStorageDomainRoutingRule" {
			t.Fatalf("must read exactly once and never write: %#v", fake.calls)
		}
		if errorCode(t, stdout) != "NotFound" {
			t.Fatalf("error code = %s; stdout=%s", errorCode(t, stdout), stdout)
		}
		assertStorageDomainRoutingPreflightOnly(t, stdout)
	})
}

func assertStorageDomainRoutingPreflightOnly(t *testing.T, stdout string) {
	t.Helper()
	actions, _ := decodeObject(t, stdout)["actions"].([]any)
	if len(actions) != 1 {
		t.Fatalf("actions = %#v, want exactly one preflight Get; stdout=%s", actions, stdout)
	}
	action, _ := actions[0].(map[string]any)
	if action["action_name"] != "GetStorageDomainRoutingRule" {
		t.Fatalf("action = %#v, want GetStorageDomainRoutingRule without any Update; stdout=%s", action, stdout)
	}
}

func TestACRRuleUpdateStorageDomainRoutingPureInputErrors(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		args  []string
		check string
	}{
		{"no route change", nil, "MissingParameter"},
		{"removal carries storage domain", []string{"--route", "-endpoint-type=Internet,instance-domain=acr.example.com,storage-domain=https://oss.example.com"}, "StorageDomainRouteDeleteValue"},
		{"missing sign", []string{"--route", "endpoint-type=Internet,instance-domain=acr.example.com,storage-domain=https://oss.example.com"}, "InvalidParameter"},
		{"duplicate key", []string{
			"--route", "+endpoint-type=Internet,instance-domain=acr.example.com,storage-domain=https://oss-a.example.com",
			"--route", "+endpoint-type=Internet,instance-domain=acr.example.com,storage-domain=https://oss-b.example.com",
		}, "StorageDomainRouteKeyDuplicate"},
		{"add and remove same key", []string{
			"--route", "+endpoint-type=Internet,instance-domain=acr.example.com,storage-domain=https://oss-a.example.com",
			"--route", "-endpoint-type=Internet,instance-domain=acr.example.com",
		}, "StorageDomainRouteKeyDuplicate"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fake := &fakeSpecCaller{}
			runCLI := acrRuleCaller(t, fake)
			args := append([]string{"acr", "rule", "update", "crsdr-1", "--region", "cn-beijing", "--instance", "cri-1", "--rule-type", "storage-domain-routing"}, tc.args...)
			stdout, stderr, code := runCLI(args...)
			if code != 1 {
				t.Fatalf("update error exit %d stderr=%s stdout=%s", code, stderr, stdout)
			}
			if len(fake.calls) != 0 {
				t.Fatalf("pure input rejection must not call the cloud: %#v", fake.calls)
			}
			if errorCode(t, stdout) != tc.check {
				t.Fatalf("error code = %s, want %s; stdout=%s", errorCode(t, stdout), tc.check, stdout)
			}
			if _, reported := decodeObject(t, stdout)["actions"]; reported {
				t.Fatalf("pure input rejection must not report cloud actions: %s", stdout)
			}
		})
	}
}

func TestACRRuleListStorageDomainRoutingUnsupported(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{}
	runCLI := acrRuleCaller(t, fake)
	stdout, stderr, code := runCLI("acr", "rule", "list", "--region", "cn-beijing", "--instance", "cri-1", "--rule-type", "storage-domain-routing")
	if code != 1 {
		t.Fatalf("list exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 0 {
		t.Fatalf("list rejection must not call the cloud: %#v", fake.calls)
	}
	if errorCode(t, stdout) != "StorageDomainRoutingListUnsupported" {
		t.Fatalf("error code = %s; stdout=%s", errorCode(t, stdout), stdout)
	}
	if _, reported := decodeObject(t, stdout)["actions"]; reported {
		t.Fatalf("list rejection must not report cloud actions: %s", stdout)
	}
}

func TestACRRuleDeleteStorageDomainRoutingWaitsAbsent(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{
		responses: []map[string]any{{"RequestId": "req-delete"}},
		errors:    []error{nil, ecerrors.NotFound("NotFound", "rule not found")},
	}
	runCLI := acrRuleCaller(t, fake)
	stdout, stderr, code := runCLI("acr", "rule", "delete", "crsdr-1",
		"--region", "cn-beijing", "--instance", "cri-1", "--rule-type", "storage-domain-routing")
	if code != 0 {
		t.Fatalf("delete exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 2 || fake.calls[0].operation != "DeleteStorageDomainRoutingRule" || fake.calls[1].operation != "GetStorageDomainRoutingRule" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	if fake.calls[1].request["RuleId"] != "crsdr-1" {
		t.Fatalf("waiter request = %#v", fake.calls[1].request)
	}
	if deleted, _ := decodeObject(t, stdout)["deleted"].(bool); !deleted {
		t.Fatalf("deleted flag missing: stdout=%s", stdout)
	}
}

func TestACRRuleUpdateStorageDomainRoutingIdempotentUpsert(t *testing.T) {
	t.Parallel()
	internetOld := map[string]any{"EndpointType": "Internet", "InstanceDomain": "acr.example.com", "StorageDomain": "https://oss.example.com"}
	internetNew := map[string]any{"EndpointType": "Internet", "InstanceDomain": "acr.example.com", "StorageDomain": "https://oss-new.example.com"}
	fake := &fakeSpecCaller{responses: []map[string]any{
		storageDomainRoutingGetResponse(internetOld),
		{"RequestId": "req-update-1"},
		storageDomainRoutingGetResponse(internetNew),
		storageDomainRoutingGetResponse(internetNew),
		{"RequestId": "req-update-2"},
		storageDomainRoutingGetResponse(internetNew),
	}}
	runCLI := acrRuleCaller(t, fake)
	change := "+endpoint-type=Internet,instance-domain=acr.example.com,storage-domain=https://oss-new.example.com"
	for round := 0; round < 2; round++ {
		stdout, stderr, code := runCLI("acr", "rule", "update", "crsdr-1",
			"--region", "cn-beijing", "--instance", "cri-1", "--rule-type", "storage-domain-routing",
			"--route", change)
		if code != 0 {
			t.Fatalf("round %d update exit %d stderr=%s stdout=%s", round, code, stderr, stdout)
		}
	}
	if len(fake.calls) != 6 {
		t.Fatalf("calls = %#v, want two Get/Update/Get rounds", fake.calls)
	}
	firstUpdate := fake.calls[1].request["Routes"]
	secondUpdate := fake.calls[4].request["Routes"]
	if !reflect.DeepEqual(firstUpdate, secondUpdate) {
		t.Fatalf("identical upsert must send identical routes: first=%#v second=%#v", firstUpdate, secondUpdate)
	}
	wantRoutes := []any{map[string]any{"EndpointType": "Internet", "InstanceDomain": "acr.example.com", "StorageDomain": "https://oss-new.example.com"}}
	if !reflect.DeepEqual(firstUpdate, wantRoutes) {
		t.Fatalf("merged routes = %#v, want %#v", firstUpdate, wantRoutes)
	}
}

func TestACRRuleDeleteStorageDomainRoutingNoWait(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{{"RequestId": "req-delete"}}}
	runCLI := acrRuleCaller(t, fake)
	stdout, stderr, code := runCLI("acr", "rule", "delete", "crsdr-1",
		"--region", "cn-beijing", "--instance", "cri-1", "--rule-type", "storage-domain-routing", "--no-wait")
	if code != 0 {
		t.Fatalf("delete --no-wait exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 1 || fake.calls[0].operation != "DeleteStorageDomainRoutingRule" {
		t.Fatalf("--no-wait must only call DeleteStorageDomainRoutingRule: %#v", fake.calls)
	}
	if deleted, _ := decodeObject(t, stdout)["deleted"].(bool); !deleted {
		t.Fatalf("deleted flag missing: stdout=%s", stdout)
	}
}

func TestACRRuleCreateStorageDomainRoutingFileRoute(t *testing.T) {
	t.Parallel()
	routeFile := filepath.Join(t.TempDir(), "route.json")
	if err := os.WriteFile(routeFile, []byte(`{"endpoint-type":"VPC","instance-domain":"acr-vpc.example.com","storage-domain":"https://oss-vpc.example.com"}`), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-create", "RuleId": "crsdr-1"},
		storageDomainRoutingGetResponse(map[string]any{"EndpointType": "VPC", "InstanceDomain": "acr-vpc.example.com", "StorageDomain": "https://oss-vpc.example.com"}),
	}}
	runCLI := acrRuleCaller(t, fake)
	stdout, stderr, code := runCLI("acr", "rule", "create",
		"--region", "cn-beijing", "--instance", "cri-1", "--rule-type", "storage-domain-routing",
		"--route", "@"+routeFile)
	if code != 0 {
		t.Fatalf("create @file exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	routes, _ := fake.calls[0].request["Routes"].([]any)
	if len(routes) != 1 {
		t.Fatalf("Routes request = %#v", fake.calls[0].request["Routes"])
	}
	route, _ := routes[0].(map[string]any)
	if route["EndpointType"] != "VPC" || route["InstanceDomain"] != "acr-vpc.example.com" || route["StorageDomain"] != "https://oss-vpc.example.com" {
		t.Fatalf("@file route must parse like inline JSON: %#v", route)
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

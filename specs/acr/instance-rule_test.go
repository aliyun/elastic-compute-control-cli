package acr

import (
	"context"
	"errors"
	"testing"

	"github.com/aliyun/elastic-compute-control-cli/pkg/engine"
	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/spec"
	spechooks "github.com/aliyun/elastic-compute-control-cli/specs"
)

func TestACRInstanceRuleSpecIsValid(t *testing.T) {
	if _, err := spec.LoadResourceWithParent("..", "acr", "rule", "instance"); err != nil {
		t.Fatalf("instance rule spec must be valid for catalog inclusion: %v", err)
	}
}

func acrRuleHook(t *testing.T, name string) spechooks.BeforeOperation {
	t.Helper()
	hook, ok := spechooks.BeforeOperationHook("acr", "rule", name)
	if !ok {
		t.Fatalf("%s hook is missing", name)
	}
	return hook
}

func acrRuleErrorCode(err error) string {
	var appErr *ecerrors.AppError
	if errors.As(err, &appErr) {
		return appErr.Payload().Code
	}
	return ""
}

func TestValidateACRRuleCreateForeignField(t *testing.T) {
	hook := acrRuleHook(t, "validate_rule_create")
	request := map[string]any{
		"InstanceId": "cri-1", "RuleType": "scan",
		"RuleName": "r", "ScanScope": "INSTANCE", "TriggerType": "MANUAL", "RepoTagFilterPattern": ".*",
		"Description": "foreign",
	}
	_, err := hook(context.Background(), nil, request)
	if acrRuleErrorCode(err) != "RuleTypeFieldMismatch" {
		t.Fatalf("err = %v, want RuleTypeFieldMismatch", err)
	}
}

func TestValidateACRRuleScanScope(t *testing.T) {
	hook := acrRuleHook(t, "validate_rule_create")
	base := func() map[string]any {
		return map[string]any{
			"InstanceId": "cri-1", "RuleType": "scan",
			"RuleName": "r", "TriggerType": "MANUAL", "RepoTagFilterPattern": ".*",
		}
	}
	cases := []struct {
		name    string
		mutate  func(map[string]any)
		wantErr string
	}{
		{"instance ok", func(r map[string]any) { r["ScanScope"] = "INSTANCE" }, ""},
		{"instance with namespaces", func(r map[string]any) { r["ScanScope"] = "INSTANCE"; r["Namespaces"] = []string{"ns"} }, "ScanScopeInstanceConflict"},
		{"namespace ok", func(r map[string]any) { r["ScanScope"] = "NAMESPACE"; r["Namespaces"] = []string{"ns"} }, ""},
		{"namespace missing namespaces", func(r map[string]any) { r["ScanScope"] = "NAMESPACE" }, "ScanScopeNamespaceRequired"},
		{"namespace with repo_names", func(r map[string]any) {
			r["ScanScope"] = "NAMESPACE"
			r["Namespaces"] = []string{"ns"}
			r["RepoNames"] = []string{"repo"}
		}, "ScanScopeNamespaceRequired"},
		{"repo ok", func(r map[string]any) {
			r["ScanScope"] = "REPO"
			r["Namespaces"] = []string{"ns"}
			r["RepoNames"] = []string{"repo"}
		}, ""},
		{"repo two namespaces", func(r map[string]any) {
			r["ScanScope"] = "REPO"
			r["Namespaces"] = []string{"ns1", "ns2"}
			r["RepoNames"] = []string{"repo"}
		}, "ScanScopeRepoRequired"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			request := base()
			tc.mutate(request)
			result, err := hook(context.Background(), nil, request)
			if tc.wantErr != "" {
				if acrRuleErrorCode(err) != tc.wantErr {
					t.Fatalf("err = %v, want %s", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("err = %v", err)
			}
			if _, ok := result["RuleType"]; ok {
				t.Fatalf("RuleType marker must be stripped: %#v", result)
			}
		})
	}
}

func TestValidateACRRuleChainRename(t *testing.T) {
	hook := acrRuleHook(t, "validate_rule_create")
	request := map[string]any{
		"InstanceId": "cri-1", "RuleType": "chain",
		"RuleName": "chain", "NamespaceName": "ns", "RepoName": "repo",
	}
	result, err := hook(context.Background(), nil, request)
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if result["Name"] != "chain" || result["RepoNamespaceName"] != "ns" || result["RepoName"] != "repo" {
		t.Fatalf("result = %#v", result)
	}
	if _, ok := result["RuleName"]; ok {
		t.Fatalf("RuleName must be renamed to Name: %#v", result)
	}
	if _, ok := result["NamespaceName"]; ok {
		t.Fatalf("NamespaceName must be renamed to RepoNamespaceName: %#v", result)
	}
}

func TestValidateACRRuleSubscription(t *testing.T) {
	hook := acrRuleHook(t, "validate_rule_create")
	base := func() map[string]any {
		return map[string]any{
			"InstanceId": "cri-1", "RuleType": "subscription",
			"SourceProvider": "DOCKER_HUB", "SourceRepoName": "library/nginx",
			"NamespaceName": "ns", "RepoName": "repo", "Platform": []string{"linux/amd64"},
		}
	}
	cases := []struct {
		name    string
		mutate  func(map[string]any)
		wantErr string
	}{
		{"tag_list ok", func(r map[string]any) { r["TagList"] = []string{"latest"} }, ""},
		{"tag_regexp+count ok", func(r map[string]any) { r["TagRegexp"] = ".*"; r["TagCount"] = 1 }, ""},
		{"no match mode", func(r map[string]any) {}, "SubscriptionTagMatchRequired"},
		{"tag_list+regexp", func(r map[string]any) { r["TagList"] = []string{"latest"}; r["TagRegexp"] = ".*" }, "SubscriptionTagMatchConflict"},
		{"tag_list too many", func(r map[string]any) {
			r["TagList"] = []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11"}
		}, "SubscriptionTagListTooMany"},
		{"gcr missing source_namespace", func(r map[string]any) { r["SourceProvider"] = "GCR"; r["TagRegexp"] = ".*"; r["TagCount"] = 1 }, "SubscriptionSourceNamespaceRequired"},
		{"gcr with source_namespace", func(r map[string]any) {
			r["SourceProvider"] = "GCR"
			r["SourceNamespaceName"] = "ns"
			r["TagRegexp"] = ".*"
			r["TagCount"] = 1
		}, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			request := base()
			tc.mutate(request)
			_, err := hook(context.Background(), nil, request)
			if acrRuleErrorCode(err) != tc.wantErr {
				t.Fatalf("err = %v, want %q", err, tc.wantErr)
			}
		})
	}
}

func TestValidateACRRuleLifecycle(t *testing.T) {
	hook := acrRuleHook(t, "validate_rule_create")
	base := func() map[string]any {
		return map[string]any{"InstanceId": "cri-1", "RuleType": "lifecycle", "RetentionTagCount": 5}
	}
	cases := []struct {
		name    string
		mutate  func(map[string]any)
		wantErr string
	}{
		{"ok", func(r map[string]any) {}, ""},
		{"both delete flags", func(r map[string]any) { r["EnableDeleteTag"] = true; r["EnableDeleteUntaggedManifest"] = true }, "LifecycleDeleteConflict"},
		{"auto without schedule", func(r map[string]any) { r["Auto"] = true }, "LifecycleScheduleRequired"},
		{"auto with schedule", func(r map[string]any) { r["Auto"] = true; r["ScheduleTime"] = "WEEK" }, ""},
		{"repo scope missing repo", func(r map[string]any) { r["Scope"] = "REPO"; r["NamespaceName"] = "ns" }, "LifecycleScopeRepoRequired"},
		{"instance scope with namespace", func(r map[string]any) { r["Scope"] = "INSTANCE"; r["NamespaceName"] = "ns" }, "LifecycleScopeInstanceConflict"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			request := base()
			tc.mutate(request)
			_, err := hook(context.Background(), nil, request)
			if acrRuleErrorCode(err) != tc.wantErr {
				t.Fatalf("err = %v, want %q", err, tc.wantErr)
			}
		})
	}
}

func TestValidateACRRuleSync(t *testing.T) {
	hook := acrRuleHook(t, "validate_rule_create")
	base := func() map[string]any {
		return map[string]any{
			"InstanceId": "cri-1", "RuleType": "sync", "RuleName": "sync",
			"TargetRegionId": "cn-beijing", "TargetInstanceId": "cri-2", "TagFilter": ".*",
		}
	}
	cases := []struct {
		name    string
		mutate  func(map[string]any)
		wantErr string
	}{
		{"repo ok", func(r map[string]any) {
			r["SyncScope"] = "REPO"
			r["NamespaceName"] = "ns"
			r["RepoName"] = "repo"
			r["TargetNamespaceName"] = "tns"
			r["TargetRepoName"] = "trepo"
		}, ""},
		{"repo missing target_repo", func(r map[string]any) {
			r["SyncScope"] = "REPO"
			r["NamespaceName"] = "ns"
			r["RepoName"] = "repo"
			r["TargetNamespaceName"] = "tns"
		}, "SyncScopeRepoRequired"},
		{"namespace ok", func(r map[string]any) {
			r["SyncScope"] = "NAMESPACE"
			r["NamespaceName"] = "ns"
			r["TargetNamespaceName"] = "tns"
		}, ""},
		{"namespace_filter on repo", func(r map[string]any) {
			r["SyncScope"] = "REPO"
			r["NamespaceName"] = "ns"
			r["RepoName"] = "repo"
			r["TargetNamespaceName"] = "tns"
			r["TargetRepoName"] = "trepo"
			r["NamespaceNameFilter"] = "ns"
		}, "SyncNamespaceFilterScope"},
		{"repo_filter on repo", func(r map[string]any) {
			r["SyncScope"] = "REPO"
			r["NamespaceName"] = "ns"
			r["RepoName"] = "repo"
			r["TargetNamespaceName"] = "tns"
			r["TargetRepoName"] = "trepo"
			r["RepoNameFilter"] = "repo"
		}, "SyncRepoFilterScope"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			request := base()
			tc.mutate(request)
			result, err := hook(context.Background(), nil, request)
			if tc.wantErr != "" {
				if acrRuleErrorCode(err) != tc.wantErr {
					t.Fatalf("err = %v, want %s", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("err = %v", err)
			}
			if result["SyncRuleName"] != "sync" {
				t.Fatalf("RuleName must be renamed to SyncRuleName: %#v", result)
			}
		})
	}
}

func TestValidateACRRuleUpdateForeignAndMix(t *testing.T) {
	hook := acrRuleHook(t, "validate_rule_update")
	t.Run("scan update rejects scan_type", func(t *testing.T) {
		request := map[string]any{
			"InstanceId": "cri-1", "RuleType": "scan", "ScanRuleId": "crscnr-1",
			"RuleName": "r", "ScanScope": "INSTANCE", "TriggerType": "MANUAL", "RepoTagFilterPattern": ".*",
			"ScanType": "SBOM",
		}
		_, err := hook(context.Background(), nil, request)
		if acrRuleErrorCode(err) != "RuleTypeFieldMismatch" {
			t.Fatalf("err = %v, want RuleTypeFieldMismatch", err)
		}
	})
	t.Run("subscription update rejects tag_list+tag_count", func(t *testing.T) {
		request := map[string]any{
			"InstanceId": "cri-1", "RuleType": "subscription", "RuleId": "crasr-1",
			"TagList": []string{"latest"}, "TagCount": 1,
		}
		_, err := hook(context.Background(), nil, request)
		if acrRuleErrorCode(err) != "SubscriptionTagMatchConflict" {
			t.Fatalf("err = %v, want SubscriptionTagMatchConflict", err)
		}
	})
}

// TestSyncTriggerOmission asserts the create binding never sends SyncTrigger
// unless the user explicitly provides --sync-trigger (Issue #244 acceptance).
func TestSyncTriggerOmission(t *testing.T) {
	resource, err := spec.LoadResourceWithParent("..", "acr", "rule", "instance")
	if err != nil {
		t.Fatalf("load spec: %v", err)
	}
	binding, ok := resource.Bindings["create_sync_rule"]
	if !ok {
		t.Fatal("create_sync_rule binding missing")
	}
	hook := acrRuleHook(t, "validate_rule_create")
	baseInput := map[string]any{
		"instance": "cri-1", "rule_type": "sync", "rule_name": "sync",
		"sync_scope": "REPO", "namespace": "ns", "repo": "repo",
		"target_region": "cn-beijing", "target_instance": "cri-2",
		"target_namespace": "tns", "target_repo": "trepo", "tag_filter": ".*",
	}
	t.Run("omitted sync_trigger is not sent", func(t *testing.T) {
		request, _, err := engine.ResolveResourceBindingRequest(resource, binding, engine.ExecutionContext{Input: baseInput})
		if err != nil {
			t.Fatalf("resolve: %v", err)
		}
		if _, present := request["SyncTrigger"]; present {
			t.Fatalf("SyncTrigger must be absent before hook: %#v", request)
		}
		resolved, err := hook(context.Background(), nil, request)
		if err != nil {
			t.Fatalf("hook: %v", err)
		}
		if _, present := resolved["SyncTrigger"]; present {
			t.Fatalf("SyncTrigger must be absent after hook: %#v", resolved)
		}
	})
	t.Run("explicit sync_trigger is forwarded", func(t *testing.T) {
		input := map[string]any{}
		for key, value := range baseInput {
			input[key] = value
		}
		input["sync_trigger"] = "INITIATIVE"
		request, _, err := engine.ResolveResourceBindingRequest(resource, binding, engine.ExecutionContext{Input: input})
		if err != nil {
			t.Fatalf("resolve: %v", err)
		}
		resolved, err := hook(context.Background(), nil, request)
		if err != nil {
			t.Fatalf("hook: %v", err)
		}
		if resolved["SyncTrigger"] != "INITIATIVE" {
			t.Fatalf("SyncTrigger = %v, want INITIATIVE", resolved["SyncTrigger"])
		}
	})
}

// TestLifecycleListEnableDeleteTagOmission asserts the lifecycle list probe only
// sends EnableDeleteTag when the filter is explicitly true. The cloud rejects a
// serialized false with InvalidEnable, so false and unset must both be omitted
// (Issue #244 live E2E observation).
func TestLifecycleListEnableDeleteTagOmission(t *testing.T) {
	resource, err := spec.LoadResourceWithParent("..", "acr", "rule", "instance")
	if err != nil {
		t.Fatalf("load spec: %v", err)
	}
	probe, ok := resource.Probes["lifecycle_list"]
	if !ok {
		t.Fatal("lifecycle_list probe missing")
	}
	resolve := func(input map[string]any) map[string]any {
		t.Helper()
		request, _, err := engine.ResolveResourceBindingRequest(resource, spec.Binding{Request: probe.Request}, engine.ExecutionContext{Input: input})
		if err != nil {
			t.Fatalf("resolve: %v", err)
		}
		return request
	}
	baseInput := map[string]any{"instance": "cri-1", "rule_type": "lifecycle", "page": 1, "limit": 100}
	t.Run("unset enable_delete_tag is not sent", func(t *testing.T) {
		if _, present := resolve(baseInput)["EnableDeleteTag"]; present {
			t.Fatal("EnableDeleteTag must be absent when the filter is unset")
		}
	})
	t.Run("false enable_delete_tag is not sent", func(t *testing.T) {
		input := map[string]any{"enable_delete_tag": false}
		for key, value := range baseInput {
			input[key] = value
		}
		if _, present := resolve(input)["EnableDeleteTag"]; present {
			t.Fatal("EnableDeleteTag must be absent when the filter is false")
		}
	})
	t.Run("true enable_delete_tag is forwarded", func(t *testing.T) {
		input := map[string]any{"enable_delete_tag": true}
		for key, value := range baseInput {
			input[key] = value
		}
		request := resolve(input)
		if request["EnableDeleteTag"] != "true" {
			t.Fatalf("EnableDeleteTag = %v, want true", request["EnableDeleteTag"])
		}
	})
}

type syncRulePageCaller struct {
	pages map[int][]any
	calls int
}

func (c *syncRulePageCaller) CallRaw(_ context.Context, _ string, request map[string]any) (map[string]any, error) {
	c.calls++
	page, _ := request["PageNo"].(int)
	items := c.pages[page]
	return map[string]any{"SyncRules": items, "RequestId": "req", "PageNo": page, "PageSize": 100, "TotalCount": len(items)}, nil
}

func TestFindACRSyncRule(t *testing.T) {
	hook := acrRuleHook(t, "find_sync_rule")
	t.Run("found pins exact page", func(t *testing.T) {
		caller := &syncRulePageCaller{pages: map[int][]any{
			1: {
				map[string]any{"SyncRuleId": "crsr-a"},
				map[string]any{"SyncRuleId": "crsr-b"},
				map[string]any{"SyncRuleId": "crsr-target"},
			},
		}}
		request := map[string]any{"InstanceId": "cri-1", "SyncRuleId": "crsr-target"}
		result, err := hook(context.Background(), caller, request)
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		if result["PageNo"] != 3 || result["PageSize"] != 1 {
			t.Fatalf("result = %#v, want PageNo=3 PageSize=1", result)
		}
		if _, present := result["SyncRuleId"]; present {
			t.Fatalf("SyncRuleId marker must be removed: %#v", result)
		}
	})
	t.Run("absent returns NotFound", func(t *testing.T) {
		caller := &syncRulePageCaller{pages: map[int][]any{
			1: {map[string]any{"SyncRuleId": "crsr-a"}},
		}}
		request := map[string]any{"InstanceId": "cri-1", "SyncRuleId": "crsr-missing"}
		_, err := hook(context.Background(), caller, request)
		if acrRuleErrorCode(err) != "NotFound" {
			t.Fatalf("err = %v, want NotFound", err)
		}
	})
	t.Run("found on second page", func(t *testing.T) {
		full := make([]any, 100)
		for index := range full {
			full[index] = map[string]any{"SyncRuleId": "crsr-x"}
		}
		caller := &syncRulePageCaller{pages: map[int][]any{
			1: full,
			2: {map[string]any{"SyncRuleId": "crsr-target"}},
		}}
		request := map[string]any{"InstanceId": "cri-1", "SyncRuleId": "crsr-target"}
		result, err := hook(context.Background(), caller, request)
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		if result["PageNo"] != 101 || result["PageSize"] != 1 {
			t.Fatalf("result = %#v, want PageNo=101 PageSize=1", result)
		}
	})
}

type chainGetCaller struct {
	response map[string]any
	err      error
	calls    int
}

func (c *chainGetCaller) CallRaw(_ context.Context, _ string, _ map[string]any) (map[string]any, error) {
	c.calls++
	return c.response, c.err
}

func TestPreserveACRChainUpdateFields(t *testing.T) {
	hook := acrRuleHook(t, "preserve_chain_update_fields")
	caller := &chainGetCaller{response: map[string]any{
		"Name":         "current-chain",
		"Description":  "current-desc",
		"ChainConfig":  map[string]any{"Version": "1", "Nodes": []any{}},
		"ScopeExclude": []any{"repo-a"},
		"RequestId":    "req",
	}}
	request := map[string]any{"InstanceId": "cri-1", "ChainId": "chi-1", "Description": "new-desc"}
	result, err := hook(context.Background(), caller, request)
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if caller.calls != 1 {
		t.Fatalf("calls = %d, want 1", caller.calls)
	}
	if result["Name"] != "current-chain" {
		t.Fatalf("Name must be preserved: %#v", result)
	}
	if result["Description"] != "new-desc" {
		t.Fatalf("explicit Description must override: %#v", result)
	}
	if _, ok := result["ChainConfig"].(string); !ok {
		t.Fatalf("ChainConfig must be serialized to a JSON string: %#v", result["ChainConfig"])
	}
	if result["ScopeExclude"] == nil {
		t.Fatalf("ScopeExclude must be preserved: %#v", result)
	}
}

func TestRejectACRSyncUpdate(t *testing.T) {
	hook := acrRuleHook(t, "reject_sync_update")
	caller := &chainGetCaller{}
	_, err := hook(context.Background(), caller, map[string]any{"InstanceId": "cri-1", "SyncRuleId": "crsr-1"})
	if acrRuleErrorCode(err) != "SyncRuleUpdateUnsupported" {
		t.Fatalf("err = %v, want SyncRuleUpdateUnsupported", err)
	}
	if caller.calls != 0 {
		t.Fatalf("no cloud call allowed, calls = %d", caller.calls)
	}
}

func TestRejectACRInvalidListFilter(t *testing.T) {
	hook := acrRuleHook(t, "reject_invalid_list_filter")
	cases := []struct {
		name     string
		request  map[string]any
		wantCode string
	}{
		{"scan_type on chain", map[string]any{"RuleType": "chain", "ScanType": "VUL"}, "RuleTypeFilterMismatch"},
		{"namespace on subscription", map[string]any{"RuleType": "subscription", "NamespaceName": "ns"}, "RuleTypeFilterMismatch"},
		{"target_instance on scan", map[string]any{"RuleType": "scan", "TargetInstanceId": "cri-2"}, "RuleTypeFilterMismatch"},
		{"enable_delete_tag on scan", map[string]any{"RuleType": "scan", "EnableDeleteTag": true}, "RuleTypeFilterMismatch"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := hook(context.Background(), nil, tc.request)
			if acrRuleErrorCode(err) != tc.wantCode {
				t.Fatalf("err = %v, want %q", err, tc.wantCode)
			}
		})
	}
}

// TestListFilterGuardCondition verifies the guard step's when expression fires
// exactly for filter/type combinations the hook rejects, and stays off for
// valid combinations (so the guard never issues an API call for a valid list).
func TestListFilterGuardCondition(t *testing.T) {
	resource, err := spec.LoadResourceWithParent("..", "acr", "rule", "instance")
	if err != nil {
		t.Fatalf("load spec: %v", err)
	}
	var when string
	for _, step := range resource.Operations["list"].Workflow {
		if step.Binding == "reject_invalid_list_filter" {
			when = step.When
		}
	}
	if when == "" {
		t.Fatal("reject_invalid_list_filter guard step missing when condition")
	}
	cases := []struct {
		name  string
		input map[string]any
		want  bool
	}{
		{"scan_type on scan", map[string]any{"rule_type": "scan", "scan_type": "VUL"}, false},
		{"scan_type on chain", map[string]any{"rule_type": "chain", "scan_type": "VUL"}, true},
		{"namespace on chain", map[string]any{"rule_type": "chain", "namespace": "ns"}, false},
		{"namespace on sync", map[string]any{"rule_type": "sync", "namespace": "ns"}, false},
		{"namespace on subscription", map[string]any{"rule_type": "subscription", "namespace": "ns"}, true},
		{"repo on lifecycle", map[string]any{"rule_type": "lifecycle", "repo": "repo"}, true},
		{"target_instance on sync", map[string]any{"rule_type": "sync", "target_instance": "cri-2"}, false},
		{"target_instance on scan", map[string]any{"rule_type": "scan", "target_instance": "cri-2"}, true},
		{"target_region on chain", map[string]any{"rule_type": "chain", "target_region": "cn-beijing"}, true},
		{"enable_delete_tag false on lifecycle", map[string]any{"rule_type": "lifecycle", "enable_delete_tag": false}, false},
		{"enable_delete_tag on scan", map[string]any{"rule_type": "scan", "enable_delete_tag": true}, true},
		{"no filters", map[string]any{"rule_type": "scan"}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := engine.ShouldRun(when, nil, engine.ExecutionContext{Input: tc.input})
			if err != nil {
				t.Fatalf("ShouldRun: %v", err)
			}
			if got != tc.want {
				t.Fatalf("when fired = %t, want %t", got, tc.want)
			}
		})
	}
}

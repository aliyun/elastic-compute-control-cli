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

func TestACRRuleSpecIsValid(t *testing.T) {
	if _, err := spec.LoadResource("..", "acr", "rule"); err != nil {
		t.Fatalf("rule spec must be valid for catalog inclusion: %v", err)
	}
}

type ruleSequenceCaller struct {
	responses []map[string]any
	errs      []error
	calls     []string
	requests  []map[string]any
}

func (c *ruleSequenceCaller) CallRaw(_ context.Context, api string, request map[string]any) (map[string]any, error) {
	c.calls = append(c.calls, api)
	c.requests = append(c.requests, request)
	var err error
	if len(c.errs) > 0 {
		err = c.errs[0]
		c.errs = c.errs[1:]
	}
	if len(c.responses) == 0 {
		return map[string]any{}, err
	}
	response := c.responses[0]
	c.responses = c.responses[1:]
	return response, err
}

func ruleHook(t *testing.T) spechooks.WorkflowHook {
	t.Helper()
	hook, ok := spechooks.WorkflowHookByName("acr", "rule", "find_rule")
	if !ok {
		t.Fatal("find_rule hook is missing")
	}
	return hook
}

func buildRulePage(ids ...string) map[string]any {
	rules := make([]any, 0, len(ids))
	for _, id := range ids {
		rules = append(rules, map[string]any{
			"BuildRuleId": id, "PushType": "GIT_BRANCH", "PushName": "master", "ImageTag": "v1",
		})
	}
	return map[string]any{"RequestId": "req-list", "Code": "success", "IsSuccess": true, "BuildRules": rules, "TotalCount": "1"}
}

func TestFindRuleBuildFirstPage(t *testing.T) {
	caller := &ruleSequenceCaller{responses: []map[string]any{buildRulePage("crbr-1")}}
	result, err := ruleHook(t)(context.Background(), caller,
		map[string]any{"rule_type": "build", "instance": "cri-1", "repository": "crr-1"}, []string{"crbr-1"})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if len(result.Items) != 1 || result.Items[0]["id"] != "crbr-1" || result.Items[0]["push_type"] != "GIT_BRANCH" {
		t.Fatalf("items = %#v", result.Items)
	}
	if len(caller.calls) != 1 || caller.calls[0] != "ListRepoBuildRule" {
		t.Fatalf("calls = %#v", caller.calls)
	}
	if caller.requests[0]["PageNo"] != 1 || caller.requests[0]["PageSize"] != acrRuleScanPageSize {
		t.Fatalf("request = %#v", caller.requests[0])
	}
}

func TestFindRuleBuildCrossPage(t *testing.T) {
	fullPage := make([]any, 0, acrRuleScanPageSize)
	for index := 0; index < acrRuleScanPageSize; index++ {
		fullPage = append(fullPage, map[string]any{"BuildRuleId": "crbr-filler"})
	}
	pageOne := map[string]any{"RequestId": "req-1", "Code": "success", "BuildRules": fullPage, "TotalCount": "101"}
	caller := &ruleSequenceCaller{responses: []map[string]any{pageOne, buildRulePage("crbr-target")}}
	result, err := ruleHook(t)(context.Background(), caller,
		map[string]any{"rule_type": "build", "instance": "cri-1", "repository": "crr-1"}, []string{"crbr-target"})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if len(result.Items) != 1 || result.Items[0]["id"] != "crbr-target" {
		t.Fatalf("items = %#v", result.Items)
	}
	if len(caller.calls) != 2 || caller.requests[1]["PageNo"] != 2 {
		t.Fatalf("calls = %#v requests = %#v", caller.calls, caller.requests)
	}
}

func TestFindRuleBuildAbsent(t *testing.T) {
	caller := &ruleSequenceCaller{responses: []map[string]any{
		{"RequestId": "req-list", "Code": "success", "BuildRules": []any{}, "TotalCount": "0"},
	}}
	result, err := ruleHook(t)(context.Background(), caller,
		map[string]any{"rule_type": "build", "instance": "cri-1", "repository": "crr-1"}, []string{"crbr-missing"})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if len(result.Items) != 0 {
		t.Fatalf("absent must yield no items: %#v", result.Items)
	}
}

func TestFindRuleTriggerExactMatch(t *testing.T) {
	caller := &ruleSequenceCaller{responses: []map[string]any{
		{"RequestId": "req-list", "Code": "success", "Triggers": []any{
			map[string]any{"TriggerId": "crw-other", "TriggerType": "ALL"},
			map[string]any{"TriggerId": "crw-1", "TriggerName": "t1", "TriggerUrl": "https://example.com/hook", "TriggerType": "ALL"},
		}},
	}}
	result, err := ruleHook(t)(context.Background(), caller,
		map[string]any{"rule_type": "trigger", "instance": "cri-1", "repository": "crr-1"}, []string{"crw-1"})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if len(result.Items) != 1 || result.Items[0]["id"] != "crw-1" || result.Items[0]["trigger_name"] != "t1" {
		t.Fatalf("items = %#v", result.Items)
	}
	if caller.requests[0]["PageNo"] != nil {
		t.Fatalf("trigger list must not paginate: %#v", caller.requests[0])
	}
}

func TestFindRuleSyncCrossPage(t *testing.T) {
	fullPage := make([]any, 0, acrRuleScanPageSize)
	for index := 0; index < acrRuleScanPageSize; index++ {
		fullPage = append(fullPage, map[string]any{"SyncRuleId": "crsr-filler"})
	}
	pageOne := map[string]any{"RequestId": "req-1", "Code": "success", "SyncRules": fullPage, "TotalCount": "101"}
	pageTwo := map[string]any{"RequestId": "req-2", "Code": "success", "SyncRules": []any{
		map[string]any{"SyncRuleId": "crsr-target", "SyncRuleName": "s1", "SyncScope": "REPO", "LocalInstanceId": "cri-1"},
	}, "TotalCount": "101"}
	caller := &ruleSequenceCaller{responses: []map[string]any{pageOne, pageTwo}}
	result, err := ruleHook(t)(context.Background(), caller,
		map[string]any{"rule_type": "sync", "instance": "cri-1"}, []string{"crsr-target"})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if len(result.Items) != 1 || result.Items[0]["id"] != "crsr-target" || result.Items[0]["rule_name"] != "s1" {
		t.Fatalf("items = %#v", result.Items)
	}
	if len(caller.calls) != 2 || caller.calls[0] != "ListRepoSyncRule" || caller.requests[1]["PageNo"] != 2 {
		t.Fatalf("calls = %#v requests = %#v", caller.calls, caller.requests)
	}
}

func TestFindRuleQueryErrorPassthrough(t *testing.T) {
	caller := &ruleSequenceCaller{responses: []map[string]any{
		{"RequestId": "req-err", "Code": "INSATNCE_UNSUPPORT_CAPABILITY", "Message": "unsupported"},
	}}
	_, err := ruleHook(t)(context.Background(), caller,
		map[string]any{"rule_type": "sync", "instance": "cri-1"}, []string{"crsr-1"})
	var appErr *ecerrors.AppError
	if !asAppError(err, &appErr) || appErr.Payload().Code != "CloudAPIError" {
		t.Fatalf("business failure must pass through, got %v", err)
	}
}

func asAppError(err error, target **ecerrors.AppError) bool {
	return errors.As(err, target)
}

func beforeHook(t *testing.T, name string) spechooks.BeforeOperation {
	t.Helper()
	hook, ok := spechooks.BeforeOperationHook("acr", "rule", name)
	if !ok {
		t.Fatalf("%s hook is missing", name)
	}
	return hook
}

func TestValidateRuleCreateScanScopeConditions(t *testing.T) {
	hook := beforeHook(t, "validate_rule_create")
	for _, tc := range []struct {
		name    string
		request map[string]any
		wantErr string
	}{
		{"instance ok", map[string]any{"RuleType": "scan", "ScanScope": "INSTANCE"}, ""},
		{"instance conflict", map[string]any{"RuleType": "scan", "ScanScope": "INSTANCE", "Namespaces": []any{"ns"}}, "ScanScopeInstanceConflict"},
		{"namespace ok", map[string]any{"RuleType": "scan", "ScanScope": "NAMESPACE", "Namespaces": []any{"ns"}}, ""},
		{"namespace missing", map[string]any{"RuleType": "scan", "ScanScope": "NAMESPACE"}, "ScanScopeNamespaceRequired"},
		{"repo ok", map[string]any{"RuleType": "scan", "ScanScope": "REPO", "Namespaces": []any{"ns"}, "RepoNames": []any{"r"}}, ""},
		{"repo multi namespace", map[string]any{"RuleType": "scan", "ScanScope": "REPO", "Namespaces": []any{"ns1", "ns2"}, "RepoNames": []any{"r"}}, "ScanScopeRepoRequired"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := hook(context.Background(), nil, tc.request)
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected err = %v", err)
				}
				return
			}
			var appErr *ecerrors.AppError
			if !asAppError(err, &appErr) || appErr.Payload().Code != tc.wantErr {
				t.Fatalf("err = %v, want %s", err, tc.wantErr)
			}
		})
	}
}

func TestValidateRuleCreateSubscriptionMatchMode(t *testing.T) {
	hook := beforeHook(t, "validate_rule_create")
	for _, tc := range []struct {
		name    string
		request map[string]any
		wantErr string
	}{
		{"tag list ok", map[string]any{"RuleType": "subscription", "SourceProvider": "DOCKER_HUB", "TagList": []any{"latest"}}, ""},
		{"tag list conflict", map[string]any{"RuleType": "subscription", "SourceProvider": "DOCKER_HUB", "TagList": []any{"latest"}, "TagRegexp": ".*"}, "SubscriptionTagMatchConflict"},
		{"tag regexp count ok", map[string]any{"RuleType": "subscription", "SourceProvider": "DOCKER_HUB", "TagRegexp": ".*", "TagCount": 1}, ""},
		{"match missing", map[string]any{"RuleType": "subscription", "SourceProvider": "DOCKER_HUB"}, "SubscriptionTagMatchRequired"},
		{"source namespace required", map[string]any{"RuleType": "subscription", "SourceProvider": "GCR", "TagList": []any{"latest"}}, "SubscriptionSourceNamespaceRequired"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := hook(context.Background(), nil, tc.request)
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected err = %v", err)
				}
				return
			}
			var appErr *ecerrors.AppError
			if !asAppError(err, &appErr) || appErr.Payload().Code != tc.wantErr {
				t.Fatalf("err = %v, want %s", err, tc.wantErr)
			}
		})
	}
}

func TestValidateRuleCreateLifecycleConditions(t *testing.T) {
	hook := beforeHook(t, "validate_rule_create")
	for _, tc := range []struct {
		name    string
		request map[string]any
		wantErr string
	}{
		{"tag mode ok", map[string]any{"RuleType": "lifecycle", "EnableDeleteTag": true, "RetentionTagCount": 1}, ""},
		{"tag mode retention missing", map[string]any{"RuleType": "lifecycle", "EnableDeleteTag": true}, "LifecycleRetentionTagCountRequired"},
		{"untagged ok", map[string]any{"RuleType": "lifecycle", "EnableDeleteUntaggedManifest": true, "DryRun": true}, ""},
		{"xor conflict", map[string]any{"RuleType": "lifecycle", "EnableDeleteTag": true, "EnableDeleteUntaggedManifest": true, "RetentionTagCount": 1}, "LifecycleDeleteConflict"},
		{"auto schedule missing", map[string]any{"RuleType": "lifecycle", "Auto": true}, "LifecycleScheduleRequired"},
		{"repo scope missing", map[string]any{"RuleType": "lifecycle", "Scope": "REPO"}, "LifecycleScopeRepoRequired"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := hook(context.Background(), nil, tc.request)
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected err = %v", err)
				}
				return
			}
			var appErr *ecerrors.AppError
			if !asAppError(err, &appErr) || appErr.Payload().Code != tc.wantErr {
				t.Fatalf("err = %v, want %s", err, tc.wantErr)
			}
		})
	}
}

func TestValidateRuleCreateSyncScopeConditions(t *testing.T) {
	hook := beforeHook(t, "validate_rule_create")
	for _, tc := range []struct {
		name    string
		request map[string]any
		wantErr string
	}{
		{"repo ok", map[string]any{"RuleType": "sync", "SyncScope": "REPO", "NamespaceName": "ns", "RepoName": "r", "TargetNamespaceName": "tns", "TargetRepoName": "tr"}, ""},
		{"repo missing target", map[string]any{"RuleType": "sync", "SyncScope": "REPO", "NamespaceName": "ns", "RepoName": "r"}, "SyncScopeRepoRequired"},
		{"namespace filter scope", map[string]any{"RuleType": "sync", "SyncScope": "REPO", "NamespaceName": "ns", "RepoName": "r", "TargetNamespaceName": "tns", "TargetRepoName": "tr", "NamespaceNameFilter": "x"}, "SyncNamespaceFilterScope"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := hook(context.Background(), nil, tc.request)
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected err = %v", err)
				}
				return
			}
			var appErr *ecerrors.AppError
			if !asAppError(err, &appErr) || appErr.Payload().Code != tc.wantErr {
				t.Fatalf("err = %v, want %s", err, tc.wantErr)
			}
		})
	}
}

func TestValidateRuleRenamesChainAndSync(t *testing.T) {
	hook := beforeHook(t, "validate_rule_create")
	resolved, err := hook(context.Background(), nil, map[string]any{
		"RuleType": "chain", "RuleName": "c1", "NamespaceName": "ns", "RepoName": "r",
	})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if resolved["Name"] != "c1" || resolved["RepoNamespaceName"] != "ns" {
		t.Fatalf("chain rename = %#v", resolved)
	}
	if _, ok := resolved["RuleType"]; ok {
		t.Fatalf("RuleType carrier must be stripped: %#v", resolved)
	}
	resolved, err = hook(context.Background(), nil, map[string]any{
		"RuleType": "sync", "RuleName": "s1", "SyncScope": "INSTANCE", "TagFilter": ".*",
	})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if resolved["SyncRuleName"] != "s1" {
		t.Fatalf("sync rename = %#v", resolved)
	}
}

func TestRejectSyncUpdate(t *testing.T) {
	hook := beforeHook(t, "reject_sync_update")
	_, err := hook(context.Background(), nil, map[string]any{"RuleType": "sync"})
	var appErr *ecerrors.AppError
	if !asAppError(err, &appErr) || appErr.Payload().Code != "SyncRuleUpdateUnsupported" {
		t.Fatalf("err = %v, want SyncRuleUpdateUnsupported", err)
	}
}

func TestRejectInvalidListFilter(t *testing.T) {
	hook := beforeHook(t, "reject_invalid_list_filter")
	_, err := hook(context.Background(), nil, map[string]any{"RuleType": "subscription", "NamespaceName": "ns"})
	var appErr *ecerrors.AppError
	if !asAppError(err, &appErr) || appErr.Payload().Code != "RuleTypeFilterMismatch" {
		t.Fatalf("err = %v, want RuleTypeFilterMismatch", err)
	}
	if appErr.Payload().Field != "--filter namespace" {
		t.Fatalf("field = %q, want --filter namespace", appErr.Payload().Field)
	}
}

func TestPreserveChainUpdateFields(t *testing.T) {
	caller := &ruleSequenceCaller{responses: []map[string]any{
		{"RequestId": "req-get", "Name": "existing", "Description": "d", "ChainConfig": map[string]any{"nodes": []any{}}, "ScopeExclude": []any{"r1"}},
	}}
	hook := beforeHook(t, "preserve_chain_update_fields")
	resolved, err := hook(context.Background(), caller, map[string]any{"InstanceId": "cri-1", "ChainId": "chi-1", "Name": "new"})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if resolved["Name"] != "new" || resolved["Description"] != "d" {
		t.Fatalf("resolved = %#v", resolved)
	}
	if _, ok := resolved["ChainConfig"].(string); !ok {
		t.Fatalf("ChainConfig must be reserialized to string: %#v", resolved["ChainConfig"])
	}
	if len(caller.calls) != 1 || caller.calls[0] != "GetChain" {
		t.Fatalf("calls = %#v", caller.calls)
	}
}

func TestLifecycleListEnableDeleteTagOmission(t *testing.T) {
	resource, err := spec.LoadResource("..", "acr", "rule")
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
	t.Run("unset is not sent", func(t *testing.T) {
		if _, present := resolve(baseInput)["EnableDeleteTag"]; present {
			t.Fatal("EnableDeleteTag must be absent when the filter is unset")
		}
	})
	t.Run("false is not sent", func(t *testing.T) {
		input := map[string]any{"enable_delete_tag": false}
		for key, value := range baseInput {
			input[key] = value
		}
		if _, present := resolve(input)["EnableDeleteTag"]; present {
			t.Fatal("EnableDeleteTag must be absent when the filter is false")
		}
	})
	t.Run("true is forwarded", func(t *testing.T) {
		input := map[string]any{"enable_delete_tag": true}
		for key, value := range baseInput {
			input[key] = value
		}
		if resolve(input)["EnableDeleteTag"] != "true" {
			t.Fatalf("EnableDeleteTag = %v, want true", resolve(input)["EnableDeleteTag"])
		}
	})
}

func TestSyncTriggerOmission(t *testing.T) {
	resource, err := spec.LoadResource("..", "acr", "rule")
	if err != nil {
		t.Fatalf("load spec: %v", err)
	}
	binding, ok := resource.Bindings["create_sync_rule"]
	if !ok {
		t.Fatal("create_sync_rule binding missing")
	}
	resolve := func(input map[string]any) map[string]any {
		t.Helper()
		request, _, err := engine.ResolveResourceBindingRequest(resource, binding, engine.ExecutionContext{Input: input})
		if err != nil {
			t.Fatalf("resolve: %v", err)
		}
		return request
	}
	baseInput := map[string]any{
		"instance": "cri-1", "rule_type": "sync", "rule_name": "s1", "sync_scope": "REPO",
		"namespace": "ns", "repo": "r", "target_region": "cn-beijing", "target_instance": "cri-2",
		"target_namespace": "tns", "target_repo": "tr", "tag_filter": ".*",
	}
	t.Run("omitted sync_trigger is not sent", func(t *testing.T) {
		if _, present := resolve(baseInput)["SyncTrigger"]; present {
			t.Fatal("SyncTrigger must be absent when omitted")
		}
	})
	t.Run("explicit sync_trigger is forwarded", func(t *testing.T) {
		input := map[string]any{"sync_trigger": "INITIATIVE"}
		for key, value := range baseInput {
			input[key] = value
		}
		if resolve(input)["SyncTrigger"] != "INITIATIVE" {
			t.Fatalf("SyncTrigger = %v, want INITIATIVE", resolve(input)["SyncTrigger"])
		}
	})
}

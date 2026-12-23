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

func fullRulePage(key, idField, total string) map[string]any {
	items := make([]any, 0, acrRuleScanPageSize)
	for index := 0; index < acrRuleScanPageSize; index++ {
		items = append(items, map[string]any{idField: "filler"})
	}
	return map[string]any{"RequestId": "req-full", "Code": "success", key: items, "TotalCount": total}
}

func TestFindRuleRejectsUnknownType(t *testing.T) {
	caller := &ruleSequenceCaller{}
	_, err := ruleHook(t)(context.Background(), caller,
		map[string]any{"rule_type": "bogus", "instance": "cri-1"}, []string{"x-1"})
	var appErr *ecerrors.AppError
	if !asAppError(err, &appErr) || appErr.Payload().Code != "InvalidRuleType" {
		t.Fatalf("err = %v, want InvalidRuleType", err)
	}
	if len(caller.calls) != 0 {
		t.Fatalf("unknown type must not call the cloud: %#v", caller.calls)
	}
}

func TestFindRuleEmptyTargetSkipsScan(t *testing.T) {
	for _, ruleType := range []string{"build", "trigger", "sync"} {
		t.Run(ruleType, func(t *testing.T) {
			caller := &ruleSequenceCaller{}
			result, err := ruleHook(t)(context.Background(), caller,
				map[string]any{"rule_type": ruleType, "instance": "cri-1", "repository": "crr-1"}, nil)
			if err != nil {
				t.Fatalf("err = %v", err)
			}
			if len(result.Items) != 0 || len(caller.calls) != 0 {
				t.Fatalf("empty target must skip scanning: items=%#v calls=%#v", result.Items, caller.calls)
			}
		})
	}
}

func TestFindRuleBuildListFailurePaths(t *testing.T) {
	t.Run("transport error", func(t *testing.T) {
		caller := &ruleSequenceCaller{errs: []error{errors.New("network down")}}
		_, err := ruleHook(t)(context.Background(), caller,
			map[string]any{"rule_type": "build", "instance": "cri-1", "repository": "crr-1"}, []string{"crbr-1"})
		if err == nil {
			t.Fatal("transport error must surface")
		}
	})
	t.Run("business error", func(t *testing.T) {
		caller := &ruleSequenceCaller{responses: []map[string]any{
			{"RequestId": "req-err", "Code": "INSATNCE_UNSUPPORT_CAPABILITY", "Message": "unsupported"},
		}}
		_, err := ruleHook(t)(context.Background(), caller,
			map[string]any{"rule_type": "build", "instance": "cri-1", "repository": "crr-1"}, []string{"crbr-1"})
		var appErr *ecerrors.AppError
		if !asAppError(err, &appErr) || appErr.Payload().Code != "CloudAPIError" {
			t.Fatalf("err = %v, want CloudAPIError", err)
		}
	})
	t.Run("invalid items", func(t *testing.T) {
		caller := &ruleSequenceCaller{responses: []map[string]any{
			{"RequestId": "req-bad", "Code": "success"},
		}}
		_, err := ruleHook(t)(context.Background(), caller,
			map[string]any{"rule_type": "build", "instance": "cri-1", "repository": "crr-1"}, []string{"crbr-1"})
		var appErr *ecerrors.AppError
		if !asAppError(err, &appErr) || appErr.Payload().Code != "InvalidRuleResponse" {
			t.Fatalf("err = %v, want InvalidRuleResponse", err)
		}
	})
}

func TestFindRuleBuildStopsAtTotalCount(t *testing.T) {
	caller := &ruleSequenceCaller{responses: []map[string]any{fullRulePage("BuildRules", "BuildRuleId", "100")}}
	result, err := ruleHook(t)(context.Background(), caller,
		map[string]any{"rule_type": "build", "instance": "cri-1", "repository": "crr-1"}, []string{"crbr-missing"})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if len(result.Items) != 0 || len(caller.calls) != 1 {
		t.Fatalf("total count must stop pagination: items=%#v calls=%#v", result.Items, caller.calls)
	}
}

func TestFindRuleBuildIncompletePagination(t *testing.T) {
	responses := make([]map[string]any, 0, maxACRRulePages)
	for page := 0; page < maxACRRulePages; page++ {
		responses = append(responses, fullRulePage("BuildRules", "BuildRuleId", "1000000"))
	}
	caller := &ruleSequenceCaller{responses: responses}
	_, err := ruleHook(t)(context.Background(), caller,
		map[string]any{"rule_type": "build", "instance": "cri-1", "repository": "crr-1"}, []string{"crbr-missing"})
	var appErr *ecerrors.AppError
	if !asAppError(err, &appErr) || appErr.Payload().Code != "IncompletePagination" {
		t.Fatalf("err = %v, want IncompletePagination", err)
	}
	if len(caller.calls) != maxACRRulePages {
		t.Fatalf("calls = %d, want %d", len(caller.calls), maxACRRulePages)
	}
}

func TestFindRuleTriggerFailurePaths(t *testing.T) {
	t.Run("transport error", func(t *testing.T) {
		caller := &ruleSequenceCaller{errs: []error{errors.New("network down")}}
		_, err := ruleHook(t)(context.Background(), caller,
			map[string]any{"rule_type": "trigger", "instance": "cri-1", "repository": "crr-1"}, []string{"crw-1"})
		if err == nil {
			t.Fatal("transport error must surface")
		}
	})
	t.Run("business error", func(t *testing.T) {
		caller := &ruleSequenceCaller{responses: []map[string]any{
			{"RequestId": "req-err", "Code": "REPO_NOT_EXIST", "Message": "missing"},
		}}
		_, err := ruleHook(t)(context.Background(), caller,
			map[string]any{"rule_type": "trigger", "instance": "cri-1", "repository": "crr-1"}, []string{"crw-1"})
		var appErr *ecerrors.AppError
		if !asAppError(err, &appErr) || appErr.Payload().Code != "CloudAPIError" {
			t.Fatalf("err = %v, want CloudAPIError", err)
		}
	})
	t.Run("invalid items", func(t *testing.T) {
		caller := &ruleSequenceCaller{responses: []map[string]any{
			{"RequestId": "req-bad", "Code": "success", "Triggers": "not-an-array"},
		}}
		_, err := ruleHook(t)(context.Background(), caller,
			map[string]any{"rule_type": "trigger", "instance": "cri-1", "repository": "crr-1"}, []string{"crw-1"})
		var appErr *ecerrors.AppError
		if !asAppError(err, &appErr) || appErr.Payload().Code != "InvalidRuleResponse" {
			t.Fatalf("err = %v, want InvalidRuleResponse", err)
		}
	})
	t.Run("absent", func(t *testing.T) {
		caller := &ruleSequenceCaller{responses: []map[string]any{
			{"RequestId": "req-list", "Code": "success", "Triggers": []any{
				map[string]any{"TriggerId": "crw-other"},
			}},
		}}
		result, err := ruleHook(t)(context.Background(), caller,
			map[string]any{"rule_type": "trigger", "instance": "cri-1", "repository": "crr-1"}, []string{"crw-missing"})
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		if len(result.Items) != 0 {
			t.Fatalf("absent trigger must yield no items: %#v", result.Items)
		}
	})
}

func TestFindRuleSyncFailurePaths(t *testing.T) {
	t.Run("transport error", func(t *testing.T) {
		caller := &ruleSequenceCaller{errs: []error{errors.New("network down")}}
		_, err := ruleHook(t)(context.Background(), caller,
			map[string]any{"rule_type": "sync", "instance": "cri-1"}, []string{"crsr-1"})
		if err == nil {
			t.Fatal("transport error must surface")
		}
	})
	t.Run("invalid items", func(t *testing.T) {
		caller := &ruleSequenceCaller{responses: []map[string]any{
			{"RequestId": "req-bad", "Code": "success", "SyncRules": []any{"not-an-object"}},
		}}
		_, err := ruleHook(t)(context.Background(), caller,
			map[string]any{"rule_type": "sync", "instance": "cri-1"}, []string{"crsr-1"})
		var appErr *ecerrors.AppError
		if !asAppError(err, &appErr) || appErr.Payload().Code != "InvalidRuleResponse" {
			t.Fatalf("err = %v, want InvalidRuleResponse", err)
		}
	})
	t.Run("absent short page", func(t *testing.T) {
		caller := &ruleSequenceCaller{responses: []map[string]any{
			{"RequestId": "req-list", "Code": "success", "SyncRules": []any{
				map[string]any{"SyncRuleId": "crsr-other"},
			}, "TotalCount": "1"},
		}}
		result, err := ruleHook(t)(context.Background(), caller,
			map[string]any{"rule_type": "sync", "instance": "cri-1"}, []string{"crsr-missing"})
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		if len(result.Items) != 0 || len(caller.calls) != 1 {
			t.Fatalf("short page must stop scanning: items=%#v calls=%#v", result.Items, caller.calls)
		}
	})
}

func TestFindRuleSyncStopsAtTotalCount(t *testing.T) {
	caller := &ruleSequenceCaller{responses: []map[string]any{fullRulePage("SyncRules", "SyncRuleId", "100")}}
	result, err := ruleHook(t)(context.Background(), caller,
		map[string]any{"rule_type": "sync", "instance": "cri-1"}, []string{"crsr-missing"})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if len(result.Items) != 0 || len(caller.calls) != 1 {
		t.Fatalf("total count must stop pagination: items=%#v calls=%#v", result.Items, caller.calls)
	}
}

func TestFindRuleSyncIncompletePagination(t *testing.T) {
	responses := make([]map[string]any, 0, maxACRRulePages)
	for page := 0; page < maxACRRulePages; page++ {
		responses = append(responses, fullRulePage("SyncRules", "SyncRuleId", "1000000"))
	}
	caller := &ruleSequenceCaller{responses: responses}
	_, err := ruleHook(t)(context.Background(), caller,
		map[string]any{"rule_type": "sync", "instance": "cri-1"}, []string{"crsr-missing"})
	var appErr *ecerrors.AppError
	if !asAppError(err, &appErr) || appErr.Payload().Code != "IncompletePagination" {
		t.Fatalf("err = %v, want IncompletePagination", err)
	}
}

func TestACRRuleItemsRejectsMalformedShapes(t *testing.T) {
	for _, response := range []map[string]any{
		{"RequestId": "req-1"},
		{"RequestId": "req-1", "BuildRules": nil},
		{"RequestId": "req-1", "BuildRules": "not-an-array"},
		{"RequestId": "req-1", "BuildRules": []any{"not-an-object"}},
	} {
		if _, err := acrRuleItems(response, "BuildRules"); err == nil {
			t.Fatalf("malformed response must be rejected: %#v", response)
		}
	}
	items, err := acrRuleItems(map[string]any{"BuildRules": []any{map[string]any{"BuildRuleId": "crbr-1"}}}, "BuildRules")
	if err != nil || len(items) != 1 {
		t.Fatalf("items = %#v, err = %v", items, err)
	}
}

func TestSetACRRuleViewValueShapes(t *testing.T) {
	view := map[string]any{}
	setACRRuleViewValue(view, "list_any", []any{"A=B"})
	setACRRuleViewValue(view, "list_string", []string{"linux/amd64"})
	setACRRuleViewValue(view, "empty_any", []any{})
	setACRRuleViewValue(view, "empty_string", []string{})
	setACRRuleViewValue(view, "missing", nil)
	setACRRuleViewValue(view, "scalar", 3)
	if len(view) != 3 || view["scalar"] != 3 {
		t.Fatalf("view = %#v", view)
	}
	if _, ok := view["list_any"].([]any); !ok {
		t.Fatalf("list_any = %#v", view["list_any"])
	}
	if _, ok := view["list_string"].([]string); !ok {
		t.Fatalf("list_string = %#v", view["list_string"])
	}
}

func TestACRRuleQueryErrorShapes(t *testing.T) {
	for _, response := range []map[string]any{
		{"RequestId": "req-1", "Code": "Denied"},
		{"RequestId": "req-1", "Code": "Denied", "Message": "<nil>"},
	} {
		err := acrRuleQueryError(response)
		var appErr *ecerrors.AppError
		if !asAppError(err, &appErr) || appErr.Payload().Code != "CloudAPIError" {
			t.Fatalf("err = %v, want CloudAPIError", err)
		}
		if appErr.Payload().Message != "Alibaba Cloud API returned an unsuccessful business response" {
			t.Fatalf("message = %q, want default", appErr.Payload().Message)
		}
	}
	err := acrRuleQueryError(map[string]any{"RequestId": "req-1", "Code": "success", "IsSuccess": false})
	var appErr *ecerrors.AppError
	if !asAppError(err, &appErr) || appErr.Payload().Code != "CloudAPIError" {
		t.Fatalf("IsSuccess=false must fail, got %v", err)
	}
	if err := acrRuleQueryError(map[string]any{"Code": "success", "IsSuccess": true}); err != nil {
		t.Fatalf("success must pass: %v", err)
	}
}

func TestValidateRuleRejectsUnknownType(t *testing.T) {
	hook := beforeHook(t, "validate_rule_create")
	_, err := hook(context.Background(), nil, map[string]any{"RuleType": "bogus"})
	var appErr *ecerrors.AppError
	if !asAppError(err, &appErr) || appErr.Payload().Code != "InvalidRuleType" {
		t.Fatalf("err = %v, want InvalidRuleType", err)
	}
}

func TestValidateRuleCreateSubscriptionTagListTooMany(t *testing.T) {
	hook := beforeHook(t, "validate_rule_create")
	tags := make([]any, 0, 11)
	for index := 0; index < 11; index++ {
		tags = append(tags, "v")
	}
	_, err := hook(context.Background(), nil, map[string]any{
		"RuleType": "subscription", "SourceProvider": "DOCKER_HUB", "TagList": tags,
	})
	var appErr *ecerrors.AppError
	if !asAppError(err, &appErr) || appErr.Payload().Code != "SubscriptionTagListTooMany" {
		t.Fatalf("err = %v, want SubscriptionTagListTooMany", err)
	}
}

func TestValidateRuleUpdateSubscriptionConditions(t *testing.T) {
	hook := beforeHook(t, "validate_rule_update")
	tags := make([]any, 0, 11)
	for index := 0; index < 11; index++ {
		tags = append(tags, "v")
	}
	for _, tc := range []struct {
		name    string
		request map[string]any
		wantErr string
	}{
		{"partial regexp ok", map[string]any{"RuleType": "subscription", "TagRegexp": ".*"}, ""},
		{"tag list ok", map[string]any{"RuleType": "subscription", "TagList": []any{"v1"}}, ""},
		{"tag list conflict", map[string]any{"RuleType": "subscription", "TagList": []any{"v1"}, "TagCount": 1}, "SubscriptionTagMatchConflict"},
		{"tag list too many", map[string]any{"RuleType": "subscription", "TagList": tags}, "SubscriptionTagListTooMany"},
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

func TestACRRuleListLenShapes(t *testing.T) {
	if acrRuleListLen([]string{"a", "b"}) != 2 {
		t.Fatal("[]string length mismatch")
	}
	if acrRuleListLen([]any{"a"}) != 1 {
		t.Fatal("[]any length mismatch")
	}
	if acrRuleListLen("not-a-list") != 0 {
		t.Fatal("non-list must report zero length")
	}
}

func TestValidateRuleCreateLifecycleScopeConditions(t *testing.T) {
	hook := beforeHook(t, "validate_rule_create")
	for _, tc := range []struct {
		name    string
		request map[string]any
		wantErr string
	}{
		{"namespace ok", map[string]any{"RuleType": "lifecycle", "Scope": "NAMESPACE", "NamespaceName": "ns"}, ""},
		{"namespace missing", map[string]any{"RuleType": "lifecycle", "Scope": "NAMESPACE"}, "LifecycleScopeNamespaceRequired"},
		{"instance ok", map[string]any{"RuleType": "lifecycle", "Scope": "INSTANCE"}, ""},
		{"instance conflict", map[string]any{"RuleType": "lifecycle", "Scope": "INSTANCE", "NamespaceName": "ns"}, "LifecycleScopeInstanceConflict"},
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

func TestValidateRuleCreateSyncNamespaceScopeConditions(t *testing.T) {
	hook := beforeHook(t, "validate_rule_create")
	for _, tc := range []struct {
		name    string
		request map[string]any
		wantErr string
	}{
		{"namespace ok", map[string]any{"RuleType": "sync", "SyncScope": "NAMESPACE", "NamespaceName": "ns", "TargetNamespaceName": "tns"}, ""},
		{"namespace missing target", map[string]any{"RuleType": "sync", "SyncScope": "NAMESPACE", "NamespaceName": "ns"}, "SyncScopeNamespaceRequired"},
		{"repo filter scope", map[string]any{"RuleType": "sync", "SyncScope": "REPO", "NamespaceName": "ns", "RepoName": "r", "TargetNamespaceName": "tns", "TargetRepoName": "tr", "RepoNameFilter": "x"}, "SyncRepoFilterScope"},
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

func TestPreserveChainUpdateFieldsEdgePaths(t *testing.T) {
	hook := beforeHook(t, "preserve_chain_update_fields")
	t.Run("missing chain id passes through", func(t *testing.T) {
		caller := &ruleSequenceCaller{}
		request := map[string]any{"InstanceId": "cri-1", "Name": "n"}
		resolved, err := hook(context.Background(), caller, request)
		if err != nil || resolved["Name"] != "n" || len(caller.calls) != 0 {
			t.Fatalf("resolved = %#v err = %v calls = %#v", resolved, err, caller.calls)
		}
	})
	t.Run("complete request skips lookup", func(t *testing.T) {
		caller := &ruleSequenceCaller{}
		resolved, err := hook(context.Background(), caller, map[string]any{
			"InstanceId": "cri-1", "ChainId": "chi-1", "Name": "n", "Description": "d",
			"ChainConfig": "{}", "ScopeExclude": []any{},
		})
		if err != nil || len(caller.calls) != 0 || resolved["Name"] != "n" {
			t.Fatalf("resolved = %#v err = %v calls = %#v", resolved, err, caller.calls)
		}
	})
	t.Run("lookup error surfaces", func(t *testing.T) {
		caller := &ruleSequenceCaller{errs: []error{errors.New("network down")}}
		_, err := hook(context.Background(), caller, map[string]any{"InstanceId": "cri-1", "ChainId": "chi-1"})
		if err == nil {
			t.Fatal("lookup error must surface")
		}
	})
	t.Run("empty response values are not copied", func(t *testing.T) {
		caller := &ruleSequenceCaller{responses: []map[string]any{
			{"RequestId": "req-get", "Name": "", "Description": "", "ChainConfig": nil, "ScopeExclude": nil},
		}}
		resolved, err := hook(context.Background(), caller, map[string]any{"InstanceId": "cri-1", "ChainId": "chi-1"})
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		for _, key := range []string{"Name", "Description", "ChainConfig", "ScopeExclude"} {
			if _, ok := resolved[key]; ok {
				t.Fatalf("%s must stay unset: %#v", key, resolved)
			}
		}
	})
	t.Run("missing name is restored", func(t *testing.T) {
		caller := &ruleSequenceCaller{responses: []map[string]any{
			{"RequestId": "req-get", "Name": "existing"},
		}}
		resolved, err := hook(context.Background(), caller, map[string]any{"InstanceId": "cri-1", "ChainId": "chi-1", "Description": "d"})
		if err != nil || resolved["Name"] != "existing" {
			t.Fatalf("resolved = %#v err = %v", resolved, err)
		}
	})
	t.Run("unserializable chain config is rejected", func(t *testing.T) {
		caller := &ruleSequenceCaller{responses: []map[string]any{
			{"RequestId": "req-get", "ChainConfig": make(chan int)},
		}}
		_, err := hook(context.Background(), caller, map[string]any{"InstanceId": "cri-1", "ChainId": "chi-1"})
		var appErr *ecerrors.AppError
		if !asAppError(err, &appErr) || appErr.Payload().Code != "InvalidRuleResponse" {
			t.Fatalf("err = %v, want InvalidRuleResponse", err)
		}
	})
}

func TestRejectInvalidListFilterOwnerFallsThrough(t *testing.T) {
	hook := beforeHook(t, "reject_invalid_list_filter")
	for _, request := range []map[string]any{
		{"RuleType": "chain", "NamespaceName": "ns"},
		{"RuleType": "scan", "ScanType": "VUL"},
	} {
		_, err := hook(context.Background(), nil, request)
		var appErr *ecerrors.AppError
		if !asAppError(err, &appErr) || appErr.Payload().Code != "RuleTypeFilterMismatch" {
			t.Fatalf("err = %v, want RuleTypeFilterMismatch", err)
		}
		if appErr.Payload().Field != "--filter" {
			t.Fatalf("field = %q, want generic --filter", appErr.Payload().Field)
		}
	}
}
func storageDomainRouteEntry(endpointType, instanceDomain, storageDomain string) map[string]any {
	return map[string]any{"endpoint_type": endpointType, "instance_domain": instanceDomain, "storage_domain": storageDomain}
}

func storageDomainRouteResponse(routes ...map[string]any) map[string]any {
	items := make([]any, 0, len(routes))
	for _, route := range routes {
		items = append(items, route)
	}
	return map[string]any{"RequestId": "req-get", "Code": "success", "RuleId": "crsdr-1", "Routes": items}
}

func storageDomainAPIRoute(endpointType, instanceDomain, storageDomain string) map[string]any {
	return map[string]any{"EndpointType": endpointType, "InstanceDomain": instanceDomain, "StorageDomain": storageDomain}
}

func TestResolveStorageDomainRoutesCreate(t *testing.T) {
	hook := beforeHook(t, "resolve_storage_domain_routes")
	caller := &ruleSequenceCaller{}
	resolved, err := hook(context.Background(), caller, map[string]any{
		"RuleType":   "storage-domain-routing",
		"InstanceId": "cri-1",
		"Routes": []any{
			storageDomainRouteEntry("Internet", "acr.example.com", "https://oss.example.com"),
			storageDomainRouteEntry("VPC", "acr-vpc.example.com", "https://oss-vpc.example.com"),
		},
	})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if len(caller.calls) != 0 {
		t.Fatalf("create resolution must not call the cloud: %#v", caller.calls)
	}
	if _, present := resolved["RuleType"]; present {
		t.Fatalf("RuleType carrier must be stripped: %#v", resolved)
	}
	payload, ok := resolved["Routes"].([]any)
	if !ok || len(payload) != 2 {
		t.Fatalf("Routes = %#v", resolved["Routes"])
	}
	first, _ := payload[0].(map[string]any)
	if first["EndpointType"] != "Internet" || first["InstanceDomain"] != "acr.example.com" || first["StorageDomain"] != "https://oss.example.com" {
		t.Fatalf("route payload = %#v", first)
	}
}

func TestResolveStorageDomainRoutesCreateRejectsInvalidInput(t *testing.T) {
	hook := beforeHook(t, "resolve_storage_domain_routes")
	for _, tc := range []struct {
		name    string
		request map[string]any
		wantErr string
	}{
		{"no routes", map[string]any{"RuleType": "storage-domain-routing", "InstanceId": "cri-1"}, "StorageDomainRouteRequired"},
		{"empty routes", map[string]any{"RuleType": "storage-domain-routing", "Routes": []any{}}, "StorageDomainRouteRequired"},
		{"missing storage domain", map[string]any{"RuleType": "storage-domain-routing", "Routes": []any{
			map[string]any{"endpoint_type": "Internet", "instance_domain": "acr.example.com"},
		}}, "StorageDomainRouteFieldsRequired"},
		{"bad endpoint type", map[string]any{"RuleType": "storage-domain-routing", "Routes": []any{
			storageDomainRouteEntry("Classic", "acr.example.com", "https://oss.example.com"),
		}}, "StorageDomainRouteEndpointType"},
		{"duplicate natural key", map[string]any{"RuleType": "storage-domain-routing", "Routes": []any{
			storageDomainRouteEntry("Internet", "acr.example.com", "https://oss-a.example.com"),
			storageDomainRouteEntry("Internet", "acr.example.com", "https://oss-b.example.com"),
		}}, "StorageDomainRouteKeyDuplicate"},
		{"other rule type", map[string]any{"RuleType": "scan"}, "InvalidRuleType"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			caller := &ruleSequenceCaller{}
			_, err := hook(context.Background(), caller, tc.request)
			var appErr *ecerrors.AppError
			if !asAppError(err, &appErr) || appErr.Payload().Code != tc.wantErr {
				t.Fatalf("err = %v, want %s", err, tc.wantErr)
			}
			if len(caller.calls) != 0 {
				t.Fatalf("pure input rejection must not call the cloud: %#v", caller.calls)
			}
		})
	}
}

func TestPreserveStorageDomainRoutesUpsertAndRemove(t *testing.T) {
	hook := beforeHook(t, "preserve_storage_domain_routes")
	for _, tc := range []struct {
		name     string
		current  []map[string]any
		changes  []string
		expected []map[string]any
	}{
		{
			name:    "append preserves existing routes",
			current: []map[string]any{storageDomainAPIRoute("Internet", "acr.example.com", "https://oss.example.com")},
			changes: []string{"+endpoint-type=VPC,instance-domain=acr-vpc.example.com,storage-domain=https://oss-vpc.example.com"},
			expected: []map[string]any{
				storageDomainAPIRoute("Internet", "acr.example.com", "https://oss.example.com"),
				storageDomainAPIRoute("VPC", "acr-vpc.example.com", "https://oss-vpc.example.com"),
			},
		},
		{
			name:    "upsert updates only the storage domain",
			current: []map[string]any{storageDomainAPIRoute("Internet", "acr.example.com", "https://oss.example.com")},
			changes: []string{"+endpoint-type=Internet,instance-domain=acr.example.com,storage-domain=https://oss-new.example.com"},
			expected: []map[string]any{
				storageDomainAPIRoute("Internet", "acr.example.com", "https://oss-new.example.com"),
			},
		},
		{
			name: "remove keeps unrelated routes",
			current: []map[string]any{
				storageDomainAPIRoute("Internet", "acr.example.com", "https://oss.example.com"),
				storageDomainAPIRoute("VPC", "acr-vpc.example.com", "https://oss-vpc.example.com"),
			},
			changes:  []string{"-endpoint-type=VPC,instance-domain=acr-vpc.example.com"},
			expected: []map[string]any{storageDomainAPIRoute("Internet", "acr.example.com", "https://oss.example.com")},
		},
		{
			name:     "removing the last route submits an empty table",
			current:  []map[string]any{storageDomainAPIRoute("Internet", "acr.example.com", "https://oss.example.com")},
			changes:  []string{"-endpoint-type=Internet,instance-domain=acr.example.com"},
			expected: []map[string]any{},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			caller := &ruleSequenceCaller{responses: []map[string]any{storageDomainRouteResponse(tc.current...)}}
			resolved, err := hook(context.Background(), caller, map[string]any{
				"RuleType":     "storage-domain-routing",
				"InstanceId":   "cri-1",
				"RuleId":       "crsdr-1",
				"RouteChanges": tc.changes,
			})
			if err != nil {
				t.Fatalf("err = %v", err)
			}
			if len(caller.calls) != 1 || caller.calls[0] != "GetStorageDomainRoutingRule" {
				t.Fatalf("calls = %#v", caller.calls)
			}
			if caller.requests[0]["RuleId"] != "crsdr-1" || caller.requests[0]["InstanceId"] != "cri-1" {
				t.Fatalf("preflight request = %#v", caller.requests[0])
			}
			for _, key := range []string{"RuleType", "RouteChanges"} {
				if _, present := resolved[key]; present {
					t.Fatalf("%s carrier must be stripped: %#v", key, resolved)
				}
			}
			payload, ok := resolved["Routes"].([]any)
			if !ok || len(payload) != len(tc.expected) {
				t.Fatalf("Routes = %#v, want %#v", resolved["Routes"], tc.expected)
			}
			for index, want := range tc.expected {
				got, _ := payload[index].(map[string]any)
				for key, value := range want {
					if got[key] != value {
						t.Fatalf("route %d = %#v, want %#v", index, got, want)
					}
				}
			}
		})
	}
}

func TestPreserveStorageDomainRoutesPureInputErrorsSkipRead(t *testing.T) {
	hook := beforeHook(t, "preserve_storage_domain_routes")
	for _, tc := range []struct {
		name    string
		changes []string
		wantErr string
	}{
		{"no changes", nil, "StorageDomainRouteChangeRequired"},
		{"removal carries storage domain", []string{"-endpoint-type=Internet,instance-domain=acr.example.com,storage-domain=https://oss.example.com"}, "StorageDomainRouteDeleteValue"},
		{"addition missing storage domain", []string{"+endpoint-type=Internet,instance-domain=acr.example.com"}, "StorageDomainRouteFieldsRequired"},
		{"removal missing instance domain", []string{"-endpoint-type=Internet"}, "StorageDomainRouteFieldsRequired"},
		{"bad endpoint type", []string{"+endpoint-type=Classic,instance-domain=acr.example.com,storage-domain=https://oss.example.com"}, "StorageDomainRouteEndpointType"},
		{"duplicate natural key", []string{
			"+endpoint-type=Internet,instance-domain=acr.example.com,storage-domain=https://oss-a.example.com",
			"+endpoint-type=Internet,instance-domain=acr.example.com,storage-domain=https://oss-b.example.com",
		}, "StorageDomainRouteKeyDuplicate"},
		{"missing sign", []string{"endpoint-type=Internet,instance-domain=acr.example.com,storage-domain=https://oss.example.com"}, "StorageDomainRouteChangeInvalid"},
		{"unknown member", []string{"+endpoint-type=Internet,instance-domain=acr.example.com,storage-domain=https://oss.example.com,scope=REPO"}, "StorageDomainRouteChangeInvalid"},
		{"entry without value", []string{"+endpoint-type"}, "StorageDomainRouteChangeInvalid"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			caller := &ruleSequenceCaller{}
			_, err := hook(context.Background(), caller, map[string]any{
				"RuleType": "storage-domain-routing", "InstanceId": "cri-1", "RuleId": "crsdr-1", "RouteChanges": tc.changes,
			})
			var appErr *ecerrors.AppError
			if !asAppError(err, &appErr) || appErr.Payload().Code != tc.wantErr {
				t.Fatalf("err = %v, want %s", err, tc.wantErr)
			}
			if len(caller.calls) != 0 {
				t.Fatalf("pure input rejection must not read or write: %#v", caller.calls)
			}
			if actions := appErr.Actions(); len(actions) != 0 {
				t.Fatalf("pure input rejection must not report cloud actions: %#v", actions)
			}
		})
	}
}

func TestPreserveStorageDomainRoutesMissingKeyReadsOnceWithoutWrite(t *testing.T) {
	hook := beforeHook(t, "preserve_storage_domain_routes")
	caller := &ruleSequenceCaller{responses: []map[string]any{
		storageDomainRouteResponse(storageDomainAPIRoute("Internet", "acr.example.com", "https://oss.example.com")),
	}}
	_, err := hook(context.Background(), caller, map[string]any{
		"RuleType": "storage-domain-routing", "InstanceId": "cri-1", "RuleId": "crsdr-1",
		"RouteChanges": []string{"-endpoint-type=VPC,instance-domain=acr-vpc.example.com"},
	})
	var appErr *ecerrors.AppError
	if !asAppError(err, &appErr) || appErr.Payload().Code != "StorageDomainRouteKeyMissing" || appErr.ExitCode() != 1 {
		t.Fatalf("err = %v, want client StorageDomainRouteKeyMissing", err)
	}
	if len(caller.calls) != 1 || caller.calls[0] != "GetStorageDomainRoutingRule" {
		t.Fatalf("state-dependent rejection must read exactly once and never write: %#v", caller.calls)
	}
	actions := appErr.Actions()
	if len(actions) != 1 || actions[0].ActionName != "GetStorageDomainRoutingRule" || actions[0].RequestID != "req-get" {
		t.Fatalf("actions = %#v, want the single preflight Get", actions)
	}
}

func TestPreserveStorageDomainRoutesReadFailurePaths(t *testing.T) {
	hook := beforeHook(t, "preserve_storage_domain_routes")
	request := map[string]any{
		"RuleType": "storage-domain-routing", "InstanceId": "cri-1", "RuleId": "crsdr-1",
		"RouteChanges": []string{"+endpoint-type=Internet,instance-domain=acr.example.com,storage-domain=https://oss.example.com"},
	}
	t.Run("absent rule surfaces not found", func(t *testing.T) {
		caller := &ruleSequenceCaller{errs: []error{ecerrors.NotFound("NotFound", "rule not found")}}
		_, err := hook(context.Background(), caller, request)
		var appErr *ecerrors.AppError
		if !asAppError(err, &appErr) || appErr.ExitCode() != 4 {
			t.Fatalf("err = %v, want NotFound", err)
		}
		if len(caller.calls) != 1 || caller.calls[0] != "GetStorageDomainRoutingRule" {
			t.Fatalf("calls = %#v", caller.calls)
		}
		if actions := appErr.Actions(); len(actions) != 1 || actions[0].ActionName != "GetStorageDomainRoutingRule" {
			t.Fatalf("actions = %#v, want the single preflight Get", actions)
		}
	})
	t.Run("business failure passes through", func(t *testing.T) {
		caller := &ruleSequenceCaller{responses: []map[string]any{
			{"RequestId": "req-err", "Code": "InternalError", "Message": "internal"},
		}}
		_, err := hook(context.Background(), caller, request)
		var appErr *ecerrors.AppError
		if !asAppError(err, &appErr) || appErr.Payload().Code != "CloudAPIError" {
			t.Fatalf("err = %v, want CloudAPIError", err)
		}
		if actions := appErr.Actions(); len(actions) != 1 || actions[0].ActionName != "GetStorageDomainRoutingRule" || actions[0].RequestID != "req-err" {
			t.Fatalf("actions = %#v, want the failed preflight Get", actions)
		}
	})
	t.Run("invalid routes shape is rejected", func(t *testing.T) {
		caller := &ruleSequenceCaller{responses: []map[string]any{
			{"RequestId": "req-bad", "Code": "success", "Routes": "not-an-array"},
		}}
		_, err := hook(context.Background(), caller, request)
		var appErr *ecerrors.AppError
		if !asAppError(err, &appErr) || appErr.Payload().Code != "InvalidRuleResponse" {
			t.Fatalf("err = %v, want InvalidRuleResponse", err)
		}
		if actions := appErr.Actions(); len(actions) != 1 || actions[0].ActionName != "GetStorageDomainRoutingRule" || actions[0].RequestID != "req-bad" {
			t.Fatalf("actions = %#v, want the preflight Get evidence", actions)
		}
	})
	t.Run("absent routes field starts from an empty table", func(t *testing.T) {
		caller := &ruleSequenceCaller{responses: []map[string]any{{"RequestId": "req-get", "Code": "success"}}}
		resolved, err := hook(context.Background(), caller, request)
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		if payload, ok := resolved["Routes"].([]any); !ok || len(payload) != 1 {
			t.Fatalf("Routes = %#v", resolved["Routes"])
		}
	})
}

func TestRejectStorageDomainRoutingList(t *testing.T) {
	hook := beforeHook(t, "reject_storage_domain_routing_list")
	caller := &ruleSequenceCaller{}
	_, err := hook(context.Background(), caller, map[string]any{"RuleType": "storage-domain-routing", "InstanceId": "cri-1"})
	var appErr *ecerrors.AppError
	if !asAppError(err, &appErr) || appErr.Payload().Code != "StorageDomainRoutingListUnsupported" || appErr.ExitCode() != 1 {
		t.Fatalf("err = %v, want client StorageDomainRoutingListUnsupported", err)
	}
	if len(caller.calls) != 0 {
		t.Fatalf("list rejection must not call the cloud: %#v", caller.calls)
	}
}

type ruleGetCaller struct {
	calls     []string
	requests  []map[string]any
	responses []map[string]any
	errs      []error
}

func (c *ruleGetCaller) Call(_ context.Context, api string, request map[string]any) (map[string]any, error) {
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

func executeStorageDomainRoutingGet(t *testing.T, caller *ruleGetCaller, input map[string]any) (engine.Result, error) {
	t.Helper()
	resource, err := spec.LoadResource("..", "acr", "rule")
	if err != nil {
		t.Fatalf("load spec: %v", err)
	}
	input["rule_type"] = "storage-domain-routing"
	return engine.NewExecutor(resource, caller).Execute(context.Background(), engine.Request{Action: "get", Input: input})
}

func storageDomainRoutingProbeResponse(ruleID string, routes ...map[string]any) map[string]any {
	items := make([]any, 0, len(routes))
	for _, route := range routes {
		items = append(items, route)
	}
	response := map[string]any{
		"RequestId": "req-get", "Code": "success", "InstanceId": "cri-1",
		"CreateTime": 1700000000000, "ModifyTime": 1700000000001, "Routes": items,
	}
	if ruleID != "" {
		response["RuleId"] = ruleID
	}
	return response
}

func TestStorageDomainRoutingProbeInstanceLevelMissingRuleID(t *testing.T) {
	route := map[string]any{"EndpointType": "Internet", "InstanceDomain": "acr.example.com", "StorageDomain": "https://oss.example.com"}
	t.Run("empty RuleId with routes shows routes without id", func(t *testing.T) {
		response := storageDomainRoutingProbeResponse("", route)
		response["RuleId"] = ""
		caller := &ruleGetCaller{responses: []map[string]any{response}}
		result, err := executeStorageDomainRoutingGet(t, caller, map[string]any{"instance": "cri-1"})
		if err != nil {
			t.Fatalf("get err = %v", err)
		}
		if _, fabricated := result.Item["id"]; fabricated {
			t.Fatalf("empty RuleId must not fabricate an id: %#v", result.Item)
		}
		routes, _ := result.Item["routes"].([]map[string]any)
		if len(routes) != 1 || routes[0]["storage_domain"] != "https://oss.example.com" {
			t.Fatalf("routes must be shown: %#v", result.Item["routes"])
		}
		if _, sent := caller.requests[0]["RuleId"]; sent {
			t.Fatalf("instance-level get must not send RuleId: %#v", caller.requests[0])
		}
	})
	t.Run("missing RuleId with routes shows routes without id", func(t *testing.T) {
		caller := &ruleGetCaller{responses: []map[string]any{storageDomainRoutingProbeResponse("", route)}}
		result, err := executeStorageDomainRoutingGet(t, caller, map[string]any{"instance": "cri-1"})
		if err != nil {
			t.Fatalf("get err = %v", err)
		}
		if _, fabricated := result.Item["id"]; fabricated {
			t.Fatalf("missing RuleId must not fabricate an id: %#v", result.Item)
		}
		if routes, _ := result.Item["routes"].([]map[string]any); len(routes) != 1 {
			t.Fatalf("routes must be shown: %#v", result.Item["routes"])
		}
	})
	t.Run("present RuleId keeps id and routes", func(t *testing.T) {
		caller := &ruleGetCaller{responses: []map[string]any{storageDomainRoutingProbeResponse("crsdr-1", route)}}
		result, err := executeStorageDomainRoutingGet(t, caller, map[string]any{"instance": "cri-1"})
		if err != nil {
			t.Fatalf("get err = %v", err)
		}
		if result.Item["id"] != "crsdr-1" {
			t.Fatalf("id = %#v, want crsdr-1", result.Item["id"])
		}
	})
	t.Run("empty response is not found", func(t *testing.T) {
		caller := &ruleGetCaller{responses: []map[string]any{{"RequestId": "req-get", "Code": "success", "Routes": []any{}}}}
		_, err := executeStorageDomainRoutingGet(t, caller, map[string]any{"instance": "cri-1"})
		var appErr *ecerrors.AppError
		if !asAppError(err, &appErr) || appErr.Payload().Code != "NotFound" || appErr.ExitCode() != 4 {
			t.Fatalf("err = %v, want NotFound exit 4", err)
		}
	})
	t.Run("by-id empty RuleId is not found", func(t *testing.T) {
		response := storageDomainRoutingProbeResponse("", route)
		response["RuleId"] = ""
		caller := &ruleGetCaller{responses: []map[string]any{response}}
		_, err := executeStorageDomainRoutingGet(t, caller, map[string]any{"instance": "cri-1", "id": "crsdr-1"})
		var appErr *ecerrors.AppError
		if !asAppError(err, &appErr) || appErr.Payload().Code != "NotFound" || appErr.ExitCode() != 4 {
			t.Fatalf("err = %v, want NotFound exit 4", err)
		}
	})
	t.Run("business failure passes through", func(t *testing.T) {
		caller := &ruleGetCaller{errs: []error{ecerrors.Service("InternalError", "internal error", false)}}
		_, err := executeStorageDomainRoutingGet(t, caller, map[string]any{"instance": "cri-1"})
		var appErr *ecerrors.AppError
		if !asAppError(err, &appErr) || appErr.Payload().Code != "InternalError" || appErr.ExitCode() != 2 {
			t.Fatalf("err = %v, want InternalError exit 2", err)
		}
	})
	t.Run("true not found passes through", func(t *testing.T) {
		caller := &ruleGetCaller{errs: []error{ecerrors.NotFound("InvalidInstanceStorageDomainRoutingRule.NotFound", "absent")}}
		_, err := executeStorageDomainRoutingGet(t, caller, map[string]any{"instance": "cri-1", "id": "crsdr-missing"})
		var appErr *ecerrors.AppError
		if !asAppError(err, &appErr) || appErr.ExitCode() != 4 {
			t.Fatalf("err = %v, want NotFound exit 4", err)
		}
	})
}

func TestNormalizeStorageDomainRoutingDetailHook(t *testing.T) {
	hook, ok := spechooks.AfterProbeHook("acr", "rule", "normalize_storage_domain_routing_detail")
	if !ok {
		t.Fatal("normalize_storage_domain_routing_detail hook is missing")
	}
	routes := []map[string]any{{"endpoint_type": "Internet", "instance_domain": "acr.example.com", "storage_domain": "https://oss.example.com"}}
	withID := map[string]any{"id": "crsdr-1", "routes": routes}
	noIDWithRoutes := map[string]any{"routes": routes}
	noIDNoRoutes := map[string]any{"instance": "cri-1"}
	t.Run("instance level keeps id-less items only with routes", func(t *testing.T) {
		result, err := hook(context.Background(), nil, map[string]any{}, []map[string]any{withID, noIDWithRoutes, noIDNoRoutes})
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		if !result.Filtered || len(result.Items) != 2 {
			t.Fatalf("result = %#v, want withID and noIDWithRoutes", result)
		}
		if _, fabricated := result.Items[1]["id"]; fabricated {
			t.Fatalf("must not fabricate an id: %#v", result.Items[1])
		}
	})
	t.Run("by id drops id-less items", func(t *testing.T) {
		result, err := hook(context.Background(), nil, map[string]any{"id": "crsdr-1"}, []map[string]any{withID, noIDWithRoutes, noIDNoRoutes})
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		if !result.Filtered || len(result.Items) != 1 || result.Items[0]["id"] != "crsdr-1" {
			t.Fatalf("result = %#v, want only withID", result)
		}
	})
	t.Run("does not mutate source items", func(t *testing.T) {
		source := map[string]any{"routes": routes}
		_, err := hook(context.Background(), nil, map[string]any{}, []map[string]any{source})
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		if _, added := source["id"]; added {
			t.Fatalf("hook must not mutate the source item: %#v", source)
		}
	})
}

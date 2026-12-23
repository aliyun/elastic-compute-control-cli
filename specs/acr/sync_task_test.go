package acr

import (
	"context"
	stderrors "errors"
	"reflect"
	"testing"

	"github.com/aliyun/elastic-compute-control-cli/pkg/engine"
	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/spec"
	spechooks "github.com/aliyun/elastic-compute-control-cli/specs"
)

func TestACRSyncTaskSpecIsValid(t *testing.T) {
	if _, err := spec.LoadResource("..", "acr", "sync-task"); err != nil {
		t.Fatalf("sync-task spec must be valid for catalog inclusion: %v", err)
	}
}

func TestACRSyncTaskSettledWaiterContract(t *testing.T) {
	resource, err := spec.LoadResource("..", "acr", "sync-task")
	if err != nil {
		t.Fatalf("load spec: %v", err)
	}
	settled := resource.Waiters["settled"]
	if settled.Probe != "wait_status" || settled.Target != "settled" || settled.Interval != "2s" || settled.Timeout != "900s" {
		t.Fatalf("settled waiter = %#v", settled)
	}
	if !reflect.DeepEqual(settled.Match.Fields, map[string]string{"settled": "true"}) {
		t.Fatalf("settled match.fields = %#v, want positive settled=true match", settled.Match.Fields)
	}
	if len(settled.Match.Excludes) != 0 || settled.Match.StateOnly || len(settled.Failure.States) != 0 {
		t.Fatalf("settled waiter must not exclude states or fail on ERROR: %#v", settled)
	}
	waitProbe := resource.Probes["wait_status"]
	if waitProbe.API != "GetRepoSyncTask" {
		t.Fatalf("wait_status probe = %#v", waitProbe)
	}
	if !reflect.DeepEqual(waitProbe.Request, map[string]any{"InstanceId": "$.instance", "SyncTaskId": "$.id"}) {
		t.Fatalf("wait_status request = %#v", waitProbe.Request)
	}
	if !reflect.DeepEqual(waitProbe.Hooks.After, []string{"mark_sync_task_settled"}) {
		t.Fatalf("wait_status hooks.after = %#v", waitProbe.Hooks.After)
	}
	if len(waitProbe.Response.Fields) != 2 || waitProbe.Response.Fields["id"].Path != "$.SyncTaskId" || waitProbe.Response.Fields["status"].Path != "$.TaskStatus" {
		t.Fatalf("wait_status response.fields = %#v, want only id/status", waitProbe.Response.Fields)
	}
	detail := resource.Probes["detail"]
	if len(detail.Hooks.After) != 0 {
		t.Fatalf("detail probe must stay clean for readback: %#v", detail.Hooks)
	}
	canceled := resource.Waiters["canceled"]
	if canceled.Probe != "detail" || !canceled.Match.StateOnly || !reflect.DeepEqual(canceled.Failure.States, []string{"SUCCESS", "ERROR"}) {
		t.Fatalf("canceled waiter must stay unchanged: %#v", canceled)
	}
	status := resource.Schema.Fields["status"]
	for _, want := range []string{"PENDING", "RECORDED", "SYNCHRONIZING", "SECOND_PHASE", "SUCCESS", "ERROR", "CANCELED"} {
		found := false
		for _, value := range status.Enum {
			if value == want {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("status enum %#v missing %s", status.Enum, want)
		}
	}
}

func TestMarkACRSyncTaskSettled(t *testing.T) {
	hook, ok := spechooks.AfterProbeHook("acr", "sync-task", "mark_sync_task_settled")
	if !ok {
		t.Fatal("mark_sync_task_settled hook is missing")
	}
	items := []map[string]any{
		{"id": "rst-1", "status": "SUCCESS"},
		{"id": "rst-2", "status": "ERROR"},
		{"id": "rst-3", "status": "CANCELED"},
		{"id": "rst-4", "status": "success"},
		{"id": "rst-5", "status": "Canceled"},
		{"id": "rst-6", "status": "PENDING"},
		{"id": "rst-7", "status": "RECORDED"},
		{"id": "rst-8", "status": "SYNCHRONIZING"},
		{"id": "rst-9", "status": "SECOND_PHASE"},
		{"id": "rst-10", "status": "FUTURE_UNKNOWN_STATE"},
		{"id": "rst-11", "status": ""},
		{"id": "rst-12"},
	}
	result, err := hook(context.Background(), nil, map[string]any{}, items)
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if !result.Filtered || len(result.Items) != len(items) {
		t.Fatalf("result = %#v", result)
	}
	wantSettled := []string{"true", "true", "true", "true", "true", "false", "false", "false", "false", "false", "false", "false"}
	for index, item := range result.Items {
		if item["settled"] != wantSettled[index] {
			t.Fatalf("item %d (%v) settled = %v, want %q", index, items[index]["status"], item["settled"], wantSettled[index])
		}
		if item["id"] != items[index]["id"] || item["status"] != items[index]["status"] {
			t.Fatalf("item %d must preserve declared fields: %#v", index, item)
		}
	}
	if _, ok := items[0]["settled"]; ok {
		t.Fatalf("hook must not mutate the source items: %#v", items[0])
	}
}

func TestMarkACRSyncTaskSettledEmpty(t *testing.T) {
	hook, ok := spechooks.AfterProbeHook("acr", "sync-task", "mark_sync_task_settled")
	if !ok {
		t.Fatal("mark_sync_task_settled hook is missing")
	}
	result, err := hook(context.Background(), nil, map[string]any{}, nil)
	if err != nil || !result.Filtered || len(result.Items) != 0 {
		t.Fatalf("result = %#v err = %v", result, err)
	}
}

func TestACRSyncTaskCreateBindingRequests(t *testing.T) {
	resource, err := spec.LoadResource("..", "acr", "sync-task")
	if err != nil {
		t.Fatalf("load spec: %v", err)
	}
	resolve := func(binding spec.Binding, input map[string]any) map[string]any {
		t.Helper()
		request, _, err := engine.ResolveResourceBindingRequest(resource, binding, engine.ExecutionContext{Input: input})
		if err != nil {
			t.Fatalf("resolve: %v", err)
		}
		return request
	}
	manual := resource.Bindings["create_manual_sync_task"]
	if manual.API != "CreateRepoSyncTask" || manual.Wait != "settled" {
		t.Fatalf("manual binding = %#v", manual)
	}
	base := map[string]any{
		"instance":         "cri-src",
		"repository":       "crr-src",
		"tag":              "tag-a",
		"target_region":    "cn-hangzhou",
		"target_instance":  "cri-tgt",
		"target_namespace": "ns-a",
		"target_repo":      "repo-a",
		"target_tag":       "tag-a",
	}
	t.Run("manual request maps target parameters", func(t *testing.T) {
		request := resolve(manual, base)
		for key, want := range map[string]any{
			"InstanceId":       "cri-src",
			"RepoId":           "crr-src",
			"Tag":              "tag-a",
			"TargetRegionId":   "cn-hangzhou",
			"TargetInstanceId": "cri-tgt",
			"TargetNamespace":  "ns-a",
			"TargetRepoName":   "repo-a",
			"TargetTag":        "tag-a",
		} {
			if request[key] != want {
				t.Fatalf("%s = %#v, want %#v; request=%#v", key, request[key], want, request)
			}
		}
		for _, key := range []string{"Override", "Priority", "TargetUserId"} {
			if _, ok := request[key]; ok {
				t.Fatalf("omitted %s must not be sent: %#v", key, request)
			}
		}
	})
	t.Run("optional override false is forwarded", func(t *testing.T) {
		input := cloneInput(base)
		input["override"] = false
		request := resolve(manual, input)
		if value, ok := request["Override"]; !ok || value != false {
			t.Fatalf("Override = %#v,%v; want false sent", value, ok)
		}
	})
	t.Run("optional override true and priority are forwarded", func(t *testing.T) {
		input := cloneInput(base)
		input["override"] = true
		input["priority"] = 5
		input["target_user_id"] = "123456789"
		request := resolve(manual, input)
		if request["Override"] != true || request["Priority"] != 5 || request["TargetUserId"] != "123456789" {
			t.Fatalf("optional parameters = %#v", request)
		}
	})

	byRule := resource.Bindings["create_rule_sync_task"]
	if byRule.API != "CreateRepoSyncTaskByRule" || byRule.Wait != "settled" {
		t.Fatalf("rule binding = %#v", byRule)
	}
	t.Run("rule request maps SyncRuleId only", func(t *testing.T) {
		request := resolve(byRule, map[string]any{
			"instance":   "cri-src",
			"repository": "crr-src",
			"tag":        "tag-a",
			"rule":       "crsr-rule",
			"priority":   3,
		})
		want := map[string]any{
			"InstanceId": "cri-src",
			"RepoId":     "crr-src",
			"Tag":        "tag-a",
			"SyncRuleId": "crsr-rule",
			"Priority":   3,
		}
		if !reflect.DeepEqual(request, want) {
			t.Fatalf("rule request = %#v, want %#v", request, want)
		}
	})
}

func cloneInput(input map[string]any) map[string]any {
	cloned := make(map[string]any, len(input))
	for key, value := range input {
		cloned[key] = value
	}
	return cloned
}

func TestValidateACRSyncTaskCreateRequiresManualTargets(t *testing.T) {
	complete := map[string]any{
		"InstanceId":       "cri-src",
		"RepoId":           "crr-src",
		"Tag":              "tag-a",
		"TargetRegionId":   "cn-hangzhou",
		"TargetInstanceId": "cri-tgt",
		"TargetNamespace":  "ns-a",
		"TargetRepoName":   "repo-a",
		"TargetTag":        "tag-a",
	}
	if resolved, err := validateACRSyncTaskCreate(context.Background(), nil, complete); err != nil || !reflect.DeepEqual(resolved, complete) {
		t.Fatalf("complete manual request rejected: resolved=%#v err=%v", resolved, err)
	}
	if _, err := validateACRSyncTaskCreate(context.Background(), nil, map[string]any{
		"InstanceId": "cri-src", "RepoId": "crr-src", "Tag": "tag-a", "SyncRuleId": "crsr-rule",
	}); err != nil {
		t.Fatalf("rule request must not require target parameters: %v", err)
	}
	for _, missing := range []struct {
		key  string
		flag string
	}{
		{"TargetRegionId", "--target-region"},
		{"TargetInstanceId", "--target-instance"},
		{"TargetNamespace", "--target-namespace"},
		{"TargetRepoName", "--target-repo"},
		{"TargetTag", "--target-tag"},
	} {
		request := cloneInput(complete)
		delete(request, missing.key)
		_, err := validateACRSyncTaskCreate(context.Background(), nil, request)
		var appErr *ecerrors.AppError
		if !stderrors.As(err, &appErr) || appErr.Payload().Code != "SyncTaskManualTargetRequired" || appErr.ExitCode() != 1 {
			t.Fatalf("missing %s error = %#v, want SyncTaskManualTargetRequired exit 1", missing.key, err)
		}
		if appErr.Payload().Field != missing.flag {
			t.Fatalf("missing %s field = %q, want %q", missing.key, appErr.Payload().Field, missing.flag)
		}
	}
}

func TestNormalizeACRSyncTaskTotalCount(t *testing.T) {
	for _, tc := range []struct {
		value any
		want  any
	}{
		{"7", int64(7)},
		{"0", int64(0)},
		{0, int64(0)},
		{7, int64(7)},
		{float64(7), int64(7)},
		{"-1", nil},
		{-1, nil},
		{"not-a-number", nil},
		{float64(1.5), nil},
		{nil, nil},
	} {
		if got := normalizeACRSyncTaskTotalCount(tc.value); got != tc.want {
			t.Fatalf("normalizeACRSyncTaskTotalCount(%#v) = %#v, want %#v", tc.value, got, tc.want)
		}
	}
}

func TestACRSyncTaskListFilterDependencies(t *testing.T) {
	resource, err := spec.LoadResource("..", "acr", "sync-task")
	if err != nil {
		t.Fatalf("load spec: %v", err)
	}
	list := resource.Operations["list"]
	want := []spec.ConditionalRequirement{
		{WhenAny: []string{"repo"}, RequireAny: []string{"namespace"}},
		{WhenAny: []string{"tag"}, RequireAny: []string{"namespace"}},
		{WhenAny: []string{"tag"}, RequireAny: []string{"repo"}},
	}
	if !reflect.DeepEqual(list.RequireWhen, want) {
		t.Fatalf("list require_when = %#v, want %#v", list.RequireWhen, want)
	}
	for key, target := range map[string]string{
		"namespace":   "namespace",
		"repo":        "repo",
		"tag":         "tag",
		"sync-record": "sync_record",
	} {
		if filter, ok := list.Filters[key]; !ok || filter.Target != target {
			t.Fatalf("list filter %q = %#v, want target %q", key, filter, target)
		}
	}
}

package acr

import (
	"context"
	stderrors "errors"
	"reflect"
	"testing"

	"github.com/aliyun/elastic-compute-control-cli/pkg/engine"
	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/spec"
)

func TestACRSyncTaskSpecIsValid(t *testing.T) {
	if _, err := spec.LoadResource("..", "acr", "sync-task"); err != nil {
		t.Fatalf("sync-task spec must be valid for catalog inclusion: %v", err)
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

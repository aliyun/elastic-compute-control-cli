package engine

import (
	"context"
	"errors"
	"testing"
	"time"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/spec"
	spechooks "github.com/aliyun/elastic-compute-control-cli/specs"
)

func hookWaiterSpec(waiter spec.Waiter, steps []spec.WorkflowStep) spec.ResourceSpec {
	resource := hookTestSpec(steps)
	resource.Waiters = map[string]spec.Waiter{"gone": waiter}
	return resource
}

func TestHookWaiterAbsentOnEmptyResult(t *testing.T) {
	restore := SetTimeScaleForTest(0.001)
	defer restore()
	calls := 0
	registerHookTestHook(t, "find_gone", func(ctx context.Context, caller spechooks.OperationCaller, input map[string]any, ids []string) (spechooks.WorkflowHookResult, error) {
		calls++
		if _, err := caller.CallRaw(ctx, "ListWidgets", map[string]any{"InstanceId": input["instance"]}); err != nil {
			return spechooks.WorkflowHookResult{}, err
		}
		return spechooks.WorkflowHookResult{}, nil
	})
	caller := &fakeCaller{responses: []map[string]any{{"RequestId": "req-wait"}}}
	resource := hookWaiterSpec(
		spec.Waiter{Hook: "find_gone", Target: "absent", Interval: "2s", Timeout: "300s"},
		[]spec.WorkflowStep{{Wait: "gone", IDs: []string{"$input.id"}}},
	)
	result, err := NewExecutor(resource, caller).Execute(context.Background(), Request{
		Action: "get", Input: map[string]any{"id": "w-1", "instance": "cri-1"},
	})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if calls != 1 || len(caller.calls) != 1 {
		t.Fatalf("hook must run once until absent: calls=%d caller=%#v", calls, caller.calls)
	}
	if len(result.Actions) != 1 || result.Actions[0].ActionName != "ListWidgets" || result.Actions[0].RequestID != "req-wait" {
		t.Fatalf("actions = %#v", result.Actions)
	}
}

func TestHookWaiterAbsentOnNotFound(t *testing.T) {
	restore := SetTimeScaleForTest(0.001)
	defer restore()
	registerHookTestHook(t, "find_notfound", func(context.Context, spechooks.OperationCaller, map[string]any, []string) (spechooks.WorkflowHookResult, error) {
		return spechooks.WorkflowHookResult{}, ecerrors.NotFound("NotFound", "widget not found")
	})
	resource := hookWaiterSpec(
		spec.Waiter{Hook: "find_notfound", Target: "absent", Interval: "2s", Timeout: "300s"},
		[]spec.WorkflowStep{{Wait: "gone", IDs: []string{"$input.id"}}},
	)
	if _, err := NewExecutor(resource, &fakeCaller{}).Execute(context.Background(), Request{
		Action: "get", Input: map[string]any{"id": "w-1"},
	}); err != nil {
		t.Fatalf("NotFound must mean absent, got %v", err)
	}
}

func TestHookWaiterPollsUntilAbsent(t *testing.T) {
	restore := SetTimeScaleForTest(0.001)
	defer restore()
	calls := 0
	registerHookTestHook(t, "find_eventually_gone", func(context.Context, spechooks.OperationCaller, map[string]any, []string) (spechooks.WorkflowHookResult, error) {
		calls++
		if calls < 3 {
			return spechooks.WorkflowHookResult{Items: []map[string]any{{"id": "w-1"}}}, nil
		}
		return spechooks.WorkflowHookResult{}, nil
	})
	resource := hookWaiterSpec(
		spec.Waiter{Hook: "find_eventually_gone", Target: "absent", Interval: "2s", Timeout: "300s"},
		[]spec.WorkflowStep{{Wait: "gone", IDs: []string{"$input.id"}}},
	)
	if _, err := NewExecutor(resource, &fakeCaller{}).Execute(context.Background(), Request{
		Action: "get", Input: map[string]any{"id": "w-1"},
	}); err != nil {
		t.Fatalf("err = %v", err)
	}
	if calls != 3 {
		t.Fatalf("hook must poll until absent: calls=%d", calls)
	}
}

func TestHookWaiterTimeoutWhilePresent(t *testing.T) {
	restore := SetTimeScaleForTest(0.001)
	defer restore()
	registerHookTestHook(t, "find_still_present", func(context.Context, spechooks.OperationCaller, map[string]any, []string) (spechooks.WorkflowHookResult, error) {
		return spechooks.WorkflowHookResult{Items: []map[string]any{{"id": "w-1"}}}, nil
	})
	resource := hookWaiterSpec(
		spec.Waiter{Hook: "find_still_present", Target: "absent", Interval: "2s", Timeout: "20s"},
		[]spec.WorkflowStep{{Wait: "gone", IDs: []string{"$input.id"}}},
	)
	_, err := NewExecutor(resource, &fakeCaller{}).Execute(context.Background(), Request{
		Action: "get", Input: map[string]any{"id": "w-1"}, Timeout: 10 * time.Millisecond,
	})
	var appErr *ecerrors.AppError
	if !errors.As(err, &appErr) || appErr.Payload().Code != "WaitTimeout" {
		t.Fatalf("expected WaitTimeout, got %v", err)
	}
}

func TestHookWaiterServiceErrorPropagates(t *testing.T) {
	restore := SetTimeScaleForTest(0.001)
	defer restore()
	registerHookTestHook(t, "find_service_failure", func(context.Context, spechooks.OperationCaller, map[string]any, []string) (spechooks.WorkflowHookResult, error) {
		return spechooks.WorkflowHookResult{}, ecerrors.Service("CloudAPIError", "boom", false)
	})
	resource := hookWaiterSpec(
		spec.Waiter{Hook: "find_service_failure", Target: "absent", Interval: "2s", Timeout: "300s"},
		[]spec.WorkflowStep{{Wait: "gone", IDs: []string{"$input.id"}}},
	)
	_, err := NewExecutor(resource, &fakeCaller{}).Execute(context.Background(), Request{
		Action: "get", Input: map[string]any{"id": "w-1"},
	})
	var appErr *ecerrors.AppError
	if !errors.As(err, &appErr) || appErr.Payload().Code != "CloudAPIError" {
		t.Fatalf("service error must propagate, got %v", err)
	}
}

func TestHookWaiterSkippedOnDryRun(t *testing.T) {
	hookRan := false
	registerHookTestHook(t, "find_dryrun_skip", func(context.Context, spechooks.OperationCaller, map[string]any, []string) (spechooks.WorkflowHookResult, error) {
		hookRan = true
		return spechooks.WorkflowHookResult{}, nil
	})
	resource := hookWaiterSpec(
		spec.Waiter{Hook: "find_dryrun_skip", Target: "absent", Interval: "2s", Timeout: "300s"},
		[]spec.WorkflowStep{
			{Binding: "create_widget"},
			{Wait: "gone", IDs: []string{"$input.id"}},
		},
	)
	resource.Bindings = map[string]spec.Binding{
		"create_widget": {API: "CreateWidget", Request: map[string]any{"Name": "$.id"}},
	}
	caller := &fakeCaller{responses: []map[string]any{{"DryRun": true}}}
	if _, err := NewExecutor(resource, caller).Execute(context.Background(), Request{
		Action: "get", Input: map[string]any{"id": "w-1"},
	}); err != nil {
		t.Fatalf("err = %v", err)
	}
	if hookRan || len(caller.calls) != 1 {
		t.Fatalf("hook waiter must not run on dry-run: hookRan=%v calls=%#v", hookRan, caller.calls)
	}
}

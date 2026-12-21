package engine

import (
	"context"
	"errors"
	"testing"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/spec"
	spechooks "github.com/aliyun/elastic-compute-control-cli/specs"
)

func registerHookTestHook(t *testing.T, name string, hook spechooks.WorkflowHook) {
	t.Helper()
	spechooks.RegisterWorkflowHook("hooktest", "widget", name, hook)
}

func hookTestSpec(steps []spec.WorkflowStep) spec.ResourceSpec {
	return spec.ResourceSpec{
		Product:  "hooktest",
		Resource: "widget",
		Identity: spec.Identity{Field: "id", OutputRoot: spec.OutputRoot{One: "widget", Many: "widgets"}},
		Operations: map[string]spec.Operation{
			"get": {Workflow: steps},
		},
	}
}

func TestWorkflowHookStepReturnsItemAndRecordsActions(t *testing.T) {
	registerHookTestHook(t, "find_widget", func(ctx context.Context, caller spechooks.OperationCaller, input map[string]any, ids []string) (spechooks.WorkflowHookResult, error) {
		if _, err := caller.CallRaw(ctx, "ListWidgets", map[string]any{"InstanceId": input["instance"]}); err != nil {
			return spechooks.WorkflowHookResult{}, err
		}
		return spechooks.WorkflowHookResult{Items: []map[string]any{{"id": ids[0], "name": "w"}}}, nil
	})
	caller := &fakeCaller{responses: []map[string]any{{"RequestId": "req-1"}}}
	resource := hookTestSpec([]spec.WorkflowStep{{Hook: "find_widget", IDs: []string{"$input.id"}, As: "final"}})
	result, err := NewExecutor(resource, caller).Execute(context.Background(), Request{
		Action: "get", Input: map[string]any{"id": "w-1", "instance": "cri-1"},
	})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if result.Item["id"] != "w-1" || result.ID != "w-1" {
		t.Fatalf("item = %#v id = %s", result.Item, result.ID)
	}
	if len(result.Actions) != 1 || result.Actions[0].ActionName != "ListWidgets" || result.Actions[0].RequestID != "req-1" {
		t.Fatalf("actions = %#v", result.Actions)
	}
	if _, ok := result.Captures["final"]; !ok {
		t.Fatalf("capture final missing: %#v", result.Captures)
	}
}

func TestWorkflowHookStepNotFounderror(t *testing.T) {
	registerHookTestHook(t, "find_empty", func(context.Context, spechooks.OperationCaller, map[string]any, []string) (spechooks.WorkflowHookResult, error) {
		return spechooks.WorkflowHookResult{}, nil
	})
	resource := hookTestSpec([]spec.WorkflowStep{{Hook: "find_empty", IDs: []string{"$input.id"}, NotFound: "error"}})
	_, err := NewExecutor(resource, &fakeCaller{}).Execute(context.Background(), Request{
		Action: "get", Input: map[string]any{"id": "w-1"},
	})
	var appErr *ecerrors.AppError
	if !errors.As(err, &appErr) || appErr.Payload().Kind != string(ecerrors.CategoryNotFound) {
		t.Fatalf("expected NotFound, got %v", err)
	}
}

func TestWorkflowHookStepNotFoundEmptyToleratesNotFound(t *testing.T) {
	registerHookTestHook(t, "find_absent", func(context.Context, spechooks.OperationCaller, map[string]any, []string) (spechooks.WorkflowHookResult, error) {
		return spechooks.WorkflowHookResult{}, ecerrors.NotFound("NotFound", "widget not found")
	})
	resource := hookTestSpec([]spec.WorkflowStep{{Hook: "find_absent", IDs: []string{"$input.id"}, NotFound: "empty"}})
	result, err := NewExecutor(resource, &fakeCaller{}).Execute(context.Background(), Request{
		Action: "get", Input: map[string]any{"id": "w-1"},
	})
	if err != nil {
		t.Fatalf("not_found:empty must tolerate NotFound, got %v", err)
	}
	if len(result.Items) != 0 {
		t.Fatalf("items = %#v", result.Items)
	}
}

func TestWorkflowHookStepNotFoundEmptyPropagatesOtherErrors(t *testing.T) {
	registerHookTestHook(t, "find_service_err", func(context.Context, spechooks.OperationCaller, map[string]any, []string) (spechooks.WorkflowHookResult, error) {
		return spechooks.WorkflowHookResult{}, ecerrors.Service("CloudAPIError", "boom", false)
	})
	resource := hookTestSpec([]spec.WorkflowStep{{Hook: "find_service_err", NotFound: "empty"}})
	_, err := NewExecutor(resource, &fakeCaller{}).Execute(context.Background(), Request{Action: "get", Input: map[string]any{}})
	var appErr *ecerrors.AppError
	if !errors.As(err, &appErr) || appErr.Payload().Code != "CloudAPIError" {
		t.Fatalf("service error must propagate, got %v", err)
	}
}

func TestWorkflowHookStepWhenRouting(t *testing.T) {
	registerHookTestHook(t, "find_routed", func(context.Context, spechooks.OperationCaller, map[string]any, []string) (spechooks.WorkflowHookResult, error) {
		return spechooks.WorkflowHookResult{Items: []map[string]any{{"id": "routed"}}}, nil
	})
	resource := hookTestSpec([]spec.WorkflowStep{{Hook: "find_routed", When: `input.rule_type == build`}})
	result, err := NewExecutor(resource, &fakeCaller{}).Execute(context.Background(), Request{
		Action: "get", Input: map[string]any{"rule_type": "trigger"},
	})
	if err != nil || len(result.Items) != 0 {
		t.Fatalf("hook must be skipped when condition false: result = %#v err = %v", result, err)
	}
	result, err = NewExecutor(resource, &fakeCaller{}).Execute(context.Background(), Request{
		Action: "get", Input: map[string]any{"rule_type": "build"},
	})
	if err != nil || len(result.Items) != 1 || result.Items[0]["id"] != "routed" {
		t.Fatalf("hook must run when condition true: result = %#v err = %v", result, err)
	}
}

func TestWorkflowHookStepUnknownHook(t *testing.T) {
	resource := hookTestSpec([]spec.WorkflowStep{{Hook: "does_not_exist"}})
	_, err := NewExecutor(resource, &fakeCaller{}).Execute(context.Background(), Request{Action: "get", Input: map[string]any{}})
	var appErr *ecerrors.AppError
	if !errors.As(err, &appErr) || appErr.Payload().Code != "UnknownHook" {
		t.Fatalf("expected UnknownHook, got %v", err)
	}
}

type rejectingValidatorCaller struct {
	fakeCaller
	rejection error
}

func (c *rejectingValidatorCaller) ValidateOperation(context.Context, string, string, map[string]any) error {
	return c.rejection
}

func TestWorkflowHookStepSkippedWhenValidationRejectsInput(t *testing.T) {
	hookRan := false
	registerHookTestHook(t, "find_guarded", func(context.Context, spechooks.OperationCaller, map[string]any, []string) (spechooks.WorkflowHookResult, error) {
		hookRan = true
		return spechooks.WorkflowHookResult{Items: []map[string]any{{"id": "guarded"}}}, nil
	})
	rejection := ecerrors.Client("InvalidRuleType", "rule_type must be build or trigger")
	caller := &rejectingValidatorCaller{rejection: rejection}
	resource := hookTestSpec([]spec.WorkflowStep{{Hook: "find_guarded", IDs: []string{"$input.id"}}})
	_, err := NewExecutor(resource, caller).Execute(context.Background(), Request{
		Action: "get", Input: map[string]any{"id": "w-1", "rule_type": "bogus"},
	})
	if !errors.Is(err, rejection) {
		t.Fatalf("validation error must propagate, got %v", err)
	}
	if hookRan || len(caller.calls) != 0 {
		t.Fatalf("workflow ran despite validation rejection: hookRan=%v calls=%#v", hookRan, caller.calls)
	}
}

package spec

import (
	"strings"
	"testing"
)

func hookValidationFixture(step WorkflowStep) ResourceSpec {
	resource := validationFixture()
	resource.Operations["get"] = Operation{Workflow: []WorkflowStep{step}}
	return resource
}

func TestValidateAcceptsWorkflowHookStep(t *testing.T) {
	resource := hookValidationFixture(WorkflowStep{
		Hook:     "find_thing",
		IDs:      []string{"$input.id"},
		NotFound: "error",
		APICalls: []HookAPICall{{
			Hook: "find_thing", API: "ListThings", Phase: "readback",
			Purpose: LocalizedText{"en": "Find the thing."},
		}},
	})
	if err := Validate(resource); err != nil {
		t.Fatalf("valid hook step rejected: %v", err)
	}
}

func TestValidateAcceptsHookWaiter(t *testing.T) {
	resource := hookValidationFixture(WorkflowStep{Wait: "gone", IDs: []string{"$input.id"}})
	resource.Waiters["gone"] = Waiter{
		Hook: "find_thing", Target: "absent", Interval: "2s", Timeout: "300s",
		APICalls: []HookAPICall{{
			Hook: "find_thing", API: "ListThings", Phase: "wait",
			Purpose: LocalizedText{"en": "Wait until the thing is gone."},
		}},
	}
	if err := Validate(resource); err != nil {
		t.Fatalf("valid hook waiter rejected: %v", err)
	}
}

func TestValidateRejectsInvalidHookWaiters(t *testing.T) {
	for _, tt := range []struct {
		name, want string
		waiter     Waiter
	}{
		{"hook with probe", "cannot combine probe and hook", Waiter{Hook: "find_thing", Probe: "detail", Target: "absent"}},
		{"hook non-absent target", "require target absent", Waiter{Hook: "find_thing", Target: "present"}},
		{"hook with match", "do not support match", Waiter{Hook: "find_thing", Target: "absent", Match: WaiterMatch{StateOnly: true}}},
		{"hook with pending", "do not support match", Waiter{Hook: "find_thing", Target: "absent", Pending: []WaiterPending{{Field: "status", Values: []string{"Deleting"}}}}},
		{"hook with failure", "do not support match", Waiter{Hook: "find_thing", Target: "absent", Failure: WaiterFailure{States: []string{"Failed"}}}},
		{"api_calls wrong hook", "references hook", Waiter{Hook: "find_thing", Target: "absent", APICalls: []HookAPICall{{Hook: "other", API: "ListThings", Phase: "wait", Purpose: LocalizedText{"en": "x"}}}}},
		{"api_calls missing api", "api is required", Waiter{Hook: "find_thing", Target: "absent", APICalls: []HookAPICall{{Hook: "find_thing", Phase: "wait", Purpose: LocalizedText{"en": "x"}}}}},
		{"api_calls bad phase", "phase", Waiter{Hook: "find_thing", Target: "absent", APICalls: []HookAPICall{{Hook: "find_thing", API: "ListThings", Phase: "readback", Purpose: LocalizedText{"en": "x"}}}}},
		{"api_calls missing purpose", "purpose is required", Waiter{Hook: "find_thing", Target: "absent", APICalls: []HookAPICall{{Hook: "find_thing", API: "ListThings", Phase: "wait"}}}},
		{"api_calls without hook", "requires a hook waiter", Waiter{Probe: "detail", Target: "absent", APICalls: []HookAPICall{{Hook: "find_thing", API: "ListThings", Phase: "wait", Purpose: LocalizedText{"en": "x"}}}}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			resource := hookValidationFixture(WorkflowStep{Wait: "gone", IDs: []string{"$input.id"}})
			resource.Waiters["gone"] = tt.waiter
			err := Validate(resource)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("err = %v, want %q", err, tt.want)
			}
		})
	}
}

func TestValidateRejectsBindingWaitOnHookWaiter(t *testing.T) {
	resource := hookValidationFixture(WorkflowStep{Binding: "create_thing"})
	resource.Bindings["create_thing"] = Binding{API: "CreateThing", Request: map[string]any{"Id": "$.id"}, Wait: "gone"}
	resource.Waiters["gone"] = Waiter{Hook: "find_thing", Target: "absent", Interval: "2s", Timeout: "300s"}
	err := Validate(resource)
	if err == nil || !strings.Contains(err.Error(), "cannot wait on hook waiter") {
		t.Fatalf("err = %v, want binding hook-waiter rejection", err)
	}
}

func TestValidateRejectsInvalidWorkflowHookSteps(t *testing.T) {
	for _, tt := range []struct {
		name, want string
		step       WorkflowStep
	}{
		{"hook with binding", "cannot combine", WorkflowStep{Hook: "find_thing", Binding: "create_thing"}},
		{"hook with probe", "cannot combine", WorkflowStep{Hook: "find_thing", Probe: "detail"}},
		{"hook with wait", "cannot combine", WorkflowStep{Hook: "find_thing", Wait: "ready"}},
		{"hook with emit", "cannot combine", WorkflowStep{Hook: "find_thing", Emit: map[string]any{"deleted": true}}},
		{"bad not_found", "not_found", WorkflowStep{Hook: "find_thing", NotFound: "bogus"}},
		{"api_calls wrong hook", "references hook", WorkflowStep{Hook: "find_thing", APICalls: []HookAPICall{{Hook: "other", API: "ListThings", Phase: "readback", Purpose: LocalizedText{"en": "x"}}}}},
		{"api_calls missing api", "api is required", WorkflowStep{Hook: "find_thing", APICalls: []HookAPICall{{Hook: "find_thing", Phase: "readback", Purpose: LocalizedText{"en": "x"}}}}},
		{"api_calls bad phase", "phase", WorkflowStep{Hook: "find_thing", APICalls: []HookAPICall{{Hook: "find_thing", API: "ListThings", Phase: "preflight", Purpose: LocalizedText{"en": "x"}}}}},
		{"api_calls missing purpose", "purpose is required", WorkflowStep{Hook: "find_thing", APICalls: []HookAPICall{{Hook: "find_thing", API: "ListThings", Phase: "readback"}}}},
		{"api_calls without hook", "requires a hook", WorkflowStep{Probe: "detail", APICalls: []HookAPICall{{Hook: "find_thing", API: "ListThings", Phase: "readback", Purpose: LocalizedText{"en": "x"}}}}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			resource := hookValidationFixture(tt.step)
			if tt.step.Binding != "" {
				resource.Bindings["create_thing"] = Binding{API: "CreateThing", Request: map[string]any{"Id": "$.id"}}
			}
			if tt.step.Wait != "" {
				resource.Waiters["ready"] = Waiter{Probe: "detail", Target: "present"}
			}
			err := Validate(resource)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("err = %v, want %q", err, tt.want)
			}
		})
	}
}

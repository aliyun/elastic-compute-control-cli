package engine

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"reflect"
	"strings"
	"testing"
	"time"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/spec"
	spechooks "github.com/aliyun/elastic-compute-control-cli/specs"
)

func TestBindingExpansionPropagatesInvalidNestedExpressionsAndCaptures(t *testing.T) {
	ctx := ExecutionContext{Input: map[string]any{"items": []any{map[string]any{"value": "one"}}}}
	for _, node := range []any{
		map[string]any{"from": "$unknown"},
		map[string]any{"each": true},
		map[string]any{"each": "$.items", "fields": map[string]any{"Value": "$unknown"}},
		map[string]any{"each": "$.items", "capture": map[string]any{"name": "items", "fields": map[string]any{"value": "$unknown"}}},
	} {
		if _, _, err := ResolveBindingRequest(spec.Binding{Request: map[string]any{"Items": node}}, ctx); err == nil {
			t.Fatalf("invalid nested mapping accepted: %#v", node)
		}
	}
	if _, err := enhancedSourceItems(map[string]any{"from_fields": map[string]any{"value": "$unknown"}}, ctx); err == nil {
		t.Fatal("invalid source expression accepted")
	}
	if _, err := enhancedSourceItems(map[string]any{}, ctx); err == nil {
		t.Fatal("empty enhanced source accepted")
	}
	if _, err := normalizeEnhancedEachItem(spec.ResourceSpec{}, "missing-normalizer", nil, nil, nil, 0); err == nil {
		t.Fatal("unknown normalizer accepted")
	}
	if _, err := normalizeEnhancedEachItem(spec.ResourceSpec{}, "", map[string]any{"value": "one"}, nil, map[string][]string{"missing": {"valid"}, "value": {}}, 0); err != nil {
		t.Fatalf("optional enum without value failed: %v", err)
	}
	request, _, err := ResolveBindingRequest(spec.Binding{Request: map[string]any{"Outer": map[string]any{"Value": "$.value", "ApiParam": map[string]any{"raw": "$.raw"}}}}, ExecutionContext{Input: map[string]any{"value": "one", "raw": []string{"Extra=two"}}})
	if err != nil || request["Outer.Value"] != "one" || request["Extra"] != "two" {
		t.Fatalf("nested raw parameter expansion=%v,%v", request, err)
	}
	captured, err := captureItems([]any{"one"}, nil, ExecutionContext{})
	if err != nil || !reflect.DeepEqual(captured, []map[string]any{{"value": "one"}}) {
		t.Fatalf("scalar capture=%v,%v", captured, err)
	}
	if got, err := captureItems([]any{"one"}, map[string]any{"invalid": true}, ExecutionContext{}); err != nil || len(got) != 1 || len(got[0]) != 0 {
		t.Fatalf("non-expression capture field=%v,%v", got, err)
	}
	if _, _, ok := parseCaptureSpec(map[string]any{"name": ""}); ok {
		t.Fatal("empty capture name accepted")
	}
}

func TestBindingScalarFallbacksPreserveValuesWithoutPanics(t *testing.T) {
	if got := decodeJSONValue("{invalid"); got != "{invalid" {
		t.Fatalf("invalid JSON scalar changed: %v", got)
	}
	if got := jsonObjectString("original", map[string]any{"invalid": make(chan int)}); got != "original" {
		t.Fatalf("unencodable object lost original: %s", got)
	}
	if got := jsonObjectString(42, map[string]any{"invalid": make(chan int)}); got != "42" {
		t.Fatalf("unencodable object lost fallback: %s", got)
	}
	if got := mapValue(map[string]string{"value": "one"}); !reflect.DeepEqual(got, map[string]any{"value": "one"}) {
		t.Fatalf("string map conversion=%v", got)
	}
	if mapValue(true) != nil || stringListValue(" ") != nil {
		t.Fatal("invalid map or blank list produced values")
	}
	for _, test := range []struct {
		value any
		want  string
	}{{nil, ""}, {json.Number("42"), "42"}, {42, "42"}} {
		if got := stringValue(test.value); got != test.want {
			t.Fatalf("scalar conversion=%s", got)
		}
	}
}

func TestWaiterCollectionMatchingAndLegacyEmitsPreserveContracts(t *testing.T) {
	ctx := ExecutionContext{Input: map[string]any{"wanted": []string{"one"}}}
	for _, match := range []spec.WaiterMatch{{Contains: map[string]string{"values": "$.wanted"}}, {Excludes: map[string]string{"values": "$.wanted"}}, {Contains: map[string]string{"values": "$.absent"}}, {Excludes: map[string]string{"values": "$.absent"}}} {
		items := []map[string]any{{"values": []string{}}}
		if len(match.Excludes) > 0 {
			items[0]["values"] = []string{"one"}
		}
		if waiterRequestedFieldsMatched(match, items, ctx) {
			t.Fatalf("unmatched collection declared complete: %+v", match)
		}
	}
	if waiterRequestedFieldsMatched(spec.WaiterMatch{}, nil, ctx) || captureItemsMatched(nil, CaptureResult{}, nil) {
		t.Fatal("empty waiter data matched")
	}
	if got := waiterState(spec.Waiter{Target: "ready", Pending: []spec.WaiterPending{{Field: "phase", Values: []string{"preparing"}}}}, spec.Probe{}, ProbeResult{Items: []map[string]any{{"status": "pending", "phase": "preparing"}}}, nil); got != "preparing" {
		t.Fatalf("pending state lost: %s", got)
	}
	if got := waiterState(spec.Waiter{Match: spec.WaiterMatch{StateOnly: true}}, spec.Probe{}, ProbeResult{}, nil); got != "" {
		t.Fatalf("empty state-only result=%s", got)
	}
	if _, _, err := conditionStartsWith("input.absent,'prefix'", ExecutionContext{}); err != nil {
		t.Fatalf("missing starts-with operand=%v", err)
	}
	if got := maxAttempts(time.Duration(1<<63-1), time.Nanosecond); got < 1 {
		t.Fatalf("overflowed retry count=%d", got)
	}
	result := Result{Items: []map[string]any{{"id": "one"}}}
	if err := applyNamedEmit(&result, "vpc_from_probe", ExecutionContext{}); err != nil || result.ID != "one" || result.Item["id"] != "one" {
		t.Fatalf("legacy probe emit=%+v,%v", result, err)
	}
	result = Result{}
	if err := applyNamedEmit(&result, "vpc_from_context", ExecutionContext{Input: map[string]any{"id": "one"}}); err != nil || result.Item["id"] != "one" {
		t.Fatalf("legacy context emit=%+v,%v", result, err)
	}
	if err := applyEmit(&result, 42, ExecutionContext{}); err != nil {
		t.Fatal(err)
	}
	if err := applyEmit(&result, "", ExecutionContext{}); err != nil {
		t.Fatal(err)
	}
	if err := applyEmitMap(&result, map[string]any{"fields": map[string]any{"invalid": "$unknown"}}, ExecutionContext{}); err == nil {
		t.Fatal("invalid emitted expression ignored")
	}
	if err := applyEmitMap(&result, map[string]any{"deleted": true}, ExecutionContext{}); err != nil || !result.Deleted {
		t.Fatalf("delete emit=%+v,%v", result, err)
	}
	result = Result{}
	appendWorkflowProbeResult(&result, ProbeResult{Items: []map[string]any{{"id": "one"}}})
	if result.Total != 1 {
		t.Fatalf("total without reported count=%d", result.Total)
	}
	var actions []ecerrors.Action
	recordAction(&actions, ecerrors.Action{})
	if len(actions) != 0 || len(appendCapability(nil, "")) != 0 {
		t.Fatal("empty evidence recorded")
	}
	firstTarget := ecerrors.ActionTarget{RoleName: "role"}
	equalTarget := ecerrors.ActionTarget{RoleName: "role"}
	deduped := dedupeActions([]ecerrors.Action{
		{ActionName: "ListPrivateLinkEndpoints", RequestID: "req-1"},
		{ActionName: "ListPrivateLinkEndpoints", RequestID: "req-1"},
		{ActionName: "ListPrivateLinkEndpoints", RequestID: "req-2"},
		{ActionName: "AttachRole", Target: &firstTarget},
		{ActionName: "AttachRole", Target: &equalTarget},
		{ActionName: "AttachRole"},
	})
	if len(deduped) != 4 || deduped[0].RequestID != "req-1" || deduped[1].RequestID != "req-2" || deduped[2].Target == nil || deduped[3].Target != nil {
		t.Fatalf("dedupeActions must keep the first occurrence of each full action value: %#v", deduped)
	}
	if !strings.Contains(jsonObjectString(map[string]any{}, map[string]any{"value": "one"}), "value") {
		t.Fatal("valid object lost")
	}
}

func TestDedupeActionsKeepsFieldValueDifferences(t *testing.T) {
	target := ecerrors.ActionTarget{RoleName: "role", PolicyName: "policy", PolicyType: "System"}
	otherTarget := ecerrors.ActionTarget{RoleName: "other", PolicyName: "policy", PolicyType: "System"}
	for _, pair := range [][2]ecerrors.Action{
		{{ActionName: "Op", RequestID: "req-1"}, {ActionName: "Op", RequestID: "req-2"}},
		{{ActionName: "Op"}, {ActionName: "Other"}},
		{{ActionName: "Op", Code: "A"}, {ActionName: "Op", Code: "B"}},
		{{ActionName: "Op", Message: "a"}, {ActionName: "Op", Message: "b"}},
		{{ActionName: "Op"}, {ActionName: "Op", ProviderVerified: true}},
		{{ActionName: "Op"}, {ActionName: "Op", Target: &ecerrors.ActionTarget{}}},
		{{ActionName: "Op", Target: &target}, {ActionName: "Op", Target: &otherTarget}},
	} {
		if got := dedupeActions([]ecerrors.Action{pair[0], pair[1]}); len(got) != 2 {
			t.Fatalf("distinct action values merged: %#v -> %#v", pair, got)
		}
		if got := dedupeActions([]ecerrors.Action{pair[0], pair[0]}); len(got) != 1 {
			t.Fatalf("identical action values kept twice: %#v -> %#v", pair[0], got)
		}
		if got := appendDistinctActions(nil, pair[0], pair[1]); len(got) != 2 {
			t.Fatalf("appendDistinctActions merged distinct action values: %#v -> %#v", pair, got)
		}
		if got := appendDistinctActions(nil, pair[0], pair[0]); len(got) != 1 {
			t.Fatalf("appendDistinctActions kept identical action values twice: %#v -> %#v", pair[0], got)
		}
		if got := appendDistinctActions([]ecerrors.Action{pair[0]}, pair[0]); len(got) != 1 {
			t.Fatalf("appendDistinctActions kept a candidate identical to an existing action: %#v -> %#v", pair[0], got)
		}
		if got := appendDistinctActions([]ecerrors.Action{pair[0], pair[0]}); len(got) != 2 {
			t.Fatalf("appendDistinctActions collapsed duplicates already present in its input: %#v -> %#v", pair[0], got)
		}
	}
}

func TestDedupeActionsCoversEveryActionField(t *testing.T) {
	actionType := reflect.TypeOf(ecerrors.Action{})
	for index := 0; index < actionType.NumField(); index++ {
		field := actionType.Field(index)
		base := ecerrors.Action{ActionName: "Op", RequestID: "req-1", Code: "C", Message: "m", ProviderVerified: true,
			Target: &ecerrors.ActionTarget{RoleName: "role", PolicyName: "policy", PolicyType: "System"}}
		variant := base
		value := reflect.ValueOf(&variant).Elem().Field(index)
		if !value.CanSet() {
			t.Fatalf("field %s: cannot probe unexported field", field.Name)
		}
		switch value.Kind() {
		case reflect.String:
			value.SetString(value.String() + "-changed")
		case reflect.Bool:
			value.SetBool(!value.Bool())
		case reflect.Pointer:
			if value.Type().Elem().Kind() != reflect.Struct {
				t.Fatalf("field %s: unsupported pointer target %s", field.Name, value.Type().Elem().Kind())
			}
			copied := reflect.New(value.Type().Elem())
			copied.Elem().Set(value.Elem())
			inner := copied.Elem()
			changed := false
			for sub := 0; sub < inner.NumField(); sub++ {
				if inner.Field(sub).Kind() == reflect.String {
					inner.Field(sub).SetString(inner.Field(sub).String() + "-changed")
					changed = true
					break
				}
			}
			if !changed {
				t.Fatalf("field %s: unsupported target shape", field.Name)
			}
			value.Set(copied)
		default:
			t.Fatalf("field %s: unhandled kind %s", field.Name, value.Kind())
		}
		if reflect.DeepEqual(base, variant) {
			t.Fatalf("field %s: probe did not change the value", field.Name)
		}
		if got := dedupeActions([]ecerrors.Action{base, variant}); len(got) != 2 {
			t.Fatalf("field %s differs but actions merged: %#v", field.Name, got)
		}
	}
}

type dedupeProbeCaller struct {
	response map[string]any
}

func (c dedupeProbeCaller) Call(context.Context, string, map[string]any) (map[string]any, error) {
	return c.response, nil
}

func runDedupeRejectionBinding(t *testing.T, resource string, caller Caller, result *Result, hookNames ...string) []ecerrors.Action {
	t.Helper()
	binding := spec.Binding{
		API:   "DeletePrivateLinkEndpointService",
		Hooks: spec.BindingHooks{Before: hookNames, RecordAPICalls: true},
	}
	err := runDedupeBinding(t, resource, caller, result, binding)
	var appErr *ecerrors.AppError
	if !stderrors.As(err, &appErr) {
		t.Fatalf("expected AppError rejection, got %v", err)
	}
	return appErr.Actions()
}

func runDedupeBinding(t *testing.T, resource string, caller Caller, result *Result, binding spec.Binding) error {
	t.Helper()
	executor := NewExecutor(spec.ResourceSpec{
		Product:  "engine-dedupe-probe",
		Resource: resource,
		Bindings: map[string]spec.Binding{"bind": binding},
	}, caller)
	_, err := executor.runSingleBinding(context.Background(), Request{Action: "delete", Input: map[string]any{}}, spec.WorkflowStep{Binding: "bind"}, binding, ExecutionContext{}, result)
	return err
}

func TestBeforeHookRejectionKeepsPriorEmptyRequestIDRecords(t *testing.T) {
	spechooks.RegisterBeforeOperation("engine-dedupe-probe", "rejection", "prior-calls", func(ctx context.Context, caller spechooks.OperationCaller, request map[string]any) (map[string]any, error) {
		for attempt := 0; attempt < 2; attempt++ {
			if _, err := caller.CallRaw(ctx, "ListPrivateLinkEndpoints", map[string]any{}); err != nil {
				return nil, err
			}
		}
		return nil, ecerrors.WithActions(ecerrors.Service("Rejected", "denied", false),
			[]ecerrors.Action{{ActionName: "ListPrivateLinkEndpoints", RequestID: "req-reject", Code: "Rejected", Message: "denied"}})
	})
	actions := runDedupeRejectionBinding(t, "rejection", dedupeProbeCaller{response: map[string]any{}}, &Result{}, "prior-calls")
	if len(actions) != 3 {
		t.Fatalf("prior call records lost: got %d want 3: %#v", len(actions), actions)
	}
	for _, prior := range actions[:2] {
		if prior.ActionName != "ListPrivateLinkEndpoints" || prior.RequestID != "" {
			t.Fatalf("prior call record changed: %#v", actions)
		}
	}
	if actions[2].RequestID != "req-reject" || actions[2].Code != "Rejected" {
		t.Fatalf("rejection action lost: %#v", actions)
	}
}

func TestBeforeHookRejectionKeepsEarlierBindingRecords(t *testing.T) {
	spechooks.RegisterBeforeOperation("engine-dedupe-probe", "history", "reject-only", func(ctx context.Context, caller spechooks.OperationCaller, request map[string]any) (map[string]any, error) {
		return nil, ecerrors.WithActions(ecerrors.Service("Rejected", "denied", false),
			[]ecerrors.Action{{ActionName: "ListPrivateLinkEndpoints"}})
	})
	result := &Result{Actions: []ecerrors.Action{
		{ActionName: "ListPrivateLinkEndpoints"},
		{ActionName: "ListPrivateLinkEndpoints"},
	}}
	actions := runDedupeRejectionBinding(t, "history", dedupeProbeCaller{response: map[string]any{}}, result, "reject-only")
	if len(actions) != 3 {
		t.Fatalf("earlier binding call records lost: got %d want 3: %#v", len(actions), actions)
	}
	if len(result.Actions) != 2 {
		t.Fatalf("result.Actions mutated: %#v", result.Actions)
	}
}

func TestBeforeHookRejectionDedupesSameHookAction(t *testing.T) {
	spechooks.RegisterBeforeOperation("engine-dedupe-probe", "same-hook", "record-and-reject", func(ctx context.Context, caller spechooks.OperationCaller, request map[string]any) (map[string]any, error) {
		response, err := caller.CallRaw(ctx, "ListPrivateLinkEndpoints", map[string]any{})
		if err != nil {
			return nil, err
		}
		requestID, _ := response["RequestId"].(string)
		return nil, ecerrors.WithActions(ecerrors.Service("DependencyViolation", "not empty", false),
			[]ecerrors.Action{{ActionName: "ListPrivateLinkEndpoints", RequestID: requestID}})
	})
	actions := runDedupeRejectionBinding(t, "same-hook", dedupeProbeCaller{response: map[string]any{"RequestId": "req-list"}}, &Result{}, "record-and-reject")
	if len(actions) != 1 || actions[0].RequestID != "req-list" || actions[0].ActionName != "ListPrivateLinkEndpoints" {
		t.Fatalf("same-hook rejection action must survive exactly once: %#v", actions)
	}
}

func TestBeforeHookRejectionKeepsEarlierHookRecords(t *testing.T) {
	spechooks.RegisterBeforeOperation("engine-dedupe-probe", "cross-hook", "prior-success", func(ctx context.Context, caller spechooks.OperationCaller, request map[string]any) (map[string]any, error) {
		if _, err := caller.CallRaw(ctx, "ListPrivateLinkEndpoints", map[string]any{}); err != nil {
			return nil, err
		}
		return request, nil
	})
	spechooks.RegisterBeforeOperation("engine-dedupe-probe", "cross-hook", "reject-only", func(ctx context.Context, caller spechooks.OperationCaller, request map[string]any) (map[string]any, error) {
		return nil, ecerrors.WithActions(ecerrors.Service("Rejected", "denied", false),
			[]ecerrors.Action{{ActionName: "ListPrivateLinkEndpoints"}})
	})
	result := &Result{}
	actions := runDedupeRejectionBinding(t, "cross-hook", dedupeProbeCaller{response: map[string]any{}}, result, "prior-success", "reject-only")
	if len(actions) != 2 {
		t.Fatalf("earlier hook call record lost: got %d want 2: %#v", len(actions), actions)
	}
	for _, action := range actions {
		if action.ActionName != "ListPrivateLinkEndpoints" || action.RequestID != "" {
			t.Fatalf("earlier hook call record changed: %#v", actions)
		}
	}
	if len(result.Actions) != 0 {
		t.Fatalf("result.Actions mutated: %#v", result.Actions)
	}
}

func TestBeforeHookRejectionDedupesOnlyFailingHookRecords(t *testing.T) {
	spechooks.RegisterBeforeOperation("engine-dedupe-probe", "cross-hook-scope", "prior-success", func(ctx context.Context, caller spechooks.OperationCaller, request map[string]any) (map[string]any, error) {
		for _, operation := range []string{"ListPrivateLinkEndpointServices", "ListPrivateLinkEndpoints"} {
			if _, err := caller.CallRaw(ctx, operation, map[string]any{}); err != nil {
				return nil, err
			}
		}
		return request, nil
	})
	spechooks.RegisterBeforeOperation("engine-dedupe-probe", "cross-hook-scope", "record-and-reject", func(ctx context.Context, caller spechooks.OperationCaller, request map[string]any) (map[string]any, error) {
		if _, err := caller.CallRaw(ctx, "ListPrivateLinkEndpoints", map[string]any{}); err != nil {
			return nil, err
		}
		return nil, ecerrors.WithActions(ecerrors.Service("Rejected", "denied", false),
			[]ecerrors.Action{{ActionName: "ListPrivateLinkEndpoints"}})
	})
	result := &Result{}
	actions := runDedupeRejectionBinding(t, "cross-hook-scope", dedupeProbeCaller{response: map[string]any{}}, result, "prior-success", "record-and-reject")
	if len(actions) != 3 {
		t.Fatalf("failing-hook scope broken: got %d want 3: %#v", len(actions), actions)
	}
	wantOrder := []string{"ListPrivateLinkEndpointServices", "ListPrivateLinkEndpoints", "ListPrivateLinkEndpoints"}
	for index, action := range actions {
		if action.ActionName != wantOrder[index] || action.RequestID != "" {
			t.Fatalf("record order or value changed at %d: %#v", index, actions)
		}
	}
	if len(result.Actions) != 0 {
		t.Fatalf("result.Actions mutated: %#v", result.Actions)
	}
}

func TestBeforeHookUnknownHookKeepsPriorRecords(t *testing.T) {
	spechooks.RegisterBeforeOperation("engine-dedupe-probe", "unknown-hook", "prior-calls", func(ctx context.Context, caller spechooks.OperationCaller, request map[string]any) (map[string]any, error) {
		for attempt := 0; attempt < 2; attempt++ {
			if _, err := caller.CallRaw(ctx, "ListPrivateLinkEndpoints", map[string]any{}); err != nil {
				return nil, err
			}
		}
		return request, nil
	})
	binding := spec.Binding{
		API:   "DeletePrivateLinkEndpointService",
		Hooks: spec.BindingHooks{Before: []string{"prior-calls", "missing-hook"}, RecordAPICalls: true},
	}
	result := &Result{}
	err := runDedupeBinding(t, "unknown-hook", dedupeProbeCaller{response: map[string]any{}}, result, binding)
	var appErr *ecerrors.AppError
	if !stderrors.As(err, &appErr) {
		t.Fatalf("expected AppError rejection, got %v", err)
	}
	if appErr.Payload().Code != "UnknownHook" {
		t.Fatalf("unknown hook rejection code changed: %s", appErr.Payload().Code)
	}
	actions := appErr.Actions()
	if len(actions) != 2 {
		t.Fatalf("prior hook records lost: got %d want 2: %#v", len(actions), actions)
	}
	for _, action := range actions {
		if action.ActionName != "ListPrivateLinkEndpoints" || action.RequestID != "" {
			t.Fatalf("prior hook record changed: %#v", actions)
		}
	}
	if len(result.Actions) != 0 {
		t.Fatalf("result.Actions mutated: %#v", result.Actions)
	}
}

func TestBeforeHookRejectionWithoutRecordAPICallsReturnsErrorUnchanged(t *testing.T) {
	rejection := ecerrors.Service("Rejected", "denied", false)
	calls := 0
	spechooks.RegisterBeforeOperation("engine-dedupe-probe", "record-off", "record-and-reject", func(ctx context.Context, caller spechooks.OperationCaller, request map[string]any) (map[string]any, error) {
		if _, err := caller.CallRaw(ctx, "ListPrivateLinkEndpoints", map[string]any{}); err != nil {
			return nil, err
		}
		calls++
		return nil, rejection
	})
	binding := spec.Binding{
		API:   "DeletePrivateLinkEndpointService",
		Hooks: spec.BindingHooks{Before: []string{"record-and-reject"}, RecordAPICalls: false},
	}
	result := &Result{}
	err := runDedupeBinding(t, "record-off", dedupeProbeCaller{response: map[string]any{"RequestId": "req-list"}}, result, binding)
	if err != rejection {
		t.Fatalf("RecordAPICalls=false must return the hook error unchanged: %v", err)
	}
	if calls != 1 {
		t.Fatalf("hook did not run before rejection: calls=%d", calls)
	}
	if actions := rejection.Actions(); len(actions) != 0 {
		t.Fatalf("RecordAPICalls=false attached actions: %#v", actions)
	}
	if len(result.Actions) != 0 {
		t.Fatalf("result.Actions mutated: %#v", result.Actions)
	}
}

func TestBeforeHookPureInputRejectionWithRecordAPICallsReportsNoSyntheticAction(t *testing.T) {
	rejection := ecerrors.Client("PureInputRejected", "rejected before any cloud call")
	spechooks.RegisterBeforeOperation("engine-dedupe-probe", "pure-input", "reject-before-call", func(context.Context, spechooks.OperationCaller, map[string]any) (map[string]any, error) {
		return nil, rejection
	})
	binding := spec.Binding{
		API:   "UpdateStorageDomainRoutingRule",
		Hooks: spec.BindingHooks{Before: []string{"reject-before-call"}, RecordAPICalls: true},
	}
	result := &Result{}
	err := runDedupeBinding(t, "pure-input", dedupeProbeCaller{response: map[string]any{"RequestId": "req-none"}}, result, binding)
	if err != rejection {
		t.Fatalf("pure-input rejection must return the hook error unchanged: %v", err)
	}
	if actions := rejection.Actions(); len(actions) != 0 {
		t.Fatalf("rejection must not carry actions: %#v", actions)
	}
	if len(result.Actions) != 0 {
		t.Fatalf("result.Actions mutated: %#v", result.Actions)
	}
}

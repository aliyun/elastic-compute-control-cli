package engine

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/spec"
	spechooks "github.com/aliyun/elastic-compute-control-cli/specs"
)

func TestRequireAnyBindingInputMatchesRequestPrefixAndExpressions(t *testing.T) {
	ctx := ExecutionContext{Input: map[string]any{
		"raw":   []string{"DryRun=true"},
		"items": []string{"sg-a"},
	}}

	cases := []struct {
		name       string
		requireAny []spec.Requirement
		request    map[string]any
	}{
		{
			name:       "request prefix",
			requireAny: []spec.Requirement{{Request: "Tag"}},
			request:    map[string]any{"Tag.1.Key": "env"},
		},
		{
			name:       "raw expression",
			requireAny: []spec.Requirement{{Raw: "$.raw"}},
			request:    map[string]any{},
		},
		{
			name:       "each expression",
			requireAny: []spec.Requirement{{Each: "$.items"}},
			request:    map[string]any{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := requireAnyBindingInput(spec.Binding{RequireAny: tc.requireAny}, tc.request, ctx)
			if err != nil {
				t.Fatalf("requireAnyBindingInput: %v", err)
			}
		})
	}
}

func TestConditionSpecifiedMatchesExplicitEmptyInput(t *testing.T) {
	ctx := ExecutionContext{Input: map[string]any{"ram_role": ""}}
	matched, err := conditionMatches("specified(input.ram_role) && !has(input.ram_role)", ctx)
	if err != nil {
		t.Fatalf("conditionMatches: %v", err)
	}
	if !matched {
		t.Fatal("specified empty input should match detach condition")
	}

	matched, err = conditionMatches("specified(input.key_pair)", ctx)
	if err != nil {
		t.Fatalf("conditionMatches omitted key: %v", err)
	}
	if matched {
		t.Fatal("omitted input should not match specified()")
	}
}

func TestConditionMatchesStartsWith(t *testing.T) {
	ctx := ExecutionContext{Input: map[string]any{
		"target":  "lt-web",
		"targets": []string{"web-lt", "lt-id"},
	}}

	matched, err := conditionMatches(`starts_with(input.target,"lt-")`, ctx)
	if err != nil {
		t.Fatalf("conditionMatches starts_with: %v", err)
	}
	if !matched {
		t.Fatal("starts_with should match scalar target")
	}

	matched, err = conditionMatches(`starts_with(input.targets,"lt-")`, ctx)
	if err != nil {
		t.Fatalf("conditionMatches starts_with list: %v", err)
	}
	if !matched {
		t.Fatal("starts_with should match one list item")
	}

	matched, err = conditionMatches(`starts_with(input.target,"pl-")`, ctx)
	if err != nil {
		t.Fatalf("conditionMatches starts_with miss: %v", err)
	}
	if matched {
		t.Fatal("starts_with should not match different prefix")
	}
}

func TestExecuteOperationCallMapsSingleProbeResult(t *testing.T) {
	resource := fakeVPCSpecForEngine(t)
	resource.Operations["call_get"] = spec.Operation{
		Call: spec.OperationCall{
			Probe:    "list",
			IDs:      []string{"$.id"},
			NotFound: "error",
		},
		Emit: "vpc_from_probe",
	}
	caller := &fakeCaller{responses: []map[string]any{{
		"RequestId":  "req-list",
		"TotalCount": 1,
		"Vpcs": map[string]any{"Vpc": []any{map[string]any{
			"VpcId":     "vpc-1",
			"VpcName":   "prod",
			"CidrBlock": "10.0.0.0/16",
			"Status":    "Available",
			"RegionId":  "cn-beijing",
		}}},
	}}}

	result, err := NewExecutor(resource, caller).Execute(context.Background(), Request{
		Action:  "call_get",
		Input:   map[string]any{"id": "vpc-1", "limit": 1, "page": 1},
		Context: map[string]any{"region": "cn-beijing"},
	})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if result.ID != "vpc-1" || result.Item["name"] != "prod" || result.Total != 1 || !result.HasTotal || result.RequestID != "req-list" {
		t.Fatalf("result = %#v", result)
	}
	if len(caller.calls) != 1 || !reflect.DeepEqual(caller.calls[0].request["VpcId"], []string{"vpc-1"}) {
		t.Fatalf("calls = %#v", caller.calls)
	}
}

func TestExecuteOperationCallReturnsNotFoundForEmptyRequiredProbe(t *testing.T) {
	resource := fakeVPCSpecForEngine(t)
	resource.Operations["call_get"] = spec.Operation{
		Call: spec.OperationCall{
			Probe:    "list",
			IDs:      []string{"$.id"},
			NotFound: "error",
		},
	}
	caller := &fakeCaller{responses: []map[string]any{{
		"RequestId":  "req-list",
		"TotalCount": 0,
		"Vpcs":       map[string]any{"Vpc": []any{}},
	}}}

	_, err := NewExecutor(resource, caller).Execute(context.Background(), Request{
		Action:  "call_get",
		Input:   map[string]any{"id": "vpc-missing", "limit": 1, "page": 1},
		Context: map[string]any{"region": "cn-beijing"},
	})
	if err == nil || !strings.Contains(err.Error(), "NotFound") {
		t.Fatalf("err = %v, want NotFound", err)
	}
}

func TestExecuteWorkflowCanTreatProviderNotFoundAsEmptyProbe(t *testing.T) {
	resource, err := spec.Load([]byte(`
schema_version: 2
product: example
resource: config
kind: regional
identity:
  field: id
  output_root:
    one: config
    many: configs
schema:
  fields:
    id:
      type: string
probes:
  detail:
    api: GetConfig
    response:
      item: $
      id: $.id
      fields:
        id: $.id
waiters:
  config_present:
    probe: detail
    target: present
    interval: 1ms
    timeout: 50ms
bindings:
  create:
    api: CreateConfig
    wait: config_present
operations:
  update:
    input:
      fields:
        - id:
            required: true
    workflow:
      - probe: detail
        as: existing
        not_found: empty
      - binding: create
        unless: has(context.existing)
`))
	if err != nil {
		t.Fatal(err)
	}
	caller := &fakeCaller{
		errors: []error{
			ecerrors.NotFound("NotFound", "config does not exist"),
			nil,
			ecerrors.NotFound("NotFound", "config is not visible yet"),
			nil,
		},
		responses: []map[string]any{
			{"request_id": "req-create"},
			{"id": "config-1"},
		},
	}

	result, err := NewExecutor(resource, caller).Execute(context.Background(), Request{
		Action: "update",
		Input:  map[string]any{"id": "config-1"},
	})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if len(caller.calls) != 4 ||
		caller.calls[0].operation != "GetConfig" ||
		caller.calls[1].operation != "CreateConfig" ||
		caller.calls[2].operation != "GetConfig" ||
		caller.calls[3].operation != "GetConfig" {
		t.Fatalf("calls = %#v", caller.calls)
	}
	if len(result.Actions) != 4 ||
		result.Actions[0].ActionName != "GetConfig" ||
		result.Actions[1].ActionName != "CreateConfig" ||
		result.Actions[2].ActionName != "GetConfig" ||
		result.Actions[3].ActionName != "GetConfig" {
		t.Fatalf("actions = %#v", result.Actions)
	}
}

func TestExecuteWorkflowCarriesProbeExtraFields(t *testing.T) {
	loaded, err := spec.Load([]byte(`
schema_version: 2
product: rg
resource: group
kind: regional
identity:
  field: id
  output_root:
    one: group
    many: groups
schema:
  fields:
    id:
      type: string
probes:
  list:
    api: ListResourceGroupsWithAuthDetails
    response:
      items: $.ResourceGroups
      total: $.TotalCount
      request_id: $.RequestId
      id: $.Id
      fields:
        id: $.Id
      extra_fields:
        auth_details: $.AuthDetails
operations:
  list:
    workflow:
      - probe: list
        many: true
`))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := spec.Validate(loaded); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	caller := &fakeCaller{responses: []map[string]any{{
		"RequestId":  "req-list",
		"TotalCount": 1,
		"ResourceGroups": []any{
			map[string]any{"Id": "rg-123"},
		},
		"AuthDetails": []any{
			map[string]any{"AccountScopeAuth": true},
		},
	}}}

	result, err := NewExecutor(loaded, caller).Execute(context.Background(), Request{Action: "list"})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if len(result.Items) != 1 || result.Items[0]["id"] != "rg-123" {
		t.Fatalf("items = %#v", result.Items)
	}
	authDetails, _ := result.Extra["auth_details"].([]any)
	if len(authDetails) != 1 {
		t.Fatalf("auth_details = %#v; result=%#v", result.Extra["auth_details"], result)
	}
	first, _ := authDetails[0].(map[string]any)
	if first["account_scope_auth"] != true {
		t.Fatalf("auth detail = %#v", first)
	}
}

func TestRequireAnyBindingInputRejectsMissingValues(t *testing.T) {
	err := requireAnyBindingInput(spec.Binding{
		RequireAny: []spec.Requirement{
			{Request: "Tag"},
			{Raw: "$.raw"},
			{Each: "$.items"},
		},
	}, map[string]any{"Tag.1.Key": ""}, ExecutionContext{Input: map[string]any{}})
	if err == nil || !strings.Contains(err.Error(), "MissingParameter") {
		t.Fatalf("err = %v, want MissingParameter", err)
	}
}

func TestShouldRunAndShouldSkipEvaluateConditions(t *testing.T) {
	ctx := ExecutionContext{Input: map[string]any{
		"status":  "running",
		"enabled": true,
		"tags":    []string{"env"},
	}}

	run, err := ShouldRun(`input.status == "running"`, []string{"input.missing", "input.tags"}, ctx)
	if err != nil || !run {
		t.Fatalf("ShouldRun = %v, %v; want true nil", run, err)
	}
	run, err = ShouldRun(`input.status != "running"`, nil, ctx)
	if err != nil || run {
		t.Fatalf("ShouldRun mismatch = %v, %v; want false nil", run, err)
	}
	run, err = ShouldRun("", []string{"input.missing"}, ctx)
	if err != nil || run {
		t.Fatalf("ShouldRun when_any missing = %v, %v; want false nil", run, err)
	}

	skip, err := ShouldSkip("input.enabled", ctx)
	if err != nil || !skip {
		t.Fatalf("ShouldSkip = %v, %v; want true nil", skip, err)
	}
	skip, err = ShouldSkip("", ctx)
	if err != nil || skip {
		t.Fatalf("ShouldSkip empty = %v, %v; want false nil", skip, err)
	}
}

func TestRequireAllBindingInputMatchesRequirementKinds(t *testing.T) {
	ctx := ExecutionContext{Input: map[string]any{
		"raw":   "value",
		"items": []string{"one"},
	}}
	binding := spec.Binding{RequireAll: []spec.Requirement{
		{Request: "Tag"},
		{Raw: "$.raw"},
		{Each: "$.items"},
	}}
	if err := requireAllBindingInput(binding, map[string]any{"Tag.1.Key": "env"}, ctx); err != nil {
		t.Fatalf("requireAllBindingInput valid input: %v", err)
	}
	if err := requireAllBindingInput(binding, map[string]any{"Tag.1.Key": "env"}, ExecutionContext{Input: map[string]any{}}); err == nil {
		t.Fatal("requireAllBindingInput missing expressions returned nil error")
	}
	if requirementMatches(spec.Requirement{}, nil, ctx) {
		t.Fatal("empty requirement should not match")
	}
}

func TestBindingEachItemsResolvesListsAndEmptyValues(t *testing.T) {
	ctx := ExecutionContext{Input: map[string]any{
		"items": []string{"one", "two"},
		"empty": []string{},
	}}
	got, err := bindingEachItems("$.items", ctx)
	if err != nil {
		t.Fatalf("bindingEachItems: %v", err)
	}
	if len(got) != 2 || got[0] != "one" || got[1] != "two" {
		t.Fatalf("bindingEachItems = %#v", got)
	}
	got, err = bindingEachItems("$.empty", ctx)
	if err != nil || got != nil {
		t.Fatalf("bindingEachItems empty = %#v, %v; want nil nil", got, err)
	}
}

func TestMergeProbeResultMergesNonEmptyFields(t *testing.T) {
	result := Result{
		Item:      map[string]any{"name": "old"},
		Extra:     map[string]any{"kept": "value"},
		RequestID: "",
	}
	mergeProbeResult(&result, ProbeResult{
		Items: []map[string]any{{"id": "i-1", "name": "new", "empty": ""}},
		Extra: map[string]any{"added": "extra", "blank": ""},
		Total: 1, NextToken: "token-2", RequestID: "req-1",
	})

	if result.ID != "i-1" || result.Item["name"] != "new" || result.Item["empty"] != nil {
		t.Fatalf("merged item = %#v id=%q", result.Item, result.ID)
	}
	if result.Extra["kept"] != "value" || result.Extra["added"] != "extra" || result.Extra["blank"] != nil {
		t.Fatalf("merged extra = %#v", result.Extra)
	}
	if result.NextToken != "token-2" || result.RequestID != "req-1" {
		t.Fatalf("merged metadata next=%q request=%q", result.NextToken, result.RequestID)
	}
}

func TestMergeProbeResultInitializesMapsAndIgnoresEmptyInputs(t *testing.T) {
	var result Result
	mergeResultExtra(&result, map[string]any{})
	if result.Extra != nil {
		t.Fatalf("empty extra initialized map: %#v", result.Extra)
	}

	mergeProbeResult(&result, ProbeResult{Extra: map[string]any{"added": "extra"}})
	if result.Extra["added"] != "extra" {
		t.Fatalf("extra = %#v", result.Extra)
	}
	mergeProbeResult(&result, ProbeResult{})
	if result.Item != nil {
		t.Fatalf("empty probe initialized item: %#v", result.Item)
	}
}

func TestAuthoritativeMergeDropsMissingDeclaredFields(t *testing.T) {
	probe := spec.Probe{Response: spec.ProbeResponse{
		ID: "$.BuildRecordId",
		Fields: map[string]spec.ProbeField{
			"id":     {Path: "$.BuildRecordId"},
			"status": {Path: "$.Status"},
			"image":  {Path: "$.Image"},
		},
	}}
	cases := []struct {
		name  string
		items []map[string]any
		want  map[string]any
	}{
		{
			name:  "missing",
			items: []map[string]any{{"id": "uuid-1"}},
			want:  map[string]any{"id": "uuid-1", "build_status": "SUCCESS"},
		},
		{
			name:  "empty",
			items: []map[string]any{{"id": "uuid-1", "status": ""}},
			want:  map[string]any{"id": "uuid-1", "build_status": "SUCCESS"},
		},
		{
			name:  "returned",
			items: []map[string]any{{"id": "uuid-1", "status": "FAILED"}},
			want:  map[string]any{"id": "uuid-1", "status": "FAILED", "build_status": "SUCCESS"},
		},
		{
			name:  "no items",
			items: nil,
			want:  map[string]any{"build_status": "SUCCESS"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			result := Result{Item: map[string]any{
				"id":           "uuid-1",
				"status":       "terminal",
				"build_status": "SUCCESS",
			}}
			probeResult := ProbeResult{Items: tc.items}
			mergeProbeResult(&result, probeResult)
			applyAuthoritativeProbeFields(&result, probeResult, probe)
			if !reflect.DeepEqual(result.Item, tc.want) {
				t.Fatalf("item = %#v, want %#v", result.Item, tc.want)
			}
		})
	}
}

func TestApplyAuthoritativeProbeFieldsCoversIDAndStateDeclarations(t *testing.T) {
	probe := spec.Probe{Response: spec.ProbeResponse{ID: "$.BuildRecordId", State: "$.Status"}}
	result := Result{Item: map[string]any{
		"id":           "uuid-1",
		"status":       "terminal",
		"build_status": "SUCCESS",
	}}
	applyAuthoritativeProbeFields(&result, ProbeResult{Items: []map[string]any{{"build_status": "SUCCESS"}}}, probe)
	if !reflect.DeepEqual(result.Item, map[string]any{"build_status": "SUCCESS"}) {
		t.Fatalf("item = %#v, want only undeclared build_status", result.Item)
	}

	empty := Result{}
	applyAuthoritativeProbeFields(&empty, ProbeResult{}, probe)
	if empty.Item != nil {
		t.Fatalf("nil item initialized: %#v", empty.Item)
	}
}

func TestAppendWorkflowProbeResultAppendsItemsAndTotals(t *testing.T) {
	result := Result{
		Items:     []map[string]any{{"id": "lt-1"}},
		Extra:     map[string]any{"kept": "value"},
		Total:     1,
		HasTotal:  true,
		RequestID: "req-1",
	}

	appendWorkflowProbeResult(&result, ProbeResult{
		Items:     []map[string]any{{"id": "lt-2"}},
		Extra:     map[string]any{"added": "extra"},
		Total:     1,
		HasTotal:  true,
		NextToken: "token-2",
		RequestID: "req-2",
	})

	if len(result.Items) != 2 || result.Items[0]["id"] != "lt-1" || result.Items[1]["id"] != "lt-2" {
		t.Fatalf("items = %#v", result.Items)
	}
	if result.Total != 2 || !result.HasTotal || result.NextToken != "token-2" || result.RequestID != "req-1" {
		t.Fatalf("metadata total=%d hasTotal=%t next=%q request=%q", result.Total, result.HasTotal, result.NextToken, result.RequestID)
	}
	if result.Extra["kept"] != "value" || result.Extra["added"] != "extra" {
		t.Fatalf("extra = %#v", result.Extra)
	}
}

func TestProbeConversionHelpersCoverSupportedTypes(t *testing.T) {
	mapping, err := stringRequestMapping(map[string]any{"Name": "$.name"})
	if err != nil || mapping["Name"] != "$.name" {
		t.Fatalf("stringRequestMapping = %#v err=%v", mapping, err)
	}
	if _, err := stringRequestMapping(map[string]any{"Name": 1}); err == nil {
		t.Fatal("stringRequestMapping accepted non-string value")
	}

	if got := anySlice([]map[string]any{{"id": "i-1"}}); len(got) != 1 {
		t.Fatalf("anySlice map slice = %#v", got)
	}
	if got := anySlice("bad"); got != nil {
		t.Fatalf("anySlice unsupported = %#v", got)
	}

	for _, value := range []any{int8(1), int16(2), int32(3), int64(4), uint(5), uint8(6), uint16(7), uint32(8), uint64(9), float32(10), float64(11), "12"} {
		if got := intValue(value); got == 0 {
			t.Fatalf("intValue(%#v) = 0", value)
		}
	}
	if got := intValue(false); got != 0 {
		t.Fatalf("intValue unsupported = %d", got)
	}
	if !isASCIIDigit('5') || isASCIIDigit('x') {
		t.Fatal("isASCIIDigit returned unexpected result")
	}
}

func TestExceptStringsExcludesRightSide(t *testing.T) {
	got := exceptStrings([]string{"id", "name", "status"}, []string{"name"})
	if !reflect.DeepEqual(got, []string{"id", "status"}) {
		t.Fatalf("exceptStrings = %#v", got)
	}
}

func TestExecuteWorkflowRoutesStepsByConditions(t *testing.T) {
	loaded, err := spec.Load([]byte(`
schema_version: 2
product: demo
resource: widget
kind: regional
identity:
  field: id
  output_root:
    one: widget
    many: widgets
schema:
  fields:
    id:
      type: string
    name:
      type: string
    direction:
      type: string
bindings:
  update_ingress:
    api: UpdateIngress
    request:
      WidgetId: $.id
      Name: $.name
    request_id_from: $.RequestId
  update_egress:
    api: UpdateEgress
    request:
      WidgetId: $.id
      Name: $.name
    request_id_from: $.RequestId
probes:
  attribute:
    api: DescribeWidget
    request:
      WidgetId: $.id
    response:
      item: $
      request_id: $.RequestId
      id: $.WidgetId
      fields:
        id: $.WidgetId
        name: $.Name
operations:
  update:
    examples:
      - ecctl widget update <id>
    input:
      fields: [id, name, direction]
    workflow:
      - binding: update_ingress
        unless: input.direction == egress
        when_any: [input.name]
      - binding: update_egress
        when: input.direction == egress
        when_any: [input.name]
      - probe: attribute
        ids:
          - $input.id
        as: final
`))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err := spec.Validate(loaded); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	caller := &fakeCaller{responses: []map[string]any{
		{"RequestId": "req-egress"},
		{"RequestId": "req-get", "WidgetId": "w-1", "Name": "web"},
	}}

	result, err := NewExecutor(loaded, caller).Execute(context.Background(), Request{
		Action: "update",
		Input: map[string]any{
			"id":        "w-1",
			"name":      "web",
			"direction": "egress",
		},
	})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if len(caller.calls) != 2 || caller.calls[0].operation != "UpdateEgress" || caller.calls[1].operation != "DescribeWidget" {
		t.Fatalf("calls = %#v", caller.calls)
	}
	if result.Item["id"] != "w-1" || result.Item["name"] != "web" {
		t.Fatalf("result = %#v", result)
	}
	if final, ok := result.Captures["final"]; !ok || len(final.Items) != 1 || final.Items[0]["id"] != "w-1" {
		t.Fatalf("named final result = %#v", result.Captures)
	}
}

func TestApplyNamedEmitFillsVpcFromContextWithoutOverwriting(t *testing.T) {
	result := Result{Item: map[string]any{"name": "existing"}}
	ctx := ExecutionContext{
		Input:   map[string]any{"id": "input-id", "name": "prod", "cidr": "10.0.0.0/16"},
		Context: map[string]any{"id": "ctx-id", "region": "cn-beijing"},
	}

	err := applyNamedEmit(&result, "vpc_from_context", ctx)
	if err != nil {
		t.Fatalf("applyNamedEmit: %v", err)
	}
	want := map[string]any{
		"id":     "ctx-id",
		"name":   "existing",
		"cidr":   "10.0.0.0/16",
		"region": "cn-beijing",
	}
	if !reflect.DeepEqual(result.Item, want) || result.ID != "ctx-id" {
		t.Fatalf("result = %#v, want item %#v and id ctx-id", result, want)
	}
}

func TestApplyEmitMapSetsDeletedAndResolvedFields(t *testing.T) {
	result := Result{}
	ctx := ExecutionContext{Input: map[string]any{"id": "vpc-1", "name": "prod"}}

	err := applyEmit(&result, map[string]any{
		"deleted": true,
		"fields": map[string]any{
			"id":     "$.id",
			"name":   "$.name",
			"static": "literal",
			"empty":  "$.missing",
		},
	}, ctx)
	if err != nil {
		t.Fatalf("applyEmit: %v", err)
	}
	if !result.Deleted || result.ID != "vpc-1" || result.Item["static"] != "literal" {
		t.Fatalf("result = %#v", result)
	}
	if _, ok := result.Item["empty"]; ok {
		t.Fatalf("empty field should be skipped: %#v", result.Item)
	}
}

func TestApplyEmitRejectsUnsupportedName(t *testing.T) {
	err := applyNamedEmit(&Result{}, "unknown", ExecutionContext{})
	if err == nil || !strings.Contains(err.Error(), "UnsupportedEmit") {
		t.Fatalf("err = %v, want UnsupportedEmit", err)
	}
}

func TestOperationHookCallerUsesRawCallerWhenAvailable(t *testing.T) {
	caller := &fakeRawCaller{response: map[string]any{"ok": true}}

	got, err := (operationHookCaller{caller: caller}).CallRaw(context.Background(), "Describe", map[string]any{"id": "vpc-1"})
	if err != nil {
		t.Fatalf("CallRaw: %v", err)
	}
	if got["ok"] != true || len(caller.rawCalls) != 1 || len(caller.calls) != 0 {
		t.Fatalf("caller = %#v got = %#v", caller, got)
	}
}

func TestOperationHookCallerFallsBackToCall(t *testing.T) {
	caller := &fakeCaller{responses: []map[string]any{{"ok": true}}}

	got, err := (operationHookCaller{caller: caller}).CallRaw(context.Background(), "Describe", map[string]any{"id": "vpc-1"})
	if err != nil {
		t.Fatalf("CallRaw: %v", err)
	}
	if got["ok"] != true || len(caller.calls) != 1 {
		t.Fatalf("caller = %#v got = %#v", caller, got)
	}
}

func TestAppendActionCopiesAndPreservesEveryCall(t *testing.T) {
	actions := []ecerrors.Action{{ActionName: "Create", RequestID: "req-1"}}

	got := appendAction(actions, ecerrors.Action{ActionName: "Create", RequestID: "req-2"})
	if actions[0].RequestID != "req-1" {
		t.Fatalf("appendAction mutated original actions: %#v", actions)
	}
	if len(got) != 2 || got[0].RequestID != "req-1" || got[1].RequestID != "req-2" {
		t.Fatalf("appendAction = %#v", got)
	}
	got = appendAction(got, ecerrors.Action{ActionName: "Describe", RequestID: "req-3"})
	if len(got) != 3 || got[2].ActionName != "Describe" {
		t.Fatalf("appendAction second append = %#v", got)
	}
}

func TestApplyAfterErrorBindingHooksRejectsUnknownHook(t *testing.T) {
	executor := NewExecutor(spec.ResourceSpec{Product: "ecs", Resource: "instance"}, &fakeCaller{})
	raw := errors.New("raw")

	err := executor.applyAfterErrorBindingHooks(context.Background(), spec.Binding{
		Hooks: spec.BindingHooks{AfterError: []string{"missing_hook"}},
	}, map[string]any{}, raw)
	if err == nil || !strings.Contains(err.Error(), "UnknownHook") {
		t.Fatalf("err = %v, want UnknownHook", err)
	}
}

func TestAfterErrorHookRequestRetainsFieldsRemovedByBeforeHook(t *testing.T) {
	before := map[string]any{
		"PolicyName":            "my-policy",
		"VersionId":             "v1",
		"DeleteTargetVersionId": "v2",
	}
	resolved := map[string]any{
		"PolicyName": "my-policy",
		"VersionId":  "v1",
	}

	got := afterErrorHookRequest(before, resolved)
	if got["DeleteTargetVersionId"] != "v2" {
		t.Fatalf("after-error request = %#v, want removed hook metadata restored", got)
	}
	got["VersionId"] = "mutated"
	if resolved["VersionId"] != "v1" {
		t.Fatalf("afterErrorHookRequest mutated resolved request: %#v", resolved)
	}
}

type fakeRawCaller struct {
	calls    []callRecord
	rawCalls []callRecord
	response map[string]any
}

func (f *fakeRawCaller) Call(_ context.Context, operation string, request map[string]any) (map[string]any, error) {
	f.calls = append(f.calls, callRecord{operation: operation, request: request})
	return f.response, nil
}

func (f *fakeRawCaller) CallRaw(_ context.Context, operation string, request map[string]any) (map[string]any, error) {
	f.rawCalls = append(f.rawCalls, callRecord{operation: operation, request: request})
	return f.response, nil
}

type pinnedRoutingFakeCaller struct {
	routingFakeCaller
	accountID string
}

func (f *pinnedRoutingFakeCaller) PinnedAccountID() string { return f.accountID }

func TestWorkflowHookStepMergesContextAndEmits(t *testing.T) {
	spechooks.RegisterWorkflowOperation("engine-test", "hook-widget", "derive", func(_ context.Context, caller spechooks.OperationCaller, state map[string]any) (map[string]any, error) {
		input, _ := state["input"].(map[string]any)
		execContext, _ := state["context"].(map[string]any)
		if input["id"] != "w-1" || execContext["region"] != "cn-beijing" {
			t.Fatalf("state = %#v", state)
		}
		if _, err := caller.CallRaw(context.Background(), "Describe", map[string]any{"id": input["id"]}); err != nil {
			return nil, err
		}
		return map[string]any{"derived": "value"}, nil
	})
	resource := spec.ResourceSpec{Product: "engine-test", Resource: "hook-widget"}
	caller := &fakeCaller{responses: []map[string]any{{"RequestId": "req-describe"}}}
	operation := spec.Operation{Workflow: []spec.WorkflowStep{
		{Hook: "derive", When: "has(input.id)"},
		{Emit: map[string]any{"fields": map[string]any{"derived": "$context.derived"}}},
	}}
	result, err := NewExecutor(resource, caller).executeOperationWorkflow(context.Background(), Request{
		Input:   map[string]any{"id": "w-1"},
		Context: map[string]any{"region": "cn-beijing"},
	}, operation)
	if err != nil {
		t.Fatalf("workflow hook: %v", err)
	}
	if result.Item["derived"] != "value" {
		t.Fatalf("result = %#v", result)
	}
	if len(result.Actions) != 1 || result.Actions[0].ActionName != "Describe" {
		t.Fatalf("actions = %#v", result.Actions)
	}
}

func TestWorkflowHookStepSkippedWhenConditionFalse(t *testing.T) {
	spechooks.RegisterWorkflowOperation("engine-test", "hook-skip", "derive", func(_ context.Context, _ spechooks.OperationCaller, _ map[string]any) (map[string]any, error) {
		t.Fatal("hook must not run when the when condition is false")
		return nil, nil
	})
	resource := spec.ResourceSpec{Product: "engine-test", Resource: "hook-skip"}
	operation := spec.Operation{Workflow: []spec.WorkflowStep{{Hook: "derive", When: "has(input.option)"}}}
	if _, err := NewExecutor(resource, &fakeCaller{}).executeOperationWorkflow(context.Background(), Request{Input: map[string]any{}}, operation); err != nil {
		t.Fatalf("workflow: %v", err)
	}
}

func TestWorkflowHookStepUnknownHookFails(t *testing.T) {
	resource := spec.ResourceSpec{Product: "engine-test", Resource: "hook-unknown"}
	operation := spec.Operation{Workflow: []spec.WorkflowStep{{Hook: "missing"}}}
	_, err := NewExecutor(resource, &fakeCaller{}).executeOperationWorkflow(context.Background(), Request{}, operation)
	if err == nil || !strings.Contains(err.Error(), "UnknownHook") {
		t.Fatalf("err = %v, want UnknownHook", err)
	}
}

func TestWaiterFailureAndTimeoutKeepDetailField(t *testing.T) {
	resource := spec.ResourceSpec{
		Waiters: map[string]spec.Waiter{"wait": {
			Probe: "detail", Target: "READY", Interval: "1s", Timeout: "1s",
			Failure: spec.WaiterFailure{States: []string{"FAILED"}, DetailField: "id"},
		}},
		Probes: map[string]spec.Probe{"detail": {API: "GetWidget", Response: spec.ProbeResponse{
			Item: "$", RequestID: "$.RequestId", ID: "$.WidgetId", State: "$.Status",
		}}},
	}
	for _, tc := range []struct {
		name  string
		state string
		code  string
	}{
		{"failure", "FAILED", "WaitFailed"},
		{"timeout", "RUNNING", "WaitTimeout"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			restore := SetTimeScaleForTest(0.01)
			defer restore()
			observation := map[string]any{"RequestId": "req-get", "WidgetId": "w-1", "Status": tc.state}
			caller := &fakeCaller{responses: []map[string]any{observation, observation, observation}}
			_, err := NewExecutor(resource, caller).wait(context.Background(), Request{}, "wait", ExecutionContext{}, []string{"w-1"})
			var app *ecerrors.AppError
			if !errors.As(err, &app) || app.Payload().Code != tc.code || app.Payload().Detail != "w-1" {
				t.Fatalf("err = %#v, want %s with detail w-1", err, tc.code)
			}
			actions := app.Actions()
			if len(actions) == 0 || actions[0].ActionName != "GetWidget" || actions[0].RequestID != "req-get" {
				t.Fatalf("actions = %#v, want GetWidget req-get", actions)
			}
		})
	}
}

func TestWorkflowHookStepErrorPreservesResultAndActions(t *testing.T) {
	spechooks.RegisterWorkflowOperation("engine-test", "hook-fail", "derive", func(_ context.Context, caller spechooks.OperationCaller, _ map[string]any) (map[string]any, error) {
		if _, err := caller.CallRaw(context.Background(), "Describe", map[string]any{}); err != nil {
			return nil, err
		}
		failure := ecerrors.Service("CleanupFailed", "cleanup failed", false,
			ecerrors.WithActionsOption(ecerrors.Action{ActionName: "Delete", Code: "AccessDenied", RequestID: "req-denied"}))
		return map[string]any{"derived": "partial"}, failure
	})
	resource := spec.ResourceSpec{Product: "engine-test", Resource: "hook-fail"}
	caller := &fakeCaller{responses: []map[string]any{{"RequestId": "req-describe"}}}
	operation := spec.Operation{Workflow: []spec.WorkflowStep{
		{Emit: map[string]any{"fields": map[string]any{"id": "$input.id"}}},
		{Hook: "derive"},
		{Emit: map[string]any{"fields": map[string]any{"derived": "$context.derived"}}},
	}}
	result, err := NewExecutor(resource, caller).executeOperationWorkflow(context.Background(), Request{Input: map[string]any{"id": "w-1"}}, operation)
	if err == nil {
		t.Fatal("hook failure must propagate")
	}
	if result.Item["id"] != "w-1" {
		t.Fatalf("partial result lost: %#v", result)
	}
	if _, ok := result.Item["derived"]; ok {
		t.Fatalf("emit after a failed hook must not run: %#v", result.Item)
	}
	actions := actionsFromError(err, "derive")
	if len(actions) != 2 || actions[0].ActionName != "Describe" || actions[1].ActionName != "Delete" || actions[1].Code != "AccessDenied" {
		t.Fatalf("actions = %#v", actions)
	}
}

func TestOperationHookCallerProductRoutingAndPin(t *testing.T) {
	caller := &pinnedRoutingFakeCaller{accountID: "1234567890"}
	caller.responses = []map[string]any{{"RequestId": "req-oss"}}
	hookCaller := operationHookCaller{caller: caller}
	response, err := hookCaller.CallProduct(context.Background(), "oss", "GetBucketInfo", map[string]any{"Bucket": "bucket"})
	if err != nil {
		t.Fatalf("CallProduct: %v", err)
	}
	if response["RequestId"] != "req-oss" || len(caller.routes) != 1 || caller.routes[0] != "oss|" {
		t.Fatalf("response = %#v routes = %#v", response, caller.routes)
	}
	if hookCaller.PinnedAccountID() != "1234567890" {
		t.Fatalf("PinnedAccountID = %q", hookCaller.PinnedAccountID())
	}
	var actions []ecerrors.Action
	recording := operationHookCaller{caller: caller, actions: &actions}
	if _, err := recording.CallProduct(context.Background(), "oss", "DeleteBucket", map[string]any{"Bucket": "bucket"}); err != nil {
		t.Fatalf("CallProduct: %v", err)
	}
	if len(actions) != 1 || actions[0].ActionName != "DeleteBucket" {
		t.Fatalf("actions = %#v", actions)
	}
	if (operationHookCaller{caller: &fakeCaller{}}).PinnedAccountID() != "" {
		t.Fatal("unpinned caller must report an empty account")
	}
	if _, err := (operationHookCaller{caller: &fakeCaller{}}).CallProduct(context.Background(), "oss", "GetBucketInfo", nil); err == nil || !strings.Contains(err.Error(), "UnsupportedProductRouting") {
		t.Fatalf("err = %v, want UnsupportedProductRouting", err)
	}
}

type failingRoutingFakeCaller struct {
	fakeCaller
}

func (f *failingRoutingFakeCaller) CallerForProduct(string, string) (Caller, error) {
	return nil, ecerrors.Client("RouteUnavailable", "oss routing unavailable")
}

func TestOperationHookCallerProductRoutingError(t *testing.T) {
	hookCaller := operationHookCaller{caller: &failingRoutingFakeCaller{}}
	if _, err := hookCaller.CallProduct(context.Background(), "oss", "GetBucketInfo", nil); err == nil || !strings.Contains(err.Error(), "RouteUnavailable") {
		t.Fatalf("err = %v, want routing failure propagated", err)
	}
}

func TestWorkflowHookStepSkippedOnDryRun(t *testing.T) {
	spechooks.RegisterWorkflowOperation("engine-test", "hook-dry", "derive", func(_ context.Context, _ spechooks.OperationCaller, _ map[string]any) (map[string]any, error) {
		t.Fatal("hook must not run for dry-run results")
		return nil, nil
	})
	resource := spec.ResourceSpec{
		Product:  "engine-test",
		Resource: "hook-dry",
		Bindings: map[string]spec.Binding{"dry_probe": {API: "Describe"}},
	}
	caller := &fakeCaller{responses: []map[string]any{{"DryRun": true}}}
	operation := spec.Operation{Workflow: []spec.WorkflowStep{{Binding: "dry_probe"}, {Hook: "derive"}}}
	result, err := NewExecutor(resource, caller).executeOperationWorkflow(context.Background(), Request{}, operation)
	if err != nil {
		t.Fatalf("workflow: %v", err)
	}
	if !result.DryRun {
		t.Fatalf("result = %#v, want dry-run signal", result)
	}
	if len(caller.calls) != 1 || caller.calls[0].operation != "Describe" {
		t.Fatalf("calls = %#v", caller.calls)
	}
}

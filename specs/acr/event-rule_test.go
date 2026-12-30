package acr

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/aliyun/elastic-compute-control-cli/pkg/engine"
	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/spec"
	spechooks "github.com/aliyun/elastic-compute-control-cli/specs"
)

func TestACREventRuleSpecIsValid(t *testing.T) {
	if _, err := spec.LoadResource("..", "acr", "event-rule"); err != nil {
		t.Fatalf("event-rule spec must be valid for catalog inclusion: %v", err)
	}
}

type eventRuleStep struct {
	response map[string]any
	err      error
}

type eventRuleCaller struct {
	steps    []eventRuleStep
	calls    []string
	requests []map[string]any
}

func (c *eventRuleCaller) CallRaw(_ context.Context, api string, request map[string]any) (map[string]any, error) {
	index := len(c.calls)
	c.calls = append(c.calls, api)
	c.requests = append(c.requests, request)
	if index >= len(c.steps) {
		return map[string]any{}, fmt.Errorf("unexpected call %d to %s", index, api)
	}
	step := c.steps[index]
	return step.response, step.err
}

func (c *eventRuleCaller) Call(ctx context.Context, api string, request map[string]any) (map[string]any, error) {
	return c.CallRaw(ctx, api, request)
}

func eventRuleNamesResponse(rules ...map[string]any) map[string]any {
	items := make([]any, 0, len(rules))
	for _, rule := range rules {
		items = append(items, rule)
	}
	return map[string]any{"RequestId": "req-list", "Code": "success", "IsSuccess": true, "RuleNames": items}
}

func eventRuleName(id, name string) map[string]any {
	return map[string]any{"RuleId": id, "RuleName": name}
}

func eventRuleHook(t *testing.T) spechooks.WorkflowHook {
	t.Helper()
	hook, ok := spechooks.WorkflowHookByName("acr", "event-rule", "find_event_rule")
	if !ok {
		t.Fatal("find_event_rule hook is missing")
	}
	return hook
}

func eventRuleBeforeHook(t *testing.T, name string) spechooks.BeforeOperation {
	t.Helper()
	hook, ok := spechooks.BeforeOperationHook("acr", "event-rule", name)
	if !ok {
		t.Fatalf("%s hook is missing", name)
	}
	return hook
}

func eventRuleAppError(t *testing.T, err error) *ecerrors.AppError {
	t.Helper()
	var appErr *ecerrors.AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("expected AppError, got %v", err)
	}
	return appErr
}

func loadEventRuleSpec(t *testing.T) spec.ResourceSpec {
	t.Helper()
	resource, err := spec.LoadResource("..", "acr", "event-rule")
	if err != nil {
		t.Fatalf("LoadResource: %v", err)
	}
	for name, waiter := range resource.Waiters {
		waiter.Interval, waiter.Timeout = "1ms", "50ms"
		resource.Waiters[name] = waiter
	}
	return resource
}

func TestFindEventRuleExactMatch(t *testing.T) {
	caller := &eventRuleCaller{steps: []eventRuleStep{
		{response: eventRuleNamesResponse(eventRuleName("crecr-other", "other"), eventRuleName("crecr-1", "target"))},
	}}
	result, err := eventRuleHook(t)(context.Background(), caller, map[string]any{"instance": "cri-1"}, []string{"crecr-1"})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if len(result.Items) != 1 || result.Items[0]["rule_id"] != "crecr-1" || result.Items[0]["rule_name"] != "target" {
		t.Fatalf("items = %#v", result.Items)
	}
	if len(result.Items[0]) != 2 {
		t.Fatalf("view must only expose rule_id/rule_name: %#v", result.Items[0])
	}
	if result.RequestID != "req-list" {
		t.Fatalf("request id = %q", result.RequestID)
	}
	if len(caller.calls) != 1 || caller.calls[0] != "ListEventCenterRuleName" {
		t.Fatalf("calls = %#v", caller.calls)
	}
	if caller.requests[0]["InstanceId"] != "cri-1" || len(caller.requests[0]) != 1 {
		t.Fatalf("list request = %#v", caller.requests[0])
	}
}

func TestFindEventRuleAbsentYieldsEmptyResult(t *testing.T) {
	caller := &eventRuleCaller{steps: []eventRuleStep{
		{response: eventRuleNamesResponse(eventRuleName("crecr-other", "other"))},
	}}
	result, err := eventRuleHook(t)(context.Background(), caller, map[string]any{"instance": "cri-1"}, []string{"crecr-1"})
	if err != nil {
		t.Fatalf("a miss must not error: %v", err)
	}
	if len(result.Items) != 0 {
		t.Fatalf("items = %#v, want empty", result.Items)
	}
}

func TestFindEventRuleEmptyTargetSkipsScan(t *testing.T) {
	caller := &eventRuleCaller{}
	result, err := eventRuleHook(t)(context.Background(), caller, map[string]any{"instance": "cri-1"}, nil)
	if err != nil || len(result.Items) != 0 {
		t.Fatalf("result = %#v err = %v", result, err)
	}
	if len(caller.calls) != 0 {
		t.Fatalf("calls = %#v, want none", caller.calls)
	}
}

func TestFindEventRuleQueryFailurePassthrough(t *testing.T) {
	for _, tc := range []struct {
		name     string
		response map[string]any
		err      error
	}{
		{"transport error", nil, errors.New("boom")},
		{"business code", map[string]any{"RequestId": "req-list", "Code": "INSTANCE_NOT_EXIST", "Message": "instance missing"}, nil},
		{"is success false", map[string]any{"RequestId": "req-list", "Code": "success", "IsSuccess": false}, nil},
		{"missing rule names", map[string]any{"RequestId": "req-list", "Code": "success", "IsSuccess": true}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			caller := &eventRuleCaller{steps: []eventRuleStep{{response: tc.response, err: tc.err}}}
			_, err := eventRuleHook(t)(context.Background(), caller, map[string]any{"instance": "cri-1"}, []string{"crecr-1"})
			if err == nil {
				t.Fatal("query failure must not be treated as absence")
			}
		})
	}
}

func TestValidateEventRuleUpdateEventConfig(t *testing.T) {
	hook := eventRuleBeforeHook(t, "validate_event_rule_update")
	for _, config := range []string{
		`{"notifyMethod":"dingding","notifyConfig":{"webhook":"https://example.com/hook","secret":"placeholder"}}`,
		`{"notifyMethod":"http","notifyConfig":{"url":"https://example.com/cb"},"notifyFilter":{}}`,
		`{"notifyMethod":"https"}`,
		`{}`,
	} {
		request := map[string]any{"InstanceId": "cri-1", "RuleId": "crecr-1", "EventConfig": config}
		resolved, err := hook(context.Background(), nil, request)
		if err != nil {
			t.Fatalf("valid config rejected: %v (%s)", err, config)
		}
		if resolved["EventConfig"] != config {
			t.Fatalf("config must pass through unchanged: %#v", resolved)
		}
	}
	for _, tc := range []struct {
		name, config, code string
	}{
		{"trailing comma", `{"notifyMethod":"dingding",}`, "InvalidEventConfig"},
		{"not json", `not-json`, "InvalidEventConfig"},
		{"json array", `[{"notifyMethod":"http"}]`, "InvalidEventConfig"},
		{"json null", `null`, "InvalidEventConfig"},
		{"json string", `"dingding"`, "InvalidEventConfig"},
		{"json number", `5`, "InvalidEventConfig"},
		{"json bool", `true`, "InvalidEventConfig"},
		{"unknown notify method", `{"notifyMethod":"sms"}`, "InvalidEventNotifyMethod"},
		{"non string notify method", `{"notifyMethod":5}`, "InvalidEventNotifyMethod"},
		{"notify config not object", `{"notifyConfig":"https://example.com"}`, "InvalidEventConfigField"},
		{"notify filter not object", `{"notifyFilter":["a"]}`, "InvalidEventConfigField"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := hook(context.Background(), nil, map[string]any{"EventConfig": tc.config})
			if code := eventRuleAppError(t, err).Payload().Code; code != tc.code {
				t.Fatalf("code = %q, want %q", code, tc.code)
			}
			if eventRuleAppError(t, err).ExitCode() != 1 {
				t.Fatalf("client validation must exit 1: %v", err)
			}
		})
	}
}

func TestValidateEventRuleUpdateWithoutEventConfigPasses(t *testing.T) {
	hook := eventRuleBeforeHook(t, "validate_event_rule_update")
	request := map[string]any{"InstanceId": "cri-1", "RuleId": "crecr-1", "RuleName": "renamed"}
	resolved, err := hook(context.Background(), nil, request)
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if resolved["RuleName"] != "renamed" || len(resolved) != len(request) {
		t.Fatalf("resolved = %#v", resolved)
	}
}

func TestRejectInvalidRecordFilter(t *testing.T) {
	hook := eventRuleBeforeHook(t, "reject_invalid_record_filter")
	for _, tc := range []struct {
		request map[string]any
		field   string
	}{
		{map[string]any{"EventType": "cr:Artifact:BuildCompleted"}, "--filter event-type"},
		{map[string]any{"RuleId": "crecr-1"}, "--filter rule-id"},
		{map[string]any{"RepoNamespaceName": "ns-1"}, "--filter repo-namespace"},
		{map[string]any{"RepoName": "repo-1"}, "--filter repo"},
		{map[string]any{"RepoName": "repo-1", "EventType": "cr:Artifact:BuildCompleted"}, "--filter event-type"},
		{map[string]any{}, "--filter"},
	} {
		_, err := hook(context.Background(), nil, tc.request)
		appErr := eventRuleAppError(t, err)
		if appErr.Payload().Code != "InvalidEventRecordFilter" || appErr.ExitCode() != 1 {
			t.Fatalf("request %#v: err = %#v, want InvalidEventRecordFilter exit 1", tc.request, appErr.Payload())
		}
		if appErr.Payload().Field != tc.field {
			t.Fatalf("request %#v: field = %q, want %q", tc.request, appErr.Payload().Field, tc.field)
		}
	}
}

func TestRejectInvalidRecordPagination(t *testing.T) {
	hook := eventRuleBeforeHook(t, "reject_invalid_record_pagination")
	for _, tc := range []struct {
		request map[string]any
		field   string
	}{
		{map[string]any{"PageNo": 2, "PageSize": 100}, "--page"},
		{map[string]any{"PageNo": 1, "PageSize": 50}, "--limit"},
		{map[string]any{"PageNo": 2, "PageSize": 50}, "--page"},
		{map[string]any{"PageNo": 1, "PageSize": 100}, "--page/--limit"},
	} {
		_, err := hook(context.Background(), nil, tc.request)
		appErr := eventRuleAppError(t, err)
		if appErr.Payload().Code != "InvalidEventRecordPagination" || appErr.ExitCode() != 1 {
			t.Fatalf("request %#v: err = %#v, want InvalidEventRecordPagination exit 1", tc.request, appErr.Payload())
		}
		if appErr.Payload().Field != tc.field {
			t.Fatalf("request %#v: field = %q, want %q", tc.request, appErr.Payload().Field, tc.field)
		}
	}
}

func TestEnsureEventRulePresentFindsTargetAndStripsForce(t *testing.T) {
	hook := eventRuleBeforeHook(t, "ensure_event_rule_present")
	caller := &eventRuleCaller{steps: []eventRuleStep{
		{response: eventRuleNamesResponse(eventRuleName("crecr-1", "target"))},
	}}
	resolved, err := hook(context.Background(), caller, map[string]any{"InstanceId": "cri-1", "RuleId": "crecr-1", "Force": false})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if _, ok := resolved["Force"]; ok {
		t.Fatalf("Force must not reach the API: %#v", resolved)
	}
	if resolved["InstanceId"] != "cri-1" || resolved["RuleId"] != "crecr-1" {
		t.Fatalf("resolved = %#v", resolved)
	}
}

func TestEnsureEventRulePresentForceSkipsPreflight(t *testing.T) {
	hook := eventRuleBeforeHook(t, "ensure_event_rule_present")
	caller := &eventRuleCaller{}
	resolved, err := hook(context.Background(), caller, map[string]any{"InstanceId": "cri-1", "RuleId": "crecr-1", "Force": true})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if len(caller.calls) != 0 {
		t.Fatalf("--force must skip the preflight: %#v", caller.calls)
	}
	if _, ok := resolved["Force"]; ok {
		t.Fatalf("Force must not reach the API: %#v", resolved)
	}
}

func TestEnsureEventRulePresentAbsentIsNotFound(t *testing.T) {
	hook := eventRuleBeforeHook(t, "ensure_event_rule_present")
	caller := &eventRuleCaller{steps: []eventRuleStep{
		{response: eventRuleNamesResponse(eventRuleName("crecr-other", "other"))},
	}}
	_, err := hook(context.Background(), caller, map[string]any{"InstanceId": "cri-1", "RuleId": "crecr-1"})
	appErr := eventRuleAppError(t, err)
	if appErr.Payload().Kind != string(ecerrors.CategoryNotFound) || appErr.ExitCode() != 4 {
		t.Fatalf("err = %#v, want NotFound exit 4", appErr.Payload())
	}
	actions := appErr.Actions()
	if len(actions) != 1 || actions[0].ActionName != "ListEventCenterRuleName" || actions[0].RequestID != "req-list" {
		t.Fatalf("actions = %#v, want the preflight list call with its request id", actions)
	}
	if len(caller.calls) != 1 {
		t.Fatalf("preflight must not call delete: %#v", caller.calls)
	}
}

func TestEnsureEventRulePresentQueryFailurePassthrough(t *testing.T) {
	hook := eventRuleBeforeHook(t, "ensure_event_rule_present")
	caller := &eventRuleCaller{steps: []eventRuleStep{
		{response: map[string]any{"RequestId": "req-list", "Code": "INSTANCE_NOT_EXIST", "Message": "instance missing"}},
	}}
	_, err := hook(context.Background(), caller, map[string]any{"InstanceId": "cri-1", "RuleId": "crecr-1"})
	appErr := eventRuleAppError(t, err)
	if appErr.Payload().Kind == string(ecerrors.CategoryNotFound) {
		t.Fatalf("query failure must not become NotFound: %#v", appErr.Payload())
	}
}

func TestEventRuleGetDerivedAndAbsent(t *testing.T) {
	resource := loadEventRuleSpec(t)
	t.Run("hit", func(t *testing.T) {
		caller := &eventRuleCaller{steps: []eventRuleStep{
			{response: eventRuleNamesResponse(eventRuleName("crecr-1", "target"))},
		}}
		result, err := engine.NewExecutor(resource, caller).Execute(context.Background(), engine.Request{
			Action: "get",
			Input:  map[string]any{"id": "crecr-1", "instance": "cri-1"},
		})
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		if result.Item["rule_id"] != "crecr-1" || result.Item["rule_name"] != "target" {
			t.Fatalf("item = %#v", result.Item)
		}
		if len(result.Actions) != 1 || result.Actions[0].ActionName != "ListEventCenterRuleName" {
			t.Fatalf("actions = %#v", result.Actions)
		}
	})
	t.Run("absent", func(t *testing.T) {
		caller := &eventRuleCaller{steps: []eventRuleStep{
			{response: eventRuleNamesResponse()},
		}}
		_, err := engine.NewExecutor(resource, caller).Execute(context.Background(), engine.Request{
			Action: "get",
			Input:  map[string]any{"id": "crecr-1", "instance": "cri-1"},
		})
		appErr := eventRuleAppError(t, err)
		if appErr.Payload().Kind != string(ecerrors.CategoryNotFound) || appErr.ExitCode() != 4 {
			t.Fatalf("err = %#v, want NotFound exit 4", appErr.Payload())
		}
	})
}

func TestEventRuleGetWithRecordsMergesHistory(t *testing.T) {
	resource := loadEventRuleSpec(t)
	caller := &eventRuleCaller{steps: []eventRuleStep{
		{response: eventRuleNamesResponse(eventRuleName("crecr-1", "target"))},
		{response: map[string]any{
			"RequestId": "req-records", "Code": "success", "IsSuccess": true,
			"PageNo": 1, "PageSize": 100, "TotalCount": 1,
			"Records": []any{map[string]any{
				"RecordId": "crecrr-1", "RuleId": "crecr-1", "InstanceId": "cri-1", "RuleName": "target",
				"Namespace": "ns-1", "RepoName": "repo-1", "Tag": "v1", "EventType": "cr:Artifact:BuildCompleted",
				"EventChannel": "EVENT_BRIDGE", "EventNotifyId": "notify-1", "EventNotifyMethod": "dingding",
				"CreateTime": 1766000000000, "UpdateTime": 1766000001000,
			}},
		}},
	}}
	result, err := engine.NewExecutor(resource, caller).Execute(context.Background(), engine.Request{
		Action: "get",
		Input:  map[string]any{"id": "crecr-1", "instance": "cri-1", "with_records": true, "page": 1, "limit": 100},
	})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if result.Item["rule_id"] != "crecr-1" {
		t.Fatalf("rule view lost: %#v", result.Item)
	}
	records, ok := result.Item["records"].([]map[string]any)
	if !ok || len(records) != 1 {
		t.Fatalf("records = %#v", result.Item["records"])
	}
	if records[0]["record_id"] != "crecrr-1" || records[0]["create_time"] != 1766000000000 {
		t.Fatalf("record = %#v", records[0])
	}
	if result.Item["records_total"] != 1 || result.Item["records_page"] != 1 || result.Item["records_page_size"] != 100 {
		t.Fatalf("history pagination = %#v", result.Item)
	}
	if len(caller.calls) != 2 || caller.calls[1] != "ListEventCenterRecord" {
		t.Fatalf("calls = %#v", caller.calls)
	}
	if caller.requests[1]["RuleId"] != "crecr-1" || caller.requests[1]["InstanceId"] != "cri-1" {
		t.Fatalf("history request must pin the rule: %#v", caller.requests[1])
	}
}

func TestEventRuleGetWithRecordsEmptyHistoryKeepsRule(t *testing.T) {
	resource := loadEventRuleSpec(t)
	caller := &eventRuleCaller{steps: []eventRuleStep{
		{response: eventRuleNamesResponse(eventRuleName("crecr-1", "target"))},
		{response: map[string]any{
			"RequestId": "req-records", "Code": "success", "IsSuccess": true,
			"PageNo": 1, "PageSize": 100, "TotalCount": 0, "Records": []any{},
		}},
	}}
	result, err := engine.NewExecutor(resource, caller).Execute(context.Background(), engine.Request{
		Action: "get",
		Input:  map[string]any{"id": "crecr-1", "instance": "cri-1", "with_records": true, "page": 1, "limit": 100},
	})
	if err != nil {
		t.Fatalf("empty history must not fail the get: %v", err)
	}
	if result.Item["rule_id"] != "crecr-1" {
		t.Fatalf("item = %#v", result.Item)
	}
	if records, ok := result.Item["records"].([]map[string]any); !ok || len(records) != 0 {
		t.Fatalf("records = %#v, want empty array", result.Item["records"])
	}
}

func TestEventRuleListModes(t *testing.T) {
	resource := loadEventRuleSpec(t)
	t.Run("rule summaries", func(t *testing.T) {
		caller := &eventRuleCaller{steps: []eventRuleStep{
			{response: eventRuleNamesResponse(eventRuleName("crecr-1", "target"))},
		}}
		result, err := engine.NewExecutor(resource, caller).Execute(context.Background(), engine.Request{
			Action: "list",
			Input:  map[string]any{"instance": "cri-1"},
		})
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		if len(result.Items) != 1 || result.Items[0]["rule_id"] != "crecr-1" {
			t.Fatalf("items = %#v", result.Items)
		}
		if result.HasTotal {
			t.Fatalf("rule summary list must not fabricate a total: %#v", result)
		}
		if len(caller.calls) != 1 || caller.calls[0] != "ListEventCenterRuleName" {
			t.Fatalf("calls = %#v", caller.calls)
		}
	})
	t.Run("event records", func(t *testing.T) {
		caller := &eventRuleCaller{steps: []eventRuleStep{
			{response: map[string]any{
				"RequestId": "req-records", "Code": "success", "IsSuccess": true,
				"PageNo": 2, "PageSize": 1, "TotalCount": 3,
				"Records": []any{map[string]any{"RecordId": "crecrr-2", "RuleId": "crecr-1"}},
			}},
		}}
		result, err := engine.NewExecutor(resource, caller).Execute(context.Background(), engine.Request{
			Action: "list",
			Input:  map[string]any{"instance": "cri-1", "records": true, "page": 2, "limit": 1, "rule_id": "crecr-1", "event_type": "cr:Artifact:BuildCompleted", "repo_namespace": "ns-1", "repo": "repo-1"},
		})
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		if len(result.Items) != 1 || result.Items[0]["record_id"] != "crecrr-2" {
			t.Fatalf("items = %#v", result.Items)
		}
		if !result.HasTotal || result.Total != 3 {
			t.Fatalf("total = %d has_total = %v", result.Total, result.HasTotal)
		}
		if caller.requests[0]["PageNo"] != 2 || caller.requests[0]["PageSize"] != 1 ||
			caller.requests[0]["RuleId"] != "crecr-1" || caller.requests[0]["EventType"] != "cr:Artifact:BuildCompleted" ||
			caller.requests[0]["RepoNamespaceName"] != "ns-1" || caller.requests[0]["RepoName"] != "repo-1" {
			t.Fatalf("records request = %#v", caller.requests[0])
		}
	})
}

func TestEventRuleUpdateRejectsNonObjectEventConfig(t *testing.T) {
	resource := loadEventRuleSpec(t)
	for _, config := range []string{`null`, `[{"notifyMethod":"http"}]`, `"dingding"`, `5`, `true`} {
		caller := &eventRuleCaller{}
		_, err := engine.NewExecutor(resource, caller).Execute(context.Background(), engine.Request{
			Action: "update",
			Input:  map[string]any{"id": "crecr-1", "instance": "cri-1", "event_config": config},
		})
		appErr := eventRuleAppError(t, err)
		if appErr.Payload().Code != "InvalidEventConfig" || appErr.ExitCode() != 1 {
			t.Fatalf("config %s: err = %#v, want InvalidEventConfig exit 1", config, appErr.Payload())
		}
		if len(caller.calls) != 0 {
			t.Fatalf("config %s reached the cloud: %#v", config, caller.calls)
		}
	}
}

func TestEventRuleListRejectsFilterWithoutRecords(t *testing.T) {
	resource := loadEventRuleSpec(t)
	for _, filter := range []map[string]any{
		{"event_type": "cr:Artifact:BuildCompleted"},
		{"rule_id": "crecr-1"},
		{"repo_namespace": "ns-1"},
		{"repo": "repo-1"},
	} {
		caller := &eventRuleCaller{}
		input := map[string]any{"instance": "cri-1"}
		for key, value := range filter {
			input[key] = value
		}
		_, err := engine.NewExecutor(resource, caller).Execute(context.Background(), engine.Request{
			Action: "list",
			Input:  input,
		})
		appErr := eventRuleAppError(t, err)
		if appErr.Payload().Code != "InvalidEventRecordFilter" || appErr.ExitCode() != 1 {
			t.Fatalf("filter %#v: err = %#v, want InvalidEventRecordFilter exit 1", filter, appErr.Payload())
		}
		if len(caller.calls) != 0 {
			t.Fatalf("filter %#v reached the cloud: %#v", filter, caller.calls)
		}
	}
}

func TestEventRuleGetRejectsNonDefaultPaginationWithoutRecords(t *testing.T) {
	resource := loadEventRuleSpec(t)
	for _, input := range []map[string]any{
		{"id": "crecr-1", "instance": "cri-1", "page": 2, "limit": 100},
		{"id": "crecr-1", "instance": "cri-1", "page": 1, "limit": 50},
		{"id": "crecr-1", "instance": "cri-1", "page": 2, "limit": 50},
	} {
		caller := &eventRuleCaller{}
		_, err := engine.NewExecutor(resource, caller).Execute(context.Background(), engine.Request{
			Action: "get",
			Input:  input,
		})
		appErr := eventRuleAppError(t, err)
		if appErr.Payload().Code != "InvalidEventRecordPagination" || appErr.ExitCode() != 1 {
			t.Fatalf("input %#v: err = %#v, want InvalidEventRecordPagination exit 1", input, appErr.Payload())
		}
		if len(caller.calls) != 0 {
			t.Fatalf("input %#v reached the cloud: %#v", input, caller.calls)
		}
	}
	t.Run("explicit defaults pass", func(t *testing.T) {
		caller := &eventRuleCaller{steps: []eventRuleStep{
			{response: eventRuleNamesResponse(eventRuleName("crecr-1", "target"))},
		}}
		result, err := engine.NewExecutor(resource, caller).Execute(context.Background(), engine.Request{
			Action: "get",
			Input:  map[string]any{"id": "crecr-1", "instance": "cri-1", "page": 1, "limit": 100},
		})
		if err != nil {
			t.Fatalf("explicit defaults must pass: %v", err)
		}
		if result.Item["rule_id"] != "crecr-1" || len(caller.calls) != 1 {
			t.Fatalf("item = %#v calls = %#v", result.Item, caller.calls)
		}
	})
	t.Run("with records keeps pagination", func(t *testing.T) {
		caller := &eventRuleCaller{steps: []eventRuleStep{
			{response: eventRuleNamesResponse(eventRuleName("crecr-1", "target"))},
			{response: map[string]any{
				"RequestId": "req-records", "Code": "success", "IsSuccess": true,
				"PageNo": 2, "PageSize": 1, "TotalCount": 3,
				"Records": []any{map[string]any{"RecordId": "crecrr-2", "RuleId": "crecr-1"}},
			}},
		}}
		result, err := engine.NewExecutor(resource, caller).Execute(context.Background(), engine.Request{
			Action: "get",
			Input:  map[string]any{"id": "crecr-1", "instance": "cri-1", "with_records": true, "page": 2, "limit": 1},
		})
		if err != nil {
			t.Fatalf("with-records pagination must pass: %v", err)
		}
		if result.Item["records_page"] != 2 || result.Item["records_page_size"] != 1 {
			t.Fatalf("history pagination = %#v", result.Item)
		}
		if len(caller.calls) != 2 || caller.requests[1]["PageNo"] != 2 || caller.requests[1]["PageSize"] != 1 {
			t.Fatalf("calls = %#v requests = %#v", caller.calls, caller.requests)
		}
	})
}

func TestEventRuleUpdateReadback(t *testing.T) {
	resource := loadEventRuleSpec(t)
	caller := &eventRuleCaller{steps: []eventRuleStep{
		{response: map[string]any{"RequestId": "req-update", "Code": 200, "RuleId": "crecr-1"}},
		{response: eventRuleNamesResponse(eventRuleName("crecr-1", "renamed"))},
		{response: eventRuleNamesResponse(eventRuleName("crecr-1", "renamed"))},
	}}
	result, err := engine.NewExecutor(resource, caller).Execute(context.Background(), engine.Request{
		Action: "update",
		Input:  map[string]any{"id": "crecr-1", "instance": "cri-1", "rule_name": "renamed"},
	})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if result.Item["rule_name"] != "renamed" || result.Item["rule_id"] != "crecr-1" {
		t.Fatalf("item = %#v", result.Item)
	}
	if len(result.Item) != 2 {
		t.Fatalf("update view must stay the clean rule view: %#v", result.Item)
	}
	wantCalls := []string{"UpdateEventCenterRule", "ListEventCenterRuleName", "ListEventCenterRuleName"}
	if len(caller.calls) != len(wantCalls) {
		t.Fatalf("calls = %#v, want %#v", caller.calls, wantCalls)
	}
	for index, api := range wantCalls {
		if caller.calls[index] != api {
			t.Fatalf("calls = %#v, want %#v", caller.calls, wantCalls)
		}
	}
	if caller.requests[0]["RuleName"] != "renamed" || caller.requests[0]["RuleId"] != "crecr-1" {
		t.Fatalf("update request = %#v", caller.requests[0])
	}
}

func TestEventRuleUpdateNoWaitSkipsReadback(t *testing.T) {
	resource := loadEventRuleSpec(t)
	caller := &eventRuleCaller{steps: []eventRuleStep{
		{response: map[string]any{"RequestId": "req-update", "Code": 200, "RuleId": "crecr-1"}},
	}}
	result, err := engine.NewExecutor(resource, caller).Execute(context.Background(), engine.Request{
		Action: "update",
		Input:  map[string]any{"id": "crecr-1", "instance": "cri-1", "rule_name": "renamed", "no_wait": true},
	})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if len(caller.calls) != 1 {
		t.Fatalf("--no-wait must skip the readback: %#v", caller.calls)
	}
	if result.Item["id"] != "crecr-1" {
		t.Fatalf("item = %#v", result.Item)
	}
}

// ACR-ER-04: a same-name update may submit the EVENT_BRIDGE channel and an
// isolated event_config together. The request must carry both fields verbatim
// plus the original RuleName; readback only exposes rule_id/rule_name.
func TestEventRuleUpdateSameNameChannelConfig(t *testing.T) {
	resource := loadEventRuleSpec(t)
	const config = `{"notifyMethod":"https","notifyConfig":{"Url":"https://isolated.example.invalid/hook"}}`
	caller := &eventRuleCaller{steps: []eventRuleStep{
		{response: map[string]any{"RequestId": "req-update", "Code": 200, "RuleId": "crecr-1"}},
		{response: eventRuleNamesResponse(eventRuleName("crecr-1", "original"))},
		{response: eventRuleNamesResponse(eventRuleName("crecr-1", "original"))},
	}}
	result, err := engine.NewExecutor(resource, caller).Execute(context.Background(), engine.Request{
		Action: "update",
		Input: map[string]any{
			"id": "crecr-1", "instance": "cri-1",
			"rule_name":     "original",
			"event_type":    "cr:Artifact:BuildCompleted",
			"event_scope":   "INSTANCE",
			"event_channel": "EVENT_BRIDGE",
			"event_config":  config,
		},
	})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if result.Item["rule_id"] != "crecr-1" || result.Item["rule_name"] != "original" || len(result.Item) != 2 {
		t.Fatalf("readback must stay the clean id/name view: %#v", result.Item)
	}
	wantCalls := []string{"UpdateEventCenterRule", "ListEventCenterRuleName", "ListEventCenterRuleName"}
	if len(caller.calls) != len(wantCalls) {
		t.Fatalf("calls = %#v, want %#v", caller.calls, wantCalls)
	}
	for index, api := range wantCalls {
		if caller.calls[index] != api {
			t.Fatalf("calls = %#v, want %#v", caller.calls, wantCalls)
		}
	}
	request := caller.requests[0]
	if request["RuleName"] != "original" || request["RuleId"] != "crecr-1" || request["InstanceId"] != "cri-1" {
		t.Fatalf("update request lost identity/name: %#v", request)
	}
	if request["EventChannel"] != "EVENT_BRIDGE" || request["EventConfig"] != config {
		t.Fatalf("update request must carry channel and config verbatim: %#v", request)
	}
	if request["EventType"] != "cr:Artifact:BuildCompleted" || request["EventScope"] != "INSTANCE" {
		t.Fatalf("update request must keep the baseline event type/scope: %#v", request)
	}
}

func TestEventRuleUpdateArraysBindAsJSONArray(t *testing.T) {
	resource := loadEventRuleSpec(t)
	binding := resource.Bindings["update_event_rule"]
	request, _, err := engine.ResolveResourceBindingRequest(resource, binding, engine.ExecutionContext{
		Input: map[string]any{"id": "crecr-1", "instance": "cri-1", "event_scope": "REPO", "namespaces": []string{"ns-1", "ns-2"}, "repo_names": []string{"repo-1"}},
	})
	if err != nil {
		t.Fatalf("ResolveResourceBindingRequest: %v", err)
	}
	namespaces, ok := request["Namespaces"].([]string)
	if !ok || len(namespaces) != 2 || namespaces[0] != "ns-1" {
		t.Fatalf("Namespaces = %#v, want the array bound whole", request["Namespaces"])
	}
	repoNames, ok := request["RepoNames"].([]string)
	if !ok || len(repoNames) != 1 || repoNames[0] != "repo-1" {
		t.Fatalf("RepoNames = %#v, want the array bound whole", request["RepoNames"])
	}
	for key := range request {
		if key != "Namespaces" && key != "RepoNames" && (len(key) > 10 && (key[:10] == "Namespaces" || key[:9] == "RepoNames")) {
			t.Fatalf("array must not expand into dot keys: %q", key)
		}
	}
}

func TestEventRuleDeletePreflightWaitAbsent(t *testing.T) {
	resource := loadEventRuleSpec(t)
	t.Run("preflight then delete then absent", func(t *testing.T) {
		caller := &eventRuleCaller{steps: []eventRuleStep{
			{response: eventRuleNamesResponse(eventRuleName("crecr-1", "target"))},
			{response: map[string]any{"RequestId": "req-del", "Code": "success", "IsSuccess": true}},
			{response: eventRuleNamesResponse()},
		}}
		result, err := engine.NewExecutor(resource, caller).Execute(context.Background(), engine.Request{
			Action: "delete",
			Input:  map[string]any{"id": "crecr-1", "instance": "cri-1"},
		})
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		if !result.Deleted {
			t.Fatalf("result = %#v, want deleted", result)
		}
		wantCalls := []string{"ListEventCenterRuleName", "DeleteEventCenterRule", "ListEventCenterRuleName"}
		if len(caller.calls) != len(wantCalls) {
			t.Fatalf("calls = %#v, want %#v", caller.calls, wantCalls)
		}
		for index, api := range wantCalls {
			if caller.calls[index] != api {
				t.Fatalf("calls = %#v, want %#v", caller.calls, wantCalls)
			}
		}
		if _, ok := caller.requests[1]["Force"]; ok {
			t.Fatalf("delete request leaked Force: %#v", caller.requests[1])
		}
		var preflight, deleted bool
		for _, action := range result.Actions {
			if action.ActionName == "ListEventCenterRuleName" {
				preflight = true
			}
			if action.ActionName == "DeleteEventCenterRule" {
				deleted = true
			}
		}
		if !preflight || !deleted {
			t.Fatalf("actions must record the preflight and the delete: %#v", result.Actions)
		}
	})
	t.Run("absent target refuses delete", func(t *testing.T) {
		caller := &eventRuleCaller{steps: []eventRuleStep{
			{response: eventRuleNamesResponse()},
		}}
		_, err := engine.NewExecutor(resource, caller).Execute(context.Background(), engine.Request{
			Action: "delete",
			Input:  map[string]any{"id": "crecr-1", "instance": "cri-1"},
		})
		appErr := eventRuleAppError(t, err)
		if appErr.Payload().Kind != string(ecerrors.CategoryNotFound) || appErr.ExitCode() != 4 {
			t.Fatalf("err = %#v, want NotFound exit 4", appErr.Payload())
		}
		if len(caller.calls) != 1 || caller.calls[0] != "ListEventCenterRuleName" {
			t.Fatalf("absent target must not call delete: %#v", caller.calls)
		}
	})
	t.Run("force skips preflight", func(t *testing.T) {
		caller := &eventRuleCaller{steps: []eventRuleStep{
			{response: map[string]any{"RequestId": "req-del", "Code": "success", "IsSuccess": true}},
			{response: eventRuleNamesResponse()},
		}}
		if _, err := engine.NewExecutor(resource, caller).Execute(context.Background(), engine.Request{
			Action: "delete",
			Input:  map[string]any{"id": "crecr-1", "instance": "cri-1", "force": true},
		}); err != nil {
			t.Fatalf("err = %v", err)
		}
		if caller.calls[0] != "DeleteEventCenterRule" {
			t.Fatalf("--force must delete first: %#v", caller.calls)
		}
	})
	t.Run("no wait skips absent waiter", func(t *testing.T) {
		caller := &eventRuleCaller{steps: []eventRuleStep{
			{response: eventRuleNamesResponse(eventRuleName("crecr-1", "target"))},
			{response: map[string]any{"RequestId": "req-del", "Code": "success", "IsSuccess": true}},
		}}
		if _, err := engine.NewExecutor(resource, caller).Execute(context.Background(), engine.Request{
			Action: "delete",
			Input:  map[string]any{"id": "crecr-1", "instance": "cri-1", "no_wait": true},
		}); err != nil {
			t.Fatalf("err = %v", err)
		}
		if len(caller.calls) != 2 {
			t.Fatalf("--no-wait must skip the absent waiter: %#v", caller.calls)
		}
	})
}

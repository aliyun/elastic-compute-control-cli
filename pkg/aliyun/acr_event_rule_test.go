package aliyun

import (
	"context"
	"errors"
	"testing"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
)

func TestACREventRuleInputPrefixValidation(t *testing.T) {
	if err := validateACREventRuleInput("list", map[string]any{"instance": "cri-1"}); err != nil {
		t.Fatalf("list must not require an id: %v", err)
	}
	for _, action := range []string{"get", "update", "delete"} {
		if err := validateACREventRuleInput(action, map[string]any{"id": "crecr-1", "instance": "cri-1"}); err != nil {
			t.Fatalf("%s accepted a crecr- id: %v", action, err)
		}
		err := validateACREventRuleInput(action, map[string]any{"id": "cri-1", "instance": "cri-1"})
		var app *ecerrors.AppError
		if !errors.As(err, &app) || app.Payload().Code != "InvalidEventRuleID" || app.Payload().Kind != "client" || app.ExitCode() != 1 {
			t.Fatalf("%s error = %#v, want InvalidEventRuleID client exit 1", action, err)
		}
		if app.Payload().Field != "id" {
			t.Fatalf("%s field = %q, want id", action, app.Payload().Field)
		}
	}
}

func TestACREventRuleValidateOperationDispatch(t *testing.T) {
	caller := &OpenAPICaller{Product: "cr", Resource: "event-rule", Region: "cn-beijing", Profile: resolvedOpenAPIProfile{Language: "en"}}
	err := caller.ValidateOperation(context.Background(), "event-rule", "get", map[string]any{"id": "wrong", "instance": "cri-1"})
	var app *ecerrors.AppError
	if !errors.As(err, &app) || app.Payload().Code != "InvalidEventRuleID" {
		t.Fatalf("err = %#v, want InvalidEventRuleID", err)
	}
	other := &OpenAPICaller{Product: "cr", Resource: "rule", Region: "cn-beijing", Profile: resolvedOpenAPIProfile{Language: "en"}}
	if err := other.ValidateOperation(context.Background(), "rule", "get", map[string]any{"id": "wrong", "instance": "cri-1"}); err == nil {
		t.Fatal("another ACR resource must not inherit the event-rule validator")
	}
}

func TestACREventRuleSuccessResponsesPass(t *testing.T) {
	for _, tc := range []struct {
		name, response string
	}{
		{"string success code", `{"Code":"success","IsSuccess":true,"RequestId":"req-1","RuleNames":[{"RuleId":"crecr-1","RuleName":"r"}]}`},
		{"integer 200 code", `{"Code":200,"RequestId":"req-1","RuleId":"crecr-1"}`},
		{"no code field", `{"RequestId":"req-1","RuleId":"crecr-1"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			caller := &OpenAPICaller{Product: "cr", Resource: "event-rule", Region: "cn-beijing", Profile: resolvedOpenAPIProfile{Language: "en"}, executor: &fakeOpenAPIExecutor{response: tc.response}}
			if _, err := caller.CallRaw(context.Background(), "ListEventCenterRuleName", map[string]any{"InstanceId": "cri-123"}); err != nil {
				t.Fatalf("success response rejected: %v", err)
			}
		})
	}
}

func TestACREventRuleIsSuccessFalseFails(t *testing.T) {
	caller := &OpenAPICaller{Product: "cr", Resource: "event-rule", Region: "cn-beijing", Profile: resolvedOpenAPIProfile{Language: "en"}, executor: &fakeOpenAPIExecutor{response: `{"Code":"success","IsSuccess":false,"Message":"list rejected","RequestId":"req-1"}`}}
	_, err := caller.CallRaw(context.Background(), "ListEventCenterRecord", map[string]any{"InstanceId": "cri-123"})
	var app *ecerrors.AppError
	if !errors.As(err, &app) || app.Payload().Code != "CloudAPIError" || app.Payload().Kind != "service" || app.ExitCode() != 2 {
		t.Fatalf("error = %#v, want CloudAPIError/service exit 2", err)
	}
	action := ecerrors.ActionFromError("ListEventCenterRecord", err)
	if action.RequestID != "req-1" || action.Code != "success" {
		t.Fatalf("action = %+v, want original request id and raw code preserved", action)
	}
}

func TestACREventRuleBusinessCodePassthrough(t *testing.T) {
	for _, tc := range []struct {
		name, api, response, rawCode string
	}{
		{"instance missing", "ListEventCenterRuleName", `{"Code":"INSTANCE_NOT_EXIST","Message":"instance missing","RequestId":"req-1"}`, "INSTANCE_NOT_EXIST"},
		{"eventbridge disabled", "UpdateEventCenterRule", `{"Code":"EVENTBRIDGE_NOT_ENABLED","Message":"eventbridge not enabled","RequestId":"req-1"}`, "EVENTBRIDGE_NOT_ENABLED"},
		{"unknown absence code", "DeleteEventCenterRule", `{"Code":"EVENT_CENTER_RULE_NOT_EXIST","Message":"rule does not exist","RequestId":"req-1"}`, "EVENT_CENTER_RULE_NOT_EXIST"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			caller := &OpenAPICaller{Product: "cr", Resource: "event-rule", Region: "cn-beijing", Profile: resolvedOpenAPIProfile{Language: "en"}, executor: &fakeOpenAPIExecutor{response: tc.response}}
			_, err := caller.CallRaw(context.Background(), tc.api, map[string]any{"InstanceId": "cri-123", "RuleId": "crecr-1"})
			var app *ecerrors.AppError
			if !errors.As(err, &app) || app.Payload().Code != "CloudAPIError" || app.Payload().Kind != "service" || app.ExitCode() != 2 {
				t.Fatalf("error = %#v, want unnormalized CloudAPIError/service exit 2", err)
			}
			action := ecerrors.ActionFromError(tc.api, err)
			if action.RequestID != "req-1" || action.Code != tc.rawCode {
				t.Fatalf("action = %+v, want original code/request id preserved", action)
			}
		})
	}
}

func TestACREventRuleUpdateArrayParamsSerializeAsJSON(t *testing.T) {
	caller := &OpenAPICaller{Product: "cr", Resource: "event-rule", Region: "cn-beijing"}
	req, err := caller.commonRequest("UpdateEventCenterRule", map[string]any{
		"InstanceId": "cri-123",
		"RuleId":     "crecr-1",
		"Namespaces": []string{"ns-1", "ns-2"},
		"RepoNames":  []string{"repo-1"},
	})
	if err != nil {
		t.Fatalf("commonRequest: %v", err)
	}
	if req.QueryParams["Namespaces"] != `["ns-1","ns-2"]` {
		t.Fatalf("Namespaces wire = %q, want a JSON array string", req.QueryParams["Namespaces"])
	}
	if req.QueryParams["RepoNames"] != `["repo-1"]` {
		t.Fatalf("RepoNames wire = %q, want a JSON array string", req.QueryParams["RepoNames"])
	}
	for key := range req.QueryParams {
		if key == "Namespaces.1" || key == "RepoNames.1" {
			t.Fatalf("array must not be sent as repeat dot keys: %#v", req.QueryParams)
		}
	}
}

func TestACREventRuleListRecordPageParams(t *testing.T) {
	caller := &OpenAPICaller{Product: "cr", Resource: "event-rule", Region: "cn-beijing"}
	req, err := caller.commonRequest("ListEventCenterRecord", map[string]any{
		"InstanceId":        "cri-123",
		"EventType":         "cr:Artifact:BuildCompleted",
		"RuleId":            "crecr-1",
		"RepoNamespaceName": "ns-1",
		"RepoName":          "repo-1",
		"PageNo":            2,
		"PageSize":          30,
	})
	if err != nil {
		t.Fatalf("commonRequest: %v", err)
	}
	want := map[string]string{
		"InstanceId": "cri-123", "EventType": "cr:Artifact:BuildCompleted", "RuleId": "crecr-1",
		"RepoNamespaceName": "ns-1", "RepoName": "repo-1", "PageNo": "2", "PageSize": "30",
	}
	for key, value := range want {
		if req.QueryParams[key] != value {
			t.Fatalf("%s wire = %q, want %q (all params: %#v)", key, req.QueryParams[key], value, req.QueryParams)
		}
	}
}

func TestACREventRulePairedDeleteRequiresFreshCheckAfterThrottle(t *testing.T) {
	fake := &fakeOpenAPIExecutor{callErrors: []error{errors.New("SDK.ServerError\nErrorCode: Throttling.User\nMessage: too many requests")}, response: `{"Code":"Success","Success":true,"RequestId":"unexpected-retry"}`}
	acr := &OpenAPICaller{Product: "cr", Resource: "event-rule", Region: "cn-beijing", executor: fake, retryMaxAttempts: 3}
	eb, err := acr.CallerForProduct("eventbridge", "")
	if err != nil {
		t.Fatal(err)
	}
	_, err = eb.Call(context.Background(), "DeleteRule", map[string]any{"EventBusName": "default", "RuleName": "original"})
	if err == nil || len(fake.requests) != 1 || fake.requests[0].ApiName != "DeleteRule" {
		t.Fatalf("attempts=%d, err=%v", len(fake.requests), err)
	}
}

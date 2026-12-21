package aliyun

import (
	"context"
	"errors"
	"testing"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
)

func TestValidateACRArtifactSubscriptionTaskInputRejectsBadPrefixes(t *testing.T) {
	caller := &OpenAPICaller{Product: "cr", Resource: "artifact-subscription-task"}
	cases := []struct {
		name     string
		action   string
		input    map[string]any
		wantCode string
		wantFld  string
	}{
		{"create bad instance", "create", map[string]any{"instance": "acr-123", "rule": "crasr-123"}, "InvalidACRInstanceID", "instance"},
		{"create bad rule", "create", map[string]any{"instance": "cri-123", "rule": "crast-123"}, "InvalidACRSubscriptionRuleID", "rule"},
		{"get bad instance", "get", map[string]any{"instance": "123", "id": "crast-123"}, "InvalidACRInstanceID", "instance"},
		{"get bad task", "get", map[string]any{"instance": "cri-123", "id": "crasr-123"}, "InvalidACRArtifactSubscriptionTaskID", "id"},
		{"list bad instance", "list", map[string]any{"instance": "cri"}, "InvalidACRInstanceID", "instance"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := caller.ValidateOperation(context.Background(), "artifact-subscription-task", tc.action, tc.input)
			var appErr *ecerrors.AppError
			if !errors.As(err, &appErr) {
				t.Fatalf("error = %v, want client error", err)
			}
			if appErr.Payload().Kind != string(ecerrors.CategoryClient) || appErr.ExitCode() != 1 || appErr.Payload().Code != tc.wantCode {
				t.Fatalf("payload = %+v", appErr.Payload())
			}
			if appErr.Payload().Field != tc.wantFld {
				t.Fatalf("field = %q, want %q", appErr.Payload().Field, tc.wantFld)
			}
		})
	}
}

func TestValidateACRArtifactSubscriptionTaskInputAllowsValidAndOtherResources(t *testing.T) {
	caller := &OpenAPICaller{Product: "cr", Resource: "artifact-subscription-task"}
	for _, tc := range []struct {
		action string
		input  map[string]any
	}{
		{"create", map[string]any{"instance": "cri-123", "rule": "crasr-123"}},
		{"get", map[string]any{"instance": "cri-123", "id": "crast-123"}},
		{"list", map[string]any{"instance": "cri-123"}},
	} {
		if err := caller.ValidateOperation(context.Background(), "artifact-subscription-task", tc.action, tc.input); err != nil {
			t.Fatalf("%s rejected valid input: %v", tc.action, err)
		}
	}
	otherResource := &OpenAPICaller{Product: "cr", Resource: "repository"}
	if err := otherResource.ValidateOperation(context.Background(), "repository", "get", map[string]any{"id": "bogus"}); err != nil {
		t.Fatalf("other ACR resources must be untouched: %v", err)
	}
	otherProduct := &OpenAPICaller{Product: "ecs", Resource: "artifact-subscription-task"}
	if err := otherProduct.ValidateOperation(context.Background(), "artifact-subscription-task", "get", map[string]any{"instance": "i-123"}); err != nil {
		t.Fatalf("other products must be untouched: %v", err)
	}
}

func TestACRArtifactSubscriptionTaskSuccessResponsePasses(t *testing.T) {
	for _, tc := range []struct {
		name, api, response string
	}{
		{"create", "CreateArtifactSubscriptionTask", `{"Code":"success","IsSuccess":true,"RequestId":"req-1","TaskId":"crast-123"}`},
		{"get", "GetArtifactSubscriptionTask", `{"Code":"success","IsSuccess":true,"RequestId":"req-1","TaskId":"crast-123","TaskStatus":"COMPLETED","TaskResult":"SUCCESS"}`},
		{"list", "ListArtifactSubscriptionTask", `{"Code":"success","IsSuccess":true,"RequestId":"req-1","TotalCount":1,"Tasks":[{"TaskId":"crast-123","TaskStatus":"COMPLETED"}]}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			caller := &OpenAPICaller{Product: "cr", Resource: "artifact-subscription-task", Region: "cn-beijing", Profile: resolvedOpenAPIProfile{Language: "en"}, executor: &fakeOpenAPIExecutor{response: tc.response}}
			resp, err := caller.CallRaw(context.Background(), tc.api, map[string]any{"InstanceId": "cri-123", "RuleId": "crasr-123", "TaskId": "crast-123", "PageNo": 1, "PageSize": 100})
			if err != nil {
				t.Fatalf("success response rejected: %v", err)
			}
			if resp["IsSuccess"] != true {
				t.Fatalf("response = %#v", resp)
			}
		})
	}
}

func TestACRArtifactSubscriptionTaskIsSuccessFalseFails(t *testing.T) {
	for _, tc := range []struct {
		name, api, response, rawCode string
	}{
		{"create success code with false flag", "CreateArtifactSubscriptionTask", `{"Code":"success","IsSuccess":false,"Message":"subscription rejected","RequestId":"req-1"}`, "success"},
		{"create missing code with false flag", "CreateArtifactSubscriptionTask", `{"IsSuccess":false,"Message":"subscription rejected","RequestId":"req-1"}`, "CloudAPIError"},
		{"get success code with false flag", "GetArtifactSubscriptionTask", `{"Code":"success","IsSuccess":false,"Message":"task read rejected","RequestId":"req-1"}`, "success"},
		{"list success code with false flag", "ListArtifactSubscriptionTask", `{"Code":"success","IsSuccess":false,"Message":"list rejected","RequestId":"req-1"}`, "success"},
		{"false flag without message", "CreateArtifactSubscriptionTask", `{"Code":"success","IsSuccess":false,"RequestId":"req-1"}`, "success"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			caller := &OpenAPICaller{Product: "cr", Resource: "artifact-subscription-task", Region: "cn-beijing", Profile: resolvedOpenAPIProfile{Language: "en"}, executor: &fakeOpenAPIExecutor{response: tc.response}}
			_, err := caller.CallRaw(context.Background(), tc.api, map[string]any{"InstanceId": "cri-123", "RuleId": "crasr-123", "TaskId": "crast-123", "PageNo": 1, "PageSize": 100})
			var app *ecerrors.AppError
			if !errors.As(err, &app) || app.Payload().Code != "CloudAPIError" || app.Payload().Kind != "service" || app.ExitCode() != 2 {
				t.Fatalf("error = %#v, want CloudAPIError/service exit 2", err)
			}
			action := ecerrors.ActionFromError(tc.api, err)
			if action.ActionName != tc.api || action.RequestID != "req-1" || action.Code != tc.rawCode {
				t.Fatalf("action = %+v, want raw code %q preserved", action, tc.rawCode)
			}
		})
	}
}

func TestACRArtifactSubscriptionTaskBusinessCodePassthrough(t *testing.T) {
	for _, tc := range []struct {
		name, api, response, rawCode string
	}{
		{"get observed absence code stays service error", "GetArtifactSubscriptionTask", `{"Code":"ARTIFACT_SUBSCRIPTION_TASK_NOT_EXIST","Message":"task does not exist","RequestId":"req-1","IsSuccess":false}`, "ARTIFACT_SUBSCRIPTION_TASK_NOT_EXIST"},
		{"create internal error", "CreateArtifactSubscriptionTask", `{"Code":"InternalError","Message":"internal","RequestId":"req-1"}`, "InternalError"},
		{"list internal error", "ListArtifactSubscriptionTask", `{"Code":"InternalError","Message":"internal","RequestId":"req-1","IsSuccess":false}`, "InternalError"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			caller := &OpenAPICaller{Product: "cr", Resource: "artifact-subscription-task", Region: "cn-beijing", Profile: resolvedOpenAPIProfile{Language: "en"}, executor: &fakeOpenAPIExecutor{response: tc.response}}
			_, err := caller.CallRaw(context.Background(), tc.api, map[string]any{"InstanceId": "cri-123", "RuleId": "crasr-123", "TaskId": "crast-123", "PageNo": 1, "PageSize": 100})
			var app *ecerrors.AppError
			if !errors.As(err, &app) || app.Payload().Code != "CloudAPIError" || app.Payload().Kind != "service" || app.ExitCode() != 2 {
				t.Fatalf("error = %#v, want unnormalized CloudAPIError/service exit 2", err)
			}
			action := ecerrors.ActionFromError(tc.api, err)
			if action.ActionName != tc.api || action.RequestID != "req-1" || action.Code != tc.rawCode {
				t.Fatalf("action = %+v, want original code/request id preserved", action)
			}
		})
	}
}

func TestACRArtifactSubscriptionTaskNormalizationScopedToArtifactSubscriptionTaskResource(t *testing.T) {
	for _, tc := range []struct{ product, resource string }{
		{"cr", "artifact-build-rule"},
		{"cr", "rule"},
		{"ecs", "artifact-subscription-task"},
	} {
		t.Run(tc.product+"/"+tc.resource, func(t *testing.T) {
			caller := &OpenAPICaller{Product: tc.product, Resource: tc.resource}
			response := map[string]any{"Code": "success", "IsSuccess": false, "Message": "rejected", "RequestId": "req-1"}
			if err := caller.resourceResponseError(&openAPIRequest{ApiName: "GetArtifactSubscriptionTask"}, response); err != nil {
				t.Fatalf("other resources must keep the generic Code-only behavior, got %v", err)
			}
		})
	}
}

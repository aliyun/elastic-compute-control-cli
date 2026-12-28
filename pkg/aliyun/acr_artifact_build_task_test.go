package aliyun

import (
	"context"
	"errors"
	"testing"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
)

func TestACRArtifactBuildTaskSuccessResponsePasses(t *testing.T) {
	caller := &OpenAPICaller{Product: "cr", Resource: "artifact-build-task", Region: "cn-beijing", Profile: resolvedOpenAPIProfile{Language: "en"}, executor: &fakeOpenAPIExecutor{response: `{"Code":"success","IsSuccess":true,"RequestId":"req-1","BuildTaskId":"i2a-1yu","TaskStatus":"SUCCESS"}`}}
	resp, err := caller.CallRaw(context.Background(), "GetArtifactBuildTask", map[string]any{"InstanceId": "cri-123", "BuildTaskId": "i2a-1yu"})
	if err != nil {
		t.Fatalf("success response rejected: %v", err)
	}
	if resp["BuildTaskId"] != "i2a-1yu" || resp["TaskStatus"] != "SUCCESS" {
		t.Fatalf("response = %#v", resp)
	}
}

func TestACRArtifactBuildTaskIsSuccessFalseFails(t *testing.T) {
	for _, tc := range []struct {
		name, api, response, rawCode string
	}{
		{"success code with false flag", "CancelArtifactBuildTask", `{"Code":"success","IsSuccess":false,"Message":"build task rejected","RequestId":"req-1"}`, "success"},
		{"missing code with false flag", "GetArtifactBuildTask", `{"IsSuccess":false,"Message":"build task rejected","RequestId":"req-1"}`, "CloudAPIError"},
		{"false flag without message", "ListArtifactBuildTaskLog", `{"Code":"success","IsSuccess":false,"RequestId":"req-1"}`, "success"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			caller := &OpenAPICaller{Product: "cr", Resource: "artifact-build-task", Region: "cn-beijing", Profile: resolvedOpenAPIProfile{Language: "en"}, executor: &fakeOpenAPIExecutor{response: tc.response}}
			_, err := caller.CallRaw(context.Background(), tc.api, map[string]any{"InstanceId": "cri-123", "BuildTaskId": "i2a-1yu", "Page": 1, "PageSize": 100})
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

func TestACRArtifactBuildTaskBusinessCodePassthrough(t *testing.T) {
	for _, tc := range []struct {
		name, api, response, rawCode string
	}{
		{"get unobserved absence code", "GetArtifactBuildTask", `{"Code":"BUILD_TASK_NOT_EXIST","Message":"build task does not exist","RequestId":"req-1","IsSuccess":false}`, "BUILD_TASK_NOT_EXIST"},
		{"logs unobserved absence code", "ListArtifactBuildTaskLog", `{"Code":"BUILD_NOT_EXIST","Message":"Build is not exist.","RequestId":"req-1","IsSuccess":false}`, "BUILD_NOT_EXIST"},
		{"cancel terminal task rejection", "CancelArtifactBuildTask", `{"Code":"IncorrectArtifactBuildTaskStatus","Message":"task status does not support cancel","RequestId":"req-1","IsSuccess":false}`, "IncorrectArtifactBuildTaskStatus"},
		{"get internal error", "GetArtifactBuildTask", `{"Code":"InternalError","Message":"internal","RequestId":"req-1"}`, "InternalError"},
		{"logs internal error", "ListArtifactBuildTaskLog", `{"Code":"InternalError","Message":"internal","RequestId":"req-1"}`, "InternalError"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			caller := &OpenAPICaller{Product: "cr", Resource: "artifact-build-task", Region: "cn-beijing", Profile: resolvedOpenAPIProfile{Language: "en"}, executor: &fakeOpenAPIExecutor{response: tc.response}}
			_, err := caller.CallRaw(context.Background(), tc.api, map[string]any{"InstanceId": "cri-123", "BuildTaskId": "i2a-1yu", "Page": 1, "PageSize": 100})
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

func TestACRArtifactBuildTaskNormalizationScopedToArtifactBuildTaskResource(t *testing.T) {
	for _, tc := range []struct{ product, resource string }{
		{"cr", "artifact-build-rule"},
		{"cr", "rule"},
		{"ecs", "artifact-build-task"},
	} {
		t.Run(tc.product+"/"+tc.resource, func(t *testing.T) {
			caller := &OpenAPICaller{Product: tc.product, Resource: tc.resource}
			response := map[string]any{"Code": "success", "IsSuccess": false, "Message": "rejected", "RequestId": "req-1"}
			if err := caller.resourceResponseError(&openAPIRequest{ApiName: "GetArtifactBuildTask"}, response); err != nil {
				t.Fatalf("other resources must keep the generic Code-only behavior, got %v", err)
			}
		})
	}
}

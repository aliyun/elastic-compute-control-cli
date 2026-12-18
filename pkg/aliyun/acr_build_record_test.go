package aliyun

import (
	"context"
	"errors"
	"testing"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
)

func TestACRBuildRecordSuccessResponsePasses(t *testing.T) {
	caller := &OpenAPICaller{Product: "cr", Resource: "build-record", Region: "cn-beijing", Profile: resolvedOpenAPIProfile{Language: "en"}, executor: &fakeOpenAPIExecutor{response: `{"Code":"success","IsSuccess":true,"RequestId":"req-1","BuildRecordId":"537e08ab-735e-415f-b7c2-160eb87f8abc","Status":"SUCCESS"}`}}
	resp, err := caller.CallRaw(context.Background(), "GetRepoBuildRecord", map[string]any{"InstanceId": "cri-123", "BuildRecordId": "537e08ab-735e-415f-b7c2-160eb87f8abc"})
	if err != nil {
		t.Fatalf("success response rejected: %v", err)
	}
	if resp["BuildRecordId"] != "537e08ab-735e-415f-b7c2-160eb87f8abc" {
		t.Fatalf("response = %#v", resp)
	}
}

func TestACRBuildRecordIsSuccessFalseFails(t *testing.T) {
	for _, tc := range []struct {
		name, response, rawCode string
	}{
		{"success code with false flag", `{"Code":"success","IsSuccess":false,"Message":"build record rejected","RequestId":"req-1"}`, "success"},
		{"missing code with false flag", `{"IsSuccess":false,"Message":"build record rejected","RequestId":"req-1"}`, "CloudAPIError"},
		{"false flag without message", `{"Code":"success","IsSuccess":false,"RequestId":"req-1"}`, "success"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			caller := &OpenAPICaller{Product: "cr", Resource: "build-record", Region: "cn-beijing", Profile: resolvedOpenAPIProfile{Language: "en"}, executor: &fakeOpenAPIExecutor{response: tc.response}}
			_, err := caller.CallRaw(context.Background(), "CancelRepoBuildRecord", map[string]any{"InstanceId": "cri-123", "RepoId": "crr-123", "BuildRecordId": "537e08ab-735e-415f-b7c2-160eb87f8abc"})
			var app *ecerrors.AppError
			if !errors.As(err, &app) || app.Payload().Code != "CloudAPIError" || app.Payload().Kind != "service" || app.ExitCode() != 2 {
				t.Fatalf("error = %#v, want CloudAPIError/service exit 2", err)
			}
			action := ecerrors.ActionFromError("CancelRepoBuildRecord", err)
			if action.ActionName != "CancelRepoBuildRecord" || action.RequestID != "req-1" || action.Code != tc.rawCode {
				t.Fatalf("action = %+v, want raw code %q preserved", action, tc.rawCode)
			}
		})
	}
}

func TestACRBuildRecordBusinessCodePassthrough(t *testing.T) {
	caller := &OpenAPICaller{Product: "cr", Resource: "build-record", Region: "cn-beijing", Profile: resolvedOpenAPIProfile{Language: "en"}, executor: &fakeOpenAPIExecutor{response: `{"Code":"BUILD_RECORD_NOT_EXIST","Message":"build record does not exist","RequestId":"req-1","IsSuccess":false}`}}
	_, err := caller.CallRaw(context.Background(), "GetRepoBuildRecord", map[string]any{"InstanceId": "cri-123", "BuildRecordId": "537e08ab-735e-415f-b7c2-160eb87f8abc"})
	var app *ecerrors.AppError
	if !errors.As(err, &app) || app.Payload().Code != "CloudAPIError" || app.Payload().Kind != "service" || app.ExitCode() != 2 {
		t.Fatalf("error = %#v, want unnormalized CloudAPIError/service exit 2", err)
	}
	action := ecerrors.ActionFromError("GetRepoBuildRecord", err)
	if action.RequestID != "req-1" || action.Code != "BUILD_RECORD_NOT_EXIST" {
		t.Fatalf("action = %+v, want original code/request id preserved", action)
	}
}

func TestACRBuildRecordNormalizationScopedToBuildRecordResource(t *testing.T) {
	for _, tc := range []struct{ product, resource string }{
		{"cr", "rule"},
		{"cr", "repository"},
		{"ecs", "build-record"},
	} {
		t.Run(tc.product+"/"+tc.resource, func(t *testing.T) {
			caller := &OpenAPICaller{Product: tc.product, Resource: tc.resource}
			response := map[string]any{"Code": "success", "IsSuccess": false, "Message": "rejected", "RequestId": "req-1"}
			if err := caller.resourceResponseError(&openAPIRequest{ApiName: "GetRepoBuildRecord"}, response); err != nil {
				t.Fatalf("other resources must keep the generic Code-only behavior, got %v", err)
			}
		})
	}
}

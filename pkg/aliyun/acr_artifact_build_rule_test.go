package aliyun

import (
	"context"
	"errors"
	"testing"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
)

func TestACRArtifactBuildRuleBusinessAbsenceNormalization(t *testing.T) {
	for _, tc := range []struct {
		name, api, response, code, kind, rawCode string
		exit                                     int
	}{
		{"get absent", "GetArtifactBuildRule", `{"Code":"BUILD_RULE_NOT_EXIST","Message":"Build rule is not exist.","RequestId":"req-1"}`, "NotFound", "not_found", "BUILD_RULE_NOT_EXIST", 4},
		{"get other business error", "GetArtifactBuildRule", `{"Code":"InternalError","Message":"internal","RequestId":"req-1"}`, "CloudAPIError", "service", "", 2},
		{"create absence passthrough", "CreateArtifactBuildRule", `{"Code":"BUILD_RULE_NOT_EXIST","Message":"Build rule is not exist.","RequestId":"req-1"}`, "CloudAPIError", "service", "", 2},
		{"get repository-family code passthrough", "GetArtifactBuildRule", `{"Code":"REPO_NOT_EXIST","Message":"Repo is not exist.","RequestId":"req-1"}`, "CloudAPIError", "service", "", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			caller := &OpenAPICaller{Product: "cr", Resource: "artifact-build-rule", Region: "cn-beijing", Profile: resolvedOpenAPIProfile{Language: "en"}, executor: &fakeOpenAPIExecutor{response: tc.response}}
			_, err := caller.CallRaw(context.Background(), tc.api, map[string]any{
				"InstanceId":   "cri-123",
				"ScopeType":    "REPOSITORY",
				"ScopeId":      "crr-123",
				"ArtifactType": "ACCELERATED_IMAGE",
				"BuildRuleId":  "crabr-123",
			})
			var app *ecerrors.AppError
			if !errors.As(err, &app) || app.Payload().Code != tc.code || app.Payload().Kind != tc.kind || app.ExitCode() != tc.exit {
				t.Fatalf("error = %#v, want %s/%s exit %d", err, tc.code, tc.kind, tc.exit)
			}
			action := ecerrors.ActionFromError(tc.api, err)
			if action.ActionName != tc.api || action.RequestID != "req-1" {
				t.Fatalf("action = %+v", action)
			}
			if tc.code == "NotFound" && action.Code != tc.rawCode {
				t.Fatalf("absence must preserve raw code: %+v", action)
			}
		})
	}
}

func TestACRArtifactBuildRuleSuccessResponsePasses(t *testing.T) {
	caller := &OpenAPICaller{Product: "cr", Resource: "artifact-build-rule", Region: "cn-beijing", Profile: resolvedOpenAPIProfile{Language: "en"}, executor: &fakeOpenAPIExecutor{response: `{"Code":"success","IsSuccess":true,"RequestId":"req-1","BuildRuleId":"crabr-123","ScopeType":"REPOSITORY","ScopeId":"crr-123","ArtifactType":"ACCELERATED_IMAGE","Parameters":{"ImageIndexOnly":false,"Priority":3,"PriorityFile":"L2hvbWUvdGVzdC8="}}`}}
	resp, err := caller.CallRaw(context.Background(), "GetArtifactBuildRule", map[string]any{"InstanceId": "cri-123", "BuildRuleId": "crabr-123"})
	if err != nil {
		t.Fatalf("success response rejected: %v", err)
	}
	if resp["BuildRuleId"] != "crabr-123" {
		t.Fatalf("response = %#v", resp)
	}
}

func TestACRArtifactBuildRuleAbsenceScopedToArtifactBuildRuleResource(t *testing.T) {
	for _, tc := range []struct{ product, resource, api, code string }{
		{"cr", "repository", "GetArtifactBuildRule", "BUILD_RULE_NOT_EXIST"},
		{"cr", "namespace", "GetArtifactBuildRule", "BUILD_RULE_NOT_EXIST"},
		{"cr", "rule", "GetArtifactBuildRule", "BUILD_RULE_NOT_EXIST"},
		{"ecs", "artifact-build-rule", "GetArtifactBuildRule", "BUILD_RULE_NOT_EXIST"},
	} {
		t.Run(tc.product+"/"+tc.resource, func(t *testing.T) {
			caller := &OpenAPICaller{Product: tc.product, Resource: tc.resource}
			response := map[string]any{"Code": tc.code, "Message": "Build rule is not exist.", "RequestId": "req-1"}
			err := caller.resourceResponseError(&openAPIRequest{ApiName: tc.api}, response)
			var app *ecerrors.AppError
			if !errors.As(err, &app) || app.Payload().Code != "CloudAPIError" {
				t.Fatalf("error = %#v, want unnormalized CloudAPIError", err)
			}
		})
	}
}

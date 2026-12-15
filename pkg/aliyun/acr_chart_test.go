package aliyun

import (
	"context"
	"errors"
	"testing"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
)

func TestACRChartBusinessAbsenceNormalization(t *testing.T) {
	for _, tc := range []struct {
		name, api, response, code, kind, rawCode string
		exit                                     int
	}{
		{"get namespace absent", "GetChartNamespace", `{"Code":"CHART_NAMESPACE_NOT_EXIST","Message":"Namespace is not exist.","RequestId":"req-1"}`, "NotFound", "not_found", "CHART_NAMESPACE_NOT_EXIST", 4},
		{"update namespace absent", "UpdateChartNamespace", `{"Code":"CHART_NAMESPACE_NOT_EXIST","Message":"Namespace is not exist.","RequestId":"req-1"}`, "NotFound", "not_found", "CHART_NAMESPACE_NOT_EXIST", 4},
		{"delete namespace absent", "DeleteChartNamespace", `{"Code":"CHART_NAMESPACE_NOT_EXIST","Message":"Namespace is not exist.","RequestId":"req-1"}`, "NotFound", "not_found", "CHART_NAMESPACE_NOT_EXIST", 4},
		{"get repository absent", "GetChartRepository", `{"Code":"CHART_REPO_NOT_EXIST","Message":"Repo is not exist.","RequestId":"req-1"}`, "NotFound", "not_found", "CHART_REPO_NOT_EXIST", 4},
		{"update repository absent", "UpdateChartRepository", `{"Code":"CHART_REPO_NOT_EXIST","Message":"Repo is not exist.","RequestId":"req-1"}`, "NotFound", "not_found", "CHART_REPO_NOT_EXIST", 4},
		{"delete repository absent", "DeleteChartRepository", `{"Code":"CHART_REPO_NOT_EXIST","Message":"Repo is not exist.","RequestId":"req-1"}`, "NotFound", "not_found", "CHART_REPO_NOT_EXIST", 4},
		{"get repository absent namespace", "GetChartRepository", `{"Code":"CHART_REPO_NOT_EXIST","Message":"Repo is not exist.","RequestId":"req-1"}`, "NotFound", "not_found", "CHART_REPO_NOT_EXIST", 4},
		{"get namespace other business error", "GetChartNamespace", `{"Code":"InternalError","Message":"internal","RequestId":"req-1"}`, "CloudAPIError", "service", "", 2},
		{"create namespace absence passthrough", "CreateChartNamespace", `{"Code":"CHART_NAMESPACE_NOT_EXIST","Message":"Namespace is not exist.","RequestId":"req-1"}`, "CloudAPIError", "service", "", 2},
		{"list namespace absence passthrough", "ListChartNamespace", `{"Code":"CHART_NAMESPACE_NOT_EXIST","Message":"Namespace is not exist.","RequestId":"req-1"}`, "CloudAPIError", "service", "", 2},
		{"list repository namespace absence passthrough", "ListChartRepository", `{"Code":"CHART_NAMESPACE_NOT_EXIST","Message":"Namespace is not exist.","RequestId":"req-1"}`, "CloudAPIError", "service", "", 2},
		{"create repository absence passthrough", "CreateChartRepository", `{"Code":"CHART_REPO_NOT_EXIST","Message":"Repo is not exist.","RequestId":"req-1"}`, "CloudAPIError", "service", "", 2},
		{"list release absence passthrough", "ListChartRelease", `{"Code":"CHART_REPO_NOT_EXIST","Message":"Repo is not exist.","RequestId":"req-1"}`, "CloudAPIError", "service", "", 2},
		{"get namespace image-family code passthrough", "GetChartNamespace", `{"Code":"NAMESPACE_NOT_EXIST","Message":"Namespace is not exist.","RequestId":"req-1"}`, "CloudAPIError", "service", "", 2},
		{"get repository image-family code passthrough", "GetChartRepository", `{"Code":"REPO_NOT_EXIST","Message":"Repo is not exist.","RequestId":"req-1"}`, "CloudAPIError", "service", "", 2},
		{"delete namespace image-family code passthrough", "DeleteChartNamespace", `{"Code":"NAMESPACE_NOT_EXIST","Message":"Namespace is not exist.","RequestId":"req-1"}`, "CloudAPIError", "service", "", 2},
		{"delete repository image-family code passthrough", "DeleteChartRepository", `{"Code":"REPO_NOT_EXIST","Message":"Repo is not exist.","RequestId":"req-1"}`, "CloudAPIError", "service", "", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			caller := &OpenAPICaller{Product: "cr", Resource: "chart", Region: "cn-beijing", Profile: resolvedOpenAPIProfile{Language: "en"}, executor: &fakeOpenAPIExecutor{response: tc.response}}
			_, err := caller.CallRaw(context.Background(), tc.api, map[string]any{"InstanceId": "cri-123", "NamespaceName": "ns-1", "RepoNamespaceName": "ns-1", "RepoName": "repo-1"})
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

func TestACRChartSuccessResponsePasses(t *testing.T) {
	caller := &OpenAPICaller{Product: "cr", Resource: "chart", Region: "cn-beijing", Profile: resolvedOpenAPIProfile{Language: "en"}, executor: &fakeOpenAPIExecutor{response: `{"Code":"success","IsSuccess":true,"RequestId":"req-1","NamespaceName":"ns-1","NamespaceStatus":"NORMAL"}`}}
	resp, err := caller.CallRaw(context.Background(), "GetChartNamespace", map[string]any{"InstanceId": "cri-123", "NamespaceName": "ns-1"})
	if err != nil {
		t.Fatalf("success response rejected: %v", err)
	}
	if resp["NamespaceName"] != "ns-1" {
		t.Fatalf("response = %#v", resp)
	}
}

func TestACRChartAbsenceScopedToChartResource(t *testing.T) {
	for _, tc := range []struct{ product, resource, api, code string }{
		{"cr", "instance", "GetChartNamespace", "CHART_NAMESPACE_NOT_EXIST"},
		{"cr", "namespace", "GetChartNamespace", "CHART_NAMESPACE_NOT_EXIST"},
		{"cr", "repository", "GetChartRepository", "CHART_REPO_NOT_EXIST"},
		{"ecs", "chart", "GetChartNamespace", "CHART_NAMESPACE_NOT_EXIST"},
	} {
		t.Run(tc.product+"/"+tc.resource, func(t *testing.T) {
			caller := &OpenAPICaller{Product: tc.product, Resource: tc.resource}
			response := map[string]any{"Code": tc.code, "Message": "Namespace is not exist.", "RequestId": "req-1"}
			err := caller.resourceResponseError(&openAPIRequest{ApiName: tc.api}, response)
			var app *ecerrors.AppError
			if !errors.As(err, &app) || app.Payload().Code != "CloudAPIError" {
				t.Fatalf("error = %#v, want unnormalized CloudAPIError", err)
			}
		})
	}
}

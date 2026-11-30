package aliyun

import (
	"context"
	"errors"
	"strings"
	"testing"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
)

func TestACRNamespaceCreateRequestContract(t *testing.T) {
	caller := &OpenAPICaller{Product: "cr", Resource: "namespace", Region: "cn-beijing", Profile: resolvedOpenAPIProfile{Language: "en"}}
	req, err := caller.commonRequest("CreateNamespace", map[string]any{
		"InstanceId":     "cri-123",
		"NamespaceName":  "ns-1",
		"AutoCreateRepo": false,
		"DefaultRepoConfiguration": map[string]any{
			"RepoType":        "PRIVATE",
			"TagImmutability": true,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if req.Method != "POST" || req.Version != "2018-12-01" || req.Domain != "cr.cn-beijing.aliyuncs.com" {
		t.Fatalf("wrong RPC request: %+v", req)
	}
	if req.QueryParams["InstanceId"] != "cri-123" || req.QueryParams["NamespaceName"] != "ns-1" || req.QueryParams["AutoCreateRepo"] != "false" {
		t.Fatalf("query params = %#v", req.QueryParams)
	}
	config := req.QueryParams["DefaultRepoConfiguration"]
	if !strings.Contains(config, `"RepoType":"PRIVATE"`) || !strings.Contains(config, `"TagImmutability":true`) {
		t.Fatalf("DefaultRepoConfiguration must serialize CamelCase JSON: %q", config)
	}
	if _, ok := req.QueryParams["DefaultRepoType"]; ok {
		t.Fatalf("deprecated DefaultRepoType must not be sent: %#v", req.QueryParams)
	}
}

func TestACRNamespaceBusinessAbsenceNormalization(t *testing.T) {
	for _, tc := range []struct {
		name, api, response, code, kind string
		exit                            int
	}{
		{"get absent", "GetNamespace", `{"Code":"NAMESPACE_NOT_EXIST","Message":"Namespace is not exist.","RequestId":"req-1"}`, "NotFound", "not_found", 4},
		{"update absent", "UpdateNamespace", `{"Code":"NAMESPACE_NOT_EXIST","Message":"Namespace is not exist.","RequestId":"req-1"}`, "NotFound", "not_found", 4},
		{"delete absent", "DeleteNamespace", `{"Code":"NAMESPACE_NOT_EXIST","Message":"Namespace is not exist.","RequestId":"req-1"}`, "NotFound", "not_found", 4},
		{"get other business error", "GetNamespace", `{"Code":"InternalError","Message":"internal","RequestId":"req-1"}`, "CloudAPIError", "service", 2},
		{"create absence passthrough", "CreateNamespace", `{"Code":"NAMESPACE_NOT_EXIST","Message":"Namespace is not exist.","RequestId":"req-1"}`, "CloudAPIError", "service", 2},
		{"list absence passthrough", "ListNamespace", `{"Code":"NAMESPACE_NOT_EXIST","Message":"Namespace is not exist.","RequestId":"req-1"}`, "CloudAPIError", "service", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			caller := &OpenAPICaller{Product: "cr", Resource: "namespace", Region: "cn-beijing", Profile: resolvedOpenAPIProfile{Language: "en"}, executor: &fakeOpenAPIExecutor{response: tc.response}}
			_, err := caller.CallRaw(context.Background(), tc.api, map[string]any{"InstanceId": "cri-123", "NamespaceName": "ns-1"})
			var app *ecerrors.AppError
			if !errors.As(err, &app) || app.Payload().Code != tc.code || app.Payload().Kind != tc.kind || app.ExitCode() != tc.exit {
				t.Fatalf("error = %#v, want %s/%s exit %d", err, tc.code, tc.kind, tc.exit)
			}
			action := ecerrors.ActionFromError(tc.api, err)
			if action.ActionName != tc.api || action.RequestID != "req-1" {
				t.Fatalf("action = %+v", action)
			}
			if tc.code == "NotFound" {
				if action.Code != "NAMESPACE_NOT_EXIST" || action.Message != "Namespace is not exist." {
					t.Fatalf("absence must preserve raw code/message: %+v", action)
				}
			}
		})
	}
}

func TestACRNamespaceSuccessResponsePasses(t *testing.T) {
	caller := &OpenAPICaller{Product: "cr", Resource: "namespace", Region: "cn-beijing", Profile: resolvedOpenAPIProfile{Language: "en"}, executor: &fakeOpenAPIExecutor{response: `{"Code":"success","IsSuccess":true,"RequestId":"req-1","NamespaceName":"ns-1","NamespaceStatus":"NORMAL"}`}}
	resp, err := caller.CallRaw(context.Background(), "GetNamespace", map[string]any{"InstanceId": "cri-123", "NamespaceName": "ns-1"})
	if err != nil {
		t.Fatalf("success response rejected: %v", err)
	}
	if resp["NamespaceName"] != "ns-1" {
		t.Fatalf("response = %#v", resp)
	}
}

func TestACRNamespaceAbsenceScopedToNamespaceResource(t *testing.T) {
	for _, tc := range []struct{ product, resource string }{
		{"cr", "instance"},
		{"cr", "repository"},
		{"ecs", "namespace"},
	} {
		t.Run(tc.product+"/"+tc.resource, func(t *testing.T) {
			caller := &OpenAPICaller{Product: tc.product, Resource: tc.resource}
			response := map[string]any{"Code": "NAMESPACE_NOT_EXIST", "Message": "Namespace is not exist.", "RequestId": "req-1"}
			err := caller.resourceResponseError(&openAPIRequest{ApiName: "GetNamespace"}, response)
			var app *ecerrors.AppError
			if !errors.As(err, &app) || app.Payload().Code != "CloudAPIError" {
				t.Fatalf("error = %#v, want unnormalized CloudAPIError", err)
			}
		})
	}
}

package aliyun

import (
	"context"
	"errors"
	"testing"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
)

func TestACRCustomDomainBusinessAbsenceNormalization(t *testing.T) {
	for _, tc := range []struct {
		name, api, response, code, kind, rawCode string
		exit                                     int
	}{
		{"get absent", "GetInstanceCustomizedDomain", `{"Code":"DOMAIN_NOT_EXIST","Message":"Domain not exist.","RequestId":"req-1"}`, "NotFound", "not_found", "DOMAIN_NOT_EXIST", 4},
		{"update absent", "UpdateInstanceCustomizedDomain", `{"Code":"DOMAIN_NOT_EXIST","Message":"Domain not exist.","RequestId":"req-1"}`, "NotFound", "not_found", "DOMAIN_NOT_EXIST", 4},
		{"delete unexpected absence code passthrough", "DeleteInstanceCustomizedDomain", `{"Code":"DOMAIN_NOT_EXIST","Message":"Domain not exist.","RequestId":"req-1"}`, "CloudAPIError", "service", "", 2},
		{"get other business error", "GetInstanceCustomizedDomain", `{"Code":"InternalError","Message":"internal","RequestId":"req-1"}`, "CloudAPIError", "service", "", 2},
		{"create absence passthrough", "CreateInstanceCustomizedDomain", `{"Code":"DOMAIN_NOT_EXIST","Message":"Domain not exist.","RequestId":"req-1"}`, "CloudAPIError", "service", "", 2},
		{"get image-family code passthrough", "GetInstanceCustomizedDomain", `{"Code":"REPO_NOT_EXIST","Message":"Repo is not exist.","RequestId":"req-1"}`, "CloudAPIError", "service", "", 2},
		{"get chart-family code passthrough", "GetInstanceCustomizedDomain", `{"Code":"CHART_NAMESPACE_NOT_EXIST","Message":"Namespace is not exist.","RequestId":"req-1"}`, "CloudAPIError", "service", "", 2},
		{"delete namespace-family code passthrough", "DeleteInstanceCustomizedDomain", `{"Code":"NAMESPACE_NOT_EXIST","Message":"Namespace is not exist.","RequestId":"req-1"}`, "CloudAPIError", "service", "", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			caller := &OpenAPICaller{Product: "cr", Resource: "custom-domain", Region: "ap-southeast-1", Profile: resolvedOpenAPIProfile{Language: "en"}, executor: &fakeOpenAPIExecutor{response: tc.response}}
			_, err := caller.CallRaw(context.Background(), tc.api, map[string]any{"InstanceId": "cri-123", "ModuleName": "Registry", "Domain": "registry.example.com"})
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

func TestACRCustomDomainSuccessResponsePasses(t *testing.T) {
	caller := &OpenAPICaller{Product: "cr", Resource: "custom-domain", Region: "ap-southeast-1", Profile: resolvedOpenAPIProfile{Language: "en"}, executor: &fakeOpenAPIExecutor{response: `{"Code":"success","IsSuccess":true,"RequestId":"req-1","InstanceId":"cri-123","ModuleName":"Registry","Domain":"registry.example.com","CertId":"26927444","DomainType":"USER","EndpointType":"internet","RegionId":"ap-southeast-1","CreateTime":1571926439000,"ModifiedTime":1638259914000}`}}
	resp, err := caller.CallRaw(context.Background(), "GetInstanceCustomizedDomain", map[string]any{"InstanceId": "cri-123", "ModuleName": "Registry", "Domain": "registry.example.com"})
	if err != nil {
		t.Fatalf("success response rejected: %v", err)
	}
	if resp["Domain"] != "registry.example.com" || resp["CertId"] != "26927444" {
		t.Fatalf("response = %#v", resp)
	}
}

func TestACRCustomDomainDeleteUnboundSuccessPasses(t *testing.T) {
	caller := &OpenAPICaller{Product: "cr", Resource: "custom-domain", Region: "ap-southeast-1", Profile: resolvedOpenAPIProfile{Language: "en"}, executor: &fakeOpenAPIExecutor{response: `{"Code":"success","IsSuccess":true,"RequestId":"req-1"}`}}
	resp, err := caller.CallRaw(context.Background(), "DeleteInstanceCustomizedDomain", map[string]any{"InstanceId": "cri-123", "ModuleName": "Registry", "Domain": "absent.example.com"})
	if err != nil {
		t.Fatalf("unbound delete success response rejected: %v", err)
	}
	if resp["Code"] != "success" || resp["IsSuccess"] != true {
		t.Fatalf("response = %#v", resp)
	}
}

func TestACRCustomDomainAbsenceScopedToCustomDomainResource(t *testing.T) {
	for _, tc := range []struct{ product, resource, api, code string }{
		{"cr", "instance", "GetInstanceCustomizedDomain", "DOMAIN_NOT_EXIST"},
		{"cr", "namespace", "GetInstanceCustomizedDomain", "DOMAIN_NOT_EXIST"},
		{"cr", "repository", "DeleteInstanceCustomizedDomain", "DOMAIN_NOT_EXIST"},
		{"cr", "chart", "UpdateInstanceCustomizedDomain", "DOMAIN_NOT_EXIST"},
		{"ecs", "custom-domain", "GetInstanceCustomizedDomain", "DOMAIN_NOT_EXIST"},
	} {
		t.Run(tc.product+"/"+tc.resource, func(t *testing.T) {
			caller := &OpenAPICaller{Product: tc.product, Resource: tc.resource}
			response := map[string]any{"Code": tc.code, "Message": "Domain not exist.", "RequestId": "req-1"}
			err := caller.resourceResponseError(&openAPIRequest{ApiName: tc.api}, response)
			var app *ecerrors.AppError
			if !errors.As(err, &app) || app.Payload().Code != "CloudAPIError" {
				t.Fatalf("error = %#v, want unnormalized CloudAPIError", err)
			}
		})
	}
}

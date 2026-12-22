package aliyun

import (
	"context"
	"errors"
	"testing"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
)

func TestACRPrivatelinkEndpointBusinessAbsenceNormalization(t *testing.T) {
	for _, tc := range []struct {
		name, api, response, code, kind, rawCode string
		exit                                     int
	}{
		{"get absent", "GetPrivateLinkEndpoint", `{"Code":"ENDPOINT_NOT_EXIST","Message":"Endpoint not exist.","RequestId":"req-1"}`, "NotFound", "not_found", "ENDPOINT_NOT_EXIST", 4},
		{"delete absent", "DeletePrivateLinkEndpoint", `{"Code":"ENDPOINT_NOT_EXIST","Message":"Endpoint not exist.","RequestId":"req-1"}`, "NotFound", "not_found", "ENDPOINT_NOT_EXIST", 4},
		{"get other business error", "GetPrivateLinkEndpoint", `{"Code":"InternalError","Message":"internal","RequestId":"req-1"}`, "CloudAPIError", "service", "", 2},
		{"create absence passthrough", "CreatePrivateLinkEndpoint", `{"Code":"ENDPOINT_NOT_EXIST","Message":"Endpoint not exist.","RequestId":"req-1"}`, "CloudAPIError", "service", "", 2},
		{"list absence passthrough", "ListPrivateLinkEndpoints", `{"Code":"ENDPOINT_NOT_EXIST","Message":"Endpoint not exist.","RequestId":"req-1"}`, "CloudAPIError", "service", "", 2},
		{"get service-family code passthrough", "GetPrivateLinkEndpoint", `{"Code":"ENDPOINT_SERVICE_NOT_EXIST","Message":"Endpoint service not exist.","RequestId":"req-1"}`, "CloudAPIError", "service", "", 2},
		{"get repository-family code passthrough", "GetPrivateLinkEndpoint", `{"Code":"REPO_NOT_EXIST","Message":"Repo is not exist.","RequestId":"req-1"}`, "CloudAPIError", "service", "", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			caller := &OpenAPICaller{Product: "cr", Resource: "privatelink-endpoint", Region: "cn-beijing", Profile: resolvedOpenAPIProfile{Language: "en"}, executor: &fakeOpenAPIExecutor{response: tc.response}}
			_, err := caller.CallRaw(context.Background(), tc.api, map[string]any{"InstanceId": "cri-123", "ServiceId": "creps-123", "EndpointId": "crep-123"})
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

func TestACRPrivatelinkEndpointSuccessResponsePasses(t *testing.T) {
	caller := &OpenAPICaller{Product: "cr", Resource: "privatelink-endpoint", Region: "cn-beijing", Profile: resolvedOpenAPIProfile{Language: "en"}, executor: &fakeOpenAPIExecutor{response: `{"Code":"success","Success":true,"RequestId":"req-1","EndpointId":"crep-123","InstanceId":"cri-123","ServiceId":"creps-123","Status":"RUNNING","VpcId":"vpc-123","SecurityGroupId":"sg-123","OwnerUserId":"123456","CreateTime":1563767620000,"ModifyTime":1571926439000,"Zones":[{"ZoneId":"cn-beijing-d","VswitchId":"vsw-123","Ip":"172.17.64.105"}]}`}}
	resp, err := caller.CallRaw(context.Background(), "GetPrivateLinkEndpoint", map[string]any{"InstanceId": "cri-123", "ServiceId": "creps-123", "EndpointId": "crep-123"})
	if err != nil {
		t.Fatalf("success response rejected: %v", err)
	}
	if resp["EndpointId"] != "crep-123" || resp["Status"] != "RUNNING" {
		t.Fatalf("response = %#v", resp)
	}
}

func TestACRPrivatelinkEndpointAbsenceScopedToPrivatelinkEndpointResource(t *testing.T) {
	for _, tc := range []struct{ product, resource, api, code string }{
		{"cr", "instance", "GetPrivateLinkEndpoint", "ENDPOINT_NOT_EXIST"},
		{"cr", "namespace", "GetPrivateLinkEndpoint", "ENDPOINT_NOT_EXIST"},
		{"cr", "repository", "DeletePrivateLinkEndpoint", "ENDPOINT_NOT_EXIST"},
		{"cr", "privatelink-endpoint-service", "GetPrivateLinkEndpoint", "ENDPOINT_NOT_EXIST"},
		{"ecs", "privatelink-endpoint", "GetPrivateLinkEndpoint", "ENDPOINT_NOT_EXIST"},
	} {
		t.Run(tc.product+"/"+tc.resource, func(t *testing.T) {
			caller := &OpenAPICaller{Product: tc.product, Resource: tc.resource}
			response := map[string]any{"Code": tc.code, "Message": "Endpoint not exist.", "RequestId": "req-1"}
			err := caller.resourceResponseError(&openAPIRequest{ApiName: tc.api}, response)
			var app *ecerrors.AppError
			if !errors.As(err, &app) || app.Payload().Code != "CloudAPIError" {
				t.Fatalf("error = %#v, want unnormalized CloudAPIError", err)
			}
		})
	}
}

func TestACRPrivatelinkEndpointDetailMustProveIdentity(t *testing.T) {
	for _, tc := range []struct {
		name, response string
		valid          bool
	}{
		{"failure without code", `{"RequestId":"req-x","Success":false,"EndpointId":"crep-a","Message":"rejected"}`, false},
		{"contradiction", `{"RequestId":"req-x","Code":"success","Success":false,"EndpointId":"crep-a"}`, false},
		{"empty", `{}`, false},
		{"missing ID", `{"RequestId":"req-x","Success":true}`, false},
		{"wrong ID", `{"RequestId":"req-x","EndpointId":"crep-other"}`, false},
		{"wrong service", `{"RequestId":"req-x","EndpointId":"crep-a","ServiceId":"creps-other"}`, false},
		{"wrong instance", `{"RequestId":"req-x","EndpointId":"crep-a","InstanceId":"cri-other"}`, false},
		{"still present", `{"Success":true,"RequestId":"req-x","EndpointId":"crep-a","Status":"DELETING"}`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			caller := &OpenAPICaller{Product: "cr", Resource: "privatelink-endpoint", Region: "cn-beijing", Profile: resolvedOpenAPIProfile{Language: "en"}, executor: &fakeOpenAPIExecutor{response: tc.response}}
			resp, err := caller.CallRaw(context.Background(), "GetPrivateLinkEndpoint", map[string]any{"InstanceId": "cri-a", "ServiceId": "creps-a", "EndpointId": "crep-a"})
			if tc.valid {
				if err != nil || resp["Status"] != "DELETING" {
					t.Fatalf("response=%v err=%v", resp, err)
				}
				return
			}
			var app *ecerrors.AppError
			if !errors.As(err, &app) || app.ExitCode() != 2 || app.Payload().Code != "CloudAPIError" {
				t.Fatalf("response=%v error=%v", resp, err)
			}
			a := ecerrors.ActionFromError("GetPrivateLinkEndpoint", err)
			if tc.response != "{}" && a.RequestID != "req-x" {
				t.Fatalf("lost request ID: %+v", a)
			}
		})
	}
}

package aliyun

import (
	"context"
	"errors"
	"testing"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
)

func TestACRRepositoryAbsenceBusinessCodeNormalizesNotFound(t *testing.T) {
	for _, apiName := range []string{"GetRepository", "UpdateRepository", "DeleteRepository", "ListRepoTag"} {
		t.Run(apiName, func(t *testing.T) {
			caller := &OpenAPICaller{
				Product: "cr", Resource: "repository", Region: "cn-beijing",
				executor: &fakeOpenAPIExecutor{response: `{"Code":"REPO_NOT_EXIST","Message":"Repo is not exist.","RequestId":"req-147"}`},
			}
			response, err := caller.CallRaw(context.Background(), apiName, map[string]any{"InstanceId": "cri-test", "RepoId": "crr-test"})
			if response != nil {
				t.Fatalf("absence response leaked a result: %+v", response)
			}
			var appErr *ecerrors.AppError
			if !errors.As(err, &appErr) {
				t.Fatalf("absence response did not produce an app error: %v", err)
			}
			if appErr.Payload().Kind != string(ecerrors.CategoryNotFound) || appErr.Payload().Code != "NotFound" || appErr.ExitCode() != 4 {
				t.Fatalf("absence business code not normalized to NotFound: %+v", appErr.Payload())
			}
			action := ecerrors.ActionFromError(apiName, err)
			if action.Code != "REPO_NOT_EXIST" || action.Message != "Repo is not exist." || action.RequestID != "req-147" {
				t.Fatalf("raw provider evidence lost from actions: %+v", action)
			}
		})
	}
}

func TestACRRepositoryBusinessErrorScopeAndPassthrough(t *testing.T) {
	absence := map[string]any{"Code": "REPO_NOT_EXIST", "Message": "Repo is not exist.", "RequestId": "req-147"}
	for _, tc := range []struct {
		name     string
		product  string
		resource string
		apiName  string
		response map[string]any
		wantKind string
	}{
		{"create passthrough", "cr", "repository", "CreateRepository", absence, string(ecerrors.CategoryService)},
		{"other failure code", "cr", "repository", "GetRepository", map[string]any{"Code": "InternalError", "Message": "The request processing has failed due to some unknown error.", "RequestId": "req-500"}, string(ecerrors.CategoryService)},
		{"namespace resource untouched", "cr", "namespace", "GetRepository", absence, string(ecerrors.CategoryService)},
		{"other product untouched", "ecs", "repository", "GetRepository", absence, string(ecerrors.CategoryService)},
		{"product code case", "CR", "repository", "GetRepository", absence, string(ecerrors.CategoryNotFound)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			caller := &OpenAPICaller{Product: tc.product, Resource: tc.resource}
			err := caller.resourceResponseError(&openAPIRequest{ApiName: tc.apiName}, tc.response)
			var appErr *ecerrors.AppError
			if !errors.As(err, &appErr) || appErr.Payload().Kind != tc.wantKind || appErr.Payload().Code == "" {
				t.Fatalf("business error scope changed: %v", err)
			}
			if tc.wantKind == string(ecerrors.CategoryService) && appErr.Payload().Code != "CloudAPIError" {
				t.Fatalf("service passthrough code changed: %+v", appErr.Payload())
			}
		})
	}
	caller := &OpenAPICaller{Product: "cr", Resource: "repository"}
	for _, code := range []any{"", "success", 200, "ok"} {
		if err := caller.resourceResponseError(&openAPIRequest{ApiName: "GetRepository"}, map[string]any{"Code": code}); err != nil {
			t.Fatalf("success business code rejected: %v", err)
		}
	}
	err := caller.resourceResponseError(&openAPIRequest{ApiName: "GetRepository"}, map[string]any{"Code": "REPO_NOT_EXIST", "RequestId": "req-empty"})
	var appErr *ecerrors.AppError
	if !errors.As(err, &appErr) || appErr.Payload().Kind != string(ecerrors.CategoryNotFound) {
		t.Fatalf("absence without message lost normalization: %v", err)
	}
	if action := ecerrors.ActionFromError("GetRepository", err); action.RequestID != "req-empty" || action.Code != "REPO_NOT_EXIST" {
		t.Fatalf("absence metadata lost: %+v", action)
	}
}

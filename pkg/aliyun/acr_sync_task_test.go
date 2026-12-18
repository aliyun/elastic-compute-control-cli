package aliyun

import (
	"errors"
	"testing"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
)

func TestACRSyncTaskCancelAbsenceNormalizesNotFound(t *testing.T) {
	caller := &OpenAPICaller{Product: "cr", Resource: "sync-task"}
	response := map[string]any{
		"Code":      "SYNC_TASK_NOT_EXIST",
		"Message":   "Sync task is not exist.",
		"RequestId": "req-cancel-absent",
	}
	err := caller.resourceResponseError(&openAPIRequest{ApiName: "CancelRepoSyncTask"}, response)
	var appErr *ecerrors.AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("cancel absence did not produce an app error: %v", err)
	}
	if appErr.Payload().Kind != string(ecerrors.CategoryNotFound) || appErr.Payload().Code != "NotFound" || appErr.ExitCode() != 4 {
		t.Fatalf("cancel absence not normalized to NotFound: %+v", appErr.Payload())
	}
	action := ecerrors.ActionFromError("CancelRepoSyncTask", err)
	if action.Code != "SYNC_TASK_NOT_EXIST" || action.Message != "Sync task is not exist." || action.RequestID != "req-cancel-absent" {
		t.Fatalf("raw provider evidence lost: %+v", action)
	}
}

func TestACRSyncTaskBusinessErrorScopeAndPassthrough(t *testing.T) {
	cases := []struct {
		name     string
		product  string
		resource string
		apiName  string
		response map[string]any
		wantKind string
	}{
		{"get absence code not mapped", "cr", "sync-task", "GetRepoSyncTask", map[string]any{"Code": "SYNC_TASK_NOT_EXIST"}, string(ecerrors.CategoryService)},
		{"create absence code not mapped", "cr", "sync-task", "CreateRepoSyncTask", map[string]any{"Code": "SYNC_TASK_NOT_EXIST"}, string(ecerrors.CategoryService)},
		{"list absence code not mapped", "cr", "sync-task", "ListRepoSyncTask", map[string]any{"Code": "SYNC_TASK_NOT_EXIST"}, string(ecerrors.CategoryService)},
		{"capability code passthrough", "cr", "sync-task", "CreateRepoSyncTask", map[string]any{"Code": "INSATNCE_UNSUPPORT_CAPABILITY"}, string(ecerrors.CategoryService)},
		{"privilege code passthrough", "cr", "sync-task", "CancelRepoSyncTask", map[string]any{"Code": "NoPrivilege"}, string(ecerrors.CategoryService)},
		{"authentication code passthrough", "cr", "sync-task", "CancelRepoSyncTask", map[string]any{"Code": "AUTHENTICATION_FAILED"}, string(ecerrors.CategoryService)},
		{"system code passthrough", "cr", "sync-task", "CancelRepoSyncTask", map[string]any{"Code": "SystemError"}, string(ecerrors.CategoryService)},
		{"other resource untouched", "cr", "rule", "CancelRepoSyncTask", map[string]any{"Code": "SYNC_TASK_NOT_EXIST"}, string(ecerrors.CategoryService)},
		{"other product untouched", "ecs", "sync-task", "CancelRepoSyncTask", map[string]any{"Code": "SYNC_TASK_NOT_EXIST"}, string(ecerrors.CategoryService)},
		{"product code case", "CR", "sync-task", "CancelRepoSyncTask", map[string]any{"Code": "SYNC_TASK_NOT_EXIST"}, string(ecerrors.CategoryNotFound)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			caller := &OpenAPICaller{Product: tc.product, Resource: tc.resource}
			err := caller.resourceResponseError(&openAPIRequest{ApiName: tc.apiName}, tc.response)
			var appErr *ecerrors.AppError
			if !errors.As(err, &appErr) || appErr.Payload().Kind != tc.wantKind {
				t.Fatalf("business error scope changed: %v", err)
			}
			if tc.wantKind == string(ecerrors.CategoryService) && appErr.Payload().Code != "CloudAPIError" {
				t.Fatalf("service passthrough code changed: %+v", appErr.Payload())
			}
		})
	}
	caller := &OpenAPICaller{Product: "cr", Resource: "sync-task"}
	for _, code := range []any{"", "success", 0, 200, "ok"} {
		if err := caller.resourceResponseError(&openAPIRequest{ApiName: "CancelRepoSyncTask"}, map[string]any{"Code": code}); err != nil {
			t.Fatalf("success business code rejected: %v", err)
		}
	}
}

func TestValidateACRSyncTaskInputIDPrefix(t *testing.T) {
	caller := &OpenAPICaller{Product: "cr", Resource: "sync-task"}
	for _, action := range []string{"get", "cancel"} {
		input := map[string]any{"id": "rst-zxjkiv5oil6f", "instance": "cri-src"}
		if err := caller.ValidateOperation(nil, "sync-task", action, input); err != nil {
			t.Fatalf("valid %s prefix rejected: %v", action, err)
		}
		input["id"] = "crsr-rule"
		err := caller.ValidateOperation(nil, "sync-task", action, input)
		var appErr *ecerrors.AppError
		if !errors.As(err, &appErr) || appErr.Payload().Code != "InvalidSyncTaskID" || appErr.ExitCode() != 1 {
			t.Fatalf("bad %s prefix err = %#v, want InvalidSyncTaskID exit 1", action, err)
		}
		if appErr.Payload().Field != "id" {
			t.Fatalf("bad %s prefix field = %q, want id", action, appErr.Payload().Field)
		}
	}
	for _, action := range []string{"create", "list"} {
		if err := caller.ValidateOperation(nil, "sync-task", action, map[string]any{"id": "not-a-task"}); err != nil {
			t.Fatalf("%s must not validate an ID prefix: %v", action, err)
		}
	}
	for _, caller := range []*OpenAPICaller{
		{Product: "cr", Resource: "namespace"},
		{Product: "ecs", Resource: "sync-task"},
	} {
		if err := caller.ValidateOperation(nil, caller.Resource, "get", map[string]any{"id": "crsr-rule"}); err != nil {
			t.Fatalf("scope leaked to %s/%s: %v", caller.Product, caller.Resource, err)
		}
	}
}

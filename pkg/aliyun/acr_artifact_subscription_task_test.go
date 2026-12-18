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

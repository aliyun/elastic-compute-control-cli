package acr

import (
	"context"
	stderrors "errors"
	"reflect"
	"testing"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
)

type acrPrivateLinkEndpointServiceHookCaller struct {
	response map[string]any
	err      error
	calls    []string
	requests []map[string]any
}

func (c *acrPrivateLinkEndpointServiceHookCaller) CallRaw(_ context.Context, operation string, request map[string]any) (map[string]any, error) {
	c.calls = append(c.calls, operation)
	c.requests = append(c.requests, request)
	return c.response, c.err
}

func TestEnsureACRPrivateLinkEndpointServiceEmptyAllowsEmptyService(t *testing.T) {
	for _, total := range []any{"0", 0, float64(0)} {
		caller := &acrPrivateLinkEndpointServiceHookCaller{response: map[string]any{"RequestId": "req-list", "TotalCount": total}}
		request := map[string]any{"InstanceId": "cri-123", "ServiceId": "creps-123"}
		resolved, err := ensureACRPrivateLinkEndpointServiceEmpty(context.Background(), caller, request)
		if err != nil {
			t.Fatalf("ensure error for TotalCount=%#v: %v", total, err)
		}
		if !reflect.DeepEqual(resolved, request) {
			t.Fatalf("resolved = %#v, want unchanged request", resolved)
		}
		if len(caller.calls) != 1 || caller.calls[0] != "ListPrivateLinkEndpoints" {
			t.Fatalf("calls = %#v, want one ListPrivateLinkEndpoints", caller.calls)
		}
		preflight := caller.requests[0]
		if preflight["InstanceId"] != "cri-123" || preflight["ServiceId"] != "creps-123" || preflight["MaxResults"] != 1 {
			t.Fatalf("ListPrivateLinkEndpoints request = %#v", preflight)
		}
	}
}

func TestEnsureACRPrivateLinkEndpointServiceEmptyRejectsNonEmptyService(t *testing.T) {
	for _, total := range []any{"3", 2, float64(1)} {
		caller := &acrPrivateLinkEndpointServiceHookCaller{response: map[string]any{"RequestId": "req-list", "TotalCount": total}}
		_, err := ensureACRPrivateLinkEndpointServiceEmpty(context.Background(), caller, map[string]any{"InstanceId": "cri-123", "ServiceId": "creps-123"})
		var appErr *ecerrors.AppError
		if !stderrors.As(err, &appErr) || appErr.Payload().Code != "DependencyViolation" || appErr.ExitCode() != 2 {
			t.Fatalf("error for TotalCount=%#v = %#v, want DependencyViolation exit 2", total, err)
		}
		actions := appErr.Actions()
		if len(actions) != 1 || actions[0].ActionName != "ListPrivateLinkEndpoints" || actions[0].RequestID != "req-list" {
			t.Fatalf("actions = %#v", actions)
		}
	}
}

func TestEnsureACRPrivateLinkEndpointServiceEmptyPropagatesPreflightError(t *testing.T) {
	caller := &acrPrivateLinkEndpointServiceHookCaller{err: ecerrors.Service("CloudAPIError", "list failed", false, ecerrors.WithRequestID("req-list"))}
	_, err := ensureACRPrivateLinkEndpointServiceEmpty(context.Background(), caller, map[string]any{"InstanceId": "cri-123", "ServiceId": "creps-123"})
	var appErr *ecerrors.AppError
	if !stderrors.As(err, &appErr) || appErr.Payload().Code != "CloudAPIError" {
		t.Fatalf("error = %#v, want propagated CloudAPIError", err)
	}
	actions := appErr.Actions()
	if len(actions) != 1 || actions[0].ActionName != "ListPrivateLinkEndpoints" || actions[0].RequestID != "req-list" {
		t.Fatalf("actions = %#v", actions)
	}
}

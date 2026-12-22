package acr

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"math"
	"reflect"
	"testing"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/i18n"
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
	for _, total := range []any{"0", 0, int64(0), float64(0), json.Number("0")} {
		for _, empty := range []map[string]any{
			{},
			{"Endpoints": []any{}},
			{"Endpoints": []map[string]any{}},
			{"NextToken": ""},
			{"Endpoints": []any{}, "NextToken": ""},
		} {
			response := map[string]any{"RequestId": "req-list", "TotalCount": total}
			for key, value := range empty {
				response[key] = value
			}
			caller := &acrPrivateLinkEndpointServiceHookCaller{response: response}
			request := map[string]any{"InstanceId": "cri-123", "ServiceId": "creps-123"}
			resolved, err := ensureACRPrivateLinkEndpointServiceEmpty(context.Background(), caller, request)
			if err != nil {
				t.Fatalf("ensure error for response %#v: %v", response, err)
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
}

func TestEnsureACRPrivateLinkEndpointServiceEmptyRejectsProvenDependencies(t *testing.T) {
	wantMessage := i18n.NewLocalizer("en").Message("DependencyViolation")
	for _, response := range []map[string]any{
		{"RequestId": "req-list", "TotalCount": "3"},
		{"RequestId": "req-list", "TotalCount": 2},
		{"RequestId": "req-list", "TotalCount": float64(1)},
		{"RequestId": "req-list", "TotalCount": json.Number("2")},
		{"RequestId": "req-list", "TotalCount": "0", "Endpoints": []any{map[string]any{"EndpointId": "crep-123"}}},
		{"RequestId": "req-list", "TotalCount": 0, "Endpoints": []map[string]any{{"EndpointId": "crep-123"}}},
		{"RequestId": "req-list", "TotalCount": 2, "Endpoints": []any{map[string]any{"EndpointId": "crep-123"}}, "NextToken": "token-2"},
		{"RequestId": "req-list", "TotalCount": "many", "Endpoints": []any{map[string]any{"EndpointId": "crep-123"}}},
		{"RequestId": "req-list", "TotalCount": -1, "Endpoints": []any{map[string]any{"EndpointId": "crep-123"}}},
		{"RequestId": "req-list", "TotalCount": float64(0.5), "Endpoints": []any{map[string]any{"EndpointId": "crep-123"}}},
		{"RequestId": "req-list", "TotalCount": 2, "Endpoints": "not-an-array"},
	} {
		caller := &acrPrivateLinkEndpointServiceHookCaller{response: response}
		_, err := ensureACRPrivateLinkEndpointServiceEmpty(context.Background(), caller, map[string]any{"InstanceId": "cri-123", "ServiceId": "creps-123"})
		var appErr *ecerrors.AppError
		if !stderrors.As(err, &appErr) || appErr.Payload().Code != "DependencyViolation" || appErr.ExitCode() != 2 {
			t.Fatalf("error for response %#v = %#v, want DependencyViolation exit 2", response, err)
		}
		if appErr.Payload().Message != wantMessage {
			t.Fatalf("message for response %#v = %q, want %q", response, appErr.Payload().Message, wantMessage)
		}
		actions := appErr.Actions()
		if len(actions) != 1 || actions[0].ActionName != "ListPrivateLinkEndpoints" || actions[0].RequestID != "req-list" {
			t.Fatalf("actions for response %#v = %#v", response, actions)
		}
		if len(caller.calls) != 1 || caller.calls[0] != "ListPrivateLinkEndpoints" {
			t.Fatalf("calls for response %#v = %#v, want only the preflight", response, caller.calls)
		}
	}
}

func TestEnsureACRPrivateLinkEndpointServiceEmptyRejectsUnprovableEmpty(t *testing.T) {
	wantMessage := i18n.NewLocalizer("en").Message("ACRPrivateLinkEndpointEmptyUnverified")
	for _, response := range []map[string]any{
		{"RequestId": "req-list"},
		{"RequestId": "req-list", "NextToken": "token-2"},
		{"RequestId": "req-list", "TotalCount": nil},
		{"RequestId": "req-list", "TotalCount": true},
		{"RequestId": "req-list", "TotalCount": "many"},
		{"RequestId": "req-list", "TotalCount": ""},
		{"RequestId": "req-list", "TotalCount": "1.5"},
		{"RequestId": "req-list", "TotalCount": " 0"},
		{"RequestId": "req-list", "TotalCount": -1},
		{"RequestId": "req-list", "TotalCount": int64(-2)},
		{"RequestId": "req-list", "TotalCount": float64(-1)},
		{"RequestId": "req-list", "TotalCount": "-1"},
		{"RequestId": "req-list", "TotalCount": float64(0.5)},
		{"RequestId": "req-list", "TotalCount": math.NaN()},
		{"RequestId": "req-list", "TotalCount": math.Inf(1)},
		{"RequestId": "req-list", "TotalCount": json.Number("many")},
		{"RequestId": "req-list", "TotalCount": json.Number("1.5")},
		{"RequestId": "req-list", "TotalCount": json.Number("-1")},
		{"RequestId": "req-list", "TotalCount": "0", "NextToken": "token-2"},
		{"RequestId": "req-list", "TotalCount": "0", "Endpoints": []any{}, "NextToken": "token-2"},
		{"RequestId": "req-list", "TotalCount": float64(0), "Endpoints": []any{}, "NextToken": "token-2"},
		{"RequestId": "req-list", "TotalCount": "0", "Endpoints": "not-an-array"},
		{"RequestId": "req-list", "TotalCount": "0", "Endpoints": nil},
		{"RequestId": "req-list", "TotalCount": "0", "NextToken": 0},
		{"RequestId": "req-list", "TotalCount": "0", "NextToken": nil},
	} {
		caller := &acrPrivateLinkEndpointServiceHookCaller{response: response}
		_, err := ensureACRPrivateLinkEndpointServiceEmpty(context.Background(), caller, map[string]any{"InstanceId": "cri-123", "ServiceId": "creps-123"})
		var appErr *ecerrors.AppError
		if !stderrors.As(err, &appErr) || appErr.Payload().Code != "DependencyViolation" || appErr.ExitCode() != 2 {
			t.Fatalf("error for response %#v = %#v, want DependencyViolation exit 2", response, err)
		}
		if appErr.Payload().Message != wantMessage {
			t.Fatalf("message for response %#v = %q, want %q", response, appErr.Payload().Message, wantMessage)
		}
		actions := appErr.Actions()
		if len(actions) != 1 || actions[0].ActionName != "ListPrivateLinkEndpoints" || actions[0].RequestID != "req-list" {
			t.Fatalf("actions for response %#v = %#v", response, actions)
		}
		if len(caller.calls) != 1 || caller.calls[0] != "ListPrivateLinkEndpoints" {
			t.Fatalf("calls for response %#v = %#v, want only the preflight", response, caller.calls)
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

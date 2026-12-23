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

type acrNamespaceHookCaller struct {
	response map[string]any
	err      error
	calls    []string
	requests []map[string]any
}

func (c *acrNamespaceHookCaller) CallRaw(_ context.Context, operation string, request map[string]any) (map[string]any, error) {
	c.calls = append(c.calls, operation)
	c.requests = append(c.requests, request)
	return c.response, c.err
}

func TestNormalizeACRDefaultRepoConfigurationConvertsMembers(t *testing.T) {
	request := map[string]any{
		"InstanceId":    "cri-123",
		"NamespaceName": "ns-1",
		"DefaultRepoConfiguration": map[string]any{
			"repo_type":        "PRIVATE",
			"tag_immutability": true,
			"artifact_build_rule_parameters": map[string]any{
				"image_index_only": true,
			},
		},
	}
	resolved, err := normalizeACRDefaultRepoConfiguration(context.Background(), nil, request)
	if err != nil {
		t.Fatalf("normalize error: %v", err)
	}
	want := map[string]any{
		"RepoType":        "PRIVATE",
		"TagImmutability": true,
		"ArtifactBuildRuleParameters": map[string]any{
			"ImageIndexOnly": true,
		},
	}
	if got := resolved["DefaultRepoConfiguration"]; !reflect.DeepEqual(got, want) {
		t.Fatalf("DefaultRepoConfiguration = %#v, want %#v", got, want)
	}
	if resolved["InstanceId"] != "cri-123" || resolved["NamespaceName"] != "ns-1" {
		t.Fatalf("request identity changed: %#v", resolved)
	}
	if original := request["DefaultRepoConfiguration"].(map[string]any); original["repo_type"] != "PRIVATE" {
		t.Fatalf("normalize mutated the input request: %#v", original)
	}
}

func TestNormalizeACRDefaultRepoConfigurationPassthrough(t *testing.T) {
	for _, request := range []map[string]any{
		{"InstanceId": "cri-123", "NamespaceName": "ns-1"},
		{"DefaultRepoConfiguration": `{"RepoType":"PRIVATE"}`},
	} {
		resolved, err := normalizeACRDefaultRepoConfiguration(context.Background(), nil, request)
		if err != nil {
			t.Fatalf("normalize error: %v", err)
		}
		if !reflect.DeepEqual(resolved, request) {
			t.Fatalf("resolved = %#v, want passthrough %#v", resolved, request)
		}
	}
}

func TestEnsureACRNamespaceEmptyAllowsEmptyNamespace(t *testing.T) {
	for _, response := range []map[string]any{
		{"RequestId": "req-list", "TotalCount": "0"},
		{"RequestId": "req-list", "TotalCount": 0},
		{"RequestId": "req-list", "TotalCount": int64(0)},
		{"RequestId": "req-list", "TotalCount": float64(0)},
		{"RequestId": "req-list", "TotalCount": json.Number("0")},
		{"RequestId": "req-list", "TotalCount": "0", "Repositories": []any{}},
		{"RequestId": "req-list", "TotalCount": "0", "Repositories": []map[string]any{}},
		{"RequestId": "req-list", "TotalCount": "0", "NextToken": ""},
		{"RequestId": "req-list", "TotalCount": "0", "Repositories": []any{}, "NextToken": ""},
	} {
		caller := &acrNamespaceHookCaller{response: response}
		request := map[string]any{"InstanceId": "cri-123", "NamespaceName": "ns-1"}
		resolved, err := ensureACRNamespaceEmpty(context.Background(), caller, request)
		if err != nil {
			t.Fatalf("ensure error for response %#v: %v", response, err)
		}
		if !reflect.DeepEqual(resolved, request) {
			t.Fatalf("resolved = %#v, want unchanged request", resolved)
		}
		if len(caller.calls) != 1 || caller.calls[0] != "ListRepository" {
			t.Fatalf("calls = %#v, want one ListRepository", caller.calls)
		}
		preflight := caller.requests[0]
		if preflight["InstanceId"] != "cri-123" || preflight["RepoNamespaceName"] != "ns-1" || preflight["PageSize"] != 1 {
			t.Fatalf("ListRepository request = %#v", preflight)
		}
	}
}

func TestEnsureACRNamespaceEmptyRejectsNonEmptyNamespace(t *testing.T) {
	wantMessage := i18n.NewLocalizer("en").Message("DependencyViolation")
	for _, response := range []map[string]any{
		{"RequestId": "req-list", "TotalCount": "3"},
		{"RequestId": "req-list", "TotalCount": 2},
		{"RequestId": "req-list", "TotalCount": int64(1)},
		{"RequestId": "req-list", "TotalCount": float64(1)},
		{"RequestId": "req-list", "TotalCount": json.Number("2")},
		{"RequestId": "req-list", "TotalCount": "0", "Repositories": []any{map[string]any{"RepoName": "repo-1"}}},
		{"RequestId": "req-list", "TotalCount": 0, "Repositories": []map[string]any{{"RepoName": "repo-1"}}},
		{"RequestId": "req-list", "TotalCount": "0", "Repositories": []any{}, "NextToken": "token-2"},
		{"RequestId": "req-list", "TotalCount": 2, "Repositories": []any{map[string]any{"RepoName": "repo-1"}}, "NextToken": "token-2"},
	} {
		caller := &acrNamespaceHookCaller{response: response}
		_, err := ensureACRNamespaceEmpty(context.Background(), caller, map[string]any{"InstanceId": "cri-123", "NamespaceName": "ns-1"})
		var appErr *ecerrors.AppError
		if !stderrors.As(err, &appErr) || appErr.Payload().Code != "DependencyViolation" || appErr.ExitCode() != 2 {
			t.Fatalf("error for response %#v = %#v, want DependencyViolation exit 2", response, err)
		}
		if appErr.Payload().Message != wantMessage {
			t.Fatalf("message for response %#v = %q, want %q", response, appErr.Payload().Message, wantMessage)
		}
		actions := appErr.Actions()
		if len(actions) != 1 || actions[0].ActionName != "ListRepository" || actions[0].RequestID != "req-list" {
			t.Fatalf("actions = %#v", actions)
		}
		if len(caller.calls) != 1 || caller.calls[0] != "ListRepository" {
			t.Fatalf("calls for response %#v = %#v, want only the preflight", response, caller.calls)
		}
	}
}

func TestEnsureACRNamespaceEmptyRejectsUnprovableEmpty(t *testing.T) {
	wantMessage := i18n.NewLocalizer("en").Message("DependencyViolation")
	for _, response := range []map[string]any{
		{"RequestId": "req-list"},
		{"RequestId": "req-list", "NextToken": "token-2"},
		{"RequestId": "req-list", "TotalCount": nil},
		{"RequestId": "req-list", "TotalCount": true},
		{"RequestId": "req-list", "TotalCount": "many"},
		{"RequestId": "req-list", "TotalCount": ""},
		{"RequestId": "req-list", "TotalCount": map[string]any{"count": 0}},
		{"RequestId": "req-list", "TotalCount": []any{0}},
		{"RequestId": "req-list", "TotalCount": -1},
		{"RequestId": "req-list", "TotalCount": int64(-1)},
		{"RequestId": "req-list", "TotalCount": float64(-1)},
		{"RequestId": "req-list", "TotalCount": float64(0.5)},
		{"RequestId": "req-list", "TotalCount": math.NaN()},
		{"RequestId": "req-list", "TotalCount": math.Inf(1)},
		{"RequestId": "req-list", "TotalCount": math.Inf(-1)},
		{"RequestId": "req-list", "TotalCount": math.MaxFloat64},
		{"RequestId": "req-list", "TotalCount": float64(1e300)},
		{"RequestId": "req-list", "TotalCount": "1.5"},
		{"RequestId": "req-list", "TotalCount": "-1"},
		{"RequestId": "req-list", "TotalCount": json.Number("many")},
		{"RequestId": "req-list", "TotalCount": json.Number("1.5")},
		{"RequestId": "req-list", "TotalCount": json.Number("-1")},
		{"RequestId": "req-list", "TotalCount": "0", "NextToken": "token-2"},
		{"RequestId": "req-list", "TotalCount": float64(0), "Repositories": []any{}, "NextToken": "token-2"},
		{"RequestId": "req-list", "TotalCount": "0", "Repositories": "not-an-array"},
		{"RequestId": "req-list", "TotalCount": "0", "Repositories": nil},
		{"RequestId": "req-list", "TotalCount": "0", "Repositories": map[string]any{}},
		{"RequestId": "req-list", "TotalCount": "0", "NextToken": 1},
		{"RequestId": "req-list", "TotalCount": "0", "NextToken": true},
	} {
		caller := &acrNamespaceHookCaller{response: response}
		_, err := ensureACRNamespaceEmpty(context.Background(), caller, map[string]any{"InstanceId": "cri-123", "NamespaceName": "ns-1"})
		var appErr *ecerrors.AppError
		if !stderrors.As(err, &appErr) || appErr.Payload().Code != "DependencyViolation" || appErr.ExitCode() != 2 {
			t.Fatalf("error for response %#v = %#v, want DependencyViolation exit 2", response, err)
		}
		if appErr.Payload().Message != wantMessage {
			t.Fatalf("message for response %#v = %q, want %q", response, appErr.Payload().Message, wantMessage)
		}
		actions := appErr.Actions()
		if len(actions) != 1 || actions[0].ActionName != "ListRepository" || actions[0].RequestID != "req-list" {
			t.Fatalf("actions = %#v", actions)
		}
		if len(caller.calls) != 1 || caller.calls[0] != "ListRepository" {
			t.Fatalf("calls for response %#v = %#v, want only the preflight", response, caller.calls)
		}
	}
}

func TestEnsureACRNamespaceEmptyPropagatesPreflightError(t *testing.T) {
	caller := &acrNamespaceHookCaller{err: ecerrors.Service("CloudAPIError", "list failed", false, ecerrors.WithRequestID("req-list"))}
	_, err := ensureACRNamespaceEmpty(context.Background(), caller, map[string]any{"InstanceId": "cri-123", "NamespaceName": "ns-1"})
	var appErr *ecerrors.AppError
	if !stderrors.As(err, &appErr) || appErr.Payload().Code != "CloudAPIError" {
		t.Fatalf("error = %#v, want propagated CloudAPIError", err)
	}
	actions := appErr.Actions()
	if len(actions) != 1 || actions[0].ActionName != "ListRepository" || actions[0].RequestID != "req-list" {
		t.Fatalf("actions = %#v", actions)
	}
}

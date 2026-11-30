package acr

import (
	"context"
	stderrors "errors"
	"reflect"
	"testing"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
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
	for _, total := range []any{"0", 0, float64(0)} {
		caller := &acrNamespaceHookCaller{response: map[string]any{"RequestId": "req-list", "TotalCount": total}}
		request := map[string]any{"InstanceId": "cri-123", "NamespaceName": "ns-1"}
		resolved, err := ensureACRNamespaceEmpty(context.Background(), caller, request)
		if err != nil {
			t.Fatalf("ensure error for TotalCount=%#v: %v", total, err)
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
	for _, total := range []any{"3", 2, float64(1)} {
		caller := &acrNamespaceHookCaller{response: map[string]any{"RequestId": "req-list", "TotalCount": total}}
		_, err := ensureACRNamespaceEmpty(context.Background(), caller, map[string]any{"InstanceId": "cri-123", "NamespaceName": "ns-1"})
		var appErr *ecerrors.AppError
		if !stderrors.As(err, &appErr) || appErr.Payload().Code != "DependencyViolation" || appErr.ExitCode() != 2 {
			t.Fatalf("error for TotalCount=%#v = %#v, want DependencyViolation exit 2", total, err)
		}
		actions := appErr.Actions()
		if len(actions) != 1 || actions[0].ActionName != "ListRepository" || actions[0].RequestID != "req-list" {
			t.Fatalf("actions = %#v", actions)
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

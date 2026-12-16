package acr

import (
	"context"
	"errors"
	"fmt"
	"testing"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/spec"
	spechooks "github.com/aliyun/elastic-compute-control-cli/specs"
)

func TestACRRepositoryReleaseSpecIsValid(t *testing.T) {
	if _, err := spec.LoadResourceWithParent("..", "acr", "release", "repository"); err != nil {
		t.Fatalf("release spec must be valid for catalog inclusion: %v", err)
	}
}

type releaseStep struct {
	response map[string]any
	err      error
}

type releaseCaller struct {
	steps    []releaseStep
	calls    []string
	requests []map[string]any
}

func (c *releaseCaller) CallRaw(_ context.Context, api string, request map[string]any) (map[string]any, error) {
	index := len(c.calls)
	c.calls = append(c.calls, api)
	c.requests = append(c.requests, request)
	if index >= len(c.steps) {
		return map[string]any{}, fmt.Errorf("unexpected call %d to %s", index, api)
	}
	step := c.steps[index]
	return step.response, step.err
}

func releaseHook(t *testing.T, name string) spechooks.BeforeOperation {
	t.Helper()
	hook, ok := spechooks.BeforeOperationHook("acr", "release", name)
	if !ok {
		t.Fatalf("%s hook is missing", name)
	}
	return hook
}

func releaseAppErrorCode(t *testing.T, err error) string {
	t.Helper()
	var appErr *ecerrors.AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("expected AppError, got %v", err)
	}
	return appErr.Payload().Code
}

func releaseDeleteRequest() map[string]any {
	return map[string]any{
		"InstanceId":        "cri-123",
		"RepoNamespaceName": "ns-1",
		"RepoName":          "repo-1",
		"Chart":             "chart-a",
		"Release":           "0.1.0",
	}
}

func releaseListResponse(total string, items []any) map[string]any {
	return map[string]any{
		"RequestId":     "req-list",
		"Code":          "success",
		"IsSuccess":     true,
		"TotalCount":    total,
		"ChartReleases": items,
	}
}

func releaseItem(chart, release string) map[string]any {
	return map[string]any{
		"Chart":      chart,
		"Release":    release,
		"RepoId":     "crcr-123",
		"InstanceId": "cri-123",
		"Status":     "ENABLED",
		"Size":       "2826",
	}
}

func TestEnsureChartReleasePresentFindsTarget(t *testing.T) {
	hook := releaseHook(t, "ensure_chart_release_present")
	caller := &releaseCaller{steps: []releaseStep{
		{response: releaseListResponse("2", []any{releaseItem("chart-a", "0.2.0"), releaseItem("chart-a", "0.1.0")})},
	}}
	request := releaseDeleteRequest()
	result, err := hook(context.Background(), caller, request)
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if result["Release"] != "0.1.0" || result["Chart"] != "chart-a" {
		t.Fatalf("result = %#v", result)
	}
	if len(caller.calls) != 1 || caller.calls[0] != "ListChartRelease" {
		t.Fatalf("calls = %#v", caller.calls)
	}
	query := caller.requests[0]
	if query["InstanceId"] != "cri-123" || query["RepoNamespaceName"] != "ns-1" || query["RepoName"] != "repo-1" ||
		query["Chart"] != "chart-a" || query["PageNo"] != 1 || query["PageSize"] != 100 {
		t.Fatalf("preflight query = %#v", query)
	}
}

func TestEnsureChartReleasePresentPagesToTarget(t *testing.T) {
	hook := releaseHook(t, "ensure_chart_release_present")
	caller := &releaseCaller{steps: []releaseStep{
		{response: releaseListResponse("2", []any{releaseItem("chart-b", "0.1.0")})},
		{response: releaseListResponse("2", []any{releaseItem("chart-a", "0.1.0")})},
	}}
	if _, err := hook(context.Background(), caller, releaseDeleteRequest()); err != nil {
		t.Fatalf("err = %v", err)
	}
	if len(caller.calls) != 2 {
		t.Fatalf("calls = %#v", caller.calls)
	}
	if caller.requests[1]["PageNo"] != 2 {
		t.Fatalf("second page = %#v", caller.requests[1])
	}
}

func TestEnsureChartReleasePresentNotFoundEmpty(t *testing.T) {
	hook := releaseHook(t, "ensure_chart_release_present")
	caller := &releaseCaller{steps: []releaseStep{
		{response: releaseListResponse("0", []any{})},
	}}
	_, err := hook(context.Background(), caller, releaseDeleteRequest())
	if code := releaseAppErrorCode(t, err); code != "NotFound" {
		t.Fatalf("code = %q, want NotFound", code)
	}
	if len(caller.calls) != 1 {
		t.Fatalf("calls = %#v", caller.calls)
	}
}

func TestEnsureChartReleasePresentNotFoundOtherVersions(t *testing.T) {
	hook := releaseHook(t, "ensure_chart_release_present")
	caller := &releaseCaller{steps: []releaseStep{
		{response: releaseListResponse("1", []any{releaseItem("chart-a", "0.2.0")})},
		{response: releaseListResponse("1", []any{})},
	}}
	_, err := hook(context.Background(), caller, releaseDeleteRequest())
	if code := releaseAppErrorCode(t, err); code != "NotFound" {
		t.Fatalf("code = %q, want NotFound", code)
	}
	if len(caller.calls) != 2 {
		t.Fatalf("calls = %#v", caller.calls)
	}
}

func TestEnsureChartReleasePresentBusinessErrorFailsClosed(t *testing.T) {
	hook := releaseHook(t, "ensure_chart_release_present")
	caller := &releaseCaller{steps: []releaseStep{
		{response: map[string]any{"RequestId": "req-err", "Code": "SystemError", "IsSuccess": false, "Message": "boom"}},
	}}
	_, err := hook(context.Background(), caller, releaseDeleteRequest())
	if code := releaseAppErrorCode(t, err); code != "CloudAPIError" {
		t.Fatalf("code = %q, want CloudAPIError", code)
	}
}

func TestEnsureChartReleasePresentMissingItemsFailsClosed(t *testing.T) {
	hook := releaseHook(t, "ensure_chart_release_present")
	caller := &releaseCaller{steps: []releaseStep{
		{response: map[string]any{"RequestId": "req-bad", "Code": "success", "IsSuccess": true, "TotalCount": "1"}},
	}}
	_, err := hook(context.Background(), caller, releaseDeleteRequest())
	if code := releaseAppErrorCode(t, err); code != "InvalidChartResponse" {
		t.Fatalf("code = %q, want InvalidChartResponse", code)
	}
}

func TestEnsureChartReleasePresentCallErrorFailsClosed(t *testing.T) {
	hook := releaseHook(t, "ensure_chart_release_present")
	caller := &releaseCaller{steps: []releaseStep{
		{err: errors.New("network down")},
	}}
	if _, err := hook(context.Background(), caller, releaseDeleteRequest()); err == nil {
		t.Fatalf("expected error")
	}
}

func TestNormalizeReleaseSize(t *testing.T) {
	cases := []struct {
		name  string
		input any
		want  any
	}{
		{"string bytes", "2826", 2826},
		{"int", 2826, 2826},
		{"float", float64(2826), 2826},
		{"non-numeric passthrough", "abc", "abc"},
		{"nil passthrough", nil, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := normalizeReleaseSize(tc.input); got != tc.want {
				t.Fatalf("normalizeReleaseSize(%#v) = %#v, want %#v", tc.input, got, tc.want)
			}
		})
	}
}

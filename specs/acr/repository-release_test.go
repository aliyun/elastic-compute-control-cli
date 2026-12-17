package acr

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/aliyun/elastic-compute-control-cli/pkg/engine"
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

func (c *releaseCaller) Call(ctx context.Context, api string, request map[string]any) (map[string]any, error) {
	return c.CallRaw(ctx, api, request)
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

func releaseFullPage(prefix string) []any {
	items := make([]any, 0, chartGuardPageSize)
	for index := 0; index < chartGuardPageSize; index++ {
		items = append(items, releaseItem("chart-a", fmt.Sprintf("%s-%d", prefix, index)))
	}
	return items
}

func TestEnsureChartReleasePresentGuardExhaustionIncompletePagination(t *testing.T) {
	cases := []struct {
		name      string
		total     string
		wantPages int
	}{
		{"page guard with target beyond truncation", "100000", maxChartGuardPages},
		{"total-derived margin with target beyond truncation", "1", 1 + chartGuardPageMargin},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			hook := releaseHook(t, "ensure_chart_release_present")
			steps := make([]releaseStep, 0, tc.wantPages)
			for page := 1; page <= tc.wantPages; page++ {
				steps = append(steps, releaseStep{response: releaseListResponse(tc.total, releaseFullPage(fmt.Sprintf("9.9.%d", page)))})
			}
			caller := &releaseCaller{steps: steps}
			_, err := hook(context.Background(), caller, releaseDeleteRequest())
			if code := releaseAppErrorCode(t, err); code != "IncompletePagination" {
				t.Fatalf("code = %q, want IncompletePagination", code)
			}
			if len(caller.calls) != tc.wantPages {
				t.Fatalf("calls = %d, want %d", len(caller.calls), tc.wantPages)
			}
			for index, api := range caller.calls {
				if api != "ListChartRelease" {
					t.Fatalf("call %d = %q, want ListChartRelease only", index, api)
				}
			}
			if last := caller.requests[tc.wantPages-1]; last["PageNo"] != tc.wantPages {
				t.Fatalf("last page = %#v, want PageNo %d", last, tc.wantPages)
			}
		})
	}
}

func releaseWorkflowHook(t *testing.T) spechooks.WorkflowHook {
	t.Helper()
	hook, ok := spechooks.WorkflowHookByName("acr", "release", "find_chart_release")
	if !ok {
		t.Fatalf("find_chart_release hook is missing")
	}
	return hook
}

func releaseWorkflowInput() map[string]any {
	return map[string]any{
		"instance":   "cri-123",
		"namespace":  "ns-1",
		"repository": "repo-1",
		"chart":      "chart-a",
		"release":    "0.1.0",
	}
}

func TestFindChartReleaseIgnoresOtherChartSameVersion(t *testing.T) {
	hook := releaseWorkflowHook(t)
	caller := &releaseCaller{steps: []releaseStep{
		{response: releaseListResponse("1", []any{releaseItem("chart-b", "0.1.0")})},
	}}
	result, err := hook(context.Background(), caller, releaseWorkflowInput(), []string{"0.1.0"})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if len(result.Items) != 0 {
		t.Fatalf("items = %#v, want empty for other chart's same version", result.Items)
	}
	if len(caller.calls) != 1 {
		t.Fatalf("calls = %#v", caller.calls)
	}
	for index, query := range caller.requests {
		if query["Chart"] != "chart-a" || query["PageNo"] != index+1 || query["PageSize"] != chartGuardPageSize {
			t.Fatalf("readback query %d = %#v", index, query)
		}
	}
}

func TestFindChartReleaseAdjacentVersionAbsent(t *testing.T) {
	hook := releaseWorkflowHook(t)
	caller := &releaseCaller{steps: []releaseStep{
		{response: releaseListResponse("1", []any{releaseItem("chart-a", "0.2.0")})},
	}}
	result, err := hook(context.Background(), caller, releaseWorkflowInput(), []string{"0.1.0"})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if len(result.Items) != 0 || len(caller.calls) != 1 {
		t.Fatalf("items = %#v calls = %#v, want single-page absence", result.Items, caller.calls)
	}
}

func TestFindChartReleaseReturnsExactTuple(t *testing.T) {
	hook := releaseWorkflowHook(t)
	caller := &releaseCaller{steps: []releaseStep{
		{response: releaseListResponse("2", []any{releaseItem("chart-b", "0.1.0"), releaseItem("chart-a", "0.1.0")})},
	}}
	result, err := hook(context.Background(), caller, releaseWorkflowInput(), []string{"0.1.0"})
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if len(result.Items) != 1 || result.Items[0]["chart"] != "chart-a" || result.Items[0]["release"] != "0.1.0" {
		t.Fatalf("items = %#v", result.Items)
	}
	if result.RequestID != "req-list" {
		t.Fatalf("request id = %q", result.RequestID)
	}
}

func TestFindChartReleaseGuardExhaustionIncompletePagination(t *testing.T) {
	hook := releaseWorkflowHook(t)
	steps := make([]releaseStep, 0, maxChartGuardPages)
	for page := 1; page <= maxChartGuardPages; page++ {
		steps = append(steps, releaseStep{response: releaseListResponse("100000", releaseFullPage(fmt.Sprintf("9.9.%d", page)))})
	}
	caller := &releaseCaller{steps: steps}
	_, err := hook(context.Background(), caller, releaseWorkflowInput(), []string{"0.1.0"})
	if code := releaseAppErrorCode(t, err); code != "IncompletePagination" {
		t.Fatalf("code = %q, want IncompletePagination", code)
	}
	if len(caller.calls) != maxChartGuardPages {
		t.Fatalf("calls = %d, want %d", len(caller.calls), maxChartGuardPages)
	}
}

func loadReleaseSpec(t *testing.T) spec.ResourceSpec {
	t.Helper()
	resource, err := spec.LoadResourceWithParent("..", "acr", "release", "repository")
	if err != nil {
		t.Fatalf("LoadResourceWithParent: %v", err)
	}
	wait := resource.Waiters["absent_after_delete"]
	wait.Interval, wait.Timeout = "1ms", "50ms"
	resource.Waiters["absent_after_delete"] = wait
	return resource
}

func releaseDeleteResponse() map[string]any {
	return map[string]any{"RequestId": "req-del", "Code": "success", "IsSuccess": true}
}

func TestReleaseDeleteReadbackChartMatch(t *testing.T) {
	resource := loadReleaseSpec(t)

	t.Run("other chart same version does not block absent", func(t *testing.T) {
		caller := &releaseCaller{steps: []releaseStep{
			{response: releaseListResponse("1", []any{releaseItem("chart-a", "0.1.0")})},
			{response: releaseDeleteResponse()},
			{response: releaseListResponse("1", []any{releaseItem("chart-b", "0.1.0")})},
		}}
		result, err := engine.NewExecutor(resource, caller).Execute(context.Background(), engine.Request{
			Action:  "delete",
			Input:   releaseWorkflowInput(),
			Context: map[string]any{"region": "cn-beijing"},
		})
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		if !result.Deleted {
			t.Fatalf("result = %#v, want deleted", result)
		}
		wantCalls := []string{"ListChartRelease", "DeleteChartRelease", "ListChartRelease"}
		if len(caller.calls) != len(wantCalls) {
			t.Fatalf("calls = %#v, want %#v", caller.calls, wantCalls)
		}
		for index, api := range wantCalls {
			if caller.calls[index] != api {
				t.Fatalf("calls = %#v, want %#v", caller.calls, wantCalls)
			}
		}
		deleteRequest := caller.requests[1]
		if deleteRequest["InstanceId"] != "cri-123" || deleteRequest["RepoNamespaceName"] != "ns-1" || deleteRequest["RepoName"] != "repo-1" ||
			deleteRequest["Chart"] != "chart-a" || deleteRequest["Release"] != "0.1.0" {
			t.Fatalf("delete request = %#v", deleteRequest)
		}
		if _, ok := deleteRequest["Force"]; ok {
			t.Fatalf("delete request leaked Force: %#v", deleteRequest)
		}
		for index, query := range caller.requests[2:] {
			if query["InstanceId"] != "cri-123" || query["RepoNamespaceName"] != "ns-1" || query["RepoName"] != "repo-1" ||
				query["Chart"] != "chart-a" || query["PageNo"] != index+1 || query["PageSize"] != chartGuardPageSize {
				t.Fatalf("readback query %d = %#v", index, query)
			}
		}
	})

	t.Run("target still present keeps waiting then succeeds", func(t *testing.T) {
		caller := &releaseCaller{steps: []releaseStep{
			{response: releaseListResponse("1", []any{releaseItem("chart-a", "0.1.0")})},
			{response: releaseDeleteResponse()},
			{response: releaseListResponse("1", []any{releaseItem("chart-a", "0.1.0")})},
			{response: releaseListResponse("0", []any{})},
		}}
		result, err := engine.NewExecutor(resource, caller).Execute(context.Background(), engine.Request{
			Action:  "delete",
			Input:   releaseWorkflowInput(),
			Context: map[string]any{"region": "cn-beijing"},
		})
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		if !result.Deleted || len(caller.calls) != 4 {
			t.Fatalf("result = %#v calls = %#v", result, caller.calls)
		}
	})

	t.Run("target still present times out", func(t *testing.T) {
		steps := []releaseStep{
			{response: releaseListResponse("1", []any{releaseItem("chart-a", "0.1.0")})},
			{response: releaseDeleteResponse()},
		}
		for attempt := 0; attempt < 30; attempt++ {
			steps = append(steps, releaseStep{response: releaseListResponse("1", []any{releaseItem("chart-a", "0.1.0")})})
		}
		caller := &releaseCaller{steps: steps}
		_, err := engine.NewExecutor(resource, caller).Execute(context.Background(), engine.Request{
			Action:  "delete",
			Input:   releaseWorkflowInput(),
			Context: map[string]any{"region": "cn-beijing"},
			Timeout: 10 * time.Millisecond,
		})
		if code := releaseAppErrorCode(t, err); code != "WaitTimeout" {
			t.Fatalf("code = %q, want WaitTimeout", code)
		}
		if len(caller.calls) < 3 || caller.calls[1] != "DeleteChartRelease" {
			t.Fatalf("calls = %#v", caller.calls)
		}
		var appErr *ecerrors.AppError
		if !errors.As(err, &appErr) {
			t.Fatalf("expected AppError, got %v", err)
		}
		sawDelete := false
		for _, action := range appErr.Actions() {
			if action.ActionName == "DeleteChartRelease" && action.RequestID == "req-del" {
				sawDelete = true
			}
		}
		if !sawDelete {
			t.Fatalf("actions lost delete evidence: %#v", appErr.Actions())
		}
	})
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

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

func TestACRChartSpecIsValid(t *testing.T) {
	if _, err := spec.LoadResource("..", "acr", "chart"); err != nil {
		t.Fatalf("chart spec must be valid for catalog inclusion: %v", err)
	}
}

type chartStep struct {
	response map[string]any
	err      error
}

type chartCaller struct {
	steps    []chartStep
	calls    []string
	requests []map[string]any
}

func (c *chartCaller) CallRaw(_ context.Context, api string, request map[string]any) (map[string]any, error) {
	index := len(c.calls)
	c.calls = append(c.calls, api)
	c.requests = append(c.requests, request)
	if index >= len(c.steps) {
		return map[string]any{}, fmt.Errorf("unexpected call %d to %s", index, api)
	}
	step := c.steps[index]
	return step.response, step.err
}

func chartHook(t *testing.T, name string) spechooks.BeforeOperation {
	t.Helper()
	hook, ok := spechooks.BeforeOperationHook("acr", "chart", name)
	if !ok {
		t.Fatalf("%s hook is missing", name)
	}
	return hook
}

func chartAppErrorCode(t *testing.T, err error) string {
	t.Helper()
	var appErr *ecerrors.AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("expected AppError, got %v", err)
	}
	return appErr.Payload().Code
}

func TestValidateChartTypeParams(t *testing.T) {
	hook := chartHook(t, "validate_chart_type_params")

	t.Run("namespace keeps namespace fields and strips chart type", func(t *testing.T) {
		request := map[string]any{
			"InstanceId": "cri-1", "NamespaceName": "ns", "ChartType": "namespace",
			"AutoCreateRepo": false, "DefaultRepoType": "PRIVATE",
		}
		result, err := hook(context.Background(), nil, request)
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		if _, ok := result["ChartType"]; ok {
			t.Fatalf("ChartType must be stripped: %#v", result)
		}
		if result["AutoCreateRepo"] != false || result["DefaultRepoType"] != "PRIVATE" || result["NamespaceName"] != "ns" {
			t.Fatalf("result = %#v", result)
		}
	})

	t.Run("repository keeps repository fields and strips chart type", func(t *testing.T) {
		request := map[string]any{
			"InstanceId": "cri-1", "RepoName": "repo", "RepoNamespaceName": "ns", "ChartType": "repository",
			"RepoType": "PRIVATE", "Summary": "s",
		}
		result, err := hook(context.Background(), nil, request)
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		if _, ok := result["ChartType"]; ok {
			t.Fatalf("ChartType must be stripped: %#v", result)
		}
		if result["RepoType"] != "PRIVATE" || result["Summary"] != "s" || result["RepoNamespaceName"] != "ns" {
			t.Fatalf("result = %#v", result)
		}
	})

	for _, field := range []string{"RepoNamespaceName", "RepoType", "Summary"} {
		t.Run("namespace rejects "+field, func(t *testing.T) {
			request := map[string]any{"InstanceId": "cri-1", "NamespaceName": "ns", "ChartType": "namespace", field: "x"}
			_, err := hook(context.Background(), nil, request)
			if chartAppErrorCode(t, err) != "ChartTypeIncompatibleField" {
				t.Fatalf("err = %v", err)
			}
		})
	}

	for _, field := range []string{"AutoCreateRepo", "DefaultRepoType"} {
		t.Run("repository rejects "+field, func(t *testing.T) {
			request := map[string]any{"InstanceId": "cri-1", "RepoName": "repo", "RepoNamespaceName": "ns", "ChartType": "repository", field: "x"}
			_, err := hook(context.Background(), nil, request)
			if chartAppErrorCode(t, err) != "ChartTypeIncompatibleField" {
				t.Fatalf("err = %v", err)
			}
		})
	}

	t.Run("repository rejects auto-create-repo=false", func(t *testing.T) {
		request := map[string]any{"InstanceId": "cri-1", "RepoName": "repo", "RepoNamespaceName": "ns", "ChartType": "repository", "AutoCreateRepo": false}
		_, err := hook(context.Background(), nil, request)
		if chartAppErrorCode(t, err) != "ChartTypeIncompatibleField" {
			t.Fatalf("err = %v", err)
		}
	})

	t.Run("unknown chart type is rejected", func(t *testing.T) {
		request := map[string]any{"InstanceId": "cri-1", "NamespaceName": "ns", "ChartType": "bogus"}
		_, err := hook(context.Background(), nil, request)
		if chartAppErrorCode(t, err) != "InvalidParameter" {
			t.Fatalf("err = %v", err)
		}
	})
}

func chartNamespaceRequest() map[string]any {
	return map[string]any{"InstanceId": "cri-1", "NamespaceName": "ns"}
}

func chartRepoItem(namespace, name string) map[string]any {
	return map[string]any{"InstanceId": "cri-1", "RepoNamespaceName": namespace, "RepoName": name, "RepoId": "crcr-" + name}
}

func TestEnsureChartNamespaceEmpty(t *testing.T) {
	hook := chartHook(t, "ensure_chart_namespace_empty")

	t.Run("first page empty allows", func(t *testing.T) {
		caller := &chartCaller{steps: []chartStep{{response: map[string]any{"IsSuccess": true, "Repositories": []any{}, "TotalCount": "0", "RequestId": "r1"}}}}
		result, err := hook(context.Background(), caller, chartNamespaceRequest())
		if err != nil || result["NamespaceName"] != "ns" {
			t.Fatalf("result = %#v err = %v", result, err)
		}
		if len(caller.calls) != 1 || caller.calls[0] != "ListChartRepository" {
			t.Fatalf("calls = %v", caller.calls)
		}
		if caller.requests[0]["PageNo"] != 1 || caller.requests[0]["PageSize"] != 100 || caller.requests[0]["RepoNamespaceName"] != "ns" {
			t.Fatalf("request = %#v", caller.requests[0])
		}
	})

	t.Run("first page in-scope rejects", func(t *testing.T) {
		caller := &chartCaller{steps: []chartStep{{response: map[string]any{"IsSuccess": true, "Repositories": []any{chartRepoItem("ns", "repo")}, "TotalCount": "1", "RequestId": "r1"}}}}
		_, err := hook(context.Background(), caller, chartNamespaceRequest())
		if chartAppErrorCode(t, err) != "DependencyViolation" {
			t.Fatalf("err = %v", err)
		}
	})

	t.Run("later page in-scope after out-of-scope pages rejects", func(t *testing.T) {
		caller := &chartCaller{steps: []chartStep{
			{response: map[string]any{"IsSuccess": true, "Repositories": []any{chartRepoItem("other", "repo")}, "TotalCount": "2", "RequestId": "r1"}},
			{response: map[string]any{"IsSuccess": true, "Repositories": []any{chartRepoItem("ns", "repo")}, "TotalCount": "2", "RequestId": "r2"}},
		}}
		_, err := hook(context.Background(), caller, chartNamespaceRequest())
		if chartAppErrorCode(t, err) != "DependencyViolation" {
			t.Fatalf("err = %v", err)
		}
		if len(caller.calls) != 2 || caller.requests[1]["PageNo"] != 2 {
			t.Fatalf("calls = %v requests = %#v", caller.calls, caller.requests)
		}
	})

	t.Run("all out-of-scope then empty page allows despite TotalCount", func(t *testing.T) {
		caller := &chartCaller{steps: []chartStep{
			{response: map[string]any{"IsSuccess": true, "Repositories": []any{chartRepoItem("other", "repo")}, "TotalCount": "5", "RequestId": "r1"}},
			{response: map[string]any{"IsSuccess": true, "Repositories": []any{}, "TotalCount": "5", "RequestId": "r2"}},
		}}
		result, err := hook(context.Background(), caller, chartNamespaceRequest())
		if err != nil || result["NamespaceName"] != "ns" {
			t.Fatalf("result = %#v err = %v", result, err)
		}
	})

	t.Run("call error rejects", func(t *testing.T) {
		caller := &chartCaller{steps: []chartStep{{err: errors.New("boom")}}}
		_, err := hook(context.Background(), caller, chartNamespaceRequest())
		if err == nil {
			t.Fatal("expected error")
		}
	})

	t.Run("absent namespace returns NotFound", func(t *testing.T) {
		caller := &chartCaller{steps: []chartStep{{err: ecerrors.Service("CloudAPIError", "Namespace is not exist.", false,
			ecerrors.WithRequestID("r-absent"), ecerrors.WithRawCause(chartNamespaceAbsentCode, "Namespace is not exist."))}}}
		_, err := hook(context.Background(), caller, chartNamespaceRequest())
		var appErr *ecerrors.AppError
		if !errors.As(err, &appErr) || appErr.Payload().Code != "NotFound" || appErr.Payload().Kind != "not_found" || appErr.ExitCode() != 4 {
			t.Fatalf("err = %#v, want NotFound exit 4", err)
		}
		if len(caller.calls) != 1 || caller.calls[0] != "ListChartRepository" {
			t.Fatalf("calls = %v", caller.calls)
		}
		action := ecerrors.ActionFromError("ListChartRepository", err)
		if action.Code != chartNamespaceAbsentCode || action.RequestID != "r-absent" {
			t.Fatalf("action = %+v", action)
		}
	})

	t.Run("list service error stays fail-closed", func(t *testing.T) {
		caller := &chartCaller{steps: []chartStep{{err: ecerrors.Service("CloudAPIError", "throttled", false,
			ecerrors.WithRequestID("r1"), ecerrors.WithRawCause("Throttling", "throttled"))}}}
		_, err := hook(context.Background(), caller, chartNamespaceRequest())
		if chartAppErrorCode(t, err) != "CloudAPIError" {
			t.Fatalf("err = %v", err)
		}
	})

	t.Run("IsSuccess=false rejects", func(t *testing.T) {
		caller := &chartCaller{steps: []chartStep{{response: map[string]any{"IsSuccess": false, "RequestId": "r1"}}}}
		_, err := hook(context.Background(), caller, chartNamespaceRequest())
		if chartAppErrorCode(t, err) != "CloudAPIError" {
			t.Fatalf("err = %v", err)
		}
	})

	t.Run("items missing rejects", func(t *testing.T) {
		caller := &chartCaller{steps: []chartStep{{response: map[string]any{"IsSuccess": true, "TotalCount": "0", "RequestId": "r1"}}}}
		_, err := hook(context.Background(), caller, chartNamespaceRequest())
		if chartAppErrorCode(t, err) != "InvalidChartResponse" {
			t.Fatalf("err = %v", err)
		}
	})

	t.Run("items unparseable rejects", func(t *testing.T) {
		caller := &chartCaller{steps: []chartStep{{response: map[string]any{"IsSuccess": true, "Repositories": "not-an-array", "RequestId": "r1"}}}}
		_, err := hook(context.Background(), caller, chartNamespaceRequest())
		if chartAppErrorCode(t, err) != "InvalidChartResponse" {
			t.Fatalf("err = %v", err)
		}
	})

	t.Run("page limit exhausted without empty page rejects", func(t *testing.T) {
		steps := make([]chartStep, 0, maxChartGuardPages)
		for index := 0; index < maxChartGuardPages; index++ {
			steps = append(steps, chartStep{response: map[string]any{"IsSuccess": true, "Repositories": []any{chartRepoItem("other", "repo")}, "TotalCount": "100000", "RequestId": "r"}})
		}
		caller := &chartCaller{steps: steps}
		_, err := hook(context.Background(), caller, chartNamespaceRequest())
		if chartAppErrorCode(t, err) != "IncompletePagination" {
			t.Fatalf("err = %v", err)
		}
		if len(caller.calls) != maxChartGuardPages {
			t.Fatalf("calls = %d", len(caller.calls))
		}
	})
}

func chartRepositoryRequest() map[string]any {
	return map[string]any{"InstanceId": "cri-1", "RepoNamespaceName": "ns", "RepoName": "repo"}
}

func chartReleaseItem(repoID string) map[string]any {
	return map[string]any{"InstanceId": "cri-1", "RepoId": repoID, "Chart": "demo", "Release": "1.0.0"}
}

func chartRepoLookup(repoID string) chartStep {
	return chartStep{response: map[string]any{"IsSuccess": true, "RepoId": repoID, "RequestId": "lookup"}}
}

func TestEnsureChartRepositoryEmpty(t *testing.T) {
	hook := chartHook(t, "ensure_chart_repository_empty")

	t.Run("empty releases allows", func(t *testing.T) {
		caller := &chartCaller{steps: []chartStep{
			chartRepoLookup("crcr-repo"),
			{response: map[string]any{"IsSuccess": true, "ChartReleases": []any{}, "TotalCount": "0", "RequestId": "r1"}},
		}}
		result, err := hook(context.Background(), caller, chartRepositoryRequest())
		if err != nil || result["RepoName"] != "repo" {
			t.Fatalf("result = %#v err = %v", result, err)
		}
		if caller.calls[0] != "GetChartRepository" || caller.calls[1] != "ListChartRelease" {
			t.Fatalf("calls = %v", caller.calls)
		}
		if caller.requests[1]["RepoNamespaceName"] != "ns" || caller.requests[1]["RepoName"] != "repo" || caller.requests[1]["PageNo"] != 1 {
			t.Fatalf("request = %#v", caller.requests[1])
		}
	})

	t.Run("in-scope release rejects", func(t *testing.T) {
		caller := &chartCaller{steps: []chartStep{
			chartRepoLookup("crcr-repo"),
			{response: map[string]any{"IsSuccess": true, "ChartReleases": []any{chartReleaseItem("crcr-repo")}, "TotalCount": "1", "RequestId": "r1"}},
		}}
		_, err := hook(context.Background(), caller, chartRepositoryRequest())
		if chartAppErrorCode(t, err) != "DependencyViolation" {
			t.Fatalf("err = %v", err)
		}
	})

	t.Run("out-of-scope releases then empty page allows", func(t *testing.T) {
		caller := &chartCaller{steps: []chartStep{
			chartRepoLookup("crcr-repo"),
			{response: map[string]any{"IsSuccess": true, "ChartReleases": []any{chartReleaseItem("crcr-other")}, "TotalCount": "3", "RequestId": "r1"}},
			{response: map[string]any{"IsSuccess": true, "ChartReleases": []any{}, "TotalCount": "3", "RequestId": "r2"}},
		}}
		result, err := hook(context.Background(), caller, chartRepositoryRequest())
		if err != nil || result["RepoName"] != "repo" {
			t.Fatalf("result = %#v err = %v", result, err)
		}
	})

	t.Run("later page in-scope rejects", func(t *testing.T) {
		caller := &chartCaller{steps: []chartStep{
			chartRepoLookup("crcr-repo"),
			{response: map[string]any{"IsSuccess": true, "ChartReleases": []any{chartReleaseItem("crcr-other")}, "TotalCount": "2", "RequestId": "r1"}},
			{response: map[string]any{"IsSuccess": true, "ChartReleases": []any{chartReleaseItem("crcr-repo")}, "TotalCount": "2", "RequestId": "r2"}},
		}}
		_, err := hook(context.Background(), caller, chartRepositoryRequest())
		if chartAppErrorCode(t, err) != "DependencyViolation" {
			t.Fatalf("err = %v", err)
		}
	})

	t.Run("repo lookup error rejects", func(t *testing.T) {
		caller := &chartCaller{steps: []chartStep{{err: ecerrors.NotFound("NotFound", "repository not found")}}}
		_, err := hook(context.Background(), caller, chartRepositoryRequest())
		if chartAppErrorCode(t, err) != "NotFound" {
			t.Fatalf("err = %v", err)
		}
	})

	t.Run("repo lookup missing RepoId rejects", func(t *testing.T) {
		caller := &chartCaller{steps: []chartStep{{response: map[string]any{"IsSuccess": true, "RequestId": "lookup"}}}}
		_, err := hook(context.Background(), caller, chartRepositoryRequest())
		if chartAppErrorCode(t, err) != "InvalidChartResponse" {
			t.Fatalf("err = %v", err)
		}
	})

	t.Run("releases items missing rejects", func(t *testing.T) {
		caller := &chartCaller{steps: []chartStep{
			chartRepoLookup("crcr-repo"),
			{response: map[string]any{"IsSuccess": true, "TotalCount": "0", "RequestId": "r1"}},
		}}
		_, err := hook(context.Background(), caller, chartRepositoryRequest())
		if chartAppErrorCode(t, err) != "InvalidChartResponse" {
			t.Fatalf("err = %v", err)
		}
	})

	t.Run("page limit exhausted rejects", func(t *testing.T) {
		steps := []chartStep{chartRepoLookup("crcr-repo")}
		for index := 0; index < maxChartGuardPages; index++ {
			steps = append(steps, chartStep{response: map[string]any{"IsSuccess": true, "ChartReleases": []any{chartReleaseItem("crcr-other")}, "TotalCount": "100000", "RequestId": "r"}})
		}
		caller := &chartCaller{steps: steps}
		_, err := hook(context.Background(), caller, chartRepositoryRequest())
		if chartAppErrorCode(t, err) != "IncompletePagination" {
			t.Fatalf("err = %v", err)
		}
	})
}

package spec_resource

import (
	"strings"
	"testing"

	"github.com/aliyun/elastic-compute-control-cli/pkg/engine"
	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/spec"
)

func acrChartCaller(t *testing.T, fake *fakeSpecCaller) func(args ...string) (string, string, int) {
	t.Helper()
	return withCaller(func(_ string, _ string, resource spec.ResourceSpec, _ string, _ func(string) string) (engine.Caller, error) {
		if resource.Product != "acr" || resource.Resource != "chart" || resource.APIProduct != "cr" {
			t.Fatalf("resource = %#v, want acr/chart with cr API product", resource)
		}
		return fake, nil
	})
}

func fakeACRChartNamespace(name, status string) map[string]any {
	return map[string]any{
		"RequestId":       "req-get",
		"Code":            "success",
		"IsSuccess":       true,
		"InstanceId":      "cri-123",
		"NamespaceName":   name,
		"NamespaceId":     "crcn-123",
		"NamespaceStatus": status,
		"AutoCreateRepo":  false,
		"DefaultRepoType": "PRIVATE",
		"ResourceGroupId": "rg-123",
	}
}

func fakeACRChartRepository(namespace, name, status string) map[string]any {
	return map[string]any{
		"RequestId":         "req-get",
		"Code":              "success",
		"IsSuccess":         true,
		"InstanceId":        "cri-123",
		"RepoNamespaceName": namespace,
		"RepoName":          name,
		"RepoId":            "crcr-123",
		"RepoStatus":        status,
		"RepoType":          "PRIVATE",
		"Summary":           "chart repo",
		"ResourceGroupId":   "rg-123",
	}
}

func TestACRChartTypeExclusionPrecheckAllActions(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		args []string
		flag string
	}{
		{"create namespace rejects --namespace", []string{"create", "--chart-type", "namespace", "--name", "ns-1", "--namespace", "other"}, "--namespace"},
		{"create namespace rejects --repo-type", []string{"create", "--chart-type", "namespace", "--name", "ns-1", "--repo-type", "PRIVATE"}, "--repo-type"},
		{"create namespace rejects --summary", []string{"create", "--chart-type", "namespace", "--name", "ns-1", "--summary", "s"}, "--summary"},
		{"create repository rejects --auto-create-repo=false", []string{"create", "--chart-type", "repository", "--name", "repo-1", "--namespace", "ns-1", "--auto-create-repo=false"}, "--auto-create-repo"},
		{"create repository rejects --default-repo-type", []string{"create", "--chart-type", "repository", "--name", "repo-1", "--namespace", "ns-1", "--default-repo-type", "PRIVATE"}, "--default-repo-type"},
		{"update namespace rejects --namespace", []string{"update", "ns-1", "--chart-type", "namespace", "--auto-create-repo=true", "--namespace", "other"}, "--namespace"},
		{"update namespace rejects --repo-type", []string{"update", "ns-1", "--chart-type", "namespace", "--auto-create-repo=true", "--repo-type", "PUBLIC"}, "--repo-type"},
		{"update repository rejects --auto-create-repo", []string{"update", "repo-1", "--chart-type", "repository", "--namespace", "ns-1", "--summary", "s", "--auto-create-repo=true"}, "--auto-create-repo"},
		{"update repository rejects --default-repo-type", []string{"update", "repo-1", "--chart-type", "repository", "--namespace", "ns-1", "--summary", "s", "--default-repo-type", "PUBLIC"}, "--default-repo-type"},
		{"delete namespace rejects --namespace", []string{"delete", "ns-1", "--chart-type", "namespace", "--namespace", "other"}, "--namespace"},
		{"get namespace rejects --namespace", []string{"get", "ns-1", "--chart-type", "namespace", "--namespace", "other"}, "--namespace"},
		{"get namespace rejects uppercase chart type --namespace", []string{"get", "ns-1", "--chart-type", "NAMESPACE", "--namespace", "other"}, "--namespace"},
		{"list namespace rejects --namespace", []string{"list", "--chart-type", "namespace", "--namespace", "other"}, "--namespace"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			fake := &fakeSpecCaller{}
			runCLI := acrChartCaller(t, fake)
			args := append([]string{"acr", "chart"}, tc.args...)
			args = append(args, "--instance", "cri-123")
			stdout, _, code := runCLI(args...)
			if code != 1 {
				t.Fatalf("exit %d, want 1; stdout=%s", code, stdout)
			}
			if got := errorCode(t, stdout); got != "ChartTypeIncompatibleField" {
				t.Fatalf("error.code = %q, want ChartTypeIncompatibleField; stdout=%s", got, stdout)
			}
			if message := errorMessage(t, stdout); !strings.Contains(message, tc.flag) {
				t.Fatalf("error.message = %q, want mention of %s", message, tc.flag)
			}
			if len(fake.calls) != 0 {
				t.Fatalf("incompatible field must not call cloud: %#v", fake.calls)
			}
		})
	}
}

func TestACRChartSpecNativeTypeValidation(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		args []string
	}{
		{"get missing chart type", []string{"get", "ns-1", "--instance", "cri-123"}},
		{"get invalid chart type", []string{"get", "ns-1", "--instance", "cri-123", "--chart-type", "bogus"}},
		{"list invalid chart type with incompatible field", []string{"list", "--instance", "cri-123", "--chart-type", "bogus", "--namespace", "ns-1"}},
		{"create repository missing namespace", []string{"create", "--instance", "cri-123", "--chart-type", "repository", "--name", "repo-1"}},
		{"get repository missing namespace", []string{"get", "repo-1", "--instance", "cri-123", "--chart-type", "repository"}},
		{"update repository missing namespace", []string{"update", "repo-1", "--instance", "cri-123", "--chart-type", "repository", "--summary", "s"}},
		{"delete repository missing namespace", []string{"delete", "repo-1", "--instance", "cri-123", "--chart-type", "repository"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			fake := &fakeSpecCaller{}
			runCLI := acrChartCaller(t, fake)
			args := append([]string{"acr", "chart"}, tc.args...)
			args = append(args, "--region", "cn-beijing")
			stdout, _, code := runCLI(args...)
			if code != 1 {
				t.Fatalf("exit %d, want 1; stdout=%s", code, stdout)
			}
			if len(fake.calls) != 0 {
				t.Fatalf("invalid type input must not call cloud: %#v", fake.calls)
			}
		})
	}
}

func TestACRChartCreateNamespaceDispatch(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-create", "Code": "success", "IsSuccess": true},
		fakeACRChartNamespace("ns-1", "NORMAL"),
	}}
	runCLI := acrChartCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "chart", "create", "--chart-type", "namespace", "--instance", "cri-123", "--name", "ns-1",
		"--auto-create-repo=false", "--default-repo-type", "PRIVATE", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("create exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 2 || fake.calls[0].operation != "CreateChartNamespace" || fake.calls[1].operation != "GetChartNamespace" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	request := fake.calls[0].request
	if request["InstanceId"] != "cri-123" || request["NamespaceName"] != "ns-1" || request["AutoCreateRepo"] != false || request["DefaultRepoType"] != "PRIVATE" {
		t.Fatalf("create request = %#v", request)
	}
	for _, field := range []string{"ChartType", "RepoNamespaceName", "RepoType", "Summary"} {
		if _, ok := request[field]; ok {
			t.Fatalf("create request must not contain %s: %#v", field, request)
		}
	}
	chart, _ := decodeObject(t, stdout)["chart"].(map[string]any)
	if chart == nil || chart["name"] != "ns-1" || chart["status"] != "NORMAL" || chart["chart_type"] != "namespace" || chart["namespace_id"] != "crcn-123" {
		t.Fatalf("chart = %#v; stdout=%s", chart, stdout)
	}
}

func TestACRChartCreateRepositoryDispatch(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-create", "Code": "success", "IsSuccess": true, "RepoId": "crcr-123"},
		fakeACRChartRepository("ns-1", "repo-1", "NORMAL"),
	}}
	runCLI := acrChartCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "chart", "create", "--chart-type", "repository", "--instance", "cri-123", "--namespace", "ns-1",
		"--name", "repo-1", "--repo-type", "PRIVATE", "--summary", "chart repo", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("create exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 2 || fake.calls[0].operation != "CreateChartRepository" || fake.calls[1].operation != "GetChartRepository" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	request := fake.calls[0].request
	if request["InstanceId"] != "cri-123" || request["RepoNamespaceName"] != "ns-1" || request["RepoName"] != "repo-1" || request["RepoType"] != "PRIVATE" || request["Summary"] != "chart repo" {
		t.Fatalf("create request = %#v", request)
	}
	for _, field := range []string{"ChartType", "AutoCreateRepo", "DefaultRepoType"} {
		if _, ok := request[field]; ok {
			t.Fatalf("create request must not contain %s: %#v", field, request)
		}
	}
	chart, _ := decodeObject(t, stdout)["chart"].(map[string]any)
	if chart == nil || chart["name"] != "repo-1" || chart["chart_type"] != "repository" || chart["repo_id"] != "crcr-123" || chart["namespace"] != "ns-1" {
		t.Fatalf("chart = %#v; stdout=%s", chart, stdout)
	}
}

func TestACRChartUpdateRepositoryMapsFields(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-update", "Code": "success", "IsSuccess": true},
		fakeACRChartRepository("ns-1", "repo-1", "NORMAL"),
	}}
	runCLI := acrChartCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "chart", "update", "repo-1", "--chart-type", "repository", "--instance", "cri-123",
		"--namespace", "ns-1", "--repo-type", "PUBLIC", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("update exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 2 || fake.calls[0].operation != "UpdateChartRepository" || fake.calls[1].operation != "GetChartRepository" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	request := fake.calls[0].request
	if request["RepoNamespaceName"] != "ns-1" || request["RepoName"] != "repo-1" || request["RepoType"] != "PUBLIC" {
		t.Fatalf("update request = %#v", request)
	}
	for _, field := range []string{"ChartType", "AutoCreateRepo", "DefaultRepoType", "Summary"} {
		if _, ok := request[field]; ok {
			t.Fatalf("update request must not contain %s: %#v", field, request)
		}
	}
}

func TestACRChartGetDispatch(t *testing.T) {
	t.Parallel()
	t.Run("namespace", func(t *testing.T) {
		t.Parallel()
		fake := &fakeSpecCaller{responses: []map[string]any{fakeACRChartNamespace("ns-1", "NORMAL")}}
		runCLI := acrChartCaller(t, fake)
		stdout, stderr, code := runCLI("acr", "chart", "get", "ns-1", "--chart-type", "namespace", "--instance", "cri-123", "--region", "cn-beijing")
		if code != 0 {
			t.Fatalf("get exit %d stderr=%s stdout=%s", code, stderr, stdout)
		}
		if len(fake.calls) != 1 || fake.calls[0].operation != "GetChartNamespace" {
			t.Fatalf("calls = %#v", fake.calls)
		}
		if fake.calls[0].request["InstanceId"] != "cri-123" || fake.calls[0].request["NamespaceName"] != "ns-1" {
			t.Fatalf("get request = %#v", fake.calls[0].request)
		}
		chart, _ := decodeObject(t, stdout)["chart"].(map[string]any)
		if chart == nil || chart["chart_type"] != "namespace" || chart["namespace_id"] != "crcn-123" || chart["status"] != "NORMAL" {
			t.Fatalf("chart = %#v; stdout=%s", chart, stdout)
		}
	})
	t.Run("repository", func(t *testing.T) {
		t.Parallel()
		fake := &fakeSpecCaller{responses: []map[string]any{fakeACRChartRepository("ns-1", "repo-1", "NORMAL")}}
		runCLI := acrChartCaller(t, fake)
		stdout, stderr, code := runCLI("acr", "chart", "get", "repo-1", "--chart-type", "repository", "--instance", "cri-123", "--namespace", "ns-1", "--region", "cn-beijing")
		if code != 0 {
			t.Fatalf("get exit %d stderr=%s stdout=%s", code, stderr, stdout)
		}
		if len(fake.calls) != 1 || fake.calls[0].operation != "GetChartRepository" {
			t.Fatalf("calls = %#v", fake.calls)
		}
		if fake.calls[0].request["RepoNamespaceName"] != "ns-1" || fake.calls[0].request["RepoName"] != "repo-1" {
			t.Fatalf("get request = %#v", fake.calls[0].request)
		}
		chart, _ := decodeObject(t, stdout)["chart"].(map[string]any)
		if chart == nil || chart["chart_type"] != "repository" || chart["repo_id"] != "crcr-123" {
			t.Fatalf("chart = %#v; stdout=%s", chart, stdout)
		}
	})
}

func TestACRChartListMapsFiltersAndPage(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{{
		"RequestId":    "req-list",
		"TotalCount":   "1",
		"PageNo":       2,
		"PageSize":     30,
		"Repositories": []any{fakeACRChartRepository("ns-1", "repo-1", "NORMAL")},
	}}}
	runCLI := acrChartCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "chart", "list", "--chart-type", "repository", "--instance", "cri-123", "--namespace", "ns-1",
		"--filter", "status=NORMAL", "--filter", "name=repo-1", "--page", "2", "--limit", "30", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("list exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	request := fake.calls[0].request
	if fake.calls[0].operation != "ListChartRepository" || request["InstanceId"] != "cri-123" || request["RepoNamespaceName"] != "ns-1" ||
		request["RepoStatus"] != "NORMAL" || request["RepoName"] != "repo-1" || request["PageNo"] != 2 || request["PageSize"] != 30 {
		t.Fatalf("list call = %#v", fake.calls)
	}
	out := decodeObject(t, stdout)
	charts, _ := out["charts"].([]any)
	if out["total"] != float64(1) || len(charts) != 1 || out["chart_type"] != "repository" {
		t.Fatalf("list output = %s", stdout)
	}
	pagination, _ := out["pagination"].(map[string]any)
	if pagination["page"] != float64(2) || pagination["limit"] != float64(30) {
		t.Fatalf("pagination = %#v; stdout=%s", pagination, stdout)
	}
}

func TestACRChartListNamespaceEmpty(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{{"RequestId": "req-empty", "TotalCount": "0", "Namespaces": []any{}}}}
	runCLI := acrChartCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "chart", "list", "--chart-type", "namespace", "--instance", "cri-123", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("list empty exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 1 || fake.calls[0].operation != "ListChartNamespace" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	out := decodeObject(t, stdout)
	charts, ok := out["charts"].([]any)
	if !ok || len(charts) != 0 || out["total"] != float64(0) {
		t.Fatalf("empty list output = %s", stdout)
	}
}

func TestACRChartDeleteNamespacePrechecksEmpty(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-list", "TotalCount": "0", "Repositories": []any{}},
		{"RequestId": "req-delete", "Code": "success", "IsSuccess": true},
	}}
	runCLI := acrChartCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "chart", "delete", "ns-1", "--chart-type", "namespace", "--instance", "cri-123", "--no-wait", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("delete exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 2 || fake.calls[0].operation != "ListChartRepository" || fake.calls[1].operation != "DeleteChartNamespace" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	preflight := fake.calls[0].request
	if preflight["InstanceId"] != "cri-123" || preflight["RepoNamespaceName"] != "ns-1" || preflight["PageNo"] != 1 || preflight["PageSize"] != 100 {
		t.Fatalf("ListChartRepository preflight = %#v", preflight)
	}
	request := fake.calls[1].request
	if _, ok := request["ChartType"]; ok {
		t.Fatalf("delete request must not contain ChartType: %#v", request)
	}
	if out := decodeObject(t, stdout); out["deleted"] != true {
		t.Fatalf("delete output missing deleted=true: %s", stdout)
	}
}

func TestACRChartDeleteNamespaceRejectsNonEmpty(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-list", "TotalCount": "1", "Repositories": []any{
			map[string]any{"InstanceId": "cri-123", "RepoNamespaceName": "ns-1", "RepoName": "repo-1", "RepoId": "crcr-1"},
		}},
	}}
	runCLI := acrChartCaller(t, fake)

	stdout, _, code := runCLI("acr", "chart", "delete", "ns-1", "--chart-type", "namespace", "--instance", "cri-123", "--no-wait", "--region", "cn-beijing")
	if code != 2 {
		t.Fatalf("delete non-empty exit %d, want 2; stdout=%s", code, stdout)
	}
	if got := errorCode(t, stdout); got != "DependencyViolation" {
		t.Fatalf("error.code = %q, want DependencyViolation; stdout=%s", got, stdout)
	}
	if len(fake.calls) != 1 || fake.calls[0].operation != "ListChartRepository" {
		t.Fatalf("non-empty delete must stop at preflight: %#v", fake.calls)
	}
}

func TestACRChartDeleteNamespaceForceSkipsPrecheck(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-delete", "Code": "success", "IsSuccess": true},
	}}
	runCLI := acrChartCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "chart", "delete", "ns-1", "--chart-type", "namespace", "--instance", "cri-123", "--force", "--no-wait", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("delete --force exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 1 || fake.calls[0].operation != "DeleteChartNamespace" {
		t.Fatalf("--force must skip ListChartRepository: %#v", fake.calls)
	}
	if out := decodeObject(t, stdout); out["deleted"] != true {
		t.Fatalf("delete output missing deleted=true: %s", stdout)
	}
}

func TestACRChartDeleteNamespaceWaitsForAbsence(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{
		errors: []error{nil, nil, ecerrors.NotFound("NotFound", "resource not found", ecerrors.WithRequestID("req-get"))},
		responses: []map[string]any{
			{"RequestId": "req-list", "TotalCount": "0", "Repositories": []any{}},
			{"RequestId": "req-delete", "Code": "success", "IsSuccess": true},
		},
	}
	runCLI := acrChartCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "chart", "delete", "ns-1", "--chart-type", "namespace", "--instance", "cri-123", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("delete exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 3 || fake.calls[0].operation != "ListChartRepository" || fake.calls[1].operation != "DeleteChartNamespace" || fake.calls[2].operation != "GetChartNamespace" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	if out := decodeObject(t, stdout); out["deleted"] != true {
		t.Fatalf("delete output missing deleted=true: %s", stdout)
	}
}

func TestACRChartDeleteNamespaceAbsentNotFound(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{
		errors: []error{ecerrors.Service("CloudAPIError", "Namespace is not exist.", false,
			ecerrors.WithRequestID("req-list"), ecerrors.WithRawCause("CHART_NAMESPACE_NOT_EXIST", "Namespace is not exist."))},
	}
	runCLI := acrChartCaller(t, fake)

	stdout, _, code := runCLI("acr", "chart", "delete", "ns-1", "--chart-type", "namespace", "--instance", "cri-123", "--no-wait", "--region", "cn-beijing")
	if code != 4 {
		t.Fatalf("delete absent exit %d, want 4; stdout=%s", code, stdout)
	}
	if got := errorCode(t, stdout); got != "NotFound" {
		t.Fatalf("error.code = %q, want NotFound; stdout=%s", got, stdout)
	}
	if len(fake.calls) != 1 || fake.calls[0].operation != "ListChartRepository" {
		t.Fatalf("absent delete must stop at preflight: %#v", fake.calls)
	}
}

func TestACRChartDeleteRepositoryAbsentNotFound(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{
		errors: []error{ecerrors.NotFound("NotFound", "resource not found", ecerrors.WithRequestID("req-get"))},
	}
	runCLI := acrChartCaller(t, fake)

	stdout, _, code := runCLI("acr", "chart", "delete", "repo-1", "--chart-type", "repository", "--instance", "cri-123", "--namespace", "ns-1", "--no-wait", "--region", "cn-beijing")
	if code != 4 {
		t.Fatalf("delete absent exit %d, want 4; stdout=%s", code, stdout)
	}
	if got := errorCode(t, stdout); got != "NotFound" {
		t.Fatalf("error.code = %q, want NotFound; stdout=%s", got, stdout)
	}
	if len(fake.calls) != 1 || fake.calls[0].operation != "GetChartRepository" {
		t.Fatalf("absent delete must stop at repo lookup: %#v", fake.calls)
	}
}

func TestACRChartDeleteRepositoryPrechecksReleases(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		fakeACRChartRepository("ns-1", "repo-1", "NORMAL"),
		{"RequestId": "req-list", "TotalCount": "0", "ChartReleases": []any{}},
		{"RequestId": "req-delete", "Code": "success", "IsSuccess": true},
	}}
	runCLI := acrChartCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "chart", "delete", "repo-1", "--chart-type", "repository", "--instance", "cri-123", "--namespace", "ns-1", "--no-wait", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("delete exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 3 || fake.calls[0].operation != "GetChartRepository" || fake.calls[1].operation != "ListChartRelease" || fake.calls[2].operation != "DeleteChartRepository" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	preflight := fake.calls[1].request
	if preflight["InstanceId"] != "cri-123" || preflight["RepoNamespaceName"] != "ns-1" || preflight["RepoName"] != "repo-1" || preflight["PageNo"] != 1 || preflight["PageSize"] != 100 {
		t.Fatalf("ListChartRelease preflight = %#v", preflight)
	}
	if out := decodeObject(t, stdout); out["deleted"] != true {
		t.Fatalf("delete output missing deleted=true: %s", stdout)
	}
}

func TestACRChartDeleteRepositoryRejectsNonEmpty(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		fakeACRChartRepository("ns-1", "repo-1", "NORMAL"),
		{"RequestId": "req-list", "TotalCount": "1", "ChartReleases": []any{
			map[string]any{"RepoId": "crcr-123", "ReleaseName": "v1"},
		}},
	}}
	runCLI := acrChartCaller(t, fake)

	stdout, _, code := runCLI("acr", "chart", "delete", "repo-1", "--chart-type", "repository", "--instance", "cri-123", "--namespace", "ns-1", "--no-wait", "--region", "cn-beijing")
	if code != 2 {
		t.Fatalf("delete non-empty exit %d, want 2; stdout=%s", code, stdout)
	}
	if got := errorCode(t, stdout); got != "DependencyViolation" {
		t.Fatalf("error.code = %q, want DependencyViolation; stdout=%s", got, stdout)
	}
	if len(fake.calls) != 2 || fake.calls[1].operation != "ListChartRelease" {
		t.Fatalf("non-empty delete must stop at release preflight: %#v", fake.calls)
	}
}

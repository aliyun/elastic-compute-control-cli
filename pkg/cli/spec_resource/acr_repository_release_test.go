package spec_resource

import (
	"testing"

	"github.com/aliyun/elastic-compute-control-cli/pkg/engine"
	"github.com/aliyun/elastic-compute-control-cli/pkg/spec"
)

func acrRepositoryReleaseCaller(t *testing.T, fake *fakeSpecCaller) func(args ...string) (string, string, int) {
	t.Helper()
	return withCaller(func(_ string, _ string, resource spec.ResourceSpec, _ string, _ func(string) string) (engine.Caller, error) {
		if resource.Product != "acr" || resource.Resource != "release" || resource.Parent != "repository" || resource.APIProduct != "cr" {
			t.Fatalf("resource = %#v, want acr/repository/release with cr API product", resource)
		}
		return fake, nil
	})
}

func fakeACRRelease(chart, release string) map[string]any {
	return map[string]any{
		"Chart":        chart,
		"Release":      release,
		"RepoId":       "crcr-123",
		"InstanceId":   "cri-123",
		"Status":       "ENABLED",
		"Size":         "2826",
		"ModifiedTime": float64(1571930323000),
	}
}

func fakeACRReleaseList(total string, items []any) map[string]any {
	return map[string]any{
		"RequestId":     "req-list",
		"Code":          "success",
		"IsSuccess":     true,
		"TotalCount":    total,
		"ChartReleases": items,
	}
}

func TestACRRepositoryReleaseListMapsFilterAndPage(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		fakeACRReleaseList("5", []any{fakeACRRelease("chart-a", "0.1.0"), fakeACRRelease("chart-a", "0.2.0")}),
	}}
	runCLI := acrRepositoryReleaseCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "repository", "release", "list", "--instance", "cri-123", "--namespace", "ns-1", "--repository", "repo-1",
		"--filter", "chart=chart-a", "--page", "2", "--limit", "2", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("list exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 1 || fake.calls[0].operation != "ListChartRelease" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	request := fake.calls[0].request
	if request["InstanceId"] != "cri-123" || request["RepoNamespaceName"] != "ns-1" || request["RepoName"] != "repo-1" ||
		request["Chart"] != "chart-a" || request["PageNo"] != 2 || request["PageSize"] != 2 {
		t.Fatalf("list request = %#v", request)
	}
	out := decodeObject(t, stdout)
	releases, _ := out["releases"].([]any)
	if out["total"] != float64(5) || len(releases) != 2 {
		t.Fatalf("list output = %s", stdout)
	}
	first, _ := releases[0].(map[string]any)
	if first["chart"] != "chart-a" || first["release"] != "0.1.0" || first["repo_id"] != "crcr-123" || first["instance"] != "cri-123" {
		t.Fatalf("release item = %#v", first)
	}
	if first["size"] != float64(2826) {
		t.Fatalf("size must normalize to number: %#v", first["size"])
	}
	if _, ok := first["namespace"]; ok {
		t.Fatalf("list item must not fabricate namespace: %#v", first)
	}
	if _, ok := first["repository"]; ok {
		t.Fatalf("list item must not fabricate repository: %#v", first)
	}
	pagination, _ := out["pagination"].(map[string]any)
	if pagination["page"] != float64(2) || pagination["limit"] != float64(2) || pagination["next_page"] != float64(3) {
		t.Fatalf("pagination = %#v; stdout=%s", pagination, stdout)
	}
}

func TestACRRepositoryReleaseListEmpty(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{fakeACRReleaseList("0", []any{})}}
	runCLI := acrRepositoryReleaseCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "repository", "release", "list", "--instance", "cri-123", "--namespace", "ns-1", "--repository", "repo-1", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("list empty exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	out := decodeObject(t, stdout)
	releases, ok := out["releases"].([]any)
	if !ok || len(releases) != 0 || out["total"] != float64(0) {
		t.Fatalf("empty list output = %s", stdout)
	}
}

func TestACRRepositoryReleaseDeletePreflightNotFound(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{fakeACRReleaseList("0", []any{})}}
	runCLI := acrRepositoryReleaseCaller(t, fake)

	stdout, _, code := runCLI("acr", "repository", "release", "delete", "0.1.0", "--instance", "cri-123", "--namespace", "ns-1", "--repository", "repo-1",
		"--chart", "chart-a", "--region", "cn-beijing")
	if code != 4 {
		t.Fatalf("delete absent exit %d, want 4; stdout=%s", code, stdout)
	}
	if got := errorCode(t, stdout); got != "NotFound" {
		t.Fatalf("error.code = %q, want NotFound; stdout=%s", got, stdout)
	}
	if len(fake.calls) != 1 || fake.calls[0].operation != "ListChartRelease" {
		t.Fatalf("absent delete must stop at preflight: %#v", fake.calls)
	}
}

func TestACRRepositoryReleaseDeleteSuccess(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		fakeACRReleaseList("1", []any{fakeACRRelease("chart-a", "0.1.0")}),
		{"RequestId": "req-delete", "Code": "success", "IsSuccess": true},
		fakeACRReleaseList("0", []any{}),
	}}
	runCLI := acrRepositoryReleaseCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "repository", "release", "delete", "0.1.0", "--instance", "cri-123", "--namespace", "ns-1", "--repository", "repo-1",
		"--chart", "chart-a", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("delete exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 3 || fake.calls[0].operation != "ListChartRelease" || fake.calls[1].operation != "DeleteChartRelease" || fake.calls[2].operation != "ListChartRelease" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	request := fake.calls[1].request
	if request["InstanceId"] != "cri-123" || request["RepoNamespaceName"] != "ns-1" || request["RepoName"] != "repo-1" ||
		request["Chart"] != "chart-a" || request["Release"] != "0.1.0" {
		t.Fatalf("delete request = %#v", request)
	}
	if _, ok := request["Force"]; ok {
		t.Fatalf("delete request must not send Force to the API: %#v", request)
	}
	out := decodeObject(t, stdout)
	if out["deleted"] != true {
		t.Fatalf("delete output missing deleted=true: %s", stdout)
	}
	release, _ := out["release"].(map[string]any)
	if release == nil || release["release"] != "0.1.0" || release["chart"] != "chart-a" {
		t.Fatalf("delete view = %#v; stdout=%s", release, stdout)
	}
}

func TestACRRepositoryReleaseDeleteReadbackKeepsAdjacentVersions(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		fakeACRReleaseList("3", []any{fakeACRRelease("chart-a", "0.1.0"), fakeACRRelease("chart-a", "0.2.0"), fakeACRRelease("chart-b", "0.1.0")}),
		{"RequestId": "req-delete", "Code": "success", "IsSuccess": true},
		fakeACRReleaseList("1", []any{fakeACRRelease("chart-a", "0.2.0")}),
	}}
	runCLI := acrRepositoryReleaseCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "repository", "release", "delete", "0.1.0", "--instance", "cri-123", "--namespace", "ns-1", "--repository", "repo-1",
		"--chart", "chart-a", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("delete exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 3 {
		t.Fatalf("readback must confirm absence on the first chart-scoped page: %#v", fake.calls)
	}
	if out := decodeObject(t, stdout); out["deleted"] != true {
		t.Fatalf("delete output missing deleted=true: %s", stdout)
	}
	readback := fake.calls[2].request
	if readback["Chart"] != "chart-a" || readback["RepoName"] != "repo-1" {
		t.Fatalf("readback must stay chart-scoped: %#v", readback)
	}
}

func TestACRRepositoryReleaseDeleteForceSkipsPreflight(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-delete", "Code": "success", "IsSuccess": true},
		fakeACRReleaseList("0", []any{}),
	}}
	runCLI := acrRepositoryReleaseCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "repository", "release", "delete", "0.1.0", "--instance", "cri-123", "--namespace", "ns-1", "--repository", "repo-1",
		"--chart", "chart-a", "--force", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("force delete exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 2 || fake.calls[0].operation != "DeleteChartRelease" {
		t.Fatalf("force delete must skip preflight: %#v", fake.calls)
	}
	if _, ok := fake.calls[0].request["Force"]; ok {
		t.Fatalf("force delete request must not send Force to the API: %#v", fake.calls[0].request)
	}
}

func TestACRRepositoryReleaseDeleteMissingChart(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{}
	runCLI := acrRepositoryReleaseCaller(t, fake)

	stdout, _, code := runCLI("acr", "repository", "release", "delete", "0.1.0", "--instance", "cri-123", "--namespace", "ns-1", "--repository", "repo-1", "--region", "cn-beijing")
	if code != 1 {
		t.Fatalf("missing chart exit %d, want 1; stdout=%s", code, stdout)
	}
	if got := errorCode(t, stdout); got != "MissingParameter" {
		t.Fatalf("error.code = %q, want MissingParameter; stdout=%s", got, stdout)
	}
	if len(fake.calls) != 0 {
		t.Fatalf("missing chart must not call cloud: %#v", fake.calls)
	}
}

package spec_resource

import (
	"fmt"
	"testing"

	"github.com/aliyun/elastic-compute-control-cli/pkg/engine"
	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/spec"
)

func acrArtifactBuildTaskCaller(t *testing.T, fake *fakeSpecCaller) func(args ...string) (string, string, int) {
	t.Helper()
	return withCaller(func(_ string, _ string, resource spec.ResourceSpec, _ string, _ func(string) string) (engine.Caller, error) {
		if resource.Product != "acr" || resource.Resource != "artifact-build-task" || resource.Parent != "" || resource.APIProduct != "cr" {
			t.Fatalf("resource = %#v, want top-level acr/artifact-build-task with cr API product", resource)
		}
		return fake, nil
	})
}

func fakeACRArtifactBuildTask(id string, status string) map[string]any {
	return map[string]any{
		"RequestId":         "req-detail",
		"Code":              "success",
		"IsSuccess":         true,
		"BuildTaskId":       id,
		"TaskStatus":        status,
		"ArtifactBuildType": "IMAGE_TO_ACCELERATED_IMAGE",
		"Priority":          3,
		"StartTime":         1685437471,
		"EndTime":           1685415871,
		"SourceArtifact": map[string]any{
			"RepoId":       "crr-123",
			"Version":      "v1",
			"ArtifactType": "IMAGE",
			"Size":         2048,
			"LayerCount":   5,
		},
		"TargetArtifact": map[string]any{
			"RepoId":       "crr-123",
			"Version":      "v1_accelerated",
			"ArtifactType": "IMAGE",
			"Size":         1024,
			"LayerCount":   3,
		},
		"ArtifactCompression": map[string]any{
			"StartLayerDigest": "sha256:abc",
			"SquashKeepLayers": 10,
			"Platform":         "linux/arm64",
		},
		"Instructions": []any{"FROM registry.example.com/base:v1"},
	}
}

func fakeACRArtifactBuildTaskLogs(total int, items []any) map[string]any {
	return map[string]any{
		"RequestId":     "req-logs",
		"Code":          "success",
		"IsSuccess":     true,
		"TotalCount":    total,
		"BuildTaskLogs": items,
	}
}

func TestACRArtifactBuildTaskGetReturnsTaskView(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{fakeACRArtifactBuildTask("i2a-1yu", "SUCCESS")}}
	runCLI := acrArtifactBuildTaskCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "artifact-build-task", "get", "i2a-1yu", "--instance", "cri-123", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("get exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 1 || fake.calls[0].operation != "GetArtifactBuildTask" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	request := fake.calls[0].request
	if request["InstanceId"] != "cri-123" || request["BuildTaskId"] != "i2a-1yu" || len(request) != 2 {
		t.Fatalf("get request = %#v", request)
	}
	out := decodeObject(t, stdout)
	if _, ok := out["actions"]; ok {
		t.Fatalf("get must not report actions: %s", stdout)
	}
	task, _ := out["build_task"].(map[string]any)
	if task == nil || task["id"] != "i2a-1yu" || task["build_task_id"] != "i2a-1yu" || task["status"] != "SUCCESS" {
		t.Fatalf("build_task = %#v; stdout=%s", task, stdout)
	}
	if task["artifact_build_type"] != "IMAGE_TO_ACCELERATED_IMAGE" || task["priority"] != float64(3) ||
		task["start_time"] != float64(1685437471) || task["end_time"] != float64(1685415871) {
		t.Fatalf("build_task scalars = %#v", task)
	}
	source, _ := task["source_artifact"].(map[string]any)
	if source == nil || source["repo_id"] != "crr-123" || source["version"] != "v1" || source["size"] != float64(2048) || source["layer_count"] != float64(5) {
		t.Fatalf("source_artifact = %#v", task["source_artifact"])
	}
	target, _ := task["target_artifact"].(map[string]any)
	if target == nil || target["version"] != "v1_accelerated" || target["layer_count"] != float64(3) {
		t.Fatalf("target_artifact = %#v", task["target_artifact"])
	}
	compression, _ := task["artifact_compression"].(map[string]any)
	if compression == nil || compression["start_layer_digest"] != "sha256:abc" || compression["squash_keep_layers"] != float64(10) || compression["platform"] != "linux/arm64" {
		t.Fatalf("artifact_compression = %#v", task["artifact_compression"])
	}
	if _, ok := task["instance"]; ok {
		t.Fatalf("build_task must not fabricate instance: %#v", task)
	}
}

func TestACRArtifactBuildTaskLogsDefaultsAndPagination(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		fakeACRArtifactBuildTaskLogs(5, []any{
			map[string]any{"LineNumber": 1, "Message": "Start Build"},
			map[string]any{"LineNumber": 2, "Message": "Build Success"},
		}),
	}}
	runCLI := acrArtifactBuildTaskCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "artifact-build-task", "logs", "i2a-1yu", "--instance", "cri-123", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("logs exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 1 || fake.calls[0].operation != "ListArtifactBuildTaskLog" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	request := fake.calls[0].request
	if request["InstanceId"] != "cri-123" || request["BuildTaskId"] != "i2a-1yu" || request["Page"] != 1 || request["PageSize"] != 100 {
		t.Fatalf("logs defaults request = %#v", request)
	}
	out := decodeObject(t, stdout)
	logs, _ := out["logs"].([]any)
	if out["total"] != float64(5) || len(logs) != 2 {
		t.Fatalf("logs output = %s", stdout)
	}
	first, _ := logs[0].(map[string]any)
	if first["line_number"] != float64(1) || first["message"] != "Start Build" {
		t.Fatalf("log item = %#v", first)
	}
	pagination, _ := out["pagination"].(map[string]any)
	if pagination["page"] != float64(1) || pagination["limit"] != float64(100) || pagination["returned"] != float64(2) {
		t.Fatalf("pagination = %#v; stdout=%s", pagination, stdout)
	}
	if pagination["has_more"] != true || pagination["next_page"] != float64(2) {
		t.Fatalf("remaining semantics: returned 2 < total 5 must advertise next_page 2: %#v; stdout=%s", pagination, stdout)
	}
}

func TestACRArtifactBuildTaskLogsExplicitPageAdvertisesNextPage(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		fakeACRArtifactBuildTaskLogs(5, []any{
			map[string]any{"LineNumber": 3, "Message": "layer 3"},
			map[string]any{"LineNumber": 4, "Message": "layer 4"},
		}),
	}}
	runCLI := acrArtifactBuildTaskCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "artifact-build-task", "logs", "i2a-1yu", "--instance", "cri-123", "--page", "2", "--limit", "2", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("logs page exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	request := fake.calls[0].request
	if request["Page"] != 2 || request["PageSize"] != 2 {
		t.Fatalf("logs request = %#v", request)
	}
	out := decodeObject(t, stdout)
	pagination, _ := out["pagination"].(map[string]any)
	if pagination["page"] != float64(2) || pagination["limit"] != float64(2) || pagination["has_more"] != true || pagination["next_page"] != float64(3) {
		t.Fatalf("pagination = %#v; stdout=%s", pagination, stdout)
	}
}

func TestACRArtifactBuildTaskLogsEmptyPageKeepsArray(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{fakeACRArtifactBuildTaskLogs(0, nil)}}
	runCLI := acrArtifactBuildTaskCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "artifact-build-task", "logs", "i2a-1yu", "--instance", "cri-123", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("logs empty exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	out := decodeObject(t, stdout)
	logs, ok := out["logs"].([]any)
	if !ok || len(logs) != 0 || out["total"] != float64(0) {
		t.Fatalf("empty logs must stay an empty array with total 0: %s", stdout)
	}
	if pagination, _ := out["pagination"].(map[string]any); pagination["returned"] != float64(0) || pagination["has_more"] != false {
		t.Fatalf("pagination = %#v; stdout=%s", pagination, stdout)
	}
}

func TestACRArtifactBuildTaskLogsRejectsLimitOverProviderMax(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{}
	runCLI := acrArtifactBuildTaskCaller(t, fake)

	stdout, _, code := runCLI("acr", "artifact-build-task", "logs", "i2a-1yu", "--instance", "cri-123", "--limit", "101", "--region", "cn-beijing")
	if code != 1 {
		t.Fatalf("logs --limit 101 exit %d, want 1; stdout=%s", code, stdout)
	}
	if got := errorCode(t, stdout); got != "InvalidLimit" {
		t.Fatalf("error.code = %q, want InvalidLimit; stdout=%s", got, stdout)
	}
	if len(fake.calls) != 0 {
		t.Fatalf("invalid limit must not reach the caller: %#v", fake.calls)
	}
}

func TestACRArtifactBuildTaskCancelWaitsThenReadsBack(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-cancel", "Code": "success", "IsSuccess": true},
		fakeACRArtifactBuildTask("i2a-1yu", "BUILDING"),
		fakeACRArtifactBuildTask("i2a-1yu", "FAILED"),
		fakeACRArtifactBuildTask("i2a-1yu", "FAILED"),
	}}
	runCLI := acrArtifactBuildTaskCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "artifact-build-task", "cancel", "i2a-1yu", "--instance", "cri-123", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("cancel exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 4 || fake.calls[0].operation != "CancelArtifactBuildTask" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	for _, call := range fake.calls[1:] {
		if call.operation != "GetArtifactBuildTask" {
			t.Fatalf("calls = %#v", fake.calls)
		}
	}
	request := fake.calls[0].request
	if request["InstanceId"] != "cri-123" || request["BuildTaskId"] != "i2a-1yu" || len(request) != 2 {
		t.Fatalf("cancel request = %#v", request)
	}
	out := decodeObject(t, stdout)
	actions, _ := out["actions"].([]any)
	if len(actions) != 4 {
		t.Fatalf("actions = %#v; stdout=%s", actions, stdout)
	}
	task, _ := out["build_task"].(map[string]any)
	if task == nil || task["id"] != "i2a-1yu" || task["status"] != "FAILED" {
		t.Fatalf("build_task = %#v; stdout=%s", task, stdout)
	}
	if task["status"] == "terminal" {
		t.Fatalf("waiter view must not leak into the readback: %#v", task)
	}
}

func TestACRArtifactBuildTaskCancelNoWaitReadsBackOnce(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-cancel", "Code": "success", "IsSuccess": true},
		fakeACRArtifactBuildTask("i2a-1yu", "BUILDING"),
	}}
	runCLI := acrArtifactBuildTaskCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "artifact-build-task", "cancel", "i2a-1yu", "--instance", "cri-123", "--no-wait", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("cancel --no-wait exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 2 || fake.calls[0].operation != "CancelArtifactBuildTask" || fake.calls[1].operation != "GetArtifactBuildTask" {
		t.Fatalf("--no-wait must bind then read back once: %#v", fake.calls)
	}
	out := decodeObject(t, stdout)
	if actions, _ := out["actions"].([]any); len(actions) != 2 {
		t.Fatalf("actions = %#v; stdout=%s", actions, stdout)
	}
	task, _ := out["build_task"].(map[string]any)
	if task == nil || task["status"] != "BUILDING" {
		t.Fatalf("--no-wait must report the readback status verbatim: %#v; stdout=%s", task, stdout)
	}
}

func TestACRArtifactBuildTaskCancelWaitTimeout(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{
		responses:             []map[string]any{{"RequestId": "req-cancel", "Code": "success", "IsSuccess": true}},
		responseWhenExhausted: fakeACRArtifactBuildTask("i2a-1yu", "BUILDING"),
	}
	runCLI := acrArtifactBuildTaskCaller(t, fake)

	stdout, _, code := runCLI("acr", "artifact-build-task", "cancel", "i2a-1yu", "--instance", "cri-123", "--timeout", "50ms", "--region", "cn-beijing")
	if code != 3 {
		t.Fatalf("cancel wait timeout exit %d, want 3; stdout=%s", code, stdout)
	}
	if got := errorCode(t, stdout); got != "WaitTimeout" {
		t.Fatalf("error.code = %q, want WaitTimeout; stdout=%s", got, stdout)
	}
	if fake.calls[0].operation != "CancelArtifactBuildTask" {
		t.Fatalf("calls = %#v", fake.calls)
	}
}

func TestACRArtifactBuildTaskCancelWaitTimeoutKeepsObservedState(t *testing.T) {
	t.Parallel()
	for _, testCase := range []struct{ status, wantState string }{
		{"TERMINAL", "observed:TERMINAL"},
		{"terminal", "observed:terminal"},
		{" terminal ", "observed:terminal"},
		{"CANCELLED", "observed:CANCELLED"},
		{"SOMETHING_NEW", "observed:SOMETHING_NEW"},
	} {
		t.Run(testCase.status, func(t *testing.T) {
			fake := &fakeSpecCaller{
				responses:             []map[string]any{{"RequestId": "req-cancel", "Code": "success", "IsSuccess": true}},
				responseWhenExhausted: fakeACRArtifactBuildTask("i2a-1yu", testCase.status),
			}
			runCLI := acrArtifactBuildTaskCaller(t, fake)

			stdout, _, code := runCLI("acr", "artifact-build-task", "cancel", "i2a-1yu", "--instance", "cri-123", "--timeout", "50ms", "--region", "cn-beijing")
			if code != 3 {
				t.Fatalf("cancel wait timeout exit %d, want 3; stdout=%s", code, stdout)
			}
			out := decodeObject(t, stdout)
			errObj, _ := out["error"].(map[string]any)
			if errObj["code"] != "WaitTimeout" || errObj["current_state"] != testCase.wantState {
				t.Fatalf("error = %#v, want WaitTimeout with current_state %q; stdout=%s", errObj, testCase.wantState, stdout)
			}
			if _, ok := out["build_task"]; ok {
				t.Fatalf("timeout must not fabricate a task view: %s", stdout)
			}
			if fake.calls[0].operation != "CancelArtifactBuildTask" {
				t.Fatalf("calls = %#v", fake.calls)
			}
			for _, call := range fake.calls[1:] {
				if call.operation != "GetArtifactBuildTask" {
					t.Fatalf("calls = %#v, want only readbacks after cancel", fake.calls)
				}
			}
		})
	}
}

func TestACRArtifactBuildTaskSentinelInternalErrorStaysCloudAPIError(t *testing.T) {
	t.Parallel()
	for _, testCase := range []struct {
		action string
		api    string
		args   []string
	}{
		{"get", "GetArtifactBuildTask", []string{"acr", "artifact-build-task", "get", "abt-absent-sentinel", "--instance", "cri-123", "--region", "cn-beijing"}},
		{"logs", "ListArtifactBuildTaskLog", []string{"acr", "artifact-build-task", "logs", "abt-absent-sentinel", "--instance", "cri-123", "--region", "cn-beijing"}},
	} {
		t.Run(testCase.action, func(t *testing.T) {
			fake := &fakeSpecCaller{errors: []error{
				ecerrors.Service("CloudAPIError", "internal", false,
					ecerrors.WithRequestID("req-sentinel"),
					ecerrors.WithRawCause("InternalError", "internal")),
			}}
			runCLI := acrArtifactBuildTaskCaller(t, fake)

			stdout, _, code := runCLI(testCase.args...)
			if code != 2 {
				t.Fatalf("sentinel %s exit %d, want 2 (InternalError must not normalize to NotFound); stdout=%s", testCase.action, code, stdout)
			}
			if got := errorCode(t, stdout); got != "CloudAPIError" {
				t.Fatalf("error.code = %q, want CloudAPIError; stdout=%s", got, stdout)
			}
			if len(fake.calls) != 1 || fake.calls[0].operation != testCase.api {
				t.Fatalf("sentinel %s must stop after the read-only probe with no cancel write: %#v", testCase.action, fake.calls)
			}
		})
	}
}

func TestACRArtifactBuildTaskCancelBusinessErrorPassesThrough(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{errors: []error{
		ecerrors.Service("CloudAPIError", "task status does not support cancel", false,
			ecerrors.WithRequestID("req-cancel"),
			ecerrors.WithRawCause("IncorrectArtifactBuildTaskStatus", "task status does not support cancel")),
	}}
	runCLI := acrArtifactBuildTaskCaller(t, fake)

	stdout, _, code := runCLI("acr", "artifact-build-task", "cancel", "i2a-1yu", "--instance", "cri-123", "--region", "cn-beijing")
	if code != 2 {
		t.Fatalf("cancel rejection exit %d, want 2; stdout=%s", code, stdout)
	}
	if got := errorCode(t, stdout); got != "CloudAPIError" {
		t.Fatalf("error.code = %q, want CloudAPIError; stdout=%s", got, stdout)
	}
	if len(fake.calls) != 1 {
		t.Fatalf("rejected cancel must stop before waiting: %#v", fake.calls)
	}
}

func acrArtifactBuildTaskLogItems(count, startLine int) []any {
	items := make([]any, 0, count)
	for index := 0; index < count; index++ {
		items = append(items, map[string]any{"LineNumber": startLine + index, "Message": fmt.Sprintf("line %d", startLine+index)})
	}
	return items
}

func TestACRArtifactBuildTaskCancelWaitsForCanceledVariants(t *testing.T) {
	t.Parallel()
	for _, status := range []string{"CANCELED", "canceled", " CANCELED ", " Canceled "} {
		t.Run(status, func(t *testing.T) {
			waitTask := fakeACRArtifactBuildTask("i2a-1yu", status)
			waitTask["StartTime"] = 1767177602000
			waitTask["EndTime"] = 1767177656000
			detailTask := fakeACRArtifactBuildTask("i2a-1yu", status)
			detailTask["StartTime"] = 1767177602000
			detailTask["EndTime"] = 1767177656000
			fake := &fakeSpecCaller{responses: []map[string]any{
				{"RequestId": "req-cancel", "Code": "success", "IsSuccess": true},
				waitTask,
				detailTask,
			}}
			runCLI := acrArtifactBuildTaskCaller(t, fake)

			stdout, stderr, code := runCLI("acr", "artifact-build-task", "cancel", "i2a-1yu", "--instance", "cri-123", "--timeout", "500ms", "--region", "cn-beijing")
			if code != 0 {
				t.Fatalf("cancel CANCELED variant exit %d stderr=%s stdout=%s", code, stderr, stdout)
			}
			out := decodeObject(t, stdout)
			task, _ := out["build_task"].(map[string]any)
			if task == nil || task["status"] != status {
				t.Fatalf("final readback must keep raw TaskStatus %q verbatim (case and whitespace): %#v; stdout=%s", status, task, stdout)
			}
			if task["status"] == "terminal" {
				t.Fatalf("waiter view must not leak into the final output: %#v", task)
			}
			if task["start_time"] != float64(1767177602000) || task["end_time"] != float64(1767177656000) {
				t.Fatalf("final readback must keep raw millisecond timestamps: %#v", task)
			}
			if actions, _ := out["actions"].([]any); len(actions) == 0 {
				t.Fatalf("cancel must report actions: %s", stdout)
			}
			if fake.calls[0].operation != "CancelArtifactBuildTask" {
				t.Fatalf("calls = %#v", fake.calls)
			}
		})
	}
}

func TestACRArtifactBuildTaskCancelTerminalNoOpAccepted(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-cancel", "Code": "success", "IsSuccess": true},
		fakeACRArtifactBuildTask("i2a-1yu", "SUCCESS"),
		fakeACRArtifactBuildTask("i2a-1yu", "SUCCESS"),
	}}
	runCLI := acrArtifactBuildTaskCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "artifact-build-task", "cancel", "i2a-1yu", "--instance", "cri-123", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("terminal cancel no-op exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	out := decodeObject(t, stdout)
	task, _ := out["build_task"].(map[string]any)
	if task == nil || task["status"] != "SUCCESS" {
		t.Fatalf("terminal cancel no-op must keep readback status SUCCESS: %#v; stdout=%s", task, stdout)
	}
}

func TestACRArtifactBuildTaskLogsRemainingPaginationSemantics(t *testing.T) {
	t.Parallel()
	for _, testCase := range []struct {
		name         string
		page, limit  int
		total        int
		returned     int
		startLine    int
		wantHasMore  bool
		wantNextPage float64
	}{
		{"r6_page1_returns_all_remaining", 1, 2, 39, 39, 1, false, 0},
		{"r6_page2_returns_all_remaining", 2, 2, 37, 37, 3, false, 0},
		{"truncated_page2_advertises_next", 2, 2, 3, 2, 3, true, 3},
		{"truncated_page3_last_row", 3, 2, 1, 1, 5, false, 0},
		{"empty_page", 1, 2, 0, 0, 1, false, 0},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			fake := &fakeSpecCaller{responses: []map[string]any{
				fakeACRArtifactBuildTaskLogs(testCase.total, acrArtifactBuildTaskLogItems(testCase.returned, testCase.startLine)),
			}}
			runCLI := acrArtifactBuildTaskCaller(t, fake)

			stdout, stderr, code := runCLI("acr", "artifact-build-task", "logs", "i2a-1yu", "--instance", "cri-123",
				"--page", fmt.Sprintf("%d", testCase.page), "--limit", fmt.Sprintf("%d", testCase.limit), "--region", "cn-beijing")
			if code != 0 {
				t.Fatalf("logs exit %d stderr=%s stdout=%s", code, stderr, stdout)
			}
			request := fake.calls[0].request
			if request["Page"] != testCase.page || request["PageSize"] != testCase.limit {
				t.Fatalf("logs must forward Page/PageSize verbatim: %#v", request)
			}
			out := decodeObject(t, stdout)
			if out["total"] != float64(testCase.total) {
				t.Fatalf("total must keep TotalCount raw value %d: %s", testCase.total, stdout)
			}
			logs, _ := out["logs"].([]any)
			if len(logs) != testCase.returned {
				t.Fatalf("returned %d logs, want %d: %s", len(logs), testCase.returned, stdout)
			}
			pagination, _ := out["pagination"].(map[string]any)
			if pagination["page"] != float64(testCase.page) || pagination["limit"] != float64(testCase.limit) || pagination["returned"] != float64(testCase.returned) {
				t.Fatalf("pagination must echo request and returned: %#v; stdout=%s", pagination, stdout)
			}
			if pagination["has_more"] != testCase.wantHasMore {
				t.Fatalf("has_more = %v, want %v (remaining semantics): %#v", pagination["has_more"], testCase.wantHasMore, pagination)
			}
			if testCase.wantHasMore {
				if pagination["next_page"] != testCase.wantNextPage {
					t.Fatalf("next_page = %v, want %v: %#v", pagination["next_page"], testCase.wantNextPage, pagination)
				}
			} else if _, ok := pagination["next_page"]; ok {
				t.Fatalf("last/empty page must not advertise next_page: %#v", pagination)
			}
		})
	}
}

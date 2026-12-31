package acr

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/aliyun/elastic-compute-control-cli/pkg/engine"
	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/spec"
	spechooks "github.com/aliyun/elastic-compute-control-cli/specs"
)

func TestACRArtifactBuildTaskSpecIsValid(t *testing.T) {
	if _, err := spec.LoadResource("..", "acr", "artifact-build-task"); err != nil {
		t.Fatalf("artifact-build-task spec must be valid for catalog inclusion: %v", err)
	}
}

func TestNormalizeACRArtifactBuildTaskWaitStatus(t *testing.T) {
	hook, ok := spechooks.AfterProbeHook("acr", "artifact-build-task", "normalize_artifact_build_task_wait_status")
	if !ok {
		t.Fatal("normalize_artifact_build_task_wait_status hook is missing")
	}
	items := []map[string]any{
		{"id": "i2a-1", "status": "PENDING"},
		{"id": "i2a-2", "status": "BUILDING"},
		{"id": "i2a-3", "status": "SUCCESS"},
		{"id": "i2a-4", "status": "failed"},
		{"id": "i2a-5", "status": " Success "},
		{"id": "i2a-6", "status": " FAILED "},
		{"id": "i2a-7", "status": " CANCELED "},
		{"id": "i2a-8", "status": "TERMINAL"},
		{"id": "i2a-9", "status": " terminal "},
		{"id": "i2a-10", "status": "SOMETHING_NEW"},
		{"id": "i2a-11", "status": ""},
		{"id": "i2a-12"},
	}
	result, err := hook(context.Background(), nil, map[string]any{}, items)
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if !result.Filtered || len(result.Items) != len(items) {
		t.Fatalf("result = %#v", result)
	}
	wantStatus := []string{"pending", "building", "terminal", "terminal", "terminal", "terminal", "terminal", "observed:TERMINAL", "observed:terminal", "observed:SOMETHING_NEW", "", ""}
	for index, item := range result.Items {
		if item["status"] != wantStatus[index] {
			t.Fatalf("item %d status = %v, want %q", index, item["status"], wantStatus[index])
		}
		if item["id"] != items[index]["id"] {
			t.Fatalf("item %d id = %v, want %v", index, item["id"], items[index]["id"])
		}
	}
	if items[0]["status"] != "PENDING" {
		t.Fatalf("hook must not mutate the source items: %#v", items[0])
	}
}

func TestNormalizeACRArtifactBuildTaskWaitStatusEmpty(t *testing.T) {
	hook, ok := spechooks.AfterProbeHook("acr", "artifact-build-task", "normalize_artifact_build_task_wait_status")
	if !ok {
		t.Fatal("normalize_artifact_build_task_wait_status hook is missing")
	}
	result, err := hook(context.Background(), nil, map[string]any{}, nil)
	if err != nil || !result.Filtered || len(result.Items) != 0 {
		t.Fatalf("result = %#v err = %v", result, err)
	}
}

type artifactBuildTaskCall struct {
	operation string
	request   map[string]any
}

type artifactBuildTaskCaller struct {
	calls                 []artifactBuildTaskCall
	responses             []map[string]any
	responseWhenExhausted map[string]any
}

func (c *artifactBuildTaskCaller) Call(_ context.Context, operation string, request map[string]any) (map[string]any, error) {
	c.calls = append(c.calls, artifactBuildTaskCall{operation: operation, request: request})
	if len(c.responses) == 0 {
		if c.responseWhenExhausted != nil {
			return c.responseWhenExhausted, nil
		}
		return map[string]any{}, nil
	}
	response := c.responses[0]
	c.responses = c.responses[1:]
	return response, nil
}

func artifactBuildTaskSpec(t *testing.T) spec.ResourceSpec {
	t.Helper()
	loaded, err := spec.LoadResource("..", "acr", "artifact-build-task")
	if err != nil {
		t.Fatalf("load artifact-build-task spec: %v", err)
	}
	return loaded
}

func artifactBuildTaskDetailResponse(status, requestID string) map[string]any {
	return map[string]any{
		"BuildTaskId":       "i2a-1yu",
		"TaskStatus":        status,
		"ArtifactBuildType": "IMAGE_TO_ACCELERATED_IMAGE",
		"Priority":          3,
		"StartTime":         "1685437471",
		"EndTime":           "1685415871",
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
		"Instructions": []any{""},
		"Code":         "success",
		"IsSuccess":    true,
		"RequestId":    requestID,
	}
}

func executeArtifactBuildTask(t *testing.T, caller *artifactBuildTaskCaller, action string, input map[string]any) engine.Result {
	t.Helper()
	restore := engine.SetTimeScaleForTest(0.001)
	defer restore()
	result, err := engine.NewExecutor(artifactBuildTaskSpec(t), caller).Execute(context.Background(), engine.Request{Action: action, Input: input})
	if err != nil {
		t.Fatalf("execute %s: %v", action, err)
	}
	return result
}

func artifactBuildTaskCallNames(caller *artifactBuildTaskCaller) []string {
	names := make([]string, 0, len(caller.calls))
	for _, call := range caller.calls {
		names = append(names, call.operation)
	}
	return names
}

func TestACRArtifactBuildTaskGetWorkflow(t *testing.T) {
	caller := &artifactBuildTaskCaller{responses: []map[string]any{
		artifactBuildTaskDetailResponse("SUCCESS", "req-detail"),
	}}
	result := executeArtifactBuildTask(t, caller, "get", map[string]any{"instance": "cri-1", "build_task_id": "i2a-1yu"})
	if len(caller.calls) != 1 || caller.calls[0].operation != "GetArtifactBuildTask" {
		t.Fatalf("calls = %v", artifactBuildTaskCallNames(caller))
	}
	request := caller.calls[0].request
	if request["InstanceId"] != "cri-1" || request["BuildTaskId"] != "i2a-1yu" || len(request) != 2 {
		t.Fatalf("get request = %#v", request)
	}
	item := result.Item
	if item["id"] != "i2a-1yu" || item["build_task_id"] != "i2a-1yu" || item["status"] != "SUCCESS" {
		t.Fatalf("item = %#v", item)
	}
	if item["artifact_build_type"] != "IMAGE_TO_ACCELERATED_IMAGE" || item["priority"] != 3 {
		t.Fatalf("item = %#v", item)
	}
	if item["start_time"] != 1685437471 || item["end_time"] != 1685415871 {
		t.Fatalf("item = %#v", item)
	}
	source, _ := item["source_artifact"].(map[string]any)
	if source["repo_id"] != "crr-123" || source["version"] != "v1" || source["artifact_type"] != "IMAGE" || source["size"] != 2048 || source["layer_count"] != 5 {
		t.Fatalf("source_artifact = %#v", item["source_artifact"])
	}
	target, _ := item["target_artifact"].(map[string]any)
	if target["repo_id"] != "crr-123" || target["version"] != "v1_accelerated" || target["layer_count"] != 3 {
		t.Fatalf("target_artifact = %#v", item["target_artifact"])
	}
	compression, _ := item["artifact_compression"].(map[string]any)
	if compression["start_layer_digest"] != "sha256:abc" || compression["squash_keep_layers"] != 10 || compression["platform"] != "linux/arm64" {
		t.Fatalf("artifact_compression = %#v", item["artifact_compression"])
	}
	if _, hasInstructions := item["instructions"]; hasInstructions {
		t.Fatalf("empty reserved instructions must be omitted: %#v", item)
	}
	if _, hasInstance := item["instance"]; hasInstance {
		t.Fatalf("get must not fabricate instance: %#v", item)
	}
	for key := range item {
		if key != strings.ToLower(key) {
			t.Fatalf("item leaks non snake_case key %q: %#v", key, item)
		}
	}
}

func TestACRArtifactBuildTaskLogsWorkflow(t *testing.T) {
	caller := &artifactBuildTaskCaller{responses: []map[string]any{
		{
			"BuildTaskLogs": []any{
				map[string]any{"LineNumber": 1, "Message": "Start Build"},
				map[string]any{"LineNumber": 2, "Message": "Build Success"},
			},
			"TotalCount": "5",
			"Code":       "success",
			"IsSuccess":  true,
			"RequestId":  "req-logs",
		},
	}}
	result := executeArtifactBuildTask(t, caller, "logs", map[string]any{"instance": "cri-1", "build_task_id": "i2a-1yu", "page": 1, "limit": 2})
	request := caller.calls[0].request
	if request["InstanceId"] != "cri-1" || request["BuildTaskId"] != "i2a-1yu" || request["Page"] != 1 || request["PageSize"] != 2 {
		t.Fatalf("logs request = %#v", request)
	}
	if len(result.Items) != 2 || result.Items[0]["line_number"] != 1 || result.Items[0]["message"] != "Start Build" {
		t.Fatalf("items = %#v", result.Items)
	}
	if result.Items[1]["line_number"] != 2 || result.Items[1]["message"] != "Build Success" {
		t.Fatalf("items = %#v", result.Items)
	}
	if result.Total != 5 || !result.HasTotal {
		t.Fatalf("total = %d hasTotal = %v", result.Total, result.HasTotal)
	}
}

func TestACRArtifactBuildTaskLogsEmptyPageKeepsShape(t *testing.T) {
	caller := &artifactBuildTaskCaller{responses: []map[string]any{
		{"Code": "success", "IsSuccess": true, "RequestId": "req-logs", "TotalCount": 0},
	}}
	result := executeArtifactBuildTask(t, caller, "logs", map[string]any{"instance": "cri-1", "build_task_id": "i2a-1yu", "page": 1, "limit": 100})
	request := caller.calls[0].request
	if request["Page"] != 1 || request["PageSize"] != 100 {
		t.Fatalf("logs must always send Page/PageSize: %#v", request)
	}
	if len(result.Items) != 0 {
		t.Fatalf("empty logs must stay empty: %#v", result.Items)
	}
}

func TestACRArtifactBuildTaskCancelWorkflow(t *testing.T) {
	caller := &artifactBuildTaskCaller{responses: []map[string]any{
		{"Code": "success", "IsSuccess": true, "RequestId": "req-cancel"},
		artifactBuildTaskDetailResponse("BUILDING", "req-wait-1"),
		artifactBuildTaskDetailResponse("FAILED", "req-wait-2"),
		artifactBuildTaskDetailResponse("FAILED", "req-detail"),
	}}
	result := executeArtifactBuildTask(t, caller, "cancel", map[string]any{"instance": "cri-1", "build_task_id": "i2a-1yu"})
	wantCalls := []string{"CancelArtifactBuildTask", "GetArtifactBuildTask", "GetArtifactBuildTask", "GetArtifactBuildTask"}
	gotCalls := artifactBuildTaskCallNames(caller)
	if len(gotCalls) != len(wantCalls) {
		t.Fatalf("calls = %v, want %v", gotCalls, wantCalls)
	}
	for index, want := range wantCalls {
		if gotCalls[index] != want {
			t.Fatalf("calls = %v, want %v", gotCalls, wantCalls)
		}
	}
	cancelRequest := caller.calls[0].request
	if cancelRequest["InstanceId"] != "cri-1" || cancelRequest["BuildTaskId"] != "i2a-1yu" || len(cancelRequest) != 2 {
		t.Fatalf("cancel request = %#v", cancelRequest)
	}
	if result.Item["id"] != "i2a-1yu" || result.Item["status"] != "FAILED" {
		t.Fatalf("item = %#v", result.Item)
	}
	if result.Item["status"] == "terminal" {
		t.Fatalf("waiter view must not leak into the readback: %#v", result.Item)
	}
	if _, hasSource := result.Item["source_artifact"]; !hasSource {
		t.Fatalf("readback must report the full task view: %#v", result.Item)
	}
	if len(result.Actions) != 4 {
		t.Fatalf("actions = %#v", result.Actions)
	}
}

func TestACRArtifactBuildTaskCancelNoWaitReadsBackOnce(t *testing.T) {
	caller := &artifactBuildTaskCaller{responses: []map[string]any{
		{"Code": "success", "IsSuccess": true, "RequestId": "req-cancel"},
		artifactBuildTaskDetailResponse("BUILDING", "req-detail"),
	}}
	result := executeArtifactBuildTask(t, caller, "cancel", map[string]any{"instance": "cri-1", "build_task_id": "i2a-1yu", "no_wait": true})
	wantCalls := []string{"CancelArtifactBuildTask", "GetArtifactBuildTask"}
	gotCalls := artifactBuildTaskCallNames(caller)
	if len(gotCalls) != 2 || gotCalls[0] != wantCalls[0] || gotCalls[1] != wantCalls[1] {
		t.Fatalf("calls = %v, want %v", gotCalls, wantCalls)
	}
	if result.Item["status"] != "BUILDING" || result.Item["build_task_id"] != "i2a-1yu" {
		t.Fatalf("item = %#v", result.Item)
	}
	if len(result.Actions) != 2 {
		t.Fatalf("actions = %#v", result.Actions)
	}
}

func executeArtifactBuildTaskCancelWait(t *testing.T, caller *artifactBuildTaskCaller, timeout time.Duration) (engine.Result, error) {
	t.Helper()
	restore := engine.SetTimeScaleForTest(0.001)
	defer restore()
	return engine.NewExecutor(artifactBuildTaskSpec(t), caller).Execute(context.Background(), engine.Request{
		Action:  "cancel",
		Input:   map[string]any{"instance": "cri-1", "build_task_id": "i2a-1yu"},
		Timeout: timeout,
	})
}

func assertArtifactBuildTaskWaitTimeout(t *testing.T, caller *artifactBuildTaskCaller, result engine.Result, err error, wantState string) {
	t.Helper()
	var appErr *ecerrors.AppError
	if !errors.As(err, &appErr) || appErr.Payload().Code != "WaitTimeout" || appErr.ExitCode() != 3 {
		t.Fatalf("err = %v, want WaitTimeout exit 3", err)
	}
	if appErr.Payload().CurrentState != wantState {
		t.Fatalf("current_state = %q, want %q", appErr.Payload().CurrentState, wantState)
	}
	if result.Item != nil || len(result.Items) != 0 {
		t.Fatalf("timeout must not fabricate a terminal view: %#v", result)
	}
	actions := appErr.Actions()
	if len(actions) < 2 || actions[0].ActionName != "CancelArtifactBuildTask" || actions[0].RequestID != "req-cancel" {
		t.Fatalf("actions = %#v, want cancel followed by readbacks", actions)
	}
	for _, action := range actions[1:] {
		if action.ActionName != "GetArtifactBuildTask" || action.RequestID != "req-wait" {
			t.Fatalf("readback actions must keep raw request ids: %#v", actions)
		}
	}
	for _, call := range caller.calls[1:] {
		if call.operation != "GetArtifactBuildTask" {
			t.Fatalf("calls = %v, want only readbacks after cancel", artifactBuildTaskCallNames(caller))
		}
	}
}

func TestACRArtifactBuildTaskCancelWaitRejectsTargetConflictVariants(t *testing.T) {
	for _, testCase := range []struct{ status, wantState string }{
		{"TERMINAL", "observed:TERMINAL"},
		{"terminal", "observed:terminal"},
		{" terminal ", "observed:terminal"},
	} {
		t.Run(testCase.status, func(t *testing.T) {
			caller := &artifactBuildTaskCaller{
				responses:             []map[string]any{{"Code": "success", "IsSuccess": true, "RequestId": "req-cancel"}},
				responseWhenExhausted: artifactBuildTaskDetailResponse(testCase.status, "req-wait"),
			}
			result, err := executeArtifactBuildTaskCancelWait(t, caller, 50*time.Millisecond)
			assertArtifactBuildTaskWaitTimeout(t, caller, result, err, testCase.wantState)
		})
	}
}

func TestACRArtifactBuildTaskCancelWaitRejectsUnknownAndEmptyStates(t *testing.T) {
	for _, testCase := range []struct {
		name      string
		response  map[string]any
		wantState string
	}{
		{"canceled_misspelled", artifactBuildTaskDetailResponse("CANCELLED", "req-wait"), "observed:CANCELLED"},
		{"unknown", artifactBuildTaskDetailResponse("SOMETHING_NEW", "req-wait"), "observed:SOMETHING_NEW"},
		{"empty", artifactBuildTaskDetailResponse("", "req-wait"), ""},
		{"missing", map[string]any{"BuildTaskId": "i2a-1yu", "Code": "success", "IsSuccess": true, "RequestId": "req-wait"}, ""},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			caller := &artifactBuildTaskCaller{
				responses:             []map[string]any{{"Code": "success", "IsSuccess": true, "RequestId": "req-cancel"}},
				responseWhenExhausted: testCase.response,
			}
			result, err := executeArtifactBuildTaskCancelWait(t, caller, 50*time.Millisecond)
			assertArtifactBuildTaskWaitTimeout(t, caller, result, err, testCase.wantState)
		})
	}
}

func TestACRArtifactBuildTaskCancelWaitAcceptsContractTerminalVariants(t *testing.T) {
	for _, status := range []string{"SUCCESS", " success ", "Failed", " FAILED "} {
		t.Run(status, func(t *testing.T) {
			caller := &artifactBuildTaskCaller{responses: []map[string]any{
				{"Code": "success", "IsSuccess": true, "RequestId": "req-cancel"},
				artifactBuildTaskDetailResponse(status, "req-wait"),
				artifactBuildTaskDetailResponse(status, "req-detail"),
			}}
			result := executeArtifactBuildTask(t, caller, "cancel", map[string]any{"instance": "cri-1", "build_task_id": "i2a-1yu"})
			wantCalls := []string{"CancelArtifactBuildTask", "GetArtifactBuildTask", "GetArtifactBuildTask"}
			gotCalls := artifactBuildTaskCallNames(caller)
			if len(gotCalls) != len(wantCalls) {
				t.Fatalf("calls = %v, want %v", gotCalls, wantCalls)
			}
			if result.Item["status"] != status {
				t.Fatalf("readback must keep the raw TaskStatus %q: %#v", status, result.Item)
			}
		})
	}
}

func TestACRArtifactBuildTaskCancelWaitAcceptsCanceledVariants(t *testing.T) {
	for _, status := range []string{"CANCELED", "canceled", " CANCELED ", " Canceled "} {
		t.Run(status, func(t *testing.T) {
			waitResponse := artifactBuildTaskDetailResponse(status, "req-wait")
			waitResponse["StartTime"] = 1767177602000
			waitResponse["EndTime"] = 1767177656000
			detailResponse := artifactBuildTaskDetailResponse(status, "req-detail")
			detailResponse["StartTime"] = 1767177602000
			detailResponse["EndTime"] = 1767177656000
			caller := &artifactBuildTaskCaller{responses: []map[string]any{
				{"Code": "success", "IsSuccess": true, "RequestId": "req-cancel"},
				waitResponse,
				detailResponse,
			}}
			result := executeArtifactBuildTask(t, caller, "cancel", map[string]any{"instance": "cri-1", "build_task_id": "i2a-1yu"})
			wantCalls := []string{"CancelArtifactBuildTask", "GetArtifactBuildTask", "GetArtifactBuildTask"}
			gotCalls := artifactBuildTaskCallNames(caller)
			if len(gotCalls) != len(wantCalls) {
				t.Fatalf("calls = %v, want %v", gotCalls, wantCalls)
			}
			for index, want := range wantCalls {
				if gotCalls[index] != want {
					t.Fatalf("calls = %v, want %v", gotCalls, wantCalls)
				}
			}
			if result.Item["status"] != status {
				t.Fatalf("readback must keep the raw TaskStatus %q verbatim (case and whitespace): %#v", status, result.Item)
			}
			if result.Item["status"] == "terminal" {
				t.Fatalf("waiter view must not leak into the readback: %#v", result.Item)
			}
			if result.Item["start_time"] != 1767177602000 || result.Item["end_time"] != 1767177656000 {
				t.Fatalf("readback must keep raw millisecond timestamps: %#v", result.Item)
			}
		})
	}
}

func TestACRArtifactBuildTaskCancelTerminalNoOpAccepted(t *testing.T) {
	caller := &artifactBuildTaskCaller{responses: []map[string]any{
		{"Code": "success", "IsSuccess": true, "RequestId": "req-cancel"},
		artifactBuildTaskDetailResponse("SUCCESS", "req-wait"),
		artifactBuildTaskDetailResponse("SUCCESS", "req-detail"),
	}}
	result := executeArtifactBuildTask(t, caller, "cancel", map[string]any{"instance": "cri-1", "build_task_id": "i2a-1yu"})
	wantCalls := []string{"CancelArtifactBuildTask", "GetArtifactBuildTask", "GetArtifactBuildTask"}
	gotCalls := artifactBuildTaskCallNames(caller)
	if len(gotCalls) != len(wantCalls) {
		t.Fatalf("calls = %v, want %v", gotCalls, wantCalls)
	}
	if result.Item["status"] != "SUCCESS" {
		t.Fatalf("terminal cancel no-op must keep the readback status SUCCESS: %#v", result.Item)
	}
}

func TestACRArtifactBuildTaskGetPassesThroughMillisecondTimestamps(t *testing.T) {
	response := artifactBuildTaskDetailResponse("SUCCESS", "req-detail")
	response["StartTime"] = 1767177602000
	response["EndTime"] = 1767177656000
	caller := &artifactBuildTaskCaller{responses: []map[string]any{response}}
	result := executeArtifactBuildTask(t, caller, "get", map[string]any{"instance": "cri-1", "build_task_id": "i2a-1yu"})
	if result.Item["start_time"] != 1767177602000 || result.Item["end_time"] != 1767177656000 {
		t.Fatalf("get must pass through 13-digit millisecond timestamps unchanged: %#v", result.Item)
	}
}

func TestACRArtifactBuildTaskCancelWaitKeepsPollingActiveStates(t *testing.T) {
	caller := &artifactBuildTaskCaller{responses: []map[string]any{
		{"Code": "success", "IsSuccess": true, "RequestId": "req-cancel"},
		artifactBuildTaskDetailResponse("BUILDING", "req-wait-1"),
		artifactBuildTaskDetailResponse(" pending ", "req-wait-2"),
		artifactBuildTaskDetailResponse(" Success ", "req-wait-3"),
		artifactBuildTaskDetailResponse("SUCCESS", "req-detail"),
	}}
	result := executeArtifactBuildTask(t, caller, "cancel", map[string]any{"instance": "cri-1", "build_task_id": "i2a-1yu"})
	wantCalls := []string{"CancelArtifactBuildTask", "GetArtifactBuildTask", "GetArtifactBuildTask", "GetArtifactBuildTask", "GetArtifactBuildTask"}
	gotCalls := artifactBuildTaskCallNames(caller)
	if len(gotCalls) != len(wantCalls) {
		t.Fatalf("calls = %v, want %v", gotCalls, wantCalls)
	}
	for index, want := range wantCalls {
		if gotCalls[index] != want {
			t.Fatalf("calls = %v, want %v", gotCalls, wantCalls)
		}
	}
	if result.Item["status"] != "SUCCESS" {
		t.Fatalf("readback = %#v", result.Item)
	}
}

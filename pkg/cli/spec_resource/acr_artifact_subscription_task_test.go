package spec_resource

import (
	"testing"

	"github.com/aliyun/elastic-compute-control-cli/pkg/engine"
	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/spec"
)

func acrArtifactSubscriptionTaskCaller(t *testing.T, fake *fakeSpecCaller) func(args ...string) (string, string, int) {
	t.Helper()
	return withCaller(func(_ string, _ string, resource spec.ResourceSpec, _ string, _ func(string) string) (engine.Caller, error) {
		if resource.Product != "acr" || resource.Resource != "artifact-subscription-task" || resource.Parent != "" || resource.APIProduct != "cr" {
			t.Fatalf("resource = %#v, want product-level acr/artifact-subscription-task with cr API product", resource)
		}
		return fake, nil
	})
}

func fakeACRArtifactSubscriptionTask(id, status, result string) map[string]any {
	return map[string]any{
		"RequestId":            "req-get",
		"Code":                 "success",
		"IsSuccess":            true,
		"TaskId":               id,
		"InstanceId":           "cri-123",
		"TaskStatus":           status,
		"TaskResult":           result,
		"TaskType":             "MANUAL",
		"ArtifactType":         "IMAGE",
		"SourceProvider":       "DOCKER_HUB",
		"SourceRepoType":       "PUBLIC",
		"SourceNamespaceName":  "library",
		"SourceRepoName":       "nginx",
		"NamespaceName":        "ns",
		"RepoName":             "repo",
		"TagSubscriptionCount": float64(1),
		"TagTotalCount":        float64(0),
		"StartTime":            float64(1691979202000),
		"EndTime":              float64(1691979209000),
		"Message":              "success",
	}
}

func TestACRArtifactSubscriptionTaskCreateWaitsCompleted(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-create", "Code": "success", "IsSuccess": true, "TaskId": "crast-123"},
		fakeACRArtifactSubscriptionTask("crast-123", "COMPLETED", "SUCCESS"),
	}}
	runCLI := acrArtifactSubscriptionTaskCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "artifact-subscription-task", "create", "--instance", "cri-123", "--rule", "crasr-123", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("create exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 2 || fake.calls[0].operation != "CreateArtifactSubscriptionTask" || fake.calls[1].operation != "GetArtifactSubscriptionTask" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	if request := fake.calls[0].request; request["InstanceId"] != "cri-123" || request["RuleId"] != "crasr-123" {
		t.Fatalf("create request = %#v", request)
	}
	if request := fake.calls[1].request; request["InstanceId"] != "cri-123" || request["TaskId"] != "crast-123" {
		t.Fatalf("wait request = %#v", request)
	}
	if !hasAction(stdout, "CreateArtifactSubscriptionTask") || !hasAction(stdout, "GetArtifactSubscriptionTask") {
		t.Fatalf("actions missing submission or readback evidence: %s", stdout)
	}
	task, _ := decodeObject(t, stdout)["task"].(map[string]any)
	if task == nil || task["id"] != "crast-123" || task["task_status"] != "COMPLETED" || task["task_result"] != "SUCCESS" ||
		task["source_provider"] != "DOCKER_HUB" || task["source_repo"] != "nginx" || task["namespace"] != "ns" || task["repo"] != "repo" {
		t.Fatalf("task = %#v; stdout=%s", task, stdout)
	}
	if task["tag_total_count"] != float64(0) {
		t.Fatalf("zero tag_total_count must be preserved: %#v", task)
	}
	if _, exists := task["rule"]; exists {
		t.Fatalf("waited readback must not invent a rule field: %#v", task)
	}
}

func TestACRArtifactSubscriptionTaskCreateAliasNoWaitReturnsSubmission(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-create", "Code": "success", "IsSuccess": true, "TaskId": "crast-123"},
	}}
	runCLI := acrArtifactSubscriptionTaskCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "ast", "create", "--instance", "cri-123", "--rule", "crasr-123", "--no-wait", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("create alias exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 1 || fake.calls[0].operation != "CreateArtifactSubscriptionTask" {
		t.Fatalf("--no-wait must not read back: %#v", fake.calls)
	}
	task, _ := decodeObject(t, stdout)["task"].(map[string]any)
	if task == nil || task["id"] != "crast-123" || task["instance"] != "cri-123" || task["rule"] != "crasr-123" || len(task) != 3 {
		t.Fatalf("--no-wait task = %#v; stdout=%s", task, stdout)
	}
}

func TestACRArtifactSubscriptionTaskCreateFailedTerminalKeepsTaskID(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-create", "Code": "success", "IsSuccess": true, "TaskId": "crast-123"},
		fakeACRArtifactSubscriptionTask("crast-123", "FAILED", "FAILED"),
	}}
	runCLI := acrArtifactSubscriptionTaskCaller(t, fake)

	stdout, _, code := runCLI("acr", "artifact-subscription-task", "create", "--instance", "cri-123", "--rule", "crasr-123", "--region", "cn-beijing")
	if code != 2 {
		t.Fatalf("failed terminal exit %d, want 2; stdout=%s", code, stdout)
	}
	if got := errorCode(t, stdout); got != "WaitFailed" {
		t.Fatalf("error.code = %q, want WaitFailed; stdout=%s", got, stdout)
	}
	errObj, _ := decodeObject(t, stdout)["error"].(map[string]any)
	if errObj["detail"] != "crast-123" {
		t.Fatalf("failed task ID must stay orchestratable: %s", stdout)
	}
	if !hasAction(stdout, "CreateArtifactSubscriptionTask") {
		t.Fatalf("submission evidence lost: %s", stdout)
	}
}

func TestACRArtifactSubscriptionTaskGetMapsFieldsWithoutActions(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{fakeACRArtifactSubscriptionTask("crast-123", "COMPLETED", "SUCCESS")}}
	runCLI := acrArtifactSubscriptionTaskCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "artifact-subscription-task", "get", "crast-123", "--instance", "cri-123", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("get exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 1 || fake.calls[0].operation != "GetArtifactSubscriptionTask" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	decoded := decodeObject(t, stdout)
	if _, exists := decoded["actions"]; exists {
		t.Fatalf("read path must not report actions: %s", stdout)
	}
	task, _ := decoded["task"].(map[string]any)
	if task == nil || task["id"] != "crast-123" || task["task_type"] != "MANUAL" || task["artifact_type"] != "IMAGE" ||
		task["source_namespace"] != "library" || task["source_repo_type"] != "PUBLIC" || task["message"] != "success" {
		t.Fatalf("task = %#v; stdout=%s", task, stdout)
	}
	if task["start_time"] != float64(1691979202000) || task["end_time"] != float64(1691979209000) {
		t.Fatalf("timestamps = %#v", task)
	}
	if _, exists := task["results"]; exists {
		t.Fatalf("results require --with-results: %s", stdout)
	}
}

func TestACRArtifactSubscriptionTaskGetWithResultsAggregatesPages(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		fakeACRArtifactSubscriptionTask("crast-123", "COMPLETED", "SUCCESS"),
		{"RequestId": "req-results-1", "Code": "success", "IsSuccess": true, "TotalCount": 2, "TaskResults": []any{
			map[string]any{"Tag": "latest", "Status": "COMPLETED", "Result": "SUCCESS", "NamespaceName": "ns", "RepoName": "repo",
				"InstanceId": "cri-123", "TaskId": "crast-123", "StartTime": float64(1691979202000), "EndTime": float64(1691979209000)},
		}},
		{"RequestId": "req-results-2", "Code": "success", "IsSuccess": true, "TotalCount": 2, "TaskResults": []any{
			map[string]any{"Tag": "stable", "Status": "COMPLETED", "Result": "FAILED", "Message": "Tag not found."},
		}},
	}}
	runCLI := acrArtifactSubscriptionTaskCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "artifact-subscription-task", "get", "crast-123", "--instance", "cri-123", "--with-results", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("get --with-results exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 3 {
		t.Fatalf("calls = %#v, want detail plus two result pages", fake.calls)
	}
	for index, call := range fake.calls[1:] {
		if call.operation != "GetArtifactSubscriptionTaskResult" || call.request["PageNo"] != index+1 || call.request["PageSize"] != 100 ||
			call.request["InstanceId"] != "cri-123" || call.request["TaskId"] != "crast-123" {
			t.Fatalf("result page request = %#v", call)
		}
	}
	decoded := decodeObject(t, stdout)
	if _, exists := decoded["actions"]; exists {
		t.Fatalf("read path must not report actions: %s", stdout)
	}
	task, _ := decoded["task"].(map[string]any)
	results, _ := task["results"].([]any)
	if len(results) != 2 {
		t.Fatalf("results = %#v; stdout=%s", task["results"], stdout)
	}
	first, _ := results[0].(map[string]any)
	if first["tag"] != "latest" || first["status"] != "COMPLETED" || first["result"] != "SUCCESS" || first["task_id"] != "crast-123" ||
		first["start_time"] != float64(1691979202000) {
		t.Fatalf("first result = %#v", first)
	}
	second, _ := results[1].(map[string]any)
	if second["tag"] != "stable" || second["result"] != "FAILED" || second["message"] != "Tag not found." {
		t.Fatalf("second result = %#v", second)
	}
}

func TestACRArtifactSubscriptionTaskGetWithResultsFailsClosed(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		fakeACRArtifactSubscriptionTask("crast-123", "COMPLETED", "SUCCESS"),
		{"RequestId": "req-results", "Code": "success", "IsSuccess": true, "TotalCount": 1},
	}}
	runCLI := acrArtifactSubscriptionTaskCaller(t, fake)

	stdout, _, code := runCLI("acr", "artifact-subscription-task", "get", "crast-123", "--instance", "cri-123", "--with-results", "--region", "cn-beijing")
	if code != 2 {
		t.Fatalf("missing result items exit %d, want 2; stdout=%s", code, stdout)
	}
	if got := errorCode(t, stdout); got != "InvalidArtifactSubscriptionTaskResponse" {
		t.Fatalf("error.code = %q; stdout=%s", got, stdout)
	}
}

func TestACRArtifactSubscriptionTaskListNormalizesPageTimestamps(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{
			"RequestId": "req-list", "Code": "success", "IsSuccess": true, "TotalCount": 1, "PageNo": 1, "PageSize": 100,
			"Tasks": []any{map[string]any{
				"TaskId": "crast-123", "InstanceId": "cri-123", "TaskStatus": "COMPLETED", "TaskResult": "SUCCESS",
				"TaskType": "MANUAL", "SourceProvider": "DOCKER_HUB", "SourceRepoName": "nginx",
				"NamespaceName": "ns", "RepoName": "repo", "TagSubscriptionCount": float64(1), "TagTotalCount": float64(0),
				"StartTime": "1691979202000", "EndTime": "1691979209000",
			}},
		},
	}}
	runCLI := acrArtifactSubscriptionTaskCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "artifact-subscription-task", "list", "--instance", "cri-123", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("list exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 1 || fake.calls[0].operation != "ListArtifactSubscriptionTask" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	if request := fake.calls[0].request; request["InstanceId"] != "cri-123" || request["PageNo"] != 1 || request["PageSize"] != 100 {
		t.Fatalf("list request = %#v", request)
	}
	decoded := decodeObject(t, stdout)
	pagination, _ := decoded["pagination"].(map[string]any)
	if pagination == nil || pagination["page"] != float64(1) || pagination["limit"] != float64(100) {
		t.Fatalf("pagination = %#v; stdout=%s", pagination, stdout)
	}
	if decoded["total"] != float64(1) {
		t.Fatalf("total = %#v; stdout=%s", decoded["total"], stdout)
	}
	tasks, _ := decoded["tasks"].([]any)
	if len(tasks) != 1 {
		t.Fatalf("tasks = %#v; stdout=%s", tasks, stdout)
	}
	task, _ := tasks[0].(map[string]any)
	if task["start_time"] != float64(1691979202000) || task["end_time"] != float64(1691979209000) {
		t.Fatalf("list string timestamps must normalize to integers: %#v", task)
	}
	if task["tag_total_count"] != float64(0) {
		t.Fatalf("zero tag_total_count must be preserved: %#v", task)
	}
}

func TestACRArtifactSubscriptionTaskGetNotFound(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{errors: []error{ecerrors.NotFound("NotFound", "task not found", ecerrors.WithRequestID("req-get"))}}
	runCLI := acrArtifactSubscriptionTaskCaller(t, fake)

	stdout, _, code := runCLI("acr", "artifact-subscription-task", "get", "crast-missing", "--instance", "cri-123", "--region", "cn-beijing")
	if code != 4 {
		t.Fatalf("get missing exit %d, want 4; stdout=%s", code, stdout)
	}
	if got := errorCode(t, stdout); got != "NotFound" {
		t.Fatalf("error.code = %q, want NotFound; stdout=%s", got, stdout)
	}
}

func TestACRArtifactSubscriptionTaskCreateWaitsUntilResultSettled(t *testing.T) {
	t.Parallel()
	unsettled := fakeACRArtifactSubscriptionTask("crast-123", "COMPLETED", "")
	delete(unsettled, "TaskResult")
	delete(unsettled, "EndTime")
	unsettled["TagSubscriptionCount"] = float64(0)
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-create", "Code": "success", "IsSuccess": true, "TaskId": "crast-123"},
		unsettled,
		fakeACRArtifactSubscriptionTask("crast-123", "COMPLETED", "SUCCESS"),
	}}
	runCLI := acrArtifactSubscriptionTaskCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "artifact-subscription-task", "create", "--instance", "cri-123", "--rule", "crasr-123", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("create exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 3 || fake.calls[0].operation != "CreateArtifactSubscriptionTask" ||
		fake.calls[1].operation != "GetArtifactSubscriptionTask" || fake.calls[2].operation != "GetArtifactSubscriptionTask" {
		t.Fatalf("create must poll past the unsettled terminal record: %#v", fake.calls)
	}
	task, _ := decodeObject(t, stdout)["task"].(map[string]any)
	if task == nil || task["task_status"] != "COMPLETED" || task["task_result"] != "SUCCESS" {
		t.Fatalf("create must return the settled view: %#v; stdout=%s", task, stdout)
	}
}

func TestACRArtifactSubscriptionTaskCreateUnsettledTimeoutKeepsTaskID(t *testing.T) {
	t.Parallel()
	unsettled := fakeACRArtifactSubscriptionTask("crast-123", "COMPLETED", "")
	delete(unsettled, "TaskResult")
	delete(unsettled, "EndTime")
	fake := &fakeSpecCaller{
		responses:             []map[string]any{{"RequestId": "req-create", "Code": "success", "IsSuccess": true, "TaskId": "crast-123"}},
		responseWhenExhausted: unsettled,
	}
	runCLI := acrArtifactSubscriptionTaskCaller(t, fake)

	stdout, _, code := runCLI("acr", "artifact-subscription-task", "create", "--instance", "cri-123", "--rule", "crasr-123", "--region", "cn-beijing")
	if code != 3 {
		t.Fatalf("unsettled timeout exit %d, want 3; stdout=%s", code, stdout)
	}
	if got := errorCode(t, stdout); got != "WaitTimeout" {
		t.Fatalf("error.code = %q, want WaitTimeout; stdout=%s", got, stdout)
	}
	errObj, _ := decodeObject(t, stdout)["error"].(map[string]any)
	if errObj["detail"] != "crast-123" {
		t.Fatalf("timed-out task ID must stay orchestratable: %s", stdout)
	}
	if !hasAction(stdout, "CreateArtifactSubscriptionTask") {
		t.Fatalf("submission evidence lost: %s", stdout)
	}
}

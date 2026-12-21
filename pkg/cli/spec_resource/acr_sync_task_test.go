package spec_resource

import (
	"strings"
	"testing"

	"github.com/aliyun/elastic-compute-control-cli/pkg/engine"
	"github.com/aliyun/elastic-compute-control-cli/pkg/spec"
)

func acrSyncTaskCaller(t *testing.T, fake *fakeSpecCaller) func(args ...string) (string, string, int) {
	t.Helper()
	return withCaller(func(_ string, _ string, resource spec.ResourceSpec, _ string, _ func(string) string) (engine.Caller, error) {
		if resource.Product != "acr" || resource.Resource != "sync-task" || resource.APIProduct != "cr" || resource.Identity.Field != "id" {
			t.Fatalf("resource = %#v, want acr/sync-task with cr API product and id identity", resource)
		}
		return fake, nil
	})
}

func fakeACRSyncTaskDetail(id, status string) map[string]any {
	response := map[string]any{
		"RequestId":           "req-get",
		"Code":                "success",
		"IsSuccess":           true,
		"SyncTaskId":          id,
		"SyncBatchTaskId":     "batch-1",
		"TaskStatus":          status,
		"TaskTrigger":         "INITIATIVE",
		"Progress":            0,
		"Priority":            3,
		"SyncedSize":          1024,
		"CrossUser":           false,
		"SyncTransAccelerate": false,
		"SyncRuleId":          "",
		"TaskIssue":           "",
		"ImageFrom": map[string]any{
			"InstanceId":        "cri-src",
			"RegionId":          "cn-beijing",
			"RepoNamespaceName": "ns-a",
			"RepoName":          "repo-src",
			"ImageTag":          "tag-a",
		},
		"ImageTo": map[string]any{
			"InstanceId":        "cri-tgt",
			"RegionId":          "cn-hangzhou",
			"RepoNamespaceName": "ns-a",
			"RepoName":          "repo-tgt",
			"ImageTag":          "tag-tgt",
		},
		"LayerTasks": []any{
			map[string]any{
				"SyncLayerTaskId": "layer-1",
				"Digest":          "sha256:aaa",
				"ArtifactDigest":  "sha256:bbb",
				"TaskStatus":      status,
				"Size":            float64(2048),
				"SyncedSize":      float64(1024),
			},
		},
	}
	if status == "SUCCESS" {
		response["Progress"] = 1
		response["SyncedSize"] = float64(2048)
	}
	if status == "ERROR" {
		response["TaskIssue"] = "TAG_CONFLICT"
	}
	return response
}

func TestACRSyncTaskCreateManualWaitsAndReadsBack(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-create", "Code": "success", "IsSuccess": true, "SyncTaskId": "rst-manual-1"},
		fakeACRSyncTaskDetail("rst-manual-1", "RECORDED"),
		fakeACRSyncTaskDetail("rst-manual-1", "SYNCHRONIZING"),
		fakeACRSyncTaskDetail("rst-manual-1", "SECOND_PHASE"),
		fakeACRSyncTaskDetail("rst-manual-1", "SUCCESS"),
		fakeACRSyncTaskDetail("rst-manual-1", "SUCCESS"),
	}}
	runCLI := acrSyncTaskCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "sync-task", "create",
		"--instance", "cri-src", "--repository", "crr-src", "--tag", "tag-a",
		"--target-region", "cn-hangzhou", "--target-instance", "cri-tgt",
		"--target-namespace", "ns-a", "--target-repo", "repo-tgt", "--target-tag", "tag-tgt",
		"--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("create exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 6 || fake.calls[0].operation != "CreateRepoSyncTask" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	for _, call := range fake.calls[1:] {
		if call.operation != "GetRepoSyncTask" || call.request["InstanceId"] != "cri-src" || call.request["SyncTaskId"] != "rst-manual-1" {
			t.Fatalf("wait/readback call = %#v", call)
		}
	}
	request := fake.calls[0].request
	for key, want := range map[string]any{
		"InstanceId":       "cri-src",
		"RepoId":           "crr-src",
		"Tag":              "tag-a",
		"TargetRegionId":   "cn-hangzhou",
		"TargetInstanceId": "cri-tgt",
		"TargetNamespace":  "ns-a",
		"TargetRepoName":   "repo-tgt",
		"TargetTag":        "tag-tgt",
	} {
		if request[key] != want {
			t.Fatalf("create request %s = %#v, want %#v; request=%#v", key, request[key], want, request)
		}
	}
	for _, key := range []string{"Override", "Priority", "SyncRuleId", "TargetUserId"} {
		if _, ok := request[key]; ok {
			t.Fatalf("omitted %s must not be sent: %#v", key, request)
		}
	}
	out := decodeObject(t, stdout)
	actions, _ := out["actions"].([]any)
	if len(actions) != 6 {
		t.Fatalf("actions = %#v; stdout=%s", actions, stdout)
	}
	task, _ := out["sync_task"].(map[string]any)
	if task == nil || task["id"] != "rst-manual-1" || task["status"] != "SUCCESS" || task["progress"] != float64(1) {
		t.Fatalf("sync_task = %#v; stdout=%s", task, stdout)
	}
	assertACRSyncTaskReadbackKeys(t, task)
	if task["sync_batch_task_id"] != "batch-1" || task["trigger"] != "INITIATIVE" || task["priority"] != float64(3) || task["synced_size"] != float64(2048) {
		t.Fatalf("readback fields = %#v; stdout=%s", task, stdout)
	}
	if _, ok := task["sync_rule_id"]; ok {
		t.Fatalf("manual task must not report sync_rule_id: %#v", task)
	}
	from, _ := task["image_from"].(map[string]any)
	if from == nil || from["instance_id"] != "cri-src" || from["region_id"] != "cn-beijing" || from["repo_namespace_name"] != "ns-a" || from["repo_name"] != "repo-src" || from["image_tag"] != "tag-a" {
		t.Fatalf("image_from = %#v; stdout=%s", from, stdout)
	}
	to, _ := task["image_to"].(map[string]any)
	if to == nil || to["instance_id"] != "cri-tgt" || to["region_id"] != "cn-hangzhou" || to["repo_name"] != "repo-tgt" || to["image_tag"] != "tag-tgt" {
		t.Fatalf("image_to = %#v; stdout=%s", to, stdout)
	}
	layers, _ := task["layer_tasks"].([]any)
	layer, _ := layers[0].(map[string]any)
	if len(layers) != 1 || layer["id"] != "layer-1" || layer["digest"] != "sha256:aaa" || layer["artifact_digest"] != "sha256:bbb" || layer["status"] != "SUCCESS" || layer["size"] != float64(2048) || layer["synced_size"] != float64(1024) {
		t.Fatalf("layer_tasks = %#v; stdout=%s", task["layer_tasks"], stdout)
	}
}

func assertACRSyncTaskReadbackKeys(t *testing.T, task map[string]any) {
	t.Helper()
	declared := map[string]bool{
		"id": true, "sync_rule_id": true, "sync_batch_task_id": true,
		"status": true, "trigger": true, "issue": true, "progress": true,
		"priority": true, "synced_size": true, "cross_user": true,
		"sync_trans_accelerate": true, "image_from": true, "image_to": true,
		"layer_tasks": true,
	}
	for key := range task {
		if !declared[key] {
			t.Fatalf("readback leaks undeclared field %q: %#v", key, task)
		}
	}
	if _, ok := task["settled"]; ok {
		t.Fatalf("readback must not expose the waiter indicator: %#v", task)
	}
}

func TestACRSyncTaskCreateUnknownStateFailsClosed(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{
		responses: []map[string]any{
			{"RequestId": "req-create", "Code": "success", "IsSuccess": true, "SyncTaskId": "rst-unknown-1"},
		},
		responseWhenExhausted: fakeACRSyncTaskDetail("rst-unknown-1", "FUTURE_UNKNOWN_STATE"),
	}
	runCLI := acrSyncTaskCaller(t, fake)

	stdout, _, code := runCLI("acr", "sync-task", "create",
		"--instance", "cri-src", "--repository", "crr-src", "--tag", "tag-a",
		"--rule", "crsr-rule-1", "--timeout", "10ms", "--region", "cn-beijing")
	if code == 0 {
		t.Fatalf("unknown state must not settle the wait: %s", stdout)
	}
	if got := errorCode(t, stdout); got != "WaitTimeout" {
		t.Fatalf("error.code = %q, want WaitTimeout; stdout=%s", got, stdout)
	}
	if strings.Contains(stdout, `"sync_task"`) {
		t.Fatalf("unknown state must not return a settled task view: %s", stdout)
	}
	if len(fake.calls) < 2 || len(fake.calls) > 8 {
		t.Fatalf("waiter must keep polling on unknown states: %#v", fake.calls)
	}
	for _, call := range fake.calls[1:] {
		if call.operation != "GetRepoSyncTask" {
			t.Fatalf("wait call = %#v", call)
		}
	}
}

func TestACRSyncTaskCreateManualForwardsOptionalParameters(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-create", "Code": "success", "IsSuccess": true, "SyncTaskId": "rst-manual-2"},
		fakeACRSyncTaskDetail("rst-manual-2", "SUCCESS"),
		fakeACRSyncTaskDetail("rst-manual-2", "SUCCESS"),
	}}
	runCLI := acrSyncTaskCaller(t, fake)

	_, stderr, code := runCLI("acr", "sync-task", "create",
		"--instance", "cri-src", "--repository", "crr-src", "--tag", "tag-a",
		"--target-region", "cn-hangzhou", "--target-instance", "cri-tgt",
		"--target-namespace", "ns-a", "--target-repo", "repo-tgt", "--target-tag", "tag-tgt",
		"--override=false", "--priority", "5", "--target-user-id", "123456789",
		"--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("create exit %d stderr=%s", code, stderr)
	}
	request := fake.calls[0].request
	if value, ok := request["Override"]; !ok || value != false {
		t.Fatalf("Override = %#v,%v; want false forwarded", value, ok)
	}
	if request["Priority"] != 5 || request["TargetUserId"] != "123456789" {
		t.Fatalf("optional parameters = %#v", request)
	}
}

func TestACRSyncTaskCreateRuleBranch(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-create", "Code": "success", "IsSuccess": true, "SyncTaskId": "rst-rule-1"},
		func() map[string]any {
			detail := fakeACRSyncTaskDetail("rst-rule-1", "SUCCESS")
			detail["SyncRuleId"] = "crsr-rule-1"
			return detail
		}(),
		func() map[string]any {
			detail := fakeACRSyncTaskDetail("rst-rule-1", "SUCCESS")
			detail["SyncRuleId"] = "crsr-rule-1"
			return detail
		}(),
	}}
	runCLI := acrSyncTaskCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "sync-task", "create",
		"--instance", "cri-src", "--repository", "crr-src", "--tag", "tag-a",
		"--rule", "crsr-rule-1", "--priority", "4", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("create exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 3 || fake.calls[0].operation != "CreateRepoSyncTaskByRule" || fake.calls[1].operation != "GetRepoSyncTask" || fake.calls[2].operation != "GetRepoSyncTask" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	request := fake.calls[0].request
	if request["InstanceId"] != "cri-src" || request["RepoId"] != "crr-src" || request["Tag"] != "tag-a" || request["SyncRuleId"] != "crsr-rule-1" || request["Priority"] != 4 {
		t.Fatalf("rule create request = %#v", request)
	}
	for _, key := range []string{"TargetRegionId", "TargetInstanceId", "TargetNamespace", "TargetRepoName", "TargetTag", "Override"} {
		if _, ok := request[key]; ok {
			t.Fatalf("rule branch must not send %s: %#v", key, request)
		}
	}
	task, _ := decodeObject(t, stdout)["sync_task"].(map[string]any)
	if task == nil || task["sync_rule_id"] != "crsr-rule-1" {
		t.Fatalf("sync_task = %#v; stdout=%s", task, stdout)
	}
	assertACRSyncTaskReadbackKeys(t, task)
}

func TestACRSyncTaskCreateNoWaitReturnsOnlyID(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-create", "Code": "success", "IsSuccess": true, "SyncTaskId": "rst-nowait-1"},
	}}
	runCLI := acrSyncTaskCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "sync-task", "create",
		"--instance", "cri-src", "--repository", "crr-src", "--tag", "tag-a",
		"--rule", "crsr-rule-1", "--no-wait", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("create no-wait exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 1 || fake.calls[0].operation != "CreateRepoSyncTaskByRule" {
		t.Fatalf("no-wait must only call the create API: %#v", fake.calls)
	}
	task, _ := decodeObject(t, stdout)["sync_task"].(map[string]any)
	if task == nil || task["id"] != "rst-nowait-1" {
		t.Fatalf("no-wait sync_task = %#v; stdout=%s", task, stdout)
	}
	if _, ok := task["status"]; ok {
		t.Fatalf("no-wait must not claim status: %#v", task)
	}
}

func TestACRSyncTaskCreateErrorTerminalExitsZero(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-create", "Code": "success", "IsSuccess": true, "SyncTaskId": "rst-error-1"},
		fakeACRSyncTaskDetail("rst-error-1", "PENDING"),
		fakeACRSyncTaskDetail("rst-error-1", "ERROR"),
		fakeACRSyncTaskDetail("rst-error-1", "ERROR"),
	}}
	runCLI := acrSyncTaskCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "sync-task", "create",
		"--instance", "cri-src", "--repository", "crr-src", "--tag", "tag-a",
		"--rule", "crsr-rule-1", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("ERROR terminal must exit 0, got %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	task, _ := decodeObject(t, stdout)["sync_task"].(map[string]any)
	if task == nil || task["status"] != "ERROR" || task["issue"] != "TAG_CONFLICT" || task["progress"] != float64(0) {
		t.Fatalf("error terminal sync_task = %#v; stdout=%s", task, stdout)
	}
	assertACRSyncTaskReadbackKeys(t, task)
}

func TestACRSyncTaskCreateValidation(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		args []string
		code string
	}{
		{
			name: "rule conflicts with target parameters",
			args: []string{"create", "--instance", "cri-src", "--repository", "crr-src", "--tag", "tag-a", "--rule", "crsr-rule-1", "--target-tag", "tag-tgt"},
			code: "ConflictingParameters",
		},
		{
			name: "rule conflicts with override",
			args: []string{"create", "--instance", "cri-src", "--repository", "crr-src", "--tag", "tag-a", "--rule", "crsr-rule-1", "--override"},
			code: "ConflictingParameters",
		},
		{
			name: "manual missing target tag",
			args: []string{"create", "--instance", "cri-src", "--repository", "crr-src", "--tag", "tag-a", "--target-region", "cn-hangzhou", "--target-instance", "cri-tgt", "--target-namespace", "ns-a", "--target-repo", "repo-tgt"},
			code: "SyncTaskManualTargetRequired",
		},
		{
			name: "manual missing target region",
			args: []string{"create", "--instance", "cri-src", "--repository", "crr-src", "--tag", "tag-a", "--target-instance", "cri-tgt", "--target-namespace", "ns-a", "--target-repo", "repo-tgt", "--target-tag", "tag-tgt"},
			code: "SyncTaskManualTargetRequired",
		},
		{
			name: "missing repository",
			args: []string{"create", "--instance", "cri-src", "--tag", "tag-a", "--rule", "crsr-rule-1"},
			code: "MissingParameter",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fake := &fakeSpecCaller{}
			runCLI := acrSyncTaskCaller(t, fake)
			stdout, _, code := runCLI(append(append([]string{"acr", "sync-task"}, tc.args...), "--region", "cn-beijing")...)
			if code != 1 {
				t.Fatalf("exit %d, want 1; stdout=%s", code, stdout)
			}
			if got := errorCode(t, stdout); got != tc.code {
				t.Fatalf("error.code = %q, want %q; stdout=%s", got, tc.code, stdout)
			}
			if len(fake.calls) != 0 {
				t.Fatalf("invalid input must not call cloud: %#v", fake.calls)
			}
		})
	}
}

func TestACRSyncTaskGetMapsDetail(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{fakeACRSyncTaskDetail("rst-get-1", "SUCCESS")}}
	runCLI := acrSyncTaskCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "sync-task", "get", "rst-get-1", "--instance", "cri-src", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("get exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 1 || fake.calls[0].operation != "GetRepoSyncTask" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	request := fake.calls[0].request
	if request["InstanceId"] != "cri-src" || request["SyncTaskId"] != "rst-get-1" {
		t.Fatalf("get request = %#v", request)
	}
	out := decodeObject(t, stdout)
	if _, ok := out["actions"]; ok {
		t.Fatalf("get must not produce actions: %s", stdout)
	}
	task, _ := out["sync_task"].(map[string]any)
	if task == nil || task["id"] != "rst-get-1" || task["status"] != "SUCCESS" || task["progress"] != float64(1) || task["synced_size"] != float64(2048) {
		t.Fatalf("sync_task = %#v; stdout=%s", task, stdout)
	}
	assertACRSyncTaskReadbackKeys(t, task)
}

func TestACRSyncTaskGetMissingNotFound(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{{"RequestId": "req-empty", "Code": "success", "IsSuccess": true}}}
	runCLI := acrSyncTaskCaller(t, fake)

	stdout, _, code := runCLI("acr", "sync-task", "get", "rst-absent", "--instance", "cri-src", "--region", "cn-beijing")
	if code != 4 {
		t.Fatalf("empty detail exit %d, want 4; stdout=%s", code, stdout)
	}
	if got := errorCode(t, stdout); got != "NotFound" {
		t.Fatalf("error.code = %q, want NotFound; stdout=%s", got, stdout)
	}
}

func TestACRSyncTaskListMapsPaginationFiltersAndTotal(t *testing.T) {
	t.Parallel()
	task := func(id, status string) map[string]any {
		return map[string]any{
			"SyncTaskId":          id,
			"SyncBatchTaskId":     "batch-1",
			"SyncRuleId":          "crsr-rule-1",
			"TaskStatus":          status,
			"TaskTrigger":         "INITIATIVE",
			"Priority":            3,
			"CrossUser":           false,
			"CustomLink":          false,
			"LinkId":              "link-1",
			"SyncTransAccelerate": true,
			"CreateTime":          float64(1795221503000),
			"ModifiedTime":        float64(1795221504000),
			"ImageFrom":           map[string]any{"InstanceId": "cri-src", "RegionId": "cn-beijing", "RepoNamespaceName": "ns-a", "RepoName": "repo-src", "ImageTag": "tag-a"},
			"ImageTo":             map[string]any{"InstanceId": "cri-tgt", "RegionId": "cn-hangzhou", "RepoNamespaceName": "ns-a", "RepoName": "repo-tgt", "ImageTag": "tag-tgt"},
		}
	}
	fake := &fakeSpecCaller{responses: []map[string]any{{
		"RequestId":  "req-list",
		"Code":       "success",
		"IsSuccess":  true,
		"TotalCount": "3",
		"SyncTasks":  []any{task("rst-1", "SUCCESS")},
	}}}
	runCLI := acrSyncTaskCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "sync-task", "list",
		"--instance", "cri-src",
		"--filter", "namespace=ns-a", "--filter", "repo=repo-src", "--filter", "tag=tag-a", "--filter", "sync-record=batch-1",
		"--page", "2", "--limit", "1", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("list exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 1 || fake.calls[0].operation != "ListRepoSyncTask" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	request := fake.calls[0].request
	for key, want := range map[string]any{
		"InstanceId":        "cri-src",
		"RepoNamespaceName": "ns-a",
		"RepoName":          "repo-src",
		"Tag":               "tag-a",
		"SyncRecordId":      "batch-1",
		"PageNo":            2,
		"PageSize":          1,
	} {
		if request[key] != want {
			t.Fatalf("list request %s = %#v, want %#v; request=%#v", key, request[key], want, request)
		}
	}
	out := decodeObject(t, stdout)
	if out["total"] != float64(3) {
		t.Fatalf("total = %#v, want 3; stdout=%s", out["total"], stdout)
	}
	pagination, _ := out["pagination"].(map[string]any)
	if pagination["page"] != float64(2) || pagination["limit"] != float64(1) || pagination["returned"] != float64(1) || pagination["has_more"] != true {
		t.Fatalf("pagination = %#v; stdout=%s", pagination, stdout)
	}
	tasks, _ := out["sync_tasks"].([]any)
	item, _ := tasks[0].(map[string]any)
	if len(tasks) != 1 || item["id"] != "rst-1" || item["status"] != "SUCCESS" || item["link_id"] != "link-1" || item["custom_link"] != false || item["sync_trans_accelerate"] != true {
		t.Fatalf("sync_tasks = %#v; stdout=%s", out["sync_tasks"], stdout)
	}
	if item["create_time"] != float64(1795221503000) || item["modified_time"] != float64(1795221504000) {
		t.Fatalf("timestamps = %#v; stdout=%s", item, stdout)
	}
}

func TestACRSyncTaskListModifiedTimeFallback(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{{
		"RequestId":  "req-list",
		"Code":       "success",
		"TotalCount": 1,
		"SyncTasks": []any{
			map[string]any{"SyncTaskId": "rst-1", "TaskStatus": "SUCCESS", "ModifedTime": float64(1795221505000)},
		},
	}}}
	runCLI := acrSyncTaskCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "sync-task", "list", "--instance", "cri-src", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("list exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	tasks, _ := decodeObject(t, stdout)["sync_tasks"].([]any)
	item, _ := tasks[0].(map[string]any)
	if item["modified_time"] != float64(1795221505000) {
		t.Fatalf("modified_time fallback = %#v; stdout=%s", item["modified_time"], stdout)
	}
}

func TestACRSyncTaskListOmitsInvalidTotal(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{{
		"RequestId":  "req-list",
		"Code":       "success",
		"TotalCount": "not-a-number",
		"SyncTasks": []any{
			map[string]any{"SyncTaskId": "rst-1", "TaskStatus": "SUCCESS"},
		},
	}}}
	runCLI := acrSyncTaskCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "sync-task", "list", "--instance", "cri-src", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("list exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if _, ok := decodeObject(t, stdout)["total"]; ok {
		t.Fatalf("invalid TotalCount must omit total instead of using page length: %s", stdout)
	}
}

func TestACRSyncTaskCancelWaitsCanceledAndReadsBack(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-cancel", "Code": "success", "IsSuccess": true},
		fakeACRSyncTaskDetail("rst-cancel-1", "SYNCHRONIZING"),
		fakeACRSyncTaskDetail("rst-cancel-1", "CANCELED"),
	}}
	runCLI := acrSyncTaskCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "sync-task", "cancel", "rst-cancel-1", "--instance", "cri-src", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("cancel exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 3 || fake.calls[0].operation != "CancelRepoSyncTask" || fake.calls[1].operation != "GetRepoSyncTask" || fake.calls[2].operation != "GetRepoSyncTask" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	if request := fake.calls[0].request; request["InstanceId"] != "cri-src" || request["SyncTaskId"] != "rst-cancel-1" {
		t.Fatalf("cancel request = %#v", request)
	}
	out := decodeObject(t, stdout)
	task, _ := out["sync_task"].(map[string]any)
	if task == nil || task["id"] != "rst-cancel-1" || task["status"] != "CANCELED" {
		t.Fatalf("cancel sync_task = %#v; stdout=%s", task, stdout)
	}
	actions, _ := out["actions"].([]any)
	if len(actions) != 3 {
		t.Fatalf("cancel actions = %#v; stdout=%s", actions, stdout)
	}
}

func TestACRSyncTaskCancelNoWaitReportsRequestAcceptance(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-cancel", "Code": "success", "IsSuccess": true},
	}}
	runCLI := acrSyncTaskCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "sync-task", "cancel", "rst-cancel-2", "--instance", "cri-src", "--no-wait", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("cancel no-wait exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 1 || fake.calls[0].operation != "CancelRepoSyncTask" {
		t.Fatalf("no-wait cancel must not read back: %#v", fake.calls)
	}
	out := decodeObject(t, stdout)
	if _, ok := out["sync_task"]; ok {
		t.Fatalf("no-wait cancel must not fabricate a task view: %s", stdout)
	}
	actions, _ := out["actions"].([]any)
	if len(actions) != 1 {
		t.Fatalf("actions = %#v; stdout=%s", out["actions"], stdout)
	}
}

func TestACRSyncTaskCancelReachesOtherTerminalStateWaitFailed(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-cancel", "Code": "success", "IsSuccess": true},
		fakeACRSyncTaskDetail("rst-cancel-3", "SUCCESS"),
	}}
	runCLI := acrSyncTaskCaller(t, fake)

	stdout, _, code := runCLI("acr", "sync-task", "cancel", "rst-cancel-3", "--instance", "cri-src", "--region", "cn-beijing")
	if code == 0 {
		t.Fatalf("cancel reaching SUCCESS must not report success: %s", stdout)
	}
	if got := errorCode(t, stdout); got != "WaitFailed" {
		t.Fatalf("error.code = %q, want WaitFailed; stdout=%s", got, stdout)
	}
	errObj, _ := decodeObject(t, stdout)["error"].(map[string]any)
	if errObj["current_state"] != "SUCCESS" {
		t.Fatalf("current_state = %#v, want SUCCESS; stdout=%s", errObj["current_state"], stdout)
	}
	if len(fake.calls) != 2 {
		t.Fatalf("calls = %#v, want cancel + one terminal probe", fake.calls)
	}
}

func liveACRSyncTaskListItem(id, status, sourceTag, targetTag string) map[string]any {
	item := map[string]any{
		"SyncTaskId":      id,
		"SyncBatchTaskId": "batch-" + id,
		"TaskStatus":      status,
		"TaskTrigger":     "INITIATIVE",
		"Priority":        3,
		"CrossUser":       false,
		"CustomLink":      false,
		"CreateTime":      float64(1797826147000),
		"ModifedTime":     float64(1797826164000),
		"ImageFrom": map[string]any{
			"InstanceId":        "cri-src",
			"RegionId":          "cn-beijing",
			"RepoNamespaceName": "ns-a",
			"RepoName":          "repo-src",
			"ImageTag":          sourceTag,
		},
		"ImageTo": map[string]any{
			"InstanceId":        "cri-tgt",
			"RegionId":          "cn-hangzhou",
			"RepoNamespaceName": "ns-a",
			"RepoName":          "repo-tgt",
			"ImageTag":          targetTag,
		},
	}
	if status == "ERROR" {
		item["TaskIssue"] = "TAG_CONFLICT"
	}
	if status == "SUCCESS" {
		item["SyncRuleId"] = "crsr-rule-1"
	}
	return item
}

func TestACRSyncTaskListFilterDependencyRejectedClientSide(t *testing.T) {
	t.Parallel()
	for _, filters := range [][]string{
		{"repo=repo-src"},
		{"tag=tag-a"},
		{"namespace=ns-a", "tag=tag-a"},
		{"repo=repo-src", "tag=tag-a"},
	} {
		fake := &fakeSpecCaller{}
		runCLI := acrSyncTaskCaller(t, fake)
		args := []string{"acr", "sync-task", "list", "--instance", "cri-src", "--region", "cn-beijing"}
		for _, filter := range filters {
			args = append(args, "--filter", filter)
		}
		stdout, _, code := runCLI(args...)
		if code != 1 || len(fake.calls) != 0 {
			t.Fatalf("filters %v must fail client-side without cloud calls: code=%d calls=%#v stdout=%s", filters, code, fake.calls, stdout)
		}
		if got := errorCode(t, stdout); got != "MissingParameter" {
			t.Fatalf("filters %v error.code = %q, want MissingParameter; stdout=%s", filters, got, stdout)
		}
		if message := errorMessage(t, stdout); !strings.Contains(message, "--filter") {
			t.Fatalf("filters %v error.message = %q, want --filter hint", filters, message)
		}
	}
}

func TestACRSyncTaskListSecondPageFromLiveResponseShape(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{
			"RequestId":  "req-list-page-1",
			"Code":       "success",
			"IsSuccess":  true,
			"TotalCount": 5,
			"SyncTasks":  []any{liveACRSyncTaskListItem("rst-conflict", "ERROR", "tag-b", "tag-conflict")},
		},
		{
			"RequestId":  "req-list-page-2",
			"Code":       "success",
			"IsSuccess":  true,
			"TotalCount": 5,
			"SyncTasks":  []any{liveACRSyncTaskListItem("rst-rule", "SUCCESS", "tag-a", "tag-a")},
		},
	}}
	runCLI := acrSyncTaskCaller(t, fake)

	firstID := ""
	for _, page := range []string{"1", "2"} {
		stdout, stderr, code := runCLI("acr", "sync-task", "list", "--instance", "cri-src",
			"--page", page, "--limit", "1", "--region", "cn-beijing")
		if code != 0 {
			t.Fatalf("list page %s exit %d stderr=%s stdout=%s", page, code, stderr, stdout)
		}
		out := decodeObject(t, stdout)
		if _, ok := out["actions"]; ok {
			t.Fatalf("read-only list page %s must not emit actions: %s", page, stdout)
		}
		if out["total"] != float64(5) {
			t.Fatalf("list page %s total = %#v, want 5; stdout=%s", page, out["total"], stdout)
		}
		pagination, _ := out["pagination"].(map[string]any)
		wantPage := float64(1)
		wantNext := float64(2)
		if page == "2" {
			wantPage, wantNext = 2, 3
		}
		if pagination["page"] != wantPage || pagination["next_page"] != wantNext ||
			pagination["limit"] != float64(1) || pagination["returned"] != float64(1) || pagination["has_more"] != true {
			t.Fatalf("list page %s pagination = %#v; stdout=%s", page, pagination, stdout)
		}
		tasks, _ := out["sync_tasks"].([]any)
		item, _ := tasks[0].(map[string]any)
		if len(tasks) != 1 || item["modified_time"] != float64(1797826164000) {
			t.Fatalf("list page %s items = %#v; stdout=%s", page, out["sync_tasks"], stdout)
		}
		id, _ := item["id"].(string)
		if page == "1" {
			firstID = id
			continue
		}
		if id == "" || id == firstID {
			t.Fatalf("second page id %q must differ from first page %q; stdout=%s", id, firstID, stdout)
		}
	}
	if len(fake.calls) != 2 {
		t.Fatalf("calls = %#v, want one list call per page", fake.calls)
	}
	for index, wantPage := range []any{1, 2} {
		call := fake.calls[index]
		if call.operation != "ListRepoSyncTask" || call.request["PageNo"] != wantPage || call.request["PageSize"] != 1 {
			t.Fatalf("call %d = %#v, want ListRepoSyncTask PageNo %v PageSize 1", index, call, wantPage)
		}
	}
}

func TestACRSyncTaskCancelTerminalSuccessFromLiveResponseShape(t *testing.T) {
	t.Parallel()
	detail := fakeACRSyncTaskDetail("rst-terminal", "SUCCESS")
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-cancel-terminal", "Code": "success", "IsSuccess": true},
		detail,
	}}
	runCLI := acrSyncTaskCaller(t, fake)

	stdout, _, code := runCLI("acr", "sync-task", "cancel", "rst-terminal", "--instance", "cri-src", "--region", "cn-beijing")
	if code != 2 {
		t.Fatalf("cancel of a SUCCESS task exit %d, want 2; stdout=%s", code, stdout)
	}
	out := decodeObject(t, stdout)
	errObj, _ := out["error"].(map[string]any)
	if errObj["kind"] != "service" || errObj["code"] != "WaitFailed" || errObj["current_state"] != "SUCCESS" {
		t.Fatalf("error = %#v, want service WaitFailed with current_state SUCCESS; stdout=%s", errObj, stdout)
	}
	expected, _ := errObj["expected_states"].([]any)
	if len(expected) != 1 || expected[0] != "CANCELED" {
		t.Fatalf("expected_states = %#v, want [CANCELED]; stdout=%s", expected, stdout)
	}
	actions, _ := out["actions"].([]any)
	if len(actions) != 2 {
		t.Fatalf("actions = %#v, want accepted cancel plus terminal probe; stdout=%s", actions, stdout)
	}
	for index, want := range []string{"CancelRepoSyncTask", "GetRepoSyncTask"} {
		action, _ := actions[index].(map[string]any)
		if action["action_name"] != want || action["request_id"] == "" || action["request_id"] == nil {
			t.Fatalf("action %d = %#v, want %s with a request id", index, action, want)
		}
	}
	if len(fake.calls) != 2 || fake.calls[0].operation != "CancelRepoSyncTask" || fake.calls[1].operation != "GetRepoSyncTask" {
		t.Fatalf("calls = %#v, want accepted cancel plus one terminal probe", fake.calls)
	}
}

func TestACRSyncTaskAliasAndHelp(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{fakeACRSyncTaskDetail("rst-alias", "SUCCESS")}}
	runCLI := acrSyncTaskCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "rst", "get", "rst-alias", "--instance", "cri-src", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("alias get exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	for _, tc := range []struct {
		args []string
		want []string
	}{
		{args: []string{"--help"}, want: []string{"create", "get", "list", "cancel"}},
		{args: []string{"create", "--help"}, want: []string{"--rule", "--target-tag", "--override", "--priority", "--no-wait"}},
		{args: []string{"list", "--help"}, want: []string{"--filter", "--page", "--limit"}},
		{args: []string{"cancel", "--help"}, want: []string{"--no-wait", "--timeout"}},
	} {
		help, stderr, code := runCLI(append([]string{"acr", "sync-task"}, tc.args...)...)
		if code != 0 {
			t.Fatalf("help exit %d stderr=%s args=%v", code, stderr, tc.args)
		}
		for _, want := range tc.want {
			if !strings.Contains(help, want) {
				t.Fatalf("help for %v missing %q: %s", tc.args, want, help)
			}
		}
	}
}

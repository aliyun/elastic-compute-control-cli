package acr

import (
	"context"
	stderrors "errors"
	"testing"
	"time"

	"github.com/aliyun/elastic-compute-control-cli/pkg/engine"
	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/spec"
	spechooks "github.com/aliyun/elastic-compute-control-cli/specs"
)

func TestACRBuildRecordSpecIsValid(t *testing.T) {
	if _, err := spec.LoadResourceWithParent("..", "acr", "build-record", "repository"); err != nil {
		t.Fatalf("build-record spec must be valid for catalog inclusion: %v", err)
	}
}

func TestNormalizeACRBuildRecordWaitStatus(t *testing.T) {
	hook, ok := spechooks.AfterProbeHook("acr", "build-record", "normalize_build_record_wait_status")
	if !ok {
		t.Fatal("normalize_build_record_wait_status hook is missing")
	}
	items := []map[string]any{
		{"build_status": "SUCCESS"},
		{"build_status": "failed"},
		{"build_status": "Canceled"},
		{"build_status": "BUILDING"},
		{"build_status": "RUNNING"},
		{"build_status": ""},
		{},
	}
	result, err := hook(context.Background(), nil, map[string]any{}, items)
	if err != nil {
		t.Fatalf("err = %v", err)
	}
	if !result.Filtered || len(result.Items) != len(items) {
		t.Fatalf("result = %#v", result)
	}
	wantStatus := []string{"terminal", "terminal", "terminal", "building", "running", "", ""}
	for index, item := range result.Items {
		if item["status"] != wantStatus[index] {
			t.Fatalf("item %d status = %v, want %q", index, item["status"], wantStatus[index])
		}
		if item["build_status"] != items[index]["build_status"] {
			t.Fatalf("item %d build_status = %v, want %v", index, item["build_status"], items[index]["build_status"])
		}
	}
	if items[0]["status"] != nil {
		t.Fatalf("hook must not mutate the source items: %#v", items[0])
	}
}

func TestNormalizeACRBuildRecordWaitStatusEmpty(t *testing.T) {
	hook, ok := spechooks.AfterProbeHook("acr", "build-record", "normalize_build_record_wait_status")
	if !ok {
		t.Fatal("normalize_build_record_wait_status hook is missing")
	}
	result, err := hook(context.Background(), nil, map[string]any{}, nil)
	if err != nil || !result.Filtered || len(result.Items) != 0 {
		t.Fatalf("result = %#v err = %v", result, err)
	}
}

type buildRecordCall struct {
	operation string
	request   map[string]any
}

type buildRecordCaller struct {
	calls                 []buildRecordCall
	responses             []map[string]any
	responseWhenExhausted map[string]any
	errs                  []error
}

func (c *buildRecordCaller) Call(_ context.Context, operation string, request map[string]any) (map[string]any, error) {
	c.calls = append(c.calls, buildRecordCall{operation: operation, request: request})
	var callErr error
	if len(c.errs) > 0 {
		callErr = c.errs[0]
		c.errs = c.errs[1:]
	}
	if len(c.responses) == 0 {
		if callErr != nil {
			return nil, callErr
		}
		if c.responseWhenExhausted != nil {
			return c.responseWhenExhausted, nil
		}
		return map[string]any{}, nil
	}
	response := c.responses[0]
	c.responses = c.responses[1:]
	if callErr != nil {
		return nil, callErr
	}
	return response, nil
}

func buildRecordSpec(t *testing.T) spec.ResourceSpec {
	t.Helper()
	loaded, err := spec.LoadResourceWithParent("..", "acr", "build-record", "repository")
	if err != nil {
		t.Fatalf("load build-record spec: %v", err)
	}
	return loaded
}

func buildRecordStatusResponse(status, requestID string) map[string]any {
	return map[string]any{"BuildStatus": status, "Code": "success", "IsSuccess": true, "RequestId": requestID}
}

func buildRecordDetailResponse(requestID string) map[string]any {
	return buildRecordDetailResponseForID("uuid-1", requestID)
}

func buildRecordDetailResponseForID(recordID, requestID string) map[string]any {
	return map[string]any{
		"BuildRecordId": recordID,
		"Status":        "SUCCESS",
		"StartTime":     "1568718698000",
		"EndTime":       "1568718798000",
		"Image":         map[string]any{"ImageTag": "v1", "RepoName": "repo", "RepoNamespaceName": "ns"},
		"Code":          "success",
		"IsSuccess":     true,
		"RequestId":     requestID,
	}
}

func executeBuildRecord(t *testing.T, caller *buildRecordCaller, action string, input map[string]any) engine.Result {
	t.Helper()
	restore := engine.SetTimeScaleForTest(0.001)
	defer restore()
	result, err := engine.NewExecutor(buildRecordSpec(t), caller).Execute(context.Background(), engine.Request{Action: action, Input: input})
	if err != nil {
		t.Fatalf("execute %s: %v", action, err)
	}
	return result
}

func buildRecordCallNames(caller *buildRecordCaller) []string {
	names := make([]string, 0, len(caller.calls))
	for _, call := range caller.calls {
		names = append(names, call.operation)
	}
	return names
}

func TestACRBuildRecordCreateByRuleWorkflow(t *testing.T) {
	caller := &buildRecordCaller{responses: []map[string]any{
		{"BuildRecordId": "uuid-1", "Code": "success", "IsSuccess": true, "RequestId": "req-create"},
		buildRecordStatusResponse("BUILDING", "req-status-1"),
		buildRecordStatusResponse("SUCCESS", "req-status-2"),
		buildRecordDetailResponse("req-detail"),
	}}
	result := executeBuildRecord(t, caller, "create", map[string]any{"instance": "cri-1", "repository": "crr-1", "rule": "crbr-1"})
	wantCalls := []string{"CreateBuildRecordByRule", "GetRepoBuildRecordStatus", "GetRepoBuildRecordStatus", "GetRepoBuildRecord"}
	gotCalls := buildRecordCallNames(caller)
	if len(gotCalls) != len(wantCalls) {
		t.Fatalf("calls = %v, want %v", gotCalls, wantCalls)
	}
	for index, name := range wantCalls {
		if gotCalls[index] != name {
			t.Fatalf("calls = %v, want %v", gotCalls, wantCalls)
		}
	}
	createRequest := caller.calls[0].request
	if createRequest["InstanceId"] != "cri-1" || createRequest["RepoId"] != "crr-1" || createRequest["BuildRuleId"] != "crbr-1" {
		t.Fatalf("create request = %#v", createRequest)
	}
	statusRequest := caller.calls[1].request
	if statusRequest["InstanceId"] != "cri-1" || statusRequest["RepoId"] != "crr-1" || statusRequest["BuildRecordId"] != "uuid-1" {
		t.Fatalf("status request = %#v", statusRequest)
	}
	detailRequest := caller.calls[3].request
	if detailRequest["InstanceId"] != "cri-1" || detailRequest["BuildRecordId"] != "uuid-1" {
		t.Fatalf("detail request = %#v", detailRequest)
	}
	if _, hasRepo := detailRequest["RepoId"]; hasRepo {
		t.Fatalf("GetRepoBuildRecord must not send RepoId: %#v", detailRequest)
	}
	item := result.Item
	if item["id"] != "uuid-1" || item["build_status"] != "SUCCESS" || item["status"] != "SUCCESS" {
		t.Fatalf("item = %#v", item)
	}
	if item["start_time"] != 1568718698000 || item["end_time"] != 1568718798000 {
		t.Fatalf("item times = %#v", item)
	}
	image, ok := item["image"].(map[string]any)
	if !ok || image["image_tag"] != "v1" || image["repo_name"] != "repo" || image["repo_namespace_name"] != "ns" {
		t.Fatalf("image = %#v", item["image"])
	}
	if len(result.Actions) != 4 {
		t.Fatalf("actions = %#v", result.Actions)
	}
}

func TestACRBuildRecordCreateFromRecordWorkflow(t *testing.T) {
	const rerunID = "01A28940-68D4-58DD-9F21-318CF845A81A"
	caller := &buildRecordCaller{responses: []map[string]any{
		{"Code": "success", "IsSuccess": true, "RequestId": rerunID},
		buildRecordStatusResponse("SUCCESS", "req-status"),
		buildRecordDetailResponseForID(rerunID, "req-detail"),
	}}
	result := executeBuildRecord(t, caller, "create", map[string]any{"instance": "cri-1", "repository": "crr-1", "from_record": "uuid-1"})
	if caller.calls[0].operation != "CreateBuildRecordByRecord" {
		t.Fatalf("calls = %v", buildRecordCallNames(caller))
	}
	createRequest := caller.calls[0].request
	if createRequest["BuildRecordId"] != "uuid-1" || createRequest["RepoId"] != "crr-1" {
		t.Fatalf("create request = %#v", createRequest)
	}
	if _, hasRule := createRequest["BuildRuleId"]; hasRule {
		t.Fatalf("rerun must not send BuildRuleId: %#v", createRequest)
	}
	if caller.calls[1].request["BuildRecordId"] != rerunID || caller.calls[2].request["BuildRecordId"] != rerunID {
		t.Fatalf("rerun readback must use the new record id: %v", caller.calls)
	}
	if result.Item["id"] != rerunID || result.Item["build_status"] != "SUCCESS" {
		t.Fatalf("item = %#v", result.Item)
	}
}

func TestACRBuildRecordCreateNoWait(t *testing.T) {
	caller := &buildRecordCaller{responses: []map[string]any{
		{"BuildRecordId": "uuid-1", "Code": "success", "IsSuccess": true, "RequestId": "req-create"},
	}}
	result := executeBuildRecord(t, caller, "create", map[string]any{"instance": "cri-1", "repository": "crr-1", "rule": "crbr-1", "no_wait": true})
	if len(caller.calls) != 1 || caller.calls[0].operation != "CreateBuildRecordByRule" {
		t.Fatalf("calls = %v", buildRecordCallNames(caller))
	}
	if result.Item["id"] != "uuid-1" || len(result.Actions) != 1 {
		t.Fatalf("result = %#v", result)
	}
}

func TestACRBuildRecordGetWorkflow(t *testing.T) {
	caller := &buildRecordCaller{responses: []map[string]any{buildRecordDetailResponse("req-detail")}}
	result := executeBuildRecord(t, caller, "get", map[string]any{"instance": "cri-1", "id": "uuid-1"})
	if len(caller.calls) != 1 || caller.calls[0].operation != "GetRepoBuildRecord" {
		t.Fatalf("calls = %v", buildRecordCallNames(caller))
	}
	if _, hasRepo := caller.calls[0].request["RepoId"]; hasRepo {
		t.Fatalf("GetRepoBuildRecord must not send RepoId: %#v", caller.calls[0].request)
	}
	if result.Item["id"] != "uuid-1" || result.Item["status"] != "SUCCESS" {
		t.Fatalf("item = %#v", result.Item)
	}
	if _, hasBuildStatus := result.Item["build_status"]; hasBuildStatus {
		t.Fatalf("plain get must not attach build_status: %#v", result.Item)
	}
}

func TestACRBuildRecordGetWithStatusWorkflow(t *testing.T) {
	caller := &buildRecordCaller{responses: []map[string]any{
		buildRecordDetailResponse("req-detail"),
		buildRecordStatusResponse("SUCCESS", "req-status"),
	}}
	result := executeBuildRecord(t, caller, "get", map[string]any{"instance": "cri-1", "repository": "crr-1", "id": "uuid-1", "with_status": true})
	wantCalls := []string{"GetRepoBuildRecord", "GetRepoBuildRecordStatus"}
	gotCalls := buildRecordCallNames(caller)
	if len(gotCalls) != 2 || gotCalls[0] != wantCalls[0] || gotCalls[1] != wantCalls[1] {
		t.Fatalf("calls = %v, want %v", gotCalls, wantCalls)
	}
	if result.Item["build_status"] != "SUCCESS" || result.Item["status"] != "SUCCESS" {
		t.Fatalf("item = %#v", result.Item)
	}
}

func TestACRBuildRecordListWorkflow(t *testing.T) {
	caller := &buildRecordCaller{responses: []map[string]any{
		{
			"BuildRecords": []any{
				map[string]any{"BuildRecordId": "uuid-1", "BuildStatus": "SUCCESS", "StartTime": "1568718698000", "EndTime": "1568718798000", "Image": map[string]any{"ImageTag": "v1", "RepoName": "repo", "RepoNamespaceName": "ns"}},
			},
			"TotalCount": "2",
			"PageNo":     1,
			"PageSize":   1,
			"Code":       "success",
			"IsSuccess":  true,
			"RequestId":  "req-list",
		},
	}}
	result := executeBuildRecord(t, caller, "list", map[string]any{"instance": "cri-1", "repository": "crr-1", "page": 1, "limit": 1})
	request := caller.calls[0].request
	if request["PageNo"] != 1 || request["PageSize"] != 1 || request["RepoId"] != "crr-1" {
		t.Fatalf("list request = %#v", request)
	}
	if result.Total != 2 || !result.HasTotal {
		t.Fatalf("total = %d hasTotal = %v", result.Total, result.HasTotal)
	}
	if result.Extra["page"] != 1 || result.Extra["page_size"] != 1 {
		t.Fatalf("extra = %#v", result.Extra)
	}
	if len(result.Items) != 1 || result.Items[0]["id"] != "uuid-1" || result.Items[0]["build_status"] != "SUCCESS" {
		t.Fatalf("items = %#v", result.Items)
	}
	if result.Items[0]["start_time"] != 1568718698000 {
		t.Fatalf("item = %#v", result.Items[0])
	}
}

func TestACRBuildRecordLogsWorkflow(t *testing.T) {
	caller := &buildRecordCaller{responses: []map[string]any{
		{
			"BuildRecordLogs": []any{
				map[string]any{"LineNumber": 1, "Message": "fetch stage begin", "BuildStage": "GIT_CLONE"},
			},
			"PageNo":     1,
			"PageSize":   100,
			"TotalCount": "1",
			"Code":       "success",
			"IsSuccess":  true,
			"RequestId":  "req-logs",
		},
	}}
	result := executeBuildRecord(t, caller, "logs", map[string]any{"instance": "cri-1", "id": "uuid-1", "offset": 0})
	request := caller.calls[0].request
	if request["InstanceId"] != "cri-1" || request["BuildRecordId"] != "uuid-1" || request["Offset"] != 0 {
		t.Fatalf("logs request = %#v", request)
	}
	if _, hasRepo := request["RepoId"]; hasRepo {
		t.Fatalf("logs must omit RepoId when not provided: %#v", request)
	}
	if len(result.Items) != 1 || result.Items[0]["line_number"] != 1 || result.Items[0]["message"] != "fetch stage begin" || result.Items[0]["build_stage"] != "GIT_CLONE" {
		t.Fatalf("items = %#v", result.Items)
	}
	if result.Extra["page"] != 1 || result.Extra["page_size"] != 100 || result.Extra["total_count"] != 1 {
		t.Fatalf("extra = %#v", result.Extra)
	}
}

func TestACRBuildRecordCancelWorkflow(t *testing.T) {
	caller := &buildRecordCaller{responses: []map[string]any{
		{"Code": "success", "IsSuccess": true, "RequestId": "req-cancel"},
		buildRecordStatusResponse("CANCELED", "req-status"),
		buildRecordDetailResponse("req-detail"),
	}}
	result := executeBuildRecord(t, caller, "cancel", map[string]any{"instance": "cri-1", "repository": "crr-1", "id": "uuid-1"})
	wantCalls := []string{"CancelRepoBuildRecord", "GetRepoBuildRecordStatus", "GetRepoBuildRecord"}
	gotCalls := buildRecordCallNames(caller)
	if len(gotCalls) != 3 || gotCalls[0] != wantCalls[0] || gotCalls[1] != wantCalls[1] || gotCalls[2] != wantCalls[2] {
		t.Fatalf("calls = %v, want %v", gotCalls, wantCalls)
	}
	cancelRequest := caller.calls[0].request
	if cancelRequest["InstanceId"] != "cri-1" || cancelRequest["RepoId"] != "crr-1" || cancelRequest["BuildRecordId"] != "uuid-1" {
		t.Fatalf("cancel request = %#v", cancelRequest)
	}
	if result.Item["id"] != "uuid-1" || result.Item["build_status"] != "CANCELED" {
		t.Fatalf("item = %#v", result.Item)
	}
	if len(result.Actions) != 3 {
		t.Fatalf("actions = %#v", result.Actions)
	}
}

func TestACRBuildRecordCancelNoWait(t *testing.T) {
	caller := &buildRecordCaller{responses: []map[string]any{
		{"Code": "success", "IsSuccess": true, "RequestId": "req-cancel"},
	}}
	result := executeBuildRecord(t, caller, "cancel", map[string]any{"instance": "cri-1", "repository": "crr-1", "id": "uuid-1", "no_wait": true})
	if len(caller.calls) != 1 || caller.calls[0].operation != "CancelRepoBuildRecord" {
		t.Fatalf("calls = %v", buildRecordCallNames(caller))
	}
	if result.Item["id"] != "uuid-1" || len(result.Actions) != 1 {
		t.Fatalf("result = %#v", result)
	}
}

func executeBuildRecordError(t *testing.T, caller *buildRecordCaller, action string, input map[string]any, timeout time.Duration) (engine.Result, error) {
	t.Helper()
	restore := engine.SetTimeScaleForTest(0.001)
	defer restore()
	return engine.NewExecutor(buildRecordSpec(t), caller).Execute(context.Background(), engine.Request{Action: action, Input: input, Timeout: timeout})
}

func TestACRBuildRecordCreateFailedTerminalSucceeds(t *testing.T) {
	detail := buildRecordDetailResponseForID("uuid-1", "req-detail")
	detail["Status"] = "FAILED"
	caller := &buildRecordCaller{responses: []map[string]any{
		{"BuildRecordId": "uuid-1", "Code": "success", "IsSuccess": true, "RequestId": "req-create"},
		buildRecordStatusResponse("FAILED", "req-status"),
		detail,
	}}
	result := executeBuildRecord(t, caller, "create", map[string]any{"instance": "cri-1", "repository": "crr-1", "rule": "crbr-1"})
	wantCalls := []string{"CreateBuildRecordByRule", "GetRepoBuildRecordStatus", "GetRepoBuildRecord"}
	gotCalls := buildRecordCallNames(caller)
	if len(gotCalls) != len(wantCalls) {
		t.Fatalf("calls = %v, want %v", gotCalls, wantCalls)
	}
	for index, name := range wantCalls {
		if gotCalls[index] != name {
			t.Fatalf("calls = %v, want %v", gotCalls, wantCalls)
		}
	}
	if result.Item["build_status"] != "FAILED" || result.Item["status"] != "FAILED" {
		t.Fatalf("item = %#v", result.Item)
	}
}

func TestACRBuildRecordCreateUnsettledBuildStatusTimesOut(t *testing.T) {
	for name, buildStatus := range map[string]string{"empty": "", "unknown": "RECORDED"} {
		t.Run(name, func(t *testing.T) {
			caller := &buildRecordCaller{
				responses:             []map[string]any{{"BuildRecordId": "uuid-1", "Code": "success", "IsSuccess": true, "RequestId": "req-create"}},
				responseWhenExhausted: buildRecordStatusResponse(buildStatus, "req-status"),
			}
			_, err := executeBuildRecordError(t, caller, "create", map[string]any{"instance": "cri-1", "repository": "crr-1", "rule": "crbr-1"}, 20*time.Millisecond)
			var appErr *ecerrors.AppError
			if !stderrors.As(err, &appErr) {
				t.Fatalf("err = %v, want WaitTimeout AppError", err)
			}
			if appErr.Payload().Code != "WaitTimeout" || appErr.ExitCode() != 3 {
				t.Fatalf("error = %#v exit=%d, want WaitTimeout exit 3", appErr.Payload(), appErr.ExitCode())
			}
			gotCalls := buildRecordCallNames(caller)
			if len(gotCalls) < 3 || gotCalls[0] != "CreateBuildRecordByRule" {
				t.Fatalf("calls = %v, want create plus repeated status polls", gotCalls)
			}
			for _, call := range gotCalls[1:] {
				if call != "GetRepoBuildRecordStatus" {
					t.Fatalf("unsettled build status must keep polling and never read detail: %v", gotCalls)
				}
			}
		})
	}
}

func TestACRBuildRecordLogsNonZeroOffset(t *testing.T) {
	caller := &buildRecordCaller{responses: []map[string]any{
		{
			"BuildRecordLogs": []any{
				map[string]any{"LineNumber": 4, "Message": "second page line"},
				map[string]any{"LineNumber": 5, "Message": "second page tail"},
			},
			"PageNo":     1,
			"PageSize":   2,
			"TotalCount": "7",
			"Code":       "success",
			"IsSuccess":  true,
			"RequestId":  "req-logs",
		},
	}}
	result := executeBuildRecord(t, caller, "logs", map[string]any{"instance": "cri-1", "repository": "crr-1", "id": "uuid-1", "offset": 3})
	request := caller.calls[0].request
	if request["Offset"] != 3 {
		t.Fatalf("logs Offset = %#v, want 3; request=%#v", request["Offset"], request)
	}
	if request["InstanceId"] != "cri-1" || request["RepoId"] != "crr-1" || request["BuildRecordId"] != "uuid-1" {
		t.Fatalf("logs request = %#v", request)
	}
	if len(result.Items) != 2 || result.Items[0]["line_number"] != 4 || result.Items[1]["line_number"] != 5 {
		t.Fatalf("items = %#v", result.Items)
	}
	if result.Extra["page"] != 1 || result.Extra["page_size"] != 2 || result.Extra["total_count"] != 7 {
		t.Fatalf("extra = %#v", result.Extra)
	}
}

func buildRecordDetailResponseWithoutStatus(recordID, requestID string) map[string]any {
	detail := buildRecordDetailResponseForID(recordID, requestID)
	delete(detail, "Status")
	return detail
}

func TestACRBuildRecordCreateDetailMissingStatusOmitsStatus(t *testing.T) {
	emptyStatus := buildRecordDetailResponseForID("uuid-1", "req-detail")
	emptyStatus["Status"] = ""
	for _, tc := range []struct {
		name   string
		detail map[string]any
	}{
		{name: "missing", detail: buildRecordDetailResponseWithoutStatus("uuid-1", "req-detail")},
		{name: "empty", detail: emptyStatus},
	} {
		t.Run(tc.name, func(t *testing.T) {
			caller := &buildRecordCaller{responses: []map[string]any{
				{"BuildRecordId": "uuid-1", "Code": "success", "IsSuccess": true, "RequestId": "req-create"},
				buildRecordStatusResponse("SUCCESS", "req-status"),
				tc.detail,
			}}
			result := executeBuildRecord(t, caller, "create", map[string]any{"instance": "cri-1", "repository": "crr-1", "rule": "crbr-1"})
			if result.Item["id"] != "uuid-1" || result.Item["build_status"] != "SUCCESS" {
				t.Fatalf("item = %#v", result.Item)
			}
			if _, leaked := result.Item["status"]; leaked {
				t.Fatalf("detail without Status must omit status, got %#v", result.Item)
			}
			if result.Item["start_time"] != 1568718698000 {
				t.Fatalf("detail fields lost: %#v", result.Item)
			}
		})
	}
}

func TestACRBuildRecordCancelDetailMissingStatusOmitsStatus(t *testing.T) {
	emptyStatus := buildRecordDetailResponseForID("uuid-1", "req-detail")
	emptyStatus["Status"] = ""
	for _, tc := range []struct {
		name   string
		detail map[string]any
	}{
		{name: "missing", detail: buildRecordDetailResponseWithoutStatus("uuid-1", "req-detail")},
		{name: "empty", detail: emptyStatus},
	} {
		t.Run(tc.name, func(t *testing.T) {
			caller := &buildRecordCaller{responses: []map[string]any{
				{"Code": "success", "IsSuccess": true, "RequestId": "req-cancel"},
				buildRecordStatusResponse("CANCELED", "req-status"),
				tc.detail,
			}}
			result := executeBuildRecord(t, caller, "cancel", map[string]any{"instance": "cri-1", "repository": "crr-1", "id": "uuid-1"})
			if result.Item["build_status"] != "CANCELED" {
				t.Fatalf("item = %#v", result.Item)
			}
			if _, leaked := result.Item["status"]; leaked {
				t.Fatalf("cancel detail without Status must omit status, got %#v", result.Item)
			}
		})
	}
}

func TestACRBuildRecordCreateDetailDeclaredFieldsAbsentStaysNotFound(t *testing.T) {
	caller := &buildRecordCaller{responses: []map[string]any{
		{"BuildRecordId": "uuid-1", "Code": "success", "IsSuccess": true, "RequestId": "req-create"},
		buildRecordStatusResponse("SUCCESS", "req-status"),
		{"Code": "success", "IsSuccess": true, "RequestId": "req-detail"},
	}}
	_, err := executeBuildRecordError(t, caller, "create", map[string]any{"instance": "cri-1", "repository": "crr-1", "rule": "crbr-1"}, time.Minute)
	var appErr *ecerrors.AppError
	if !stderrors.As(err, &appErr) || appErr.Payload().Code != "NotFound" || appErr.ExitCode() != 4 {
		t.Fatalf("err = %v, want NotFound exit 4 (authoritative must not change not_found)", err)
	}
}

func TestACRBuildRecordCreateDetailNotFoundStaysNotFound(t *testing.T) {
	caller := &buildRecordCaller{
		responses: []map[string]any{
			{"BuildRecordId": "uuid-1", "Code": "success", "IsSuccess": true, "RequestId": "req-create"},
			buildRecordStatusResponse("SUCCESS", "req-status"),
		},
		errs: []error{nil, nil, ecerrors.NotFound("NotFound", "build record not found")},
	}
	_, err := executeBuildRecordError(t, caller, "create", map[string]any{"instance": "cri-1", "repository": "crr-1", "rule": "crbr-1"}, time.Minute)
	var appErr *ecerrors.AppError
	if !stderrors.As(err, &appErr) || appErr.Payload().Code != "NotFound" || appErr.ExitCode() != 4 {
		t.Fatalf("err = %v, want NotFound exit 4", err)
	}
	wantActions := []string{"CreateBuildRecordByRule", "GetRepoBuildRecordStatus", "GetRepoBuildRecord"}
	actions := appErr.Actions()
	if len(actions) != len(wantActions) {
		t.Fatalf("actions = %#v, want %v", actions, wantActions)
	}
	for index, name := range wantActions {
		if actions[index].ActionName != name {
			t.Fatalf("actions = %#v, want %v", actions, wantActions)
		}
	}
}

func TestACRBuildRecordCreateDetailServiceErrorPassesThrough(t *testing.T) {
	caller := &buildRecordCaller{
		responses: []map[string]any{
			{"BuildRecordId": "uuid-1", "Code": "success", "IsSuccess": true, "RequestId": "req-create"},
			buildRecordStatusResponse("SUCCESS", "req-status"),
		},
		errs: []error{nil, nil, ecerrors.Service("CloudAPIError", "detail failed", false)},
	}
	_, err := executeBuildRecordError(t, caller, "create", map[string]any{"instance": "cri-1", "repository": "crr-1", "rule": "crbr-1"}, time.Minute)
	var appErr *ecerrors.AppError
	if !stderrors.As(err, &appErr) || appErr.Payload().Code != "CloudAPIError" || appErr.ExitCode() != 2 {
		t.Fatalf("err = %v, want CloudAPIError exit 2", err)
	}
}

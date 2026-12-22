package acr

import (
	"context"
	stderrors "errors"
	"reflect"
	"testing"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
)

type acrArtifactSubscriptionTaskHookCaller struct {
	responses []map[string]any
	errs      []error
	requests  []map[string]any
}

func (c *acrArtifactSubscriptionTaskHookCaller) CallRaw(_ context.Context, operation string, request map[string]any) (map[string]any, error) {
	index := len(c.requests)
	c.requests = append(c.requests, request)
	if index < len(c.errs) && c.errs[index] != nil {
		return nil, c.errs[index]
	}
	if index < len(c.responses) {
		return c.responses[index], nil
	}
	return map[string]any{"RequestId": "req-empty", "TotalCount": 0, "TaskResults": []any{}}, nil
}

func artifactSubscriptionTaskResultItem(tag string, start, end any) map[string]any {
	return map[string]any{
		"Tag":           tag,
		"Status":        "COMPLETED",
		"Result":        "SUCCESS",
		"Message":       "ok",
		"NamespaceName": "ns",
		"RepoName":      "repo",
		"InstanceId":    "cri-123",
		"TaskId":        "crast-123",
		"StartTime":     start,
		"EndTime":       end,
	}
}

func TestAttachACRArtifactSubscriptionTaskResultsAggregatesPages(t *testing.T) {
	caller := &acrArtifactSubscriptionTaskHookCaller{responses: []map[string]any{
		{"RequestId": "req-1", "Code": "success", "IsSuccess": true, "TotalCount": 3, "TaskResults": []any{
			artifactSubscriptionTaskResultItem("v1", float64(1691719501000), float64(1692756630000)),
		}},
		{"RequestId": "req-2", "Code": "success", "IsSuccess": true, "TotalCount": 3, "TaskResults": []any{
			artifactSubscriptionTaskResultItem("v2", "1691719502000", "1692756630000"),
			artifactSubscriptionTaskResultItem("v3", int64(1691719503000), int64(1692756630000)),
		}},
	}}
	derived, err := attachACRArtifactSubscriptionTaskResults(context.Background(), caller, map[string]any{
		"input": map[string]any{"instance": "cri-123", "id": "crast-123"},
	})
	if err != nil {
		t.Fatalf("hook error: %v", err)
	}
	if len(caller.requests) != 2 {
		t.Fatalf("requests = %d, want 2", len(caller.requests))
	}
	for index, request := range caller.requests {
		if request["InstanceId"] != "cri-123" || request["TaskId"] != "crast-123" || request["PageNo"] != index+1 || request["PageSize"] != 100 {
			t.Fatalf("request %d = %#v", index, request)
		}
	}
	results, ok := derived["results"].([]any)
	if !ok || len(results) != 3 {
		t.Fatalf("results = %#v, want 3 entries", derived["results"])
	}
	first := results[0].(map[string]any)
	wantFirst := map[string]any{
		"tag": "v1", "status": "COMPLETED", "result": "SUCCESS", "message": "ok",
		"namespace": "ns", "repo": "repo", "instance": "cri-123", "task_id": "crast-123",
		"start_time": 1691719501000, "end_time": 1692756630000,
	}
	if !reflect.DeepEqual(first, wantFirst) {
		t.Fatalf("first result = %#v, want %#v", first, wantFirst)
	}
	if second := results[1].(map[string]any); second["start_time"] != 1691719502000 || second["tag"] != "v2" {
		t.Fatalf("string timestamps must normalize to integers: %#v", second)
	}
}

func TestAttachACRArtifactSubscriptionTaskResultsStopsOnEmptyPage(t *testing.T) {
	caller := &acrArtifactSubscriptionTaskHookCaller{responses: []map[string]any{
		{"RequestId": "req-1", "Code": "success", "IsSuccess": true, "TaskResults": []any{
			artifactSubscriptionTaskResultItem("v1", 1, 2),
		}},
		{"RequestId": "req-2", "Code": "success", "IsSuccess": true, "TaskResults": []any{}},
	}}
	derived, err := attachACRArtifactSubscriptionTaskResults(context.Background(), caller, map[string]any{
		"input": map[string]any{"instance": "cri-123", "id": "crast-123"},
	})
	if err != nil {
		t.Fatalf("hook error: %v", err)
	}
	if len(caller.requests) != 2 {
		t.Fatalf("requests = %d, want 2", len(caller.requests))
	}
	if results := derived["results"].([]any); len(results) != 1 {
		t.Fatalf("results = %#v, want 1 entry", results)
	}
}

func TestAttachACRArtifactSubscriptionTaskResultsStopsOnEmptyPageBelowTotalCount(t *testing.T) {
	caller := &acrArtifactSubscriptionTaskHookCaller{responses: []map[string]any{
		{"RequestId": "req-1", "Code": "success", "IsSuccess": true, "TotalCount": 5, "TaskResults": []any{
			artifactSubscriptionTaskResultItem("v1", 1, 2),
		}},
		{"RequestId": "req-2", "Code": "success", "IsSuccess": true, "TotalCount": 5, "TaskResults": []any{}},
	}}
	derived, err := attachACRArtifactSubscriptionTaskResults(context.Background(), caller, map[string]any{
		"input": map[string]any{"instance": "cri-123", "id": "crast-123"},
	})
	if err != nil {
		t.Fatalf("hook error: %v", err)
	}
	if len(caller.requests) != 2 {
		t.Fatalf("requests = %d, want 2", len(caller.requests))
	}
	results := derived["results"].([]any)
	if len(results) != 1 {
		t.Fatalf("results = %#v, want 1 entry", results)
	}
	if tag := results[0].(map[string]any)["tag"]; tag != "v1" {
		t.Fatalf("results[0] tag = %#v, want v1", tag)
	}
}

func TestAttachACRArtifactSubscriptionTaskResultsGuardsRepeatedPages(t *testing.T) {
	page := map[string]any{"RequestId": "req-repeat", "Code": "success", "IsSuccess": true, "TaskResults": []any{
		artifactSubscriptionTaskResultItem("v1", 1, 2),
	}}
	responses := make([]map[string]any, artifactSubscriptionTaskResultPageLimit)
	for index := range responses {
		responses[index] = page
	}
	caller := &acrArtifactSubscriptionTaskHookCaller{responses: responses}
	derived, err := attachACRArtifactSubscriptionTaskResults(context.Background(), caller, map[string]any{
		"input": map[string]any{"instance": "cri-123", "id": "crast-123"},
	})
	var appErr *ecerrors.AppError
	if !stderrors.As(err, &appErr) || appErr.Payload().Code != "IncompletePagination" || appErr.ExitCode() != 2 {
		t.Fatalf("error = %#v, want IncompletePagination exit 2", err)
	}
	if derived != nil {
		t.Fatalf("derived = %#v, want no partial result list", derived)
	}
	actions := appErr.Actions()
	if len(actions) != 1 || actions[0].ActionName != artifactSubscriptionTaskResultAPI || actions[0].RequestID != "req-repeat" {
		t.Fatalf("actions = %#v", actions)
	}
	if len(caller.requests) != artifactSubscriptionTaskResultPageLimit {
		t.Fatalf("requests = %d, want %d", len(caller.requests), artifactSubscriptionTaskResultPageLimit)
	}
	if last := caller.requests[len(caller.requests)-1]; last["PageNo"] != artifactSubscriptionTaskResultPageLimit {
		t.Fatalf("last request = %#v, want PageNo %d", last, artifactSubscriptionTaskResultPageLimit)
	}
}

func TestAttachACRArtifactSubscriptionTaskResultsPreservesDuplicatesAndOrder(t *testing.T) {
	caller := &acrArtifactSubscriptionTaskHookCaller{responses: []map[string]any{
		{"RequestId": "req-1", "Code": "success", "IsSuccess": true, "TotalCount": 5, "TaskResults": []any{
			artifactSubscriptionTaskResultItem("v2", 2, 3),
			artifactSubscriptionTaskResultItem("v1", 1, 2),
			artifactSubscriptionTaskResultItem("v2", 2, 3),
		}},
		{"RequestId": "req-2", "Code": "success", "IsSuccess": true, "TotalCount": 5, "TaskResults": []any{
			artifactSubscriptionTaskResultItem("v1", 1, 2),
			artifactSubscriptionTaskResultItem("v3", 3, 4),
		}},
	}}
	derived, err := attachACRArtifactSubscriptionTaskResults(context.Background(), caller, map[string]any{
		"input": map[string]any{"instance": "cri-123", "id": "crast-123"},
	})
	if err != nil {
		t.Fatalf("hook error: %v", err)
	}
	if len(caller.requests) != 2 {
		t.Fatalf("requests = %d, want 2", len(caller.requests))
	}
	results := derived["results"].([]any)
	wantTags := []string{"v2", "v1", "v2", "v1", "v3"}
	if len(results) != len(wantTags) {
		t.Fatalf("results = %#v, want %d entries", results, len(wantTags))
	}
	for index, want := range wantTags {
		if tag := results[index].(map[string]any)["tag"]; tag != want {
			t.Fatalf("results[%d] tag = %#v, want %s", index, tag, want)
		}
	}
}

func TestAttachACRArtifactSubscriptionTaskResultsGuardsPagination(t *testing.T) {
	items := make([]any, artifactSubscriptionTaskResultPageSize)
	for index := range items {
		items[index] = artifactSubscriptionTaskResultItem("v", 1, 2)
	}
	responses := make([]map[string]any, artifactSubscriptionTaskResultPageLimit)
	for index := range responses {
		responses[index] = map[string]any{"RequestId": "req-guard", "Code": "success", "IsSuccess": true, "TaskResults": items}
	}
	caller := &acrArtifactSubscriptionTaskHookCaller{responses: responses}
	_, err := attachACRArtifactSubscriptionTaskResults(context.Background(), caller, map[string]any{
		"input": map[string]any{"instance": "cri-123", "id": "crast-123"},
	})
	var appErr *ecerrors.AppError
	if !stderrors.As(err, &appErr) || appErr.Payload().Code != "IncompletePagination" || appErr.ExitCode() != 2 {
		t.Fatalf("error = %#v, want IncompletePagination exit 2", err)
	}
	actions := appErr.Actions()
	if len(actions) != 1 || actions[0].ActionName != artifactSubscriptionTaskResultAPI || actions[0].RequestID != "req-guard" {
		t.Fatalf("actions = %#v", actions)
	}
	if len(caller.requests) != artifactSubscriptionTaskResultPageLimit {
		t.Fatalf("requests = %d, want %d", len(caller.requests), artifactSubscriptionTaskResultPageLimit)
	}
}

func TestAttachACRArtifactSubscriptionTaskResultsFailsClosed(t *testing.T) {
	cases := []struct {
		name      string
		caller    *acrArtifactSubscriptionTaskHookCaller
		wantCode  string
		wantKind  string
		wantTimes int
	}{
		{
			name: "call failure",
			caller: &acrArtifactSubscriptionTaskHookCaller{errs: []error{
				ecerrors.Service("CloudAPIError", "denied", false, ecerrors.WithRequestID("req-err")),
			}},
			wantCode:  "CloudAPIError",
			wantKind:  "service",
			wantTimes: 1,
		},
		{
			name: "business error",
			caller: &acrArtifactSubscriptionTaskHookCaller{responses: []map[string]any{
				{"RequestId": "req-biz", "Code": "InvalidParameter", "Message": "bad task"},
			}},
			wantCode:  "CloudAPIError",
			wantKind:  "service",
			wantTimes: 1,
		},
		{
			name: "is success false",
			caller: &acrArtifactSubscriptionTaskHookCaller{responses: []map[string]any{
				{"RequestId": "req-false", "Code": "success", "IsSuccess": false, "TaskResults": []any{}},
			}},
			wantCode:  "CloudAPIError",
			wantKind:  "service",
			wantTimes: 1,
		},
		{
			name: "missing task results",
			caller: &acrArtifactSubscriptionTaskHookCaller{responses: []map[string]any{
				{"RequestId": "req-missing", "Code": "success", "IsSuccess": true},
			}},
			wantCode:  "InvalidArtifactSubscriptionTaskResponse",
			wantKind:  "service",
			wantTimes: 1,
		},
		{
			name: "unparsable task results",
			caller: &acrArtifactSubscriptionTaskHookCaller{responses: []map[string]any{
				{"RequestId": "req-bad", "Code": "success", "IsSuccess": true, "TaskResults": []any{"not-an-object"}},
			}},
			wantCode:  "InvalidArtifactSubscriptionTaskResponse",
			wantKind:  "service",
			wantTimes: 1,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := attachACRArtifactSubscriptionTaskResults(context.Background(), tc.caller, map[string]any{
				"input": map[string]any{"instance": "cri-123", "id": "crast-123"},
			})
			var appErr *ecerrors.AppError
			if !stderrors.As(err, &appErr) || appErr.Payload().Code != tc.wantCode || appErr.Payload().Kind != tc.wantKind {
				t.Fatalf("error = %#v, want %s/%s", err, tc.wantKind, tc.wantCode)
			}
			actions := appErr.Actions()
			if len(actions) != tc.wantTimes || actions[0].ActionName != artifactSubscriptionTaskResultAPI {
				t.Fatalf("actions = %#v", actions)
			}
		})
	}
}

func TestAttachACRArtifactSubscriptionTaskResultsSkipsMissingInput(t *testing.T) {
	caller := &acrArtifactSubscriptionTaskHookCaller{}
	derived, err := attachACRArtifactSubscriptionTaskResults(context.Background(), caller, map[string]any{
		"input": map[string]any{"instance": "cri-123"},
	})
	if err != nil || derived != nil || len(caller.requests) != 0 {
		t.Fatalf("derived=%#v err=%v requests=%d, want no call", derived, err, len(caller.requests))
	}
}

func TestArtifactSubscriptionTaskResultViewKeepsUnparsableTimestamps(t *testing.T) {
	view := artifactSubscriptionTaskResultView(map[string]any{
		"Tag": "latest", "StartTime": "not-a-number", "EndTime": nil,
	})
	if view["start_time"] != "not-a-number" {
		t.Fatalf("start_time = %#v, want the raw provider value", view["start_time"])
	}
	if _, exists := view["end_time"]; exists {
		t.Fatalf("nil end_time must be omitted: %#v", view)
	}
	if _, exists := view["status"]; exists {
		t.Fatalf("empty fields must be omitted: %#v", view)
	}
}

func TestAwaitACRArtifactSubscriptionTaskSettledResult(t *testing.T) {
	cases := []struct {
		name       string
		status     string
		result     string
		wantStatus string
	}{
		{"completed without result stays pending", "COMPLETED", "", "RUNNING"},
		{"completed mixed case without result stays pending", "Completed", "", "RUNNING"},
		{"completed with result is settled", "COMPLETED", "SUCCESS", "COMPLETED"},
		{"failed stays a failure terminal", "FAILED", "", "FAILED"},
		{"running is untouched", "RUNNING", "", "RUNNING"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			item := map[string]any{"id": "crast-123", "status": tc.status, "task_status": tc.status}
			if tc.result != "" {
				item["task_result"] = tc.result
			}
			derived, err := awaitACRArtifactSubscriptionTaskSettledResult(context.Background(), nil, nil, []map[string]any{item})
			if err != nil {
				t.Fatalf("hook error: %v", err)
			}
			if len(derived.Items) != 1 || derived.Items[0]["status"] != tc.wantStatus {
				t.Fatalf("status = %#v, want %s", derived.Items, tc.wantStatus)
			}
			if derived.Items[0]["task_status"] != tc.status {
				t.Fatalf("raw task_status must be preserved: %#v", derived.Items[0])
			}
		})
	}
}

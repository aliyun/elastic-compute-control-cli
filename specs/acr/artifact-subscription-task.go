package acr

import (
	"context"
	"strings"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/i18n"
	spechooks "github.com/aliyun/elastic-compute-control-cli/specs"
)

const (
	artifactSubscriptionTaskResultAPI       = "GetArtifactSubscriptionTaskResult"
	artifactSubscriptionTaskResultPageSize  = 100
	artifactSubscriptionTaskResultPageLimit = 100
)

func init() {
	spechooks.RegisterWorkflowOperation("acr", "artifact-subscription-task", "attach_task_results", attachACRArtifactSubscriptionTaskResults)
	spechooks.RegisterAfterProbe("acr", "artifact-subscription-task", "await_settled_task_result", awaitACRArtifactSubscriptionTaskSettledResult)
}

// awaitACRArtifactSubscriptionTaskSettledResult keeps the create waiter pending
// while a terminal task record has not settled yet. Live measurement (#252)
// showed GetArtifactSubscriptionTask can report TaskStatus=COMPLETED before
// TaskResult/EndTime are written, so a COMPLETED item whose task_result is still
// empty is demoted to the RUNNING pending state and polled again. FAILED stays a
// failure terminal regardless of result, and a record that never settles hits the
// waiter timeout (fail-closed, task ID preserved). Only the waiter-facing state is
// rewritten; the raw get read path is untouched. The COMPLETED comparison is
// case-insensitive so it matches the waiter engine's EqualFold target matching.
func awaitACRArtifactSubscriptionTaskSettledResult(_ context.Context, _ spechooks.OperationCaller, _ map[string]any, items []map[string]any) (spechooks.AfterProbeResult, error) {
	for _, item := range items {
		if strings.EqualFold(stringValue(item["status"]), "COMPLETED") && stringValue(item["task_result"]) == "" {
			item["status"] = "RUNNING"
		}
	}
	return spechooks.AfterProbeResult{Items: items}, nil
}

// attachACRArtifactSubscriptionTaskResults aggregates every per-tag result page
// of one subscription task. The declarative probe schema cannot express the
// cross-page loop behind --with-results, so the pages are collected here. An
// empty page or reaching TotalCount ends the scan; exhausting the page guard
// fails closed with IncompletePagination instead of returning a partial list.
func attachACRArtifactSubscriptionTaskResults(ctx context.Context, caller spechooks.OperationCaller, state map[string]any) (map[string]any, error) {
	input, _ := state["input"].(map[string]any)
	instance := stringValue(input["instance"])
	taskID := stringValue(input["id"])
	if instance == "" || taskID == "" {
		return nil, nil
	}
	results := make([]any, 0)
	for page := 1; ; page++ {
		response, err := caller.CallRaw(ctx, artifactSubscriptionTaskResultAPI, map[string]any{
			"InstanceId": instance,
			"TaskId":     taskID,
			"PageNo":     page,
			"PageSize":   artifactSubscriptionTaskResultPageSize,
		})
		if err != nil {
			return nil, ecerrors.WithActions(err, []ecerrors.Action{ecerrors.ActionFromError(artifactSubscriptionTaskResultAPI, err)})
		}
		requestID := stringValue(response["RequestId"])
		if err := chartQueryError(response); err != nil {
			return nil, ecerrors.WithActions(err, []ecerrors.Action{{ActionName: artifactSubscriptionTaskResultAPI, RequestID: requestID}})
		}
		rawItems, present := response["TaskResults"]
		if !present || rawItems == nil {
			return nil, invalidArtifactSubscriptionTaskResponse(response)
		}
		items, ok := chartResponseItems(rawItems)
		if !ok {
			return nil, invalidArtifactSubscriptionTaskResponse(response)
		}
		for _, item := range items {
			results = append(results, artifactSubscriptionTaskResultView(item))
		}
		if total, ok := parseChartCount(response["TotalCount"]); ok && len(results) >= total {
			break
		}
		if len(items) == 0 {
			break
		}
		if page >= artifactSubscriptionTaskResultPageLimit {
			err := ecerrors.Service("IncompletePagination", i18n.NewLocalizer("en").Message("IncompletePagination"), false, ecerrors.WithRequestID(requestID))
			return nil, ecerrors.WithActions(err, []ecerrors.Action{{ActionName: artifactSubscriptionTaskResultAPI, RequestID: requestID}})
		}
	}
	return map[string]any{"results": results}, nil
}

func artifactSubscriptionTaskResultView(item map[string]any) map[string]any {
	view := map[string]any{}
	for key, source := range map[string]string{
		"tag":       "Tag",
		"status":    "Status",
		"result":    "Result",
		"message":   "Message",
		"namespace": "NamespaceName",
		"repo":      "RepoName",
		"instance":  "InstanceId",
		"task_id":   "TaskId",
	} {
		if value := stringValue(item[source]); value != "" {
			view[key] = value
		}
	}
	for key, source := range map[string]string{"start_time": "StartTime", "end_time": "EndTime"} {
		raw, present := item[source]
		if !present || raw == nil {
			continue
		}
		if count, ok := parseChartCount(raw); ok {
			view[key] = count
			continue
		}
		if value := stringValue(raw); value != "" {
			view[key] = value
		}
	}
	return view
}

func invalidArtifactSubscriptionTaskResponse(response map[string]any) error {
	err := ecerrors.Service("InvalidArtifactSubscriptionTaskResponse",
		i18n.NewLocalizer("en").Message("InvalidArtifactSubscriptionTaskResponse"), false,
		ecerrors.WithRequestID(stringValue(response["RequestId"])))
	return ecerrors.WithActions(err, []ecerrors.Action{{ActionName: artifactSubscriptionTaskResultAPI, RequestID: stringValue(response["RequestId"])}})
}

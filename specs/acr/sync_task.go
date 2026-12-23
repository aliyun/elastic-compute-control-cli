package acr

import (
	"context"
	"strings"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/i18n"
	spechooks "github.com/aliyun/elastic-compute-control-cli/specs"
)

func init() {
	spechooks.RegisterBeforeOperation("acr", "sync-task", "validate_sync_task_create", validateACRSyncTaskCreate)
	spechooks.RegisterAfterProbe("acr", "sync-task", "mark_sync_task_settled", markACRSyncTaskSettled)
	spechooks.RegisterFieldMapper("acr", "sync-task", "total_count", normalizeACRSyncTaskTotalCount)
}

// validateACRSyncTaskCreate rejects a manual create request whose five target
// parameters are not all present. The spec schema cannot express "required
// when --rule is absent", so this value-conditional check runs before the
// CreateRepoSyncTask request is sent.
func validateACRSyncTaskCreate(_ context.Context, _ spechooks.OperationCaller, request map[string]any) (map[string]any, error) {
	if stringValue(request["SyncRuleId"]) != "" {
		return request, nil
	}
	for _, target := range []struct {
		parameter string
		flag      string
	}{
		{parameter: "TargetRegionId", flag: "--target-region"},
		{parameter: "TargetInstanceId", flag: "--target-instance"},
		{parameter: "TargetNamespace", flag: "--target-namespace"},
		{parameter: "TargetRepoName", flag: "--target-repo"},
		{parameter: "TargetTag", flag: "--target-tag"},
	} {
		if stringValue(request[target.parameter]) == "" {
			return nil, ecerrors.Client("SyncTaskManualTargetRequired",
				i18n.NewLocalizer("en").MessageData("SyncTaskManualTargetRequired", map[string]any{"Flag": target.flag}),
				ecerrors.WithField(target.flag))
		}
	}
	return request, nil
}

// markACRSyncTaskSettled derives the positive terminal indicator the waiter
// schema cannot express as an any-of match: only SUCCESS, ERROR, and CANCELED
// (case-insensitive) settle the create wait. Every other status, including
// undocumented intermediate states such as RECORDED and SECOND_PHASE, keeps
// settled false so the waiter keeps polling (fail-closed). The hook runs only
// on the waiter-only wait_status probe, so the derived field never reaches
// command output.
func markACRSyncTaskSettled(_ context.Context, _ spechooks.OperationCaller, _ map[string]any, items []map[string]any) (spechooks.AfterProbeResult, error) {
	normalized := make([]map[string]any, 0, len(items))
	for _, item := range items {
		view := make(map[string]any, len(item)+1)
		for key, value := range item {
			view[key] = value
		}
		view["settled"] = acrSyncTaskSettled(stringValue(item["status"]))
		normalized = append(normalized, view)
	}
	return spechooks.AfterProbeResult{Items: normalized, Filtered: true}, nil
}

func acrSyncTaskSettled(status string) string {
	switch strings.ToUpper(strings.TrimSpace(status)) {
	case "SUCCESS", "ERROR", "CANCELED":
		return "true"
	default:
		return "false"
	}
}

// normalizeACRSyncTaskTotalCount accepts the documented string TotalCount as
// well as a numeric one and keeps zero. A missing or unparsable count becomes
// nil so the list output omits total instead of substituting the page length.
func normalizeACRSyncTaskTotalCount(value any) any {
	count, ok := parseRepositoryTagCount(value)
	if !ok || count < 0 {
		return nil
	}
	return count
}

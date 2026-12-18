package acr

import (
	"context"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/i18n"
	spechooks "github.com/aliyun/elastic-compute-control-cli/specs"
)

func init() {
	spechooks.RegisterBeforeOperation("acr", "sync-task", "validate_sync_task_create", validateACRSyncTaskCreate)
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

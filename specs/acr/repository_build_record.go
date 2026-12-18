package acr

import (
	"context"
	"strings"

	spechooks "github.com/aliyun/elastic-compute-control-cli/specs"
)

func init() {
	spechooks.RegisterAfterProbe("acr", "build-record", "normalize_build_record_wait_status", normalizeACRBuildRecordWaitStatus)
}

// normalizeACRBuildRecordWaitStatus derives the waiter view the spec schema
// cannot express: GetRepoBuildRecordStatus reports BuildStatus, while the
// waiter engine matches the generic status field. SUCCESS, FAILED, and
// CANCELED all count as terminal so a finished build is reported as the
// resource state instead of failing the operation. The original BuildStatus
// is preserved as build_status for the final readback merge.
func normalizeACRBuildRecordWaitStatus(_ context.Context, _ spechooks.OperationCaller, _ map[string]any, items []map[string]any) (spechooks.AfterProbeResult, error) {
	normalized := make([]map[string]any, 0, len(items))
	for _, item := range items {
		view := make(map[string]any, len(item)+1)
		for key, value := range item {
			view[key] = value
		}
		view["status"] = acrBuildRecordWaitState(stringValue(item["build_status"]))
		normalized = append(normalized, view)
	}
	return spechooks.AfterProbeResult{Items: normalized, Filtered: true}, nil
}

func acrBuildRecordWaitState(buildStatus string) string {
	trimmed := strings.TrimSpace(buildStatus)
	switch strings.ToUpper(trimmed) {
	case "SUCCESS", "FAILED", "CANCELED":
		return "terminal"
	case "":
		return ""
	default:
		return strings.ToLower(trimmed)
	}
}

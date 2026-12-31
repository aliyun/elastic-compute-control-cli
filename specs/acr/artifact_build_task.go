package acr

import (
	"context"
	"strings"

	spechooks "github.com/aliyun/elastic-compute-control-cli/specs"
)

func init() {
	spechooks.RegisterAfterProbe("acr", "artifact-build-task", "normalize_artifact_build_task_wait_status", normalizeACRArtifactBuildTaskWaitStatus)
}

// normalizeACRArtifactBuildTaskWaitStatus derives the waiter view the spec
// schema cannot express: the waiter engine matches the generic status field
// against the single target "terminal" with strings.EqualFold, while cancel
// waits for TaskStatus to reach a contract terminal state. SUCCESS, FAILED and
// the live-observed post-cancel terminal CANCELED (case-insensitive, trimmed)
// map to terminal; PENDING/BUILDING keep waiting as lowercase active states and
// empty/missing statuses stay empty.
// Any other non-empty status maps to the diagnostic token
// "observed:<trimmed value>", which can never case-fold equal the target, so
// unknown values (including provider variants of "terminal" itself) keep
// waiting until timeout instead of being mistaken for success. The hook is
// attached to the waiter-only probe so the derived value never reaches the
// get/cancel view; the readback keeps reporting the provider TaskStatus
// verbatim.
func normalizeACRArtifactBuildTaskWaitStatus(_ context.Context, _ spechooks.OperationCaller, _ map[string]any, items []map[string]any) (spechooks.AfterProbeResult, error) {
	normalized := make([]map[string]any, 0, len(items))
	for _, item := range items {
		view := make(map[string]any, len(item))
		for key, value := range item {
			view[key] = value
		}
		view["status"] = acrArtifactBuildTaskWaitState(stringValue(item["status"]))
		normalized = append(normalized, view)
	}
	return spechooks.AfterProbeResult{Items: normalized, Filtered: true}, nil
}

func acrArtifactBuildTaskWaitState(taskStatus string) string {
	trimmed := strings.TrimSpace(taskStatus)
	switch strings.ToUpper(trimmed) {
	case "":
		return ""
	case "PENDING", "BUILDING":
		return strings.ToLower(trimmed)
	case "SUCCESS", "FAILED", "CANCELED":
		return "terminal"
	default:
		return "observed:" + trimmed
	}
}

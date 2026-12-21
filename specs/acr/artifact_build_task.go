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
// against one target, while cancel waits for TaskStatus to leave the active
// states PENDING/BUILDING. Every other non-empty status is reported as
// terminal, including the terminal state the provider reports after a cancel
// (the documented enum only lists SUCCESS/FAILED). The hook is attached to the
// waiter-only probe so the derived value never reaches the get/cancel view;
// the readback keeps reporting the provider TaskStatus verbatim.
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
	default:
		return "terminal"
	}
}

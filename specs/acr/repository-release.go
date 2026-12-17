package acr

import (
	"context"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/i18n"
	spechooks "github.com/aliyun/elastic-compute-control-cli/specs"
)

func init() {
	spechooks.RegisterBeforeOperation("acr", "release", "ensure_chart_release_present", ensureChartReleasePresent)
	spechooks.RegisterWorkflowHook("acr", "release", "find_chart_release", findACRChartRelease)
	spechooks.RegisterFieldMapper("acr", "release", "size", normalizeReleaseSize)
}

func ensureChartReleasePresent(ctx context.Context, caller spechooks.OperationCaller, request map[string]any) (map[string]any, error) {
	force, _ := request["Force"].(bool)
	resolved := make(map[string]any, len(request))
	for key, value := range request {
		if key != "Force" {
			resolved[key] = value
		}
	}
	if force {
		return resolved, nil
	}
	instance := stringValue(resolved["InstanceId"])
	namespace := stringValue(resolved["RepoNamespaceName"])
	name := stringValue(resolved["RepoName"])
	chart := stringValue(resolved["Chart"])
	release := stringValue(resolved["Release"])
	baseQuery := map[string]any{
		"InstanceId":        instance,
		"RepoNamespaceName": namespace,
		"RepoName":          name,
		"Chart":             chart,
	}
	item, requestID, guardExhausted, err := scanChartReleasePages(ctx, caller, baseQuery, chart, release, false)
	if err != nil {
		return nil, err
	}
	if item != nil {
		return resolved, nil
	}
	if guardExhausted {
		err := ecerrors.Service("IncompletePagination", i18n.NewLocalizer("en").Message("IncompletePagination"), false, ecerrors.WithRequestID(requestID))
		return nil, ecerrors.WithActions(err, []ecerrors.Action{{ActionName: "ListChartRelease", RequestID: requestID}})
	}
	err = ecerrors.NotFound("NotFound", i18n.NewLocalizer("en").Message("NotFound"), ecerrors.WithRequestID(requestID))
	return nil, ecerrors.WithActions(err, []ecerrors.Action{{ActionName: "ListChartRelease", RequestID: requestID}})
}

// findACRChartRelease derives the readback the spec schema cannot express: an
// exact client-side (chart, release) tuple match within the owning repository.
// The server may ignore the Chart filter, so another chart's same version must
// not block the absent verdict. A miss after an exhausted scan yields an empty
// result so the hook waiter applies absent semantics.
func findACRChartRelease(ctx context.Context, caller spechooks.OperationCaller, input map[string]any, ids []string) (spechooks.WorkflowHookResult, error) {
	release := ""
	if len(ids) > 0 {
		release = stringValue(ids[0])
	}
	if release == "" {
		return spechooks.WorkflowHookResult{}, nil
	}
	chart := stringValue(input["chart"])
	baseQuery := map[string]any{
		"InstanceId":        stringValue(input["instance"]),
		"RepoNamespaceName": stringValue(input["namespace"]),
		"RepoName":          stringValue(input["repository"]),
		"Chart":             chart,
	}
	item, requestID, guardExhausted, err := scanChartReleasePages(ctx, caller, baseQuery, chart, release, true)
	if err != nil {
		return spechooks.WorkflowHookResult{}, err
	}
	if item != nil {
		return spechooks.WorkflowHookResult{
			Items:     []map[string]any{chartReleaseView(item)},
			RequestID: requestID,
		}, nil
	}
	if guardExhausted {
		err := ecerrors.Service("IncompletePagination", i18n.NewLocalizer("en").Message("IncompletePagination"), false, ecerrors.WithRequestID(requestID))
		return spechooks.WorkflowHookResult{}, ecerrors.WithActions(err, []ecerrors.Action{{ActionName: "ListChartRelease", RequestID: requestID}})
	}
	return spechooks.WorkflowHookResult{}, nil
}

func scanChartReleasePages(ctx context.Context, caller spechooks.OperationCaller, baseQuery map[string]any, chart, release string, stopOnShortPage bool) (map[string]any, string, bool, error) {
	limit := maxChartGuardPages
	requestID := ""
	for page := 1; ; page++ {
		query := make(map[string]any, len(baseQuery)+2)
		for key, value := range baseQuery {
			query[key] = value
		}
		query["PageNo"] = page
		query["PageSize"] = chartGuardPageSize
		response, err := caller.CallRaw(ctx, "ListChartRelease", query)
		if err != nil {
			return nil, "", false, ecerrors.WithActions(err, []ecerrors.Action{ecerrors.ActionFromError("ListChartRelease", err)})
		}
		requestID = stringValue(response["RequestId"])
		if err := chartQueryError(response); err != nil {
			return nil, "", false, ecerrors.WithActions(err, []ecerrors.Action{{ActionName: "ListChartRelease", RequestID: requestID}})
		}
		rawItems, present := response["ChartReleases"]
		if !present || rawItems == nil {
			return nil, "", false, ecerrors.WithActions(invalidChartResponse(response), []ecerrors.Action{{ActionName: "ListChartRelease", RequestID: requestID}})
		}
		items, ok := chartResponseItems(rawItems)
		if !ok {
			return nil, "", false, ecerrors.WithActions(invalidChartResponse(response), []ecerrors.Action{{ActionName: "ListChartRelease", RequestID: requestID}})
		}
		if page == 1 {
			if total, ok := parseChartCount(response["TotalCount"]); ok && total > 0 {
				expected := (total + chartGuardPageSize - 1) / chartGuardPageSize
				if expected+chartGuardPageMargin < limit {
					limit = expected + chartGuardPageMargin
				}
			}
		}
		for _, item := range items {
			if stringValue(item["Chart"]) == chart && stringValue(item["Release"]) == release {
				return item, requestID, false, nil
			}
		}
		if len(items) == 0 || (stopOnShortPage && len(items) < chartGuardPageSize) {
			return nil, requestID, false, nil
		}
		if page >= limit {
			return nil, requestID, true, nil
		}
	}
}

func chartReleaseView(item map[string]any) map[string]any {
	view := map[string]any{
		"id":      stringValue(item["Release"]),
		"chart":   stringValue(item["Chart"]),
		"release": stringValue(item["Release"]),
	}
	for key, source := range map[string]string{
		"repo_id":  "RepoId",
		"instance": "InstanceId",
		"status":   "Status",
	} {
		if value := stringValue(item[source]); value != "" {
			view[key] = value
		}
	}
	if size, ok := item["Size"]; ok {
		view["size"] = normalizeReleaseSize(size)
	}
	if modified, ok := item["ModifiedTime"]; ok {
		view["modified_time"] = modified
	}
	return view
}

func normalizeReleaseSize(value any) any {
	if count, ok := parseChartCount(value); ok {
		return count
	}
	return value
}

package acr

import (
	"context"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/i18n"
	spechooks "github.com/aliyun/elastic-compute-control-cli/specs"
)

func init() {
	spechooks.RegisterBeforeOperation("acr", "release", "ensure_chart_release_present", ensureChartReleasePresent)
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
			return nil, ecerrors.WithActions(err, []ecerrors.Action{ecerrors.ActionFromError("ListChartRelease", err)})
		}
		requestID = stringValue(response["RequestId"])
		if err := chartQueryError(response); err != nil {
			return nil, ecerrors.WithActions(err, []ecerrors.Action{{ActionName: "ListChartRelease", RequestID: requestID}})
		}
		rawItems, present := response["ChartReleases"]
		if !present || rawItems == nil {
			return nil, ecerrors.WithActions(invalidChartResponse(response), []ecerrors.Action{{ActionName: "ListChartRelease", RequestID: requestID}})
		}
		items, ok := chartResponseItems(rawItems)
		if !ok {
			return nil, ecerrors.WithActions(invalidChartResponse(response), []ecerrors.Action{{ActionName: "ListChartRelease", RequestID: requestID}})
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
				return resolved, nil
			}
		}
		if len(items) == 0 || page >= limit {
			break
		}
	}
	err := ecerrors.NotFound("NotFound", i18n.NewLocalizer("en").Message("NotFound"), ecerrors.WithRequestID(requestID))
	return nil, ecerrors.WithActions(err, []ecerrors.Action{{ActionName: "ListChartRelease", RequestID: requestID}})
}

func normalizeReleaseSize(value any) any {
	if count, ok := parseChartCount(value); ok {
		return count
	}
	return value
}

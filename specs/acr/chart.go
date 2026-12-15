package acr

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/i18n"
	spechooks "github.com/aliyun/elastic-compute-control-cli/specs"
)

func init() {
	spechooks.RegisterBeforeOperation("acr", "chart", "validate_chart_type_params", validateChartTypeParams)
	spechooks.RegisterBeforeOperation("acr", "chart", "ensure_chart_namespace_empty", ensureChartNamespaceEmpty)
	spechooks.RegisterBeforeOperation("acr", "chart", "ensure_chart_repository_empty", ensureChartRepositoryEmpty)
}

var chartNamespaceOnlyFields = map[string]string{
	"AutoCreateRepo":  "--auto-create-repo",
	"DefaultRepoType": "--default-repo-type",
}

var chartRepositoryOnlyFields = map[string]string{
	"RepoNamespaceName": "--namespace",
	"RepoType":          "--repo-type",
	"Summary":           "--summary",
}

func validateChartTypeParams(_ context.Context, _ spechooks.OperationCaller, request map[string]any) (map[string]any, error) {
	chartType := strings.ToLower(stringValue(request["ChartType"]))
	resolved := make(map[string]any, len(request))
	for key, value := range request {
		if key != "ChartType" {
			resolved[key] = value
		}
	}
	var incompatible map[string]string
	switch chartType {
	case "namespace":
		incompatible = chartRepositoryOnlyFields
	case "repository":
		incompatible = chartNamespaceOnlyFields
	default:
		return nil, ecerrors.Client("InvalidParameter", i18n.NewLocalizer("en").Message("InvalidParameter"), ecerrors.WithField("chart-type"))
	}
	for field, flag := range incompatible {
		if _, ok := resolved[field]; ok {
			return nil, ecerrors.Client("ChartTypeIncompatibleField",
				i18n.NewLocalizer("en").MessageData("ChartTypeIncompatibleField", map[string]any{"Field": flag}),
				ecerrors.WithField(flag))
		}
	}
	return resolved, nil
}

const (
	chartGuardPageSize   = 100
	maxChartGuardPages   = 100
	chartGuardPageMargin = 2
)

const chartNamespaceAbsentCode = "CHART_NAMESPACE_NOT_EXIST"

func ensureChartNamespaceEmpty(ctx context.Context, caller spechooks.OperationCaller, request map[string]any) (map[string]any, error) {
	instance := stringValue(request["InstanceId"])
	namespace := stringValue(request["NamespaceName"])
	baseQuery := map[string]any{
		"InstanceId":        instance,
		"RepoNamespaceName": namespace,
	}
	inScope := func(item map[string]any) bool {
		return stringValue(item["InstanceId"]) == instance && stringValue(item["RepoNamespaceName"]) == namespace
	}
	result, err := ensureChartCollectionEmpty(ctx, caller, request, "ListChartRepository", "Repositories", baseQuery, inScope)
	if err != nil {
		if action := ecerrors.ActionFromError("ListChartRepository", err); action.Code == chartNamespaceAbsentCode {
			return nil, ecerrors.WithActions(
				ecerrors.NotFound("NotFound", "resource not found",
					ecerrors.WithRequestID(action.RequestID),
					ecerrors.WithRawCause(action.Code, action.Message)),
				[]ecerrors.Action{action})
		}
	}
	return result, err
}

func ensureChartRepositoryEmpty(ctx context.Context, caller spechooks.OperationCaller, request map[string]any) (map[string]any, error) {
	instance := stringValue(request["InstanceId"])
	namespace := stringValue(request["RepoNamespaceName"])
	name := stringValue(request["RepoName"])
	repoResponse, err := caller.CallRaw(ctx, "GetChartRepository", map[string]any{
		"InstanceId":        instance,
		"RepoNamespaceName": namespace,
		"RepoName":          name,
	})
	if err != nil {
		return nil, ecerrors.WithActions(err, []ecerrors.Action{ecerrors.ActionFromError("GetChartRepository", err)})
	}
	if err := chartQueryError(repoResponse); err != nil {
		return nil, ecerrors.WithActions(err, []ecerrors.Action{{ActionName: "GetChartRepository", RequestID: stringValue(repoResponse["RequestId"])}})
	}
	repoID := stringValue(repoResponse["RepoId"])
	if repoID == "" {
		return nil, invalidChartResponse(repoResponse)
	}
	baseQuery := map[string]any{
		"InstanceId":        instance,
		"RepoNamespaceName": namespace,
		"RepoName":          name,
	}
	inScope := func(item map[string]any) bool {
		return stringValue(item["RepoId"]) == repoID
	}
	return ensureChartCollectionEmpty(ctx, caller, request, "ListChartRelease", "ChartReleases", baseQuery, inScope)
}

func ensureChartCollectionEmpty(ctx context.Context, caller spechooks.OperationCaller, request map[string]any, listAPI, itemsKey string, baseQuery map[string]any, inScope func(map[string]any) bool) (map[string]any, error) {
	limit := maxChartGuardPages
	for page := 1; ; page++ {
		query := make(map[string]any, len(baseQuery)+2)
		for key, value := range baseQuery {
			query[key] = value
		}
		query["PageNo"] = page
		query["PageSize"] = chartGuardPageSize
		response, err := caller.CallRaw(ctx, listAPI, query)
		if err != nil {
			return nil, ecerrors.WithActions(err, []ecerrors.Action{ecerrors.ActionFromError(listAPI, err)})
		}
		requestID := stringValue(response["RequestId"])
		if err := chartQueryError(response); err != nil {
			return nil, ecerrors.WithActions(err, []ecerrors.Action{{ActionName: listAPI, RequestID: requestID}})
		}
		rawItems, present := response[itemsKey]
		if !present || rawItems == nil {
			return nil, ecerrors.WithActions(invalidChartResponse(response), []ecerrors.Action{{ActionName: listAPI, RequestID: requestID}})
		}
		items, ok := chartResponseItems(rawItems)
		if !ok {
			return nil, ecerrors.WithActions(invalidChartResponse(response), []ecerrors.Action{{ActionName: listAPI, RequestID: requestID}})
		}
		if page == 1 {
			if total, ok := parseChartCount(response["TotalCount"]); ok && total > 0 {
				expected := (total + chartGuardPageSize - 1) / chartGuardPageSize
				if expected+chartGuardPageMargin < limit {
					limit = expected + chartGuardPageMargin
				}
			}
		}
		if len(items) == 0 {
			return request, nil
		}
		for _, item := range items {
			if inScope(item) {
				err := ecerrors.Service("DependencyViolation", i18n.NewLocalizer("en").Message("DependencyViolation"), false, ecerrors.WithRequestID(requestID))
				return nil, ecerrors.WithActions(err, []ecerrors.Action{{ActionName: listAPI, RequestID: requestID}})
			}
		}
		if page >= limit {
			err := ecerrors.Service("IncompletePagination", i18n.NewLocalizer("en").Message("IncompletePagination"), false, ecerrors.WithRequestID(requestID))
			return nil, ecerrors.WithActions(err, []ecerrors.Action{{ActionName: listAPI, RequestID: requestID}})
		}
	}
}

func chartQueryError(response map[string]any) error {
	requestID := stringValue(response["RequestId"])
	if rawCode, ok := response["Code"]; ok {
		code := strings.TrimSpace(fmt.Sprint(rawCode))
		switch strings.ToLower(code) {
		case "", "0", "200", "ok", "success", "successful":
		default:
			message := strings.TrimSpace(fmt.Sprint(response["Message"]))
			if message == "" || message == "<nil>" {
				message = i18n.NewLocalizer("en").Message("CloudAPIError")
			}
			return ecerrors.Service("CloudAPIError", message, false,
				ecerrors.WithRequestID(requestID), ecerrors.WithRawCause(code, message))
		}
	}
	if isSuccess, ok := response["IsSuccess"].(bool); ok && !isSuccess {
		return ecerrors.Service("CloudAPIError", i18n.NewLocalizer("en").Message("CloudAPIError"), false,
			ecerrors.WithRequestID(requestID))
	}
	return nil
}

func chartResponseItems(raw any) ([]map[string]any, bool) {
	switch typed := raw.(type) {
	case []any:
		items := make([]map[string]any, 0, len(typed))
		for _, entry := range typed {
			item, ok := entry.(map[string]any)
			if !ok {
				return nil, false
			}
			items = append(items, item)
		}
		return items, true
	case []map[string]any:
		return typed, true
	default:
		return nil, false
	}
}

func parseChartCount(value any) (int, bool) {
	switch typed := value.(type) {
	case int:
		return typed, true
	case int64:
		return int(typed), true
	case float64:
		count := int(typed)
		return count, float64(count) == typed
	case string:
		count, err := strconv.Atoi(strings.TrimSpace(typed))
		return count, err == nil
	default:
		return 0, false
	}
}

func invalidChartResponse(response map[string]any) error {
	return ecerrors.Service("InvalidChartResponse", i18n.NewLocalizer("en").Message("InvalidChartResponse"), false,
		ecerrors.WithRequestID(stringValue(response["RequestId"])))
}

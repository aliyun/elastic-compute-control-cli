package acr

import (
	"context"
	"encoding/json"
	"strconv"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/i18n"
	spechooks "github.com/aliyun/elastic-compute-control-cli/specs"
)

func init() {
	spechooks.RegisterBeforeOperation("acr", "privatelink-endpoint-service", "ensure_privatelink_endpoint_service_empty", ensureACRPrivateLinkEndpointServiceEmpty)
}

func ensureACRPrivateLinkEndpointServiceEmpty(ctx context.Context, caller spechooks.OperationCaller, request map[string]any) (map[string]any, error) {
	response, err := caller.CallRaw(ctx, "ListPrivateLinkEndpoints", map[string]any{
		"InstanceId": request["InstanceId"],
		"ServiceId":  request["ServiceId"],
		"MaxResults": 1,
	})
	if err != nil {
		return nil, ecerrors.WithActions(err, []ecerrors.Action{ecerrors.ActionFromError("ListPrivateLinkEndpoints", err)})
	}
	requestID, _ := response["RequestId"].(string)
	if !acrPrivateLinkEndpointListProvesEmpty(response) {
		messageID := "ACRPrivateLinkEndpointEmptyUnverified"
		if acrPrivateLinkEndpointListProvesDependency(response) {
			messageID = "DependencyViolation"
		}
		err := ecerrors.Service("DependencyViolation", i18n.NewLocalizer("en").Message(messageID), false, ecerrors.WithRequestID(requestID))
		return nil, ecerrors.WithActions(err, []ecerrors.Action{{ActionName: "ListPrivateLinkEndpoints", RequestID: requestID}})
	}
	return request, nil
}

func acrPrivateLinkEndpointListProvesDependency(response map[string]any) bool {
	if total, ok := acrPrivateLinkEndpointCount(response["TotalCount"]); ok && total > 0 {
		return true
	}
	value, present := response["Endpoints"]
	if !present {
		return false
	}
	switch typed := value.(type) {
	case []any:
		return len(typed) > 0
	case []map[string]any:
		return len(typed) > 0
	default:
		return false
	}
}

func acrPrivateLinkEndpointListProvesEmpty(response map[string]any) bool {
	total, ok := acrPrivateLinkEndpointCount(response["TotalCount"])
	if !ok || total != 0 {
		return false
	}
	if value, present := response["Endpoints"]; present {
		switch typed := value.(type) {
		case []any:
			if len(typed) != 0 {
				return false
			}
		case []map[string]any:
			if len(typed) != 0 {
				return false
			}
		default:
			return false
		}
	}
	if value, present := response["NextToken"]; present {
		token, ok := value.(string)
		if !ok || token != "" {
			return false
		}
	}
	return true
}

func acrPrivateLinkEndpointCount(value any) (int64, bool) {
	switch typed := value.(type) {
	case int:
		return int64(typed), typed >= 0
	case int64:
		return typed, typed >= 0
	case float64:
		count := int64(typed)
		return count, count >= 0 && float64(count) == typed
	case json.Number:
		count, err := typed.Int64()
		return count, err == nil && count >= 0
	case string:
		count, err := strconv.ParseInt(typed, 10, 64)
		return count, err == nil && count >= 0
	default:
		return 0, false
	}
}

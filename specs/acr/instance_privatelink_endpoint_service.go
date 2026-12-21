package acr

import (
	"context"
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
	if total := acrPrivateLinkEndpointCount(response["TotalCount"]); total > 0 {
		err := ecerrors.Service("DependencyViolation", i18n.NewLocalizer("en").Message("DependencyViolation"), false, ecerrors.WithRequestID(requestID))
		return nil, ecerrors.WithActions(err, []ecerrors.Action{{ActionName: "ListPrivateLinkEndpoints", RequestID: requestID}})
	}
	return request, nil
}

func acrPrivateLinkEndpointCount(value any) int {
	switch typed := value.(type) {
	case int:
		return typed
	case int64:
		return int(typed)
	case float64:
		return int(typed)
	case string:
		parsed, _ := strconv.Atoi(typed)
		return parsed
	default:
		return 0
	}
}

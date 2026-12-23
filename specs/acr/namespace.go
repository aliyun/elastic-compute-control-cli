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
	spechooks.RegisterBeforeOperation("acr", "namespace", "normalize_default_repo_configuration", normalizeACRDefaultRepoConfiguration)
	spechooks.RegisterBeforeOperation("acr", "namespace", "ensure_namespace_empty", ensureACRNamespaceEmpty)
}

var acrDefaultRepoConfigurationKeys = map[string]string{
	"repo_type":                      "RepoType",
	"tag_immutability":               "TagImmutability",
	"artifact_build_rule_parameters": "ArtifactBuildRuleParameters",
}

var acrArtifactBuildRuleParametersKeys = map[string]string{
	"image_index_only": "ImageIndexOnly",
}

func normalizeACRDefaultRepoConfiguration(_ context.Context, _ spechooks.OperationCaller, request map[string]any) (map[string]any, error) {
	config, ok := request["DefaultRepoConfiguration"].(map[string]any)
	if !ok {
		return request, nil
	}
	resolved := make(map[string]any, len(request))
	for key, value := range request {
		resolved[key] = value
	}
	resolved["DefaultRepoConfiguration"] = normalizeACRDefaultRepoConfigurationMembers(config)
	return resolved, nil
}

func normalizeACRDefaultRepoConfigurationMembers(config map[string]any) map[string]any {
	normalized := make(map[string]any, len(config))
	for key, value := range config {
		name, known := acrDefaultRepoConfigurationKeys[key]
		if !known {
			normalized[key] = value
			continue
		}
		if name == "ArtifactBuildRuleParameters" {
			if nested, ok := value.(map[string]any); ok {
				normalized[name] = normalizeACRArtifactBuildRuleParameters(nested)
				continue
			}
		}
		normalized[name] = value
	}
	return normalized
}

func normalizeACRArtifactBuildRuleParameters(parameters map[string]any) map[string]any {
	normalized := make(map[string]any, len(parameters))
	for key, value := range parameters {
		if name, known := acrArtifactBuildRuleParametersKeys[key]; known {
			normalized[name] = value
			continue
		}
		normalized[key] = value
	}
	return normalized
}

func ensureACRNamespaceEmpty(ctx context.Context, caller spechooks.OperationCaller, request map[string]any) (map[string]any, error) {
	response, err := caller.CallRaw(ctx, "ListRepository", map[string]any{
		"InstanceId":        request["InstanceId"],
		"RepoNamespaceName": request["NamespaceName"],
		"PageSize":          1,
	})
	if err != nil {
		return nil, ecerrors.WithActions(err, []ecerrors.Action{ecerrors.ActionFromError("ListRepository", err)})
	}
	requestID, _ := response["RequestId"].(string)
	if !acrNamespaceListProvesEmpty(response) {
		err := ecerrors.Service("DependencyViolation", i18n.NewLocalizer("en").Message("DependencyViolation"), false, ecerrors.WithRequestID(requestID))
		return nil, ecerrors.WithActions(err, []ecerrors.Action{{ActionName: "ListRepository", RequestID: requestID}})
	}
	return request, nil
}

func acrNamespaceListProvesEmpty(response map[string]any) bool {
	total, ok := acrNamespaceRepositoryCount(response["TotalCount"])
	if !ok || total != 0 {
		return false
	}
	if value, present := response["Repositories"]; present {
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

func acrNamespaceRepositoryCount(value any) (int64, bool) {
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

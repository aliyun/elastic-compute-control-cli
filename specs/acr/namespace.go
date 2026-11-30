package acr

import (
	"context"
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
	if total := acrNamespaceRepositoryCount(response["TotalCount"]); total > 0 {
		err := ecerrors.Service("DependencyViolation", i18n.NewLocalizer("en").Message("DependencyViolation"), false, ecerrors.WithRequestID(requestID))
		return nil, ecerrors.WithActions(err, []ecerrors.Action{{ActionName: "ListRepository", RequestID: requestID}})
	}
	return request, nil
}

func acrNamespaceRepositoryCount(value any) int {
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

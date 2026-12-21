package acr

import (
	"context"

	spechooks "github.com/aliyun/elastic-compute-control-cli/specs"
)

func init() {
	spechooks.RegisterBeforeOperation("acr", "artifact-build-rule", "normalize_artifact_build_rule_parameters", normalizeACRArtifactBuildRuleRequestParameters)
}

var acrArtifactBuildRuleRequestParameterKeys = map[string]string{
	"image_index_only": "ImageIndexOnly",
	"priority":         "Priority",
	"priority_file":    "PriorityFile",
}

func normalizeACRArtifactBuildRuleRequestParameters(_ context.Context, _ spechooks.OperationCaller, request map[string]any) (map[string]any, error) {
	parameters, ok := request["Parameters"].(map[string]any)
	if !ok {
		return request, nil
	}
	resolved := make(map[string]any, len(request))
	for key, value := range request {
		resolved[key] = value
	}
	resolved["Parameters"] = normalizeACRArtifactBuildRuleRequestParameterKeys(parameters)
	return resolved, nil
}

func normalizeACRArtifactBuildRuleRequestParameterKeys(parameters map[string]any) map[string]any {
	normalized := make(map[string]any, len(parameters))
	for key, value := range parameters {
		if name, known := acrArtifactBuildRuleRequestParameterKeys[key]; known {
			normalized[name] = value
			continue
		}
		normalized[key] = value
	}
	return normalized
}

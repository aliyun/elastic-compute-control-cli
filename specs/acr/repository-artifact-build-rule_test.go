package acr

import (
	"context"
	"reflect"
	"testing"

	"github.com/aliyun/elastic-compute-control-cli/pkg/spec"
)

func TestACRRepositoryArtifactBuildRuleSpecIsValid(t *testing.T) {
	if _, err := spec.LoadResourceWithParent("..", "acr", "artifact-build-rule", "repository"); err != nil {
		t.Fatalf("artifact-build-rule spec must be valid for catalog inclusion: %v", err)
	}
}

func TestNormalizeACRArtifactBuildRuleRequestParametersConvertsMembers(t *testing.T) {
	request := map[string]any{
		"InstanceId": "cri-123",
		"ScopeType":  "REPOSITORY",
		"ScopeId":    "crr-123",
		"Parameters": map[string]any{
			"image_index_only": false,
			"priority":         3,
			"priority_file":    "L2hvbWUvdGVzdC8=",
			"custom_member":    "keep",
		},
	}
	resolved, err := normalizeACRArtifactBuildRuleRequestParameters(context.Background(), nil, request)
	if err != nil {
		t.Fatalf("normalize error: %v", err)
	}
	want := map[string]any{
		"ImageIndexOnly": false,
		"Priority":       3,
		"PriorityFile":   "L2hvbWUvdGVzdC8=",
		"custom_member":  "keep",
	}
	if got := resolved["Parameters"]; !reflect.DeepEqual(got, want) {
		t.Fatalf("Parameters = %#v, want %#v", got, want)
	}
	if resolved["InstanceId"] != "cri-123" || resolved["ScopeId"] != "crr-123" {
		t.Fatalf("request identity changed: %#v", resolved)
	}
	if original := request["Parameters"].(map[string]any); original["image_index_only"] != false || original["priority"] != 3 {
		t.Fatalf("normalize mutated the input request: %#v", original)
	}
}

func TestNormalizeACRArtifactBuildRuleRequestParametersPassthrough(t *testing.T) {
	for _, request := range []map[string]any{
		{"InstanceId": "cri-123", "ScopeId": "crr-123"},
		{"InstanceId": "cri-123", "Parameters": `{"ImageIndexOnly":true}`},
	} {
		resolved, err := normalizeACRArtifactBuildRuleRequestParameters(context.Background(), nil, request)
		if err != nil {
			t.Fatalf("normalize error: %v", err)
		}
		if !reflect.DeepEqual(resolved, request) {
			t.Fatalf("resolved = %#v, want passthrough %#v", resolved, request)
		}
	}
}

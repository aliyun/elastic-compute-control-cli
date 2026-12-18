package spec_resource

import (
	"testing"

	"github.com/aliyun/elastic-compute-control-cli/pkg/engine"
	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/spec"
)

func acrRepositoryArtifactBuildRuleCaller(t *testing.T, fake *fakeSpecCaller) func(args ...string) (string, string, int) {
	t.Helper()
	return withCaller(func(_ string, _ string, resource spec.ResourceSpec, _ string, _ func(string) string) (engine.Caller, error) {
		if resource.Product != "acr" || resource.Resource != "artifact-build-rule" || resource.Parent != "repository" || resource.APIProduct != "cr" {
			t.Fatalf("resource = %#v, want acr/repository/artifact-build-rule with cr API product", resource)
		}
		return fake, nil
	})
}

func fakeACRArtifactBuildRule(id string) map[string]any {
	return map[string]any{
		"RequestId":    "req-get",
		"Code":         "success",
		"IsSuccess":    true,
		"BuildRuleId":  id,
		"ScopeType":    "REPOSITORY",
		"ScopeId":      "crr-123",
		"ArtifactType": "ACCELERATED_IMAGE",
		"Parameters": map[string]any{
			"ImageIndexOnly": false,
			"Priority":       3,
			"PriorityFile":   "L2hvbWUvdGVzdC8=",
		},
	}
}

func TestACRRepositoryArtifactBuildRuleCreateNormalizesParameters(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-create", "Code": "success", "IsSuccess": true, "BuildRuleId": "crabr-123"},
		fakeACRArtifactBuildRule("crabr-123"),
	}}
	runCLI := acrRepositoryArtifactBuildRuleCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "repository", "artifact-build-rule", "create",
		"--instance", "cri-123", "--repository", "crr-123",
		"--parameters", `{"image_index_only":false,"priority":3,"priority_file":"L2hvbWUvdGVzdC8="}`,
		"--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("create exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 2 || fake.calls[0].operation != "CreateArtifactBuildRule" || fake.calls[1].operation != "GetArtifactBuildRule" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	request := fake.calls[0].request
	if request["InstanceId"] != "cri-123" || request["ScopeType"] != "REPOSITORY" || request["ScopeId"] != "crr-123" || request["ArtifactType"] != "ACCELERATED_IMAGE" {
		t.Fatalf("create request = %#v", request)
	}
	parameters, ok := request["Parameters"].(map[string]any)
	if !ok || parameters["ImageIndexOnly"] != false || parameters["Priority"] != 3 || parameters["PriorityFile"] != "L2hvbWUvdGVzdC8=" {
		t.Fatalf("Parameters = %#v", request["Parameters"])
	}
	if _, ok := parameters["image_index_only"]; ok {
		t.Fatalf("snake_case member must be normalized: %#v", parameters)
	}
	rule, _ := decodeObject(t, stdout)["build_rule"].(map[string]any)
	if rule == nil || rule["id"] != "crabr-123" || rule["scope_type"] != "REPOSITORY" || rule["scope_id"] != "crr-123" || rule["artifact_type"] != "ACCELERATED_IMAGE" {
		t.Fatalf("build_rule = %#v; stdout=%s", rule, stdout)
	}
	outputParameters, _ := rule["parameters"].(map[string]any)
	if outputParameters["image_index_only"] != false || outputParameters["priority"] != float64(3) || outputParameters["priority_file"] != "L2hvbWUvdGVzdC8=" {
		t.Fatalf("parameters = %#v", rule["parameters"])
	}
	if _, ok := rule["instance"]; ok {
		t.Fatalf("build_rule must not fabricate instance: %#v", rule)
	}
	if _, ok := rule["repository"]; ok {
		t.Fatalf("build_rule must not fabricate repository: %#v", rule)
	}
}

func TestACRRepositoryArtifactBuildRuleCreateOmitsParametersWhenUnset(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-create", "Code": "success", "IsSuccess": true, "BuildRuleId": "crabr-123"},
		fakeACRArtifactBuildRule("crabr-123"),
	}}
	runCLI := acrRepositoryArtifactBuildRuleCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "repository", "artifact-build-rule", "create",
		"--instance", "cri-123", "--repository", "crr-123", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("create exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 2 || fake.calls[0].operation != "CreateArtifactBuildRule" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	if _, ok := fake.calls[0].request["Parameters"]; ok {
		t.Fatalf("unset --parameters must omit Parameters: %#v", fake.calls[0].request)
	}
}

func TestACRRepositoryArtifactBuildRuleCreateRejectsUnknownParameterMember(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{}
	runCLI := acrRepositoryArtifactBuildRuleCaller(t, fake)

	stdout, _, code := runCLI("acr", "repository", "artifact-build-rule", "create",
		"--instance", "cri-123", "--repository", "crr-123",
		"--parameters", `{"unknown_member":true}`, "--region", "cn-beijing")
	if code != 1 {
		t.Fatalf("unknown parameter member exit %d, want 1; stdout=%s", code, stdout)
	}
	if got := errorCode(t, stdout); got != "InvalidParameter" {
		t.Fatalf("error.code = %q, want InvalidParameter; stdout=%s", got, stdout)
	}
	if len(fake.calls) != 0 {
		t.Fatalf("invalid input must not call cloud: %#v", fake.calls)
	}
}

func TestACRRepositoryArtifactBuildRuleCreateFailsWhenReadBackMisses(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-create", "Code": "success", "IsSuccess": true, "BuildRuleId": "crabr-123"},
		{"RequestId": "req-get", "Code": "success", "IsSuccess": true, "BuildRuleId": ""},
	}}
	runCLI := acrRepositoryArtifactBuildRuleCaller(t, fake)

	stdout, _, code := runCLI("acr", "repository", "artifact-build-rule", "create",
		"--instance", "cri-123", "--repository", "crr-123", "--region", "cn-beijing")
	if code != 4 {
		t.Fatalf("read-back miss exit %d, want 4; stdout=%s", code, stdout)
	}
	if got := errorCode(t, stdout); got != "NotFound" {
		t.Fatalf("error.code = %q, want NotFound; stdout=%s", got, stdout)
	}
}

func TestACRRepositoryArtifactBuildRuleGetMapsFields(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{fakeACRArtifactBuildRule("crabr-123")}}
	runCLI := acrRepositoryArtifactBuildRuleCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "repository", "artifact-build-rule", "get", "crabr-123",
		"--instance", "cri-123", "--repository", "crr-123", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("get exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 1 || fake.calls[0].operation != "GetArtifactBuildRule" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	request := fake.calls[0].request
	if request["InstanceId"] != "cri-123" || request["ScopeType"] != "REPOSITORY" || request["ScopeId"] != "crr-123" ||
		request["ArtifactType"] != "ACCELERATED_IMAGE" || request["BuildRuleId"] != "crabr-123" {
		t.Fatalf("get request = %#v", request)
	}
	out := decodeObject(t, stdout)
	rule, _ := out["build_rule"].(map[string]any)
	if rule == nil || rule["id"] != "crabr-123" || rule["scope_id"] != "crr-123" {
		t.Fatalf("build_rule = %#v; stdout=%s", rule, stdout)
	}
	if _, ok := out["actions"]; ok {
		t.Fatalf("get must not emit actions: %s", stdout)
	}
}

func TestACRRepositoryArtifactBuildRuleGetAliasNotFound(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{errors: []error{ecerrors.NotFound("NotFound", "build rule not found", ecerrors.WithRequestID("req-get"))}}
	runCLI := acrRepositoryArtifactBuildRuleCaller(t, fake)

	stdout, _, code := runCLI("acr", "repository", "abr", "get", "crabr-missing",
		"--instance", "cri-123", "--repository", "crr-123", "--region", "cn-beijing")
	if code != 4 {
		t.Fatalf("get missing exit %d, want 4; stdout=%s", code, stdout)
	}
	if got := errorCode(t, stdout); got != "NotFound" {
		t.Fatalf("error.code = %q, want NotFound; stdout=%s", got, stdout)
	}
}

func TestACRRepositoryArtifactBuildRuleCreateRequiresRepository(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{}
	runCLI := acrRepositoryArtifactBuildRuleCaller(t, fake)

	stdout, _, code := runCLI("acr", "repository", "artifact-build-rule", "create",
		"--instance", "cri-123", "--region", "cn-beijing")
	if code != 1 {
		t.Fatalf("create missing --repository exit %d, want 1; stdout=%s", code, stdout)
	}
	if got := errorCode(t, stdout); got != "MissingParameter" {
		t.Fatalf("error.code = %q, want MissingParameter; stdout=%s", got, stdout)
	}
	if len(fake.calls) != 0 {
		t.Fatalf("missing input must not call cloud: %#v", fake.calls)
	}
}

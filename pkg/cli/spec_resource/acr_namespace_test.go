package spec_resource

import (
	"testing"

	"github.com/aliyun/elastic-compute-control-cli/pkg/engine"
	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/spec"
)

func acrNamespaceCaller(t *testing.T, fake *fakeSpecCaller) func(args ...string) (string, string, int) {
	t.Helper()
	return withCaller(func(_ string, _ string, resource spec.ResourceSpec, _ string, _ func(string) string) (engine.Caller, error) {
		if resource.Product != "acr" || resource.Resource != "namespace" || resource.APIProduct != "cr" {
			t.Fatalf("resource = %#v, want acr/namespace with cr API product", resource)
		}
		return fake, nil
	})
}

func fakeACRNamespace(name, status string, autoCreateRepo bool) map[string]any {
	return map[string]any{
		"RequestId":       "req-get",
		"Code":            "success",
		"IsSuccess":       true,
		"InstanceId":      "cri-123",
		"NamespaceName":   name,
		"NamespaceId":     "crn-123",
		"NamespaceStatus": status,
		"AutoCreateRepo":  autoCreateRepo,
		"DefaultRepoType": "PRIVATE",
		"ResourceGroupId": "rg-123",
		"DefaultRepoConfiguration": map[string]any{
			"RepoType":        "PRIVATE",
			"TagImmutability": true,
			"ArtifactBuildRuleParameters": map[string]any{
				"ImageIndexOnly": true,
			},
		},
	}
}

func TestACRNamespaceCreateUsesCreateNamespace(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-create", "Code": "success", "IsSuccess": true},
		fakeACRNamespace("ns-1", "NORMAL", false),
	}}
	runCLI := acrNamespaceCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "namespace", "create", "--instance", "cri-123", "--name", "ns-1", "--auto-create-repo=false", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("create exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 2 || fake.calls[0].operation != "CreateNamespace" || fake.calls[1].operation != "GetNamespace" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	request := fake.calls[0].request
	if request["InstanceId"] != "cri-123" || request["NamespaceName"] != "ns-1" || request["AutoCreateRepo"] != false {
		t.Fatalf("create request = %#v", request)
	}
	if _, ok := request["DefaultRepoType"]; ok {
		t.Fatalf("deprecated DefaultRepoType must not be sent: %#v", request)
	}
	namespace, _ := decodeObject(t, stdout)["namespace"].(map[string]any)
	if namespace == nil || namespace["name"] != "ns-1" || namespace["status"] != "NORMAL" || namespace["auto_create_repo"] != false || namespace["instance"] != "cri-123" {
		t.Fatalf("namespace = %#v; stdout=%s", namespace, stdout)
	}
}

func TestACRNamespaceCreateNormalizesDefaultRepoConfiguration(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-create", "Code": "success"},
		fakeACRNamespace("ns-1", "NORMAL", true),
	}}
	runCLI := acrNamespaceCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "namespace", "create", "--instance", "cri-123", "--name", "ns-1",
		"--default-repo-configuration", `{"repo_type":"PRIVATE","tag_immutability":true,"artifact_build_rule_parameters":{"image_index_only":true}}`,
		"--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("create exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	config, ok := fake.calls[0].request["DefaultRepoConfiguration"].(map[string]any)
	if !ok || config["RepoType"] != "PRIVATE" || config["TagImmutability"] != true {
		t.Fatalf("DefaultRepoConfiguration = %#v", fake.calls[0].request["DefaultRepoConfiguration"])
	}
	nested, ok := config["ArtifactBuildRuleParameters"].(map[string]any)
	if !ok || nested["ImageIndexOnly"] != true {
		t.Fatalf("ArtifactBuildRuleParameters = %#v", config["ArtifactBuildRuleParameters"])
	}
}

func TestACRNamespaceCreateRejectsInvalidConfigurationMember(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{}
	runCLI := acrNamespaceCaller(t, fake)

	stdout, _, code := runCLI("acr", "namespace", "create", "--instance", "cri-123", "--name", "ns-1",
		"--default-repo-configuration", `{"repo_type":"PRIVATE"}`, "--region", "cn-beijing")
	if code != 1 {
		t.Fatalf("create missing tag_immutability exit %d, want 1; stdout=%s", code, stdout)
	}
	if len(fake.calls) != 0 {
		t.Fatalf("invalid input must not call cloud: %#v", fake.calls)
	}
}

func TestACRNamespaceUpdateRequiresChangeField(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{}
	runCLI := acrNamespaceCaller(t, fake)

	stdout, _, code := runCLI("acr", "namespace", "update", "ns-1", "--instance", "cri-123", "--region", "cn-beijing")
	if code != 1 {
		t.Fatalf("update without change field exit %d, want 1; stdout=%s", code, stdout)
	}
	if got := errorCode(t, stdout); got != "MissingParameter" {
		t.Fatalf("error.code = %q, want MissingParameter; stdout=%s", got, stdout)
	}
	if len(fake.calls) != 0 {
		t.Fatalf("update without change field must not call cloud: %#v", fake.calls)
	}
}

func TestACRNamespaceUpdateMapsFields(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-update", "Code": "success"},
		fakeACRNamespace("ns-1", "NORMAL", true),
	}}
	runCLI := acrNamespaceCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "namespace", "update", "ns-1", "--instance", "cri-123", "--auto-create-repo=true", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("update exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 2 || fake.calls[0].operation != "UpdateNamespace" || fake.calls[1].operation != "GetNamespace" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	request := fake.calls[0].request
	if request["InstanceId"] != "cri-123" || request["NamespaceName"] != "ns-1" || request["AutoCreateRepo"] != true {
		t.Fatalf("update request = %#v", request)
	}
	if namespace, _ := decodeObject(t, stdout)["namespace"].(map[string]any); namespace == nil || namespace["auto_create_repo"] != true {
		t.Fatalf("update readback = %s", stdout)
	}
}

func TestACRNamespaceDeletePrechecksEmptyNamespace(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-list", "TotalCount": "0", "Repositories": []any{}},
		{"RequestId": "req-delete", "Code": "success"},
	}}
	runCLI := acrNamespaceCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "namespace", "delete", "ns-1", "--instance", "cri-123", "--no-wait", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("delete exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 2 || fake.calls[0].operation != "ListRepository" || fake.calls[1].operation != "DeleteNamespace" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	preflight := fake.calls[0].request
	if preflight["InstanceId"] != "cri-123" || preflight["RepoNamespaceName"] != "ns-1" || preflight["PageSize"] != 1 {
		t.Fatalf("ListRepository preflight = %#v", preflight)
	}
	if out := decodeObject(t, stdout); out["deleted"] != true {
		t.Fatalf("delete output missing deleted=true: %s", stdout)
	}
}

func TestACRNamespaceDeleteRejectsNonEmptyNamespace(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-list", "TotalCount": "2", "Repositories": []any{map[string]any{"RepoName": "repo-1"}}},
	}}
	runCLI := acrNamespaceCaller(t, fake)

	stdout, _, code := runCLI("acr", "namespace", "delete", "ns-1", "--instance", "cri-123", "--no-wait", "--region", "cn-beijing")
	if code != 2 {
		t.Fatalf("delete non-empty exit %d, want 2; stdout=%s", code, stdout)
	}
	if got := errorCode(t, stdout); got != "DependencyViolation" {
		t.Fatalf("error.code = %q, want DependencyViolation; stdout=%s", got, stdout)
	}
	if len(fake.calls) != 1 || fake.calls[0].operation != "ListRepository" {
		t.Fatalf("non-empty delete must stop at preflight: %#v", fake.calls)
	}
	actions, _ := decodeObject(t, stdout)["actions"].([]any)
	if len(actions) != 1 {
		t.Fatalf("rejected delete actions = %#v, want only the preflight; stdout=%s", actions, stdout)
	}
	action, _ := actions[0].(map[string]any)
	if action["action_name"] != "ListRepository" || action["request_id"] != "req-list" {
		t.Fatalf("rejected delete action = %#v; stdout=%s", action, stdout)
	}
}

func TestACRNamespaceDeleteRejectsUnverifiedEmptyNamespace(t *testing.T) {
	t.Parallel()
	for _, response := range []map[string]any{
		{"RequestId": "req-list"},
		{"RequestId": "req-list", "TotalCount": "0", "Repositories": []any{map[string]any{"RepoName": "repo-1"}}},
		{"RequestId": "req-list", "TotalCount": "0", "Repositories": []any{}, "NextToken": "token-2"},
		{"RequestId": "req-list", "TotalCount": "-1"},
		{"RequestId": "req-list", "TotalCount": "0", "Repositories": "not-an-array"},
	} {
		fake := &fakeSpecCaller{responses: []map[string]any{response}}
		runCLI := acrNamespaceCaller(t, fake)

		stdout, _, code := runCLI("acr", "namespace", "delete", "ns-1", "--instance", "cri-123", "--no-wait", "--region", "cn-beijing")
		if code != 2 {
			t.Fatalf("delete unverified-empty response %#v exit %d, want 2; stdout=%s", response, code, stdout)
		}
		if got := errorCode(t, stdout); got != "DependencyViolation" {
			t.Fatalf("error.code for response %#v = %q, want DependencyViolation; stdout=%s", response, got, stdout)
		}
		if len(fake.calls) != 1 || fake.calls[0].operation != "ListRepository" {
			t.Fatalf("unverified-empty delete must stop at preflight for response %#v: %#v", response, fake.calls)
		}
		actions, _ := decodeObject(t, stdout)["actions"].([]any)
		if len(actions) != 1 {
			t.Fatalf("rejected delete actions for response %#v = %#v, want only the preflight; stdout=%s", response, actions, stdout)
		}
		action, _ := actions[0].(map[string]any)
		if action["action_name"] != "ListRepository" || action["request_id"] != "req-list" {
			t.Fatalf("rejected delete action for response %#v = %#v; stdout=%s", response, action, stdout)
		}
	}
}

func TestACRNamespaceDeleteForceSkipsPrecheck(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-delete", "Code": "success"},
	}}
	runCLI := acrNamespaceCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "namespace", "delete", "ns-1", "--instance", "cri-123", "--force", "--no-wait", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("delete --force exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 1 || fake.calls[0].operation != "DeleteNamespace" {
		t.Fatalf("--force must skip ListRepository: %#v", fake.calls)
	}
	if out := decodeObject(t, stdout); out["deleted"] != true {
		t.Fatalf("delete output missing deleted=true: %s", stdout)
	}
}

func TestACRNamespaceDeleteWaitsForAbsence(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{
		errors: []error{nil, nil, ecerrors.NotFound("NotFound", "resource not found", ecerrors.WithRequestID("req-get"))},
		responses: []map[string]any{
			{"RequestId": "req-list", "TotalCount": "0"},
			{"RequestId": "req-delete", "Code": "success"},
		},
	}
	runCLI := acrNamespaceCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "namespace", "delete", "ns-1", "--instance", "cri-123", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("delete exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 3 || fake.calls[0].operation != "ListRepository" || fake.calls[1].operation != "DeleteNamespace" || fake.calls[2].operation != "GetNamespace" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	if out := decodeObject(t, stdout); out["deleted"] != true {
		t.Fatalf("delete output missing deleted=true: %s", stdout)
	}
}

func TestACRNamespaceGetUsesGetNamespace(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{fakeACRNamespace("ns-1", "NORMAL", true)}}
	runCLI := acrNamespaceCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "namespace", "get", "ns-1", "--instance", "cri-123", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("get exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 1 || fake.calls[0].operation != "GetNamespace" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	if fake.calls[0].request["InstanceId"] != "cri-123" || fake.calls[0].request["NamespaceName"] != "ns-1" {
		t.Fatalf("get request = %#v", fake.calls[0].request)
	}
	namespace, _ := decodeObject(t, stdout)["namespace"].(map[string]any)
	if namespace == nil || namespace["name"] != "ns-1" || namespace["namespace_id"] != "crn-123" || namespace["status"] != "NORMAL" || namespace["default_repo_type"] != "PRIVATE" || namespace["resource_group"] != "rg-123" {
		t.Fatalf("namespace = %#v; stdout=%s", namespace, stdout)
	}
	config, _ := namespace["default_repo_configuration"].(map[string]any)
	if config == nil || config["repo_type"] != "PRIVATE" || config["tag_immutability"] != true {
		t.Fatalf("default_repo_configuration must be snake_case: %#v; stdout=%s", config, stdout)
	}
	nested, _ := config["artifact_build_rule_parameters"].(map[string]any)
	if nested == nil || nested["image_index_only"] != true {
		t.Fatalf("artifact_build_rule_parameters must be snake_case: %#v", nested)
	}
}

func TestACRNamespaceGetNotFound(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{errors: []error{ecerrors.NotFound("NotFound", "resource not found", ecerrors.WithRequestID("req-get"))}}
	runCLI := acrNamespaceCaller(t, fake)

	stdout, _, code := runCLI("acr", "namespace", "get", "ns-missing", "--instance", "cri-123", "--region", "cn-beijing")
	if code != 4 {
		t.Fatalf("get missing exit %d, want 4; stdout=%s", code, stdout)
	}
	if got := errorCode(t, stdout); got != "NotFound" {
		t.Fatalf("error.code = %q, want NotFound; stdout=%s", got, stdout)
	}
}

func TestACRNamespaceListMapsFiltersAndPage(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{{
		"RequestId":  "req-list",
		"TotalCount": "1",
		"PageNo":     2,
		"PageSize":   30,
		"Namespaces": []any{fakeACRNamespace("ns-1", "NORMAL", true)},
	}}}
	runCLI := acrNamespaceCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "namespace", "list", "--instance", "cri-123",
		"--filter", "status=NORMAL", "--filter", "name=ns-1", "--page", "2", "--limit", "30", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("list exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	request := fake.calls[0].request
	if request["InstanceId"] != "cri-123" || request["NamespaceStatus"] != "NORMAL" || request["NamespaceName"] != "ns-1" || request["PageNo"] != 2 || request["PageSize"] != 30 {
		t.Fatalf("list request = %#v", request)
	}
	out := decodeObject(t, stdout)
	if out["total"] != float64(1) {
		t.Fatalf("string TotalCount must normalize to int total: %s", stdout)
	}
	namespaces, _ := out["namespaces"].([]any)
	if len(namespaces) != 1 {
		t.Fatalf("namespaces = %#v; stdout=%s", namespaces, stdout)
	}
	pagination, _ := out["pagination"].(map[string]any)
	if pagination["page"] != float64(2) || pagination["limit"] != float64(30) {
		t.Fatalf("pagination = %#v; stdout=%s", pagination, stdout)
	}
}

func TestACRNamespaceListEmptyReturnsEmptyArray(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{{"RequestId": "req-empty", "TotalCount": "0", "Namespaces": []any{}}}}
	runCLI := acrNamespaceCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "namespace", "list", "--instance", "cri-123", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("list empty exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	out := decodeObject(t, stdout)
	namespaces, ok := out["namespaces"].([]any)
	if !ok || len(namespaces) != 0 || out["total"] != float64(0) {
		t.Fatalf("empty list output = %#v; stdout=%s", out, stdout)
	}
}

func TestACRNamespaceRequiresInstance(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{}
	runCLI := acrNamespaceCaller(t, fake)

	stdout, _, code := runCLI("acr", "namespace", "get", "ns-1", "--region", "cn-beijing")
	if code != 1 {
		t.Fatalf("get without --instance exit %d, want 1; stdout=%s", code, stdout)
	}
	if len(fake.calls) != 0 {
		t.Fatalf("missing --instance must not call cloud: %#v", fake.calls)
	}
}

func TestACRNamespaceAlias(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{{"RequestId": "req-list", "TotalCount": "0", "Namespaces": []any{}}}}
	runCLI := acrNamespaceCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "ns", "list", "--instance", "cri-123", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("alias ns list exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 1 || fake.calls[0].operation != "ListNamespace" {
		t.Fatalf("calls = %#v", fake.calls)
	}
}

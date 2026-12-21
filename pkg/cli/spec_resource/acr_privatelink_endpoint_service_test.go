package spec_resource

import (
	"testing"

	"github.com/aliyun/elastic-compute-control-cli/pkg/engine"
	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/spec"
)

func acrPrivateLinkEndpointServiceCaller(t *testing.T, fake *fakeSpecCaller) func(args ...string) (string, string, int) {
	t.Helper()
	return withCaller(func(_ string, _ string, resource spec.ResourceSpec, _ string, _ func(string) string) (engine.Caller, error) {
		if resource.Product != "acr" || resource.Resource != "privatelink-endpoint-service" || resource.Parent != "instance" || resource.APIProduct != "cr" {
			t.Fatalf("resource = %#v, want acr/privatelink-endpoint-service (parent instance) with cr API product", resource)
		}
		return fake, nil
	})
}

func fakeACRPrivateLinkEndpointService(id, status string) map[string]any {
	return map[string]any{
		"RequestId":  "req-get",
		"Code":       "success",
		"Success":    true,
		"ServiceId":  id,
		"Status":     status,
		"InstanceId": "cri-123",
		"ModuleName": "Registry",
		"CreateTime": float64(1795221503000),
		"ModifyTime": float64(1768832495000),
		"Zones":      []any{`{"cn-beijing-a":"vsw-xxx"}`},
	}
}

func TestACRPrivateLinkEndpointServiceCreateWaitsRunning(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-create", "Code": "success", "Success": true, "ServiceId": "creps-123", "Status": "PENDING"},
		fakeACRPrivateLinkEndpointService("creps-123", "RUNNING"),
	}}
	runCLI := acrPrivateLinkEndpointServiceCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "instance", "privatelink-endpoint-service", "create", "--instance", "cri-123", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("create exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 2 || fake.calls[0].operation != "CreatePrivateLinkEndpointService" || fake.calls[1].operation != "GetPrivateLinkEndpointService" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	request := fake.calls[0].request
	if request["InstanceId"] != "cri-123" || request["ModuleName"] != "Registry" {
		t.Fatalf("create request = %#v", request)
	}
	service, _ := decodeObject(t, stdout)["privatelink_endpoint_service"].(map[string]any)
	if service == nil || service["id"] != "creps-123" || service["status"] != "RUNNING" || service["instance"] != "cri-123" || service["module_name"] != "Registry" {
		t.Fatalf("service = %#v; stdout=%s", service, stdout)
	}
}

func TestACRPrivateLinkEndpointServiceCreateAliasAndNoWait(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-create", "Code": "success", "ServiceId": "creps-123", "Status": "PENDING"},
		fakeACRPrivateLinkEndpointService("creps-123", "PENDING"),
	}}
	runCLI := acrPrivateLinkEndpointServiceCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "instance", "creps", "create", "--instance", "cri-123", "--no-wait", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("create alias exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 2 || fake.calls[0].operation != "CreatePrivateLinkEndpointService" || fake.calls[1].operation != "GetPrivateLinkEndpointService" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	if service, _ := decodeObject(t, stdout)["privatelink_endpoint_service"].(map[string]any); service == nil || service["status"] != "PENDING" {
		t.Fatalf("--no-wait must return creation-time status: %s", stdout)
	}
}

func TestACRPrivateLinkEndpointServiceGetMapsFields(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{fakeACRPrivateLinkEndpointService("creps-123", "RUNNING")}}
	runCLI := acrPrivateLinkEndpointServiceCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "instance", "privatelink-endpoint-service", "get", "creps-123", "--instance", "cri-123", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("get exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 1 || fake.calls[0].operation != "GetPrivateLinkEndpointService" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	if request := fake.calls[0].request; request["InstanceId"] != "cri-123" || request["ServiceId"] != "creps-123" {
		t.Fatalf("get request = %#v", request)
	}
	service, _ := decodeObject(t, stdout)["privatelink_endpoint_service"].(map[string]any)
	if service == nil || service["id"] != "creps-123" || service["status"] != "RUNNING" || service["module_name"] != "Registry" {
		t.Fatalf("service = %#v; stdout=%s", service, stdout)
	}
	zones, _ := service["zones"].([]any)
	if len(zones) != 1 || zones[0] != `{"cn-beijing-a":"vsw-xxx"}` {
		t.Fatalf("zones must pass through unchanged: %#v", service["zones"])
	}
}

func TestACRPrivateLinkEndpointServiceGetNotFound(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{errors: []error{ecerrors.NotFound("NotFound", "endpoint service not found", ecerrors.WithRequestID("req-get"))}}
	runCLI := acrPrivateLinkEndpointServiceCaller(t, fake)

	stdout, _, code := runCLI("acr", "instance", "privatelink-endpoint-service", "get", "creps-missing", "--instance", "cri-123", "--region", "cn-beijing")
	if code != 4 {
		t.Fatalf("get missing exit %d, want 4; stdout=%s", code, stdout)
	}
	if got := errorCode(t, stdout); got != "NotFound" {
		t.Fatalf("error.code = %q, want NotFound; stdout=%s", got, stdout)
	}
}

func TestACRPrivateLinkEndpointServiceListTokenPagination(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{
			"RequestId":  "req-list",
			"Code":       "success",
			"TotalCount": 1,
			"NextToken":  "",
			"Services": []any{map[string]any{
				"ServiceId": "creps-123", "Status": "RUNNING", "InstanceId": "cri-123",
				"ModuleName": "Registry", "CreateTime": float64(1795221503000), "ModifyTime": float64(1768832495000),
			}},
		},
	}}
	runCLI := acrPrivateLinkEndpointServiceCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "instance", "privatelink-endpoint-service", "list", "--instance", "cri-123", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("list exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 1 || fake.calls[0].operation != "ListPrivateLinkEndpointServices" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	request := fake.calls[0].request
	if request["InstanceId"] != "cri-123" || request["MaxResults"] != 30 {
		t.Fatalf("list request = %#v", request)
	}
	if _, ok := request["NextToken"]; ok {
		t.Fatalf("first list page must omit NextToken: %#v", request)
	}
	out := decodeObject(t, stdout)
	services, _ := out["privatelink_endpoint_services"].([]any)
	if len(services) != 1 {
		t.Fatalf("services = %#v; stdout=%s", services, stdout)
	}
	pagination, _ := out["pagination"].(map[string]any)
	if pagination["limit"] != float64(30) || pagination["returned"] != float64(1) || pagination["has_more"] != false {
		t.Fatalf("pagination = %#v; stdout=%s", pagination, stdout)
	}
	if _, ok := pagination["next_token"]; ok {
		t.Fatalf("last page must omit next_token: %#v", pagination)
	}
	if _, ok := pagination["page"]; ok {
		t.Fatalf("token pagination must not include page: %#v", pagination)
	}
	if out["total"] != float64(1) {
		t.Fatalf("total = %#v; stdout=%s", out["total"], stdout)
	}
}

func TestACRPrivateLinkEndpointServiceListNextToken(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-list", "Code": "success", "TotalCount": 2, "NextToken": "token-2", "Services": []any{map[string]any{"ServiceId": "creps-123", "Status": "RUNNING", "InstanceId": "cri-123", "ModuleName": "Registry"}}},
	}}
	runCLI := acrPrivateLinkEndpointServiceCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "instance", "privatelink-endpoint-service", "list", "--instance", "cri-123", "--limit", "1", "--next-token", "token-1", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("list exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	request := fake.calls[0].request
	if request["MaxResults"] != 1 || request["NextToken"] != "token-1" {
		t.Fatalf("list request = %#v", request)
	}
	pagination, _ := decodeObject(t, stdout)["pagination"].(map[string]any)
	if pagination["limit"] != float64(1) || pagination["next_token"] != "token-2" || pagination["has_more"] != true {
		t.Fatalf("pagination = %#v; stdout=%s", pagination, stdout)
	}
}

func TestACRPrivateLinkEndpointServiceDeletePrechecksEmpty(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-list", "TotalCount": "0", "Endpoints": []any{}},
		{"RequestId": "req-delete", "Code": "success", "Success": true},
	}}
	runCLI := acrPrivateLinkEndpointServiceCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "instance", "privatelink-endpoint-service", "delete", "creps-123", "--instance", "cri-123", "--no-wait", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("delete exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 2 || fake.calls[0].operation != "ListPrivateLinkEndpoints" || fake.calls[1].operation != "DeletePrivateLinkEndpointService" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	preflight := fake.calls[0].request
	if preflight["InstanceId"] != "cri-123" || preflight["ServiceId"] != "creps-123" || preflight["MaxResults"] != 1 {
		t.Fatalf("ListPrivateLinkEndpoints preflight = %#v", preflight)
	}
	if out := decodeObject(t, stdout); out["deleted"] != true {
		t.Fatalf("delete output missing deleted=true: %s", stdout)
	}
	if !hasAction(stdout, "ListPrivateLinkEndpoints") || !hasAction(stdout, "DeletePrivateLinkEndpointService") {
		t.Fatalf("delete actions must record the preflight and the deletion: %s", stdout)
	}
}

func TestACRPrivateLinkEndpointServiceDeleteRejectsNonEmpty(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-list", "TotalCount": "2", "Endpoints": []any{map[string]any{"EndpointId": "crep-123"}}},
	}}
	runCLI := acrPrivateLinkEndpointServiceCaller(t, fake)

	stdout, _, code := runCLI("acr", "instance", "privatelink-endpoint-service", "delete", "creps-123", "--instance", "cri-123", "--no-wait", "--region", "cn-beijing")
	if code != 2 {
		t.Fatalf("delete non-empty exit %d, want 2; stdout=%s", code, stdout)
	}
	if got := errorCode(t, stdout); got != "DependencyViolation" {
		t.Fatalf("error.code = %q, want DependencyViolation; stdout=%s", got, stdout)
	}
	if len(fake.calls) != 1 || fake.calls[0].operation != "ListPrivateLinkEndpoints" {
		t.Fatalf("non-empty delete must stop at preflight: %#v", fake.calls)
	}
	if !hasAction(stdout, "ListPrivateLinkEndpoints") || hasAction(stdout, "DeletePrivateLinkEndpointService") {
		t.Fatalf("rejected delete actions must record only the preflight: %s", stdout)
	}
	if got := actionCount(stdout, "ListPrivateLinkEndpoints"); got != 1 {
		t.Fatalf("rejected delete actions must record the preflight exactly once, got %d: %s", got, stdout)
	}
}

func TestACRPrivateLinkEndpointServiceDeleteRejectsUnprovableEmpty(t *testing.T) {
	t.Parallel()
	for _, preflight := range []map[string]any{
		{"RequestId": "req-list", "Endpoints": []any{}},
		{"RequestId": "req-list", "TotalCount": "many"},
		{"RequestId": "req-list", "TotalCount": -1},
		{"RequestId": "req-list", "TotalCount": float64(0.5)},
		{"RequestId": "req-list", "TotalCount": "0", "Endpoints": []any{map[string]any{"EndpointId": "crep-123"}}},
		{"RequestId": "req-list", "TotalCount": float64(0), "NextToken": "token-2"},
	} {
		fake := &fakeSpecCaller{responses: []map[string]any{preflight}}
		runCLI := acrPrivateLinkEndpointServiceCaller(t, fake)

		stdout, _, code := runCLI("acr", "instance", "privatelink-endpoint-service", "delete", "creps-123", "--instance", "cri-123", "--no-wait", "--region", "cn-beijing")
		if code != 2 {
			t.Fatalf("delete unprovable-empty exit %d, want 2; preflight=%#v stdout=%s", code, preflight, stdout)
		}
		if got := errorCode(t, stdout); got != "DependencyViolation" {
			t.Fatalf("error.code = %q, want DependencyViolation; preflight=%#v stdout=%s", got, preflight, stdout)
		}
		if len(fake.calls) != 1 || fake.calls[0].operation != "ListPrivateLinkEndpoints" {
			t.Fatalf("unprovable-empty delete must stop at preflight: %#v; preflight=%#v", fake.calls, preflight)
		}
		if !hasAction(stdout, "ListPrivateLinkEndpoints") || hasAction(stdout, "DeletePrivateLinkEndpointService") {
			t.Fatalf("rejected delete actions must record only the preflight: %s", stdout)
		}
		if got := actionCount(stdout, "ListPrivateLinkEndpoints"); got != 1 {
			t.Fatalf("rejected delete actions must record the preflight exactly once, got %d: %s", got, stdout)
		}
	}
}

func TestACRPrivateLinkEndpointServiceDeleteBlocksOnPreflightError(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{
		errors: []error{ecerrors.Service("CloudAPIError", "list failed", false, ecerrors.WithRequestID("req-list"))},
	}
	runCLI := acrPrivateLinkEndpointServiceCaller(t, fake)

	stdout, _, code := runCLI("acr", "instance", "privatelink-endpoint-service", "delete", "creps-123", "--instance", "cri-123", "--no-wait", "--region", "cn-beijing")
	if code == 0 {
		t.Fatalf("delete must fail when the preflight fails: %s", stdout)
	}
	if got := errorCode(t, stdout); got != "CloudAPIError" {
		t.Fatalf("error.code = %q, want CloudAPIError; stdout=%s", got, stdout)
	}
	if len(fake.calls) != 1 || fake.calls[0].operation != "ListPrivateLinkEndpoints" {
		t.Fatalf("failed preflight must stop before deletion: %#v", fake.calls)
	}
	if hasAction(stdout, "DeletePrivateLinkEndpointService") {
		t.Fatalf("failed preflight must not record a deletion: %s", stdout)
	}
}

func TestACRPrivateLinkEndpointServiceDeleteForceSkipsPrecheck(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-delete", "Code": "success", "Success": true},
	}}
	runCLI := acrPrivateLinkEndpointServiceCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "instance", "privatelink-endpoint-service", "delete", "creps-123", "--instance", "cri-123", "--force", "--no-wait", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("delete --force exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 1 || fake.calls[0].operation != "DeletePrivateLinkEndpointService" {
		t.Fatalf("--force must skip ListPrivateLinkEndpoints: %#v", fake.calls)
	}
	if out := decodeObject(t, stdout); out["deleted"] != true {
		t.Fatalf("delete output missing deleted=true: %s", stdout)
	}
	if hasAction(stdout, "ListPrivateLinkEndpoints") || !hasAction(stdout, "DeletePrivateLinkEndpointService") {
		t.Fatalf("--force actions must record the deletion but not the skipped preflight: %s", stdout)
	}
}

func TestACRPrivateLinkEndpointServiceDeleteWaitsForAbsence(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{
		errors: []error{nil, nil, ecerrors.NotFound("NotFound", "endpoint service not found", ecerrors.WithRequestID("req-get"))},
		responses: []map[string]any{
			{"RequestId": "req-list", "TotalCount": "0"},
			{"RequestId": "req-delete", "Code": "success"},
		},
	}
	runCLI := acrPrivateLinkEndpointServiceCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "instance", "privatelink-endpoint-service", "delete", "creps-123", "--instance", "cri-123", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("delete exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 3 || fake.calls[0].operation != "ListPrivateLinkEndpoints" || fake.calls[1].operation != "DeletePrivateLinkEndpointService" || fake.calls[2].operation != "GetPrivateLinkEndpointService" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	if out := decodeObject(t, stdout); out["deleted"] != true {
		t.Fatalf("delete output missing deleted=true: %s", stdout)
	}
	if !hasAction(stdout, "ListPrivateLinkEndpoints") || !hasAction(stdout, "DeletePrivateLinkEndpointService") {
		t.Fatalf("delete actions must record the preflight and the deletion: %s", stdout)
	}
}

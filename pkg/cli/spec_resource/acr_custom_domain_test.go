package spec_resource

import (
	"strings"
	"testing"

	"github.com/aliyun/elastic-compute-control-cli/pkg/engine"
	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/spec"
)

func acrCustomDomainCaller(t *testing.T, fake *fakeSpecCaller) func(args ...string) (string, string, int) {
	t.Helper()
	return withCaller(func(_ string, _ string, resource spec.ResourceSpec, _ string, _ func(string) string) (engine.Caller, error) {
		if resource.Product != "acr" || resource.Resource != "custom-domain" || resource.Parent != "instance" || resource.APIProduct != "cr" {
			t.Fatalf("resource = %#v, want acr instance custom-domain with cr API product", resource)
		}
		return fake, nil
	})
}

func fakeACRCustomDomain(domain, certID string) map[string]any {
	return map[string]any{
		"RequestId":    "req-get",
		"Code":         "success",
		"IsSuccess":    true,
		"InstanceId":   "cri-123",
		"ModuleName":   "Registry",
		"Domain":       domain,
		"CertId":       certID,
		"DomainType":   "USER",
		"EndpointType": "internet",
		"RegionId":     "ap-southeast-1",
		"CreateTime":   float64(1571926439000),
		"ModifiedTime": float64(1638259914000),
	}
}

func TestACRCustomDomainCreateMapsTripleKeyAndCertificate(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-create", "Code": "success", "IsSuccess": true},
		fakeACRCustomDomain("registry.example.com", "26927444"),
	}}
	runCLI := acrCustomDomainCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "instance", "custom-domain", "create", "registry.example.com",
		"--instance", "cri-123", "--module", "Registry", "--cert-id", "26927444", "--region", "ap-southeast-1")
	if code != 0 {
		t.Fatalf("create exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 2 || fake.calls[0].operation != "CreateInstanceCustomizedDomain" || fake.calls[1].operation != "GetInstanceCustomizedDomain" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	request := fake.calls[0].request
	if request["InstanceId"] != "cri-123" || request["ModuleName"] != "Registry" || request["Domain"] != "registry.example.com" || request["CertId"] != "26927444" {
		t.Fatalf("create request = %#v", request)
	}
	if _, ok := request["CertRegionId"]; ok {
		t.Fatalf("omitted CertRegionId must not be sent: %#v", request)
	}
	readback := fake.calls[1].request
	if readback["InstanceId"] != "cri-123" || readback["ModuleName"] != "Registry" || readback["Domain"] != "registry.example.com" {
		t.Fatalf("readback request = %#v", readback)
	}
	domain, _ := decodeObject(t, stdout)["custom_domain"].(map[string]any)
	if domain == nil || domain["domain"] != "registry.example.com" || domain["instance"] != "cri-123" || domain["module"] != "Registry" || domain["cert_id"] != "26927444" {
		t.Fatalf("custom_domain = %#v; stdout=%s", domain, stdout)
	}
	if domain["domain_type"] != "USER" || domain["endpoint_type"] != "internet" || domain["region_id"] != "ap-southeast-1" {
		t.Fatalf("read-only view fields missing: %#v", domain)
	}
	if domain["create_time"] != float64(1571926439000) || domain["modified_time"] != float64(1638259914000) {
		t.Fatalf("timestamps must pass through as integers: %#v", domain)
	}
}

func TestACRCustomDomainCreatePassesCertRegionID(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-create", "Code": "success"},
		fakeACRCustomDomain("registry.example.com", "26927444"),
	}}
	runCLI := acrCustomDomainCaller(t, fake)

	_, stderr, code := runCLI("acr", "instance", "custom-domain", "create", "registry.example.com",
		"--instance", "cri-123", "--module", "Registry", "--cert-id", "26927444", "--cert-region-id", "cn-hangzhou", "--region", "ap-southeast-1")
	if code != 0 {
		t.Fatalf("create exit %d stderr=%s", code, stderr)
	}
	if fake.calls[0].request["CertRegionId"] != "cn-hangzhou" {
		t.Fatalf("CertRegionId = %#v", fake.calls[0].request["CertRegionId"])
	}
}

func TestACRCustomDomainCreateRequiresIdentityAndCertificate(t *testing.T) {
	t.Parallel()
	for _, args := range [][]string{
		{"acr", "instance", "custom-domain", "create", "registry.example.com", "--instance", "cri-123", "--module", "Registry"},
		{"acr", "instance", "custom-domain", "create", "registry.example.com", "--instance", "cri-123", "--cert-id", "26927444"},
		{"acr", "instance", "custom-domain", "create", "registry.example.com", "--module", "Registry", "--cert-id", "26927444"},
		{"acr", "instance", "custom-domain", "create", "--instance", "cri-123", "--module", "Registry", "--cert-id", "26927444"},
	} {
		fake := &fakeSpecCaller{}
		runCLI := acrCustomDomainCaller(t, fake)
		stdout, _, code := runCLI(append(args, "--region", "ap-southeast-1")...)
		if code != 1 {
			t.Fatalf("create missing required input exit %d, want 1; args=%v stdout=%s", code, args, stdout)
		}
		if len(fake.calls) != 0 {
			t.Fatalf("invalid input must not call cloud: %#v", fake.calls)
		}
	}
}

func TestACRCustomDomainGetMapsTripleKey(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{fakeACRCustomDomain("registry.example.com", "26927444")}}
	runCLI := acrCustomDomainCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "instance", "custom-domain", "get", "registry.example.com",
		"--instance", "cri-123", "--module", "Registry", "--region", "ap-southeast-1")
	if code != 0 {
		t.Fatalf("get exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 1 || fake.calls[0].operation != "GetInstanceCustomizedDomain" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	request := fake.calls[0].request
	if request["InstanceId"] != "cri-123" || request["ModuleName"] != "Registry" || request["Domain"] != "registry.example.com" {
		t.Fatalf("get request = %#v", request)
	}
	if domain, _ := decodeObject(t, stdout)["custom_domain"].(map[string]any); domain == nil || domain["cert_id"] != "26927444" {
		t.Fatalf("get output = %s", stdout)
	}
}

func TestACRCustomDomainGetAbsentNotFound(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{
		errors: []error{ecerrors.NotFound("NotFound", "resource not found", ecerrors.WithRequestID("req-get"),
			ecerrors.WithRawCause("DOMAIN_NOT_EXIST", "Domain not exist."))},
	}
	runCLI := acrCustomDomainCaller(t, fake)

	stdout, _, code := runCLI("acr", "instance", "custom-domain", "get", "absent.example.com",
		"--instance", "cri-123", "--module", "Registry", "--region", "ap-southeast-1")
	if code != 4 {
		t.Fatalf("get absent exit %d, want 4; stdout=%s", code, stdout)
	}
	if got := errorCode(t, stdout); got != "NotFound" {
		t.Fatalf("error.code = %q, want NotFound; stdout=%s", got, stdout)
	}
	errObj, _ := decodeObject(t, stdout)["error"].(map[string]any)
	if errObj["kind"] != "not_found" {
		t.Fatalf("error.kind = %#v, want not_found", errObj["kind"])
	}
}

func TestACRCustomDomainUpdateRebindsCertificate(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-update", "Code": "success", "IsSuccess": true},
		fakeACRCustomDomain("registry.example.com", "25351157"),
	}}
	runCLI := acrCustomDomainCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "instance", "custom-domain", "update", "registry.example.com",
		"--instance", "cri-123", "--module", "Registry", "--cert-id", "25351157", "--region", "ap-southeast-1")
	if code != 0 {
		t.Fatalf("update exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 2 || fake.calls[0].operation != "UpdateInstanceCustomizedDomain" || fake.calls[1].operation != "GetInstanceCustomizedDomain" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	request := fake.calls[0].request
	if request["InstanceId"] != "cri-123" || request["ModuleName"] != "Registry" || request["Domain"] != "registry.example.com" || request["CertId"] != "25351157" {
		t.Fatalf("update request = %#v", request)
	}
	if domain, _ := decodeObject(t, stdout)["custom_domain"].(map[string]any); domain == nil || domain["cert_id"] != "25351157" {
		t.Fatalf("update readback = %s", stdout)
	}
}

func TestACRCustomDomainUpdateRequiresCertID(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{}
	runCLI := acrCustomDomainCaller(t, fake)

	stdout, _, code := runCLI("acr", "instance", "custom-domain", "update", "registry.example.com",
		"--instance", "cri-123", "--module", "Registry", "--region", "ap-southeast-1")
	if code != 1 {
		t.Fatalf("update without --cert-id exit %d, want 1; stdout=%s", code, stdout)
	}
	if len(fake.calls) != 0 {
		t.Fatalf("update without --cert-id must not call cloud: %#v", fake.calls)
	}
}

func TestACRCustomDomainUpdateAbsentNotFound(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{
		errors: []error{ecerrors.NotFound("NotFound", "resource not found", ecerrors.WithRequestID("req-update"),
			ecerrors.WithRawCause("DOMAIN_NOT_EXIST", "Domain not exist."))},
	}
	runCLI := acrCustomDomainCaller(t, fake)

	stdout, _, code := runCLI("acr", "instance", "custom-domain", "update", "absent.example.com",
		"--instance", "cri-123", "--module", "Registry", "--cert-id", "26927444", "--region", "ap-southeast-1")
	if code != 4 {
		t.Fatalf("update absent exit %d, want 4; stdout=%s", code, stdout)
	}
	if got := errorCode(t, stdout); got != "NotFound" {
		t.Fatalf("error.code = %q, want NotFound; stdout=%s", got, stdout)
	}
	if len(fake.calls) != 1 || fake.calls[0].operation != "UpdateInstanceCustomizedDomain" {
		t.Fatalf("absent update must stop at the update call: %#v", fake.calls)
	}
}

func TestACRCustomDomainDeleteEmitsDeleted(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-delete", "Code": "success", "IsSuccess": true},
	}}
	runCLI := acrCustomDomainCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "instance", "custom-domain", "delete", "registry.example.com",
		"--instance", "cri-123", "--module", "Registry", "--region", "ap-southeast-1")
	if code != 0 {
		t.Fatalf("delete exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 1 || fake.calls[0].operation != "DeleteInstanceCustomizedDomain" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	request := fake.calls[0].request
	if request["InstanceId"] != "cri-123" || request["ModuleName"] != "Registry" || request["Domain"] != "registry.example.com" {
		t.Fatalf("delete request = %#v", request)
	}
	if _, ok := request["CertId"]; ok {
		t.Fatalf("delete must not send CertId: %#v", request)
	}
	out := decodeObject(t, stdout)
	if out["deleted"] != true {
		t.Fatalf("delete output missing deleted=true: %s", stdout)
	}
	domain, _ := out["custom_domain"].(map[string]any)
	if domain == nil || domain["domain"] != "registry.example.com" || domain["instance"] != "cri-123" || domain["module"] != "Registry" {
		t.Fatalf("delete identity echo = %#v; stdout=%s", domain, stdout)
	}
}

func TestACRCustomDomainDeleteAbsentNotFound(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{
		errors: []error{ecerrors.NotFound("NotFound", "resource not found", ecerrors.WithRequestID("req-delete"),
			ecerrors.WithRawCause("DOMAIN_NOT_EXIST", "Domain not exist."))},
	}
	runCLI := acrCustomDomainCaller(t, fake)

	stdout, _, code := runCLI("acr", "instance", "custom-domain", "delete", "absent.example.com",
		"--instance", "cri-123", "--module", "Registry", "--region", "ap-southeast-1")
	if code != 4 {
		t.Fatalf("delete absent exit %d, want 4; stdout=%s", code, stdout)
	}
	if got := errorCode(t, stdout); got != "NotFound" {
		t.Fatalf("error.code = %q, want NotFound; stdout=%s", got, stdout)
	}
}

func TestACRCustomDomainDeleteUnboundIdempotentSuccess(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-delete-unbound", "Code": "success", "IsSuccess": true},
	}}
	runCLI := acrCustomDomainCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "instance", "custom-domain", "delete", "absent.example.com",
		"--instance", "cri-123", "--module", "Registry", "--region", "ap-southeast-1")
	if code != 0 {
		t.Fatalf("delete unbound exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 1 || fake.calls[0].operation != "DeleteInstanceCustomizedDomain" {
		t.Fatalf("unbound delete must call DeleteInstanceCustomizedDomain once: %#v", fake.calls)
	}
	out := decodeObject(t, stdout)
	if out["deleted"] != true {
		t.Fatalf("unbound delete output missing deleted=true: %s", stdout)
	}
	domain, _ := out["custom_domain"].(map[string]any)
	if domain == nil || domain["domain"] != "absent.example.com" || domain["instance"] != "cri-123" || domain["module"] != "Registry" {
		t.Fatalf("unbound delete identity echo = %#v; stdout=%s", domain, stdout)
	}
}

func TestACRCustomDomainAliasAndHelp(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{}
	runCLI := acrCustomDomainCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "instance", "cd", "--help")
	if code != 0 {
		t.Fatalf("alias help exit %d stderr=%s", code, stderr)
	}
	if !strings.Contains(stdout, "custom-domain") {
		t.Fatalf("alias help must document custom-domain: %s", stdout)
	}
}

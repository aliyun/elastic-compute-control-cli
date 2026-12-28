package spec_resource

import (
	"strings"
	"testing"
	"time"

	"github.com/aliyun/elastic-compute-control-cli/pkg/engine"
	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/spec"
)

func acrInstanceCaller(t *testing.T, fake *fakeSpecCaller) func(args ...string) (string, string, int) {
	t.Helper()
	return withCaller(func(_ string, _ string, resource spec.ResourceSpec, _ string, _ func(string) string) (engine.Caller, error) {
		if resource.Product != "acr" || resource.Resource != "instance" || resource.APIProduct != "cr" {
			t.Fatalf("resource = %#v, want acr/instance with cr API product", resource)
		}
		return fake, nil
	})
}

func fakeACRInstance(id, name, status, spec string) map[string]any {
	return map[string]any{
		"InstanceId":            id,
		"InstanceName":          name,
		"InstanceStatus":        status,
		"InstanceSpecification": spec,
		"RegionId":              "cn-beijing",
		"ResourceGroupId":       "rg-acfm2xwmxvrzq6q",
		"CreateTime":            "1571926439000",
		"ModifiedTime":          "1571926440000",
		"Tags": []any{
			map[string]any{"TagKey": "env", "TagValue": "prod"},
		},
	}
}

func TestACRInstanceListUsesListInstance(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{{
		"RequestId":  "req-list",
		"TotalCount": 1,
		"Instances":  []any{fakeACRInstance("cri-123", "test12333", "RUNNING", "Enterprise_Basic")},
	}}}
	runCLI := acrInstanceCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "instance", "list", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("acr instance list exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 1 || fake.calls[0].operation != "ListInstance" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	request := fake.calls[0].request
	if request["PageNo"] != 1 || request["PageSize"] != 100 {
		t.Fatalf("list request = %#v", request)
	}
	if _, ok := request["InstanceStatus"]; ok {
		t.Fatalf("unfiltered list must not send InstanceStatus: %#v", request)
	}
	out := decodeObject(t, stdout)
	instances, _ := out["instances"].([]any)
	if out["total"] != float64(1) || len(instances) != 1 {
		t.Fatalf("unexpected list output: %s", stdout)
	}
	first, _ := instances[0].(map[string]any)
	if first["id"] != "cri-123" || first["name"] != "test12333" || first["status"] != "RUNNING" ||
		first["spec"] != "Enterprise_Basic" || first["region"] != "cn-beijing" ||
		first["resource_group"] != "rg-acfm2xwmxvrzq6q" || first["create_time"] != "1571926439000" {
		t.Fatalf("instance = %#v; stdout=%s", first, stdout)
	}
	tags, _ := first["tags"].(map[string]any)
	if tags["env"] != "prod" {
		t.Fatalf("tags = %#v; stdout=%s", first["tags"], stdout)
	}
	pagination, _ := out["pagination"].(map[string]any)
	if pagination["page"] != float64(1) || pagination["limit"] != float64(100) || pagination["returned"] != float64(1) {
		t.Fatalf("pagination = %#v; stdout=%s", pagination, stdout)
	}
}

func TestACRInstanceListMapsFiltersAndPage(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{{
		"RequestId":  "req-list",
		"TotalCount": 2,
		"Instances":  []any{fakeACRInstance("cri-123", "test12333", "RUNNING", "Enterprise_Basic")},
	}}}
	runCLI := acrInstanceCaller(t, fake)

	stdout, stderr, code := runCLI(
		"acr", "instance", "list", "--region", "cn-beijing",
		"--filter", "status=RUNNING",
		"--filter", "resource-group=rg-acfm2xwmxvrzq6q",
		"--page", "1", "--limit", "1",
	)
	if code != 0 {
		t.Fatalf("acr instance list filters exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	request := fake.calls[0].request
	if request["InstanceStatus"] != "RUNNING" || request["ResourceGroupId"] != "rg-acfm2xwmxvrzq6q" ||
		request["PageNo"] != 1 || request["PageSize"] != 1 {
		t.Fatalf("filtered list request = %#v", request)
	}
	out := decodeObject(t, stdout)
	pagination, _ := out["pagination"].(map[string]any)
	if pagination["has_more"] != true || pagination["next_page"] != float64(2) {
		t.Fatalf("pagination = %#v; stdout=%s", pagination, stdout)
	}
}

func TestACRInstanceListEmptyReturnsEmptyArray(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{{
		"RequestId":  "req-empty",
		"TotalCount": 0,
		"Instances":  []any{},
	}}}
	runCLI := acrInstanceCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "instance", "list", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("acr instance list empty exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	out := decodeObject(t, stdout)
	instances, ok := out["instances"].([]any)
	if !ok || len(instances) != 0 || out["total"] != float64(0) {
		t.Fatalf("empty list output = %#v; stdout=%s", out, stdout)
	}
}

func TestACRInstanceGetUsesGetInstance(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{{
		"RequestId":             "req-get",
		"InstanceId":            "cri-123",
		"InstanceName":          "test12333",
		"InstanceStatus":        "RUNNING",
		"InstanceSpecification": "Enterprise_Basic",
		"ResourceGroupId":       "rg-acfm2xwmxvrzq6q",
		"CreateTime":            1571926439000,
		"ModifiedTime":          1571926440000,
		"Tags": []any{
			map[string]any{"TagKey": "env", "TagValue": "prod"},
		},
	}}}
	runCLI := acrInstanceCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "instance", "get", "cri-123", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("acr instance get exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 1 || fake.calls[0].operation != "GetInstance" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	if fake.calls[0].request["InstanceId"] != "cri-123" {
		t.Fatalf("get request = %#v", fake.calls[0].request)
	}
	instance, _ := decodeObject(t, stdout)["instance"].(map[string]any)
	if instance == nil || instance["id"] != "cri-123" || instance["status"] != "RUNNING" ||
		instance["spec"] != "Enterprise_Basic" || instance["resource_group"] != "rg-acfm2xwmxvrzq6q" {
		t.Fatalf("instance = %#v; stdout=%s", instance, stdout)
	}
	if instance["create_time"] != float64(1571926439000) {
		t.Fatalf("create_time = %#v; stdout=%s", instance["create_time"], stdout)
	}
	if _, ok := instance["region"]; ok {
		t.Fatalf("GetInstance output must not carry region: %#v", instance)
	}
	tags, _ := instance["tags"].(map[string]any)
	if tags["env"] != "prod" {
		t.Fatalf("tags = %#v; stdout=%s", instance["tags"], stdout)
	}
}

func TestACRInstanceGetEmptyResponseReturnsNotFound(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{{
		"RequestId":  "req-missing",
		"InstanceId": "",
	}}}
	runCLI := acrInstanceCaller(t, fake)

	stdout, _, code := runCLI("acr", "instance", "get", "cri-missing", "--region", "cn-beijing")
	if code != 4 {
		t.Fatalf("acr instance get missing exit %d, want 4; stdout=%s", code, stdout)
	}
	if got := errorCode(t, stdout); got != "NotFound" {
		t.Fatalf("error.code = %q, want NotFound; stdout=%s", got, stdout)
	}
}

func TestACRInstanceGetNotFoundPassesThrough(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{errors: []error{
		ecerrors.NotFound("InstanceNotFound", "instance cri-missing does not exist", ecerrors.WithRequestID("req-nf")),
	}}
	runCLI := acrInstanceCaller(t, fake)

	stdout, _, code := runCLI("acr", "instance", "get", "cri-missing", "--region", "cn-beijing")
	if code != 4 {
		t.Fatalf("acr instance get not found exit %d, want 4; stdout=%s", code, stdout)
	}
	if got := errorCode(t, stdout); got != "InstanceNotFound" {
		t.Fatalf("error.code = %q, want InstanceNotFound; stdout=%s", got, stdout)
	}
}

func TestACRInstanceGetServiceErrorPassesThrough(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{errors: []error{
		ecerrors.Service("SystemError", "internal system error", false, ecerrors.WithRequestID("req-sys")),
	}}
	runCLI := acrInstanceCaller(t, fake)

	stdout, _, code := runCLI("acr", "instance", "get", "cri-123", "--region", "cn-beijing")
	if code != 2 {
		t.Fatalf("acr instance get system error exit %d, want 2; stdout=%s", code, stdout)
	}
	if got := errorCode(t, stdout); got != "SystemError" {
		t.Fatalf("error.code = %q, want SystemError; stdout=%s", got, stdout)
	}
	actions, _ := decodeObject(t, stdout)["actions"].([]any)
	if len(actions) != 1 {
		t.Fatalf("actions = %#v; stdout=%s", actions, stdout)
	}
	action, _ := actions[0].(map[string]any)
	if action["action_name"] != "GetInstance" || action["request_id"] != "req-sys" {
		t.Fatalf("action = %#v; stdout=%s", action, stdout)
	}
}

func fakeACRCreateResponse(id, orderID string) map[string]any {
	return map[string]any{
		"RequestId": "req-create",
		"Code":      "Success",
		"Success":   true,
		"Data":      map[string]any{"InstanceId": id, "OrderId": orderID},
	}
}

func fakeACRRefundResponse(orderID string) map[string]any {
	return map[string]any{
		"RequestId": "req-refund",
		"Code":      "Success",
		"Success":   true,
		"Data":      map[string]any{"OrderId": orderID},
	}
}

func TestACRInstanceCreateMapsBSSRequest(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		fakeACRCreateResponse("cri-new", "order-1"),
		fakeACRInstance("cri-new", "my-instance", "RUNNING", "Enterprise_Basic"),
	}}
	runCLI := acrInstanceCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "instance", "create", "--name", "my-instance", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("create exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 2 || fake.calls[0].operation != "CreateInstance" || fake.calls[1].operation != "GetInstance" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	if len(fake.routes) != 1 || fake.routes[0].apiProduct != "bssopenapi" || fake.routes[0].endpointRegion != "cn-hangzhou" {
		t.Fatalf("routes = %#v", fake.routes)
	}
	request := fake.calls[0].request
	if request["ProductCode"] != "acr" || request["SubscriptionType"] != "Subscription" ||
		request["ProductType"] != "acr_ee_public_cn" || request["Period"] != 1 || request["RenewalStatus"] != "ManualRenewal" {
		t.Fatalf("create request = %#v", request)
	}
	if request["Parameter.1.Code"] != "InstanceType" || request["Parameter.1.Value"] != "Basic" ||
		request["Parameter.2.Code"] != "InstanceName" || request["Parameter.2.Value"] != "my-instance" ||
		request["Parameter.3.Code"] != "Region" || request["Parameter.3.Value"] != "cn-beijing" ||
		request["Parameter.4.Code"] != "DefaultOssBucket" || request["Parameter.4.Value"] != true {
		t.Fatalf("create Parameter.N = %#v", request)
	}
	if _, ok := request["Parameter.5.Code"]; ok {
		t.Fatalf("InstanceStorageName must be omitted by default: %#v", request)
	}
	if token, _ := request["ClientToken"].(string); token == "" {
		t.Fatalf("ClientToken must be auto-generated: %#v", request)
	}
	instance, _ := decodeObject(t, stdout)["instance"].(map[string]any)
	if instance == nil || instance["id"] != "cri-new" || instance["order_id"] != "order-1" || instance["status"] != "RUNNING" {
		t.Fatalf("create instance = %#v; stdout=%s", instance, stdout)
	}
}

func TestACRInstanceCreateIntlSiteAndSpec(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		fakeACRCreateResponse("cri-new", "order-1"),
		fakeACRInstance("cri-new", "my-instance", "RUNNING", "Enterprise_Advanced"),
	}}
	runCLI := acrInstanceCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "instance", "create", "--name", "my-instance", "--spec", "advanced", "--site", "intl", "--region", "ap-southeast-1")
	if code != 0 {
		t.Fatalf("create intl exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	request := fake.calls[0].request
	if request["ProductType"] != "acr_ee_public_intl" || request["Parameter.1.Value"] != "Advanced" {
		t.Fatalf("intl create request = %#v", request)
	}
	if fake.routes[0].endpointRegion != "ap-southeast-1" {
		t.Fatalf("intl endpoint route = %#v", fake.routes)
	}
}

func TestACRInstanceCreateAutoRenewalAndStorage(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		fakeACRCreateResponse("cri-new", "order-1"),
		fakeACRInstance("cri-new", "my-instance", "RUNNING", "Enterprise_Basic"),
	}}
	runCLI := acrInstanceCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "instance", "create", "--name", "my-instance",
		"--renewal-status", "auto", "--renew-period", "3",
		"--default-oss-bucket=false", "--instance-storage-name", "my-bucket", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("create auto renewal exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	request := fake.calls[0].request
	if request["RenewalStatus"] != "AutoRenewal" || request["RenewPeriod"] != 3 {
		t.Fatalf("renewal request = %#v", request)
	}
	if request["Parameter.4.Value"] != false || request["Parameter.5.Code"] != "InstanceStorageName" || request["Parameter.5.Value"] != "my-bucket" {
		t.Fatalf("storage Parameter.N = %#v", request)
	}
}

func TestACRInstanceCreateIdempotencyKey(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		fakeACRCreateResponse("cri-new", "order-1"),
		fakeACRInstance("cri-new", "my-instance", "RUNNING", "Enterprise_Basic"),
	}}
	runCLI := acrInstanceCaller(t, fake)

	_, stderr, code := runCLI("acr", "instance", "create", "--name", "my-instance", "--idempotency-key", "token-abc", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("create idempotency exit %d stderr=%s", code, stderr)
	}
	if fake.calls[0].request["ClientToken"] != "token-abc" {
		t.Fatalf("ClientToken = %#v", fake.calls[0].request["ClientToken"])
	}
}

func TestACRInstanceCreateNoWaitReturnsOnlyIDAndOrder(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{fakeACRCreateResponse("cri-new", "order-1")}}
	runCLI := acrInstanceCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "instance", "create", "--name", "my-instance", "--no-wait", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("create no-wait exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 1 || fake.calls[0].operation != "CreateInstance" {
		t.Fatalf("no-wait must not read back: %#v", fake.calls)
	}
	instance, _ := decodeObject(t, stdout)["instance"].(map[string]any)
	if instance == nil || instance["id"] != "cri-new" || instance["order_id"] != "order-1" {
		t.Fatalf("no-wait instance = %#v; stdout=%s", instance, stdout)
	}
	if _, ok := instance["status"]; ok {
		t.Fatalf("no-wait must not claim status: %#v", instance)
	}
}

func TestACRInstanceCreatePeriodMinNotClientEnforced(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{fakeACRCreateResponse("cri-new", "order-1")}}
	runCLI := acrInstanceCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "instance", "create", "--name", "my-instance", "--period", "0", "--no-wait", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("create period 0 exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 1 || fake.calls[0].operation != "CreateInstance" {
		t.Fatalf("period below schema min must keep reaching the API unchanged: %#v", fake.calls)
	}
}

func TestACRInstanceCreateRequireWhen(t *testing.T) {
	t.Parallel()
	cases := [][]string{
		{"--renewal-status", "auto"},
		{"--default-oss-bucket=false"},
	}
	for _, extra := range cases {
		fake := &fakeSpecCaller{}
		runCLI := acrInstanceCaller(t, fake)
		args := append([]string{"acr", "instance", "create", "--name", "my-instance", "--region", "cn-beijing"}, extra...)
		stdout, _, code := runCLI(args...)
		if code == 0 || len(fake.calls) != 0 {
			t.Fatalf("require_when %v must fail client-side: code=%d calls=%#v stdout=%s", extra, code, fake.calls, stdout)
		}
		if got := errorCode(t, stdout); got != "MissingParameter" {
			t.Fatalf("require_when %v error.code = %q, want MissingParameter; stdout=%s", extra, got, stdout)
		}
	}
}

func TestACRInstanceCreateInitErrorFailsWaiter(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		fakeACRCreateResponse("cri-new", "order-1"),
		fakeACRInstance("cri-new", "my-instance", "INIT_ERROR", "Enterprise_Basic"),
	}}
	runCLI := acrInstanceCaller(t, fake)

	stdout, _, code := runCLI("acr", "instance", "create", "--name", "my-instance", "--region", "cn-beijing")
	if code == 0 {
		t.Fatalf("INIT_ERROR must fail the waiter: stdout=%s", stdout)
	}
}

func TestACRInstanceDeleteMapsBSSRequestAndWaitsAbsent(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		fakeACRRefundResponse("refund-order-1"),
		{"RequestId": "req-list", "TotalCount": 0, "Instances": []any{}},
	}}
	runCLI := acrInstanceCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "instance", "delete", "cri-123", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("delete exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 2 || fake.calls[0].operation != "RefundInstance" || fake.calls[1].operation != "ListInstance" {
		t.Fatalf("delete calls = %#v", fake.calls)
	}
	if len(fake.routes) != 1 || fake.routes[0].apiProduct != "bssopenapi" || fake.routes[0].endpointRegion != "cn-hangzhou" {
		t.Fatalf("delete routes = %#v", fake.routes)
	}
	request := fake.calls[0].request
	if request["ProductCode"] != "acr" || request["ProductType"] != "acr_ee_public_cn" ||
		request["ImmediatelyRelease"] != 1 || request["InstanceId"] != "cri-123" {
		t.Fatalf("delete request = %#v", request)
	}
	if token, _ := request["ClientToken"].(string); token == "" {
		t.Fatalf("delete ClientToken must be auto-generated: %#v", request)
	}
	out := decodeObject(t, stdout)
	if out["id"] != "cri-123" || out["order_id"] != "refund-order-1" || out["deleted"] != true {
		t.Fatalf("delete output = %#v; stdout=%s", out, stdout)
	}
	if _, ok := out["deletion_requested"]; ok {
		t.Fatalf("waited delete must not report deletion_requested: %#v", out)
	}
	if _, ok := out["delete_option_results"]; ok {
		t.Fatalf("delete without --delete-option must not report cleanup results: %#v", out)
	}
}

func TestACRInstanceDeleteNoWaitReportsDeletionRequested(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{fakeACRRefundResponse("refund-order-1")}}
	runCLI := acrInstanceCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "instance", "delete", "cri-123", "--no-wait", "--site", "intl", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("delete no-wait exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 1 || fake.calls[0].operation != "RefundInstance" {
		t.Fatalf("no-wait delete must not probe list: %#v", fake.calls)
	}
	if fake.calls[0].request["ProductType"] != "acr_ee_public_intl" || fake.routes[0].endpointRegion != "ap-southeast-1" {
		t.Fatalf("intl delete request/route = %#v / %#v", fake.calls[0].request, fake.routes)
	}
	out := decodeObject(t, stdout)
	if out["id"] != "cri-123" || out["order_id"] != "refund-order-1" || out["deletion_requested"] != true {
		t.Fatalf("no-wait delete output = %#v; stdout=%s", out, stdout)
	}
	if _, ok := out["deleted"]; ok {
		t.Fatalf("no-wait delete must not claim deleted: %#v", out)
	}
}

func TestACRInstanceDeleteNotFoundExit4(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{errors: []error{
		ecerrors.NotFound("NotFound", "The specific resource is not exists.", ecerrors.WithRequestID("req-nf")),
	}}
	runCLI := acrInstanceCaller(t, fake)

	stdout, _, code := runCLI("acr", "instance", "delete", "cri-missing", "--region", "cn-beijing")
	if code != 4 {
		t.Fatalf("delete not found exit %d, want 4; stdout=%s", code, stdout)
	}
}

func TestACRInstanceDeleteNotApplicablePassesThrough(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{errors: []error{
		ecerrors.Service("NotApplicable", "The API is not applicable to the user", false, ecerrors.WithRequestID("req-na")),
	}}
	runCLI := acrInstanceCaller(t, fake)

	stdout, _, code := runCLI("acr", "instance", "delete", "cri-123", "--region", "cn-beijing")
	if code != 2 {
		t.Fatalf("delete NotApplicable exit %d, want 2; stdout=%s", code, stdout)
	}
	if got := errorCode(t, stdout); got != "NotApplicable" {
		t.Fatalf("error.code = %q, want NotApplicable; stdout=%s", got, stdout)
	}
}

func TestACRInstanceCreateBusinessErrorPassesThrough(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{errors: []error{
		ecerrors.Service("CloudAPIError", "balance not enough", false, ecerrors.WithRequestID("req-biz"), ecerrors.WithRawCause("InvalidParameter", "balance not enough")),
	}}
	runCLI := acrInstanceCaller(t, fake)

	stdout, _, code := runCLI("acr", "instance", "create", "--name", "my-instance", "--region", "cn-beijing")
	if code != 2 {
		t.Fatalf("create business error exit %d, want 2; stdout=%s", code, stdout)
	}
	if got := errorCode(t, stdout); got != "CloudAPIError" {
		t.Fatalf("error.code = %q, want CloudAPIError; stdout=%s", got, stdout)
	}
}

func countSpecCalls(fake *fakeSpecCaller, operation string) int {
	count := 0
	for _, call := range fake.calls {
		if call.operation == operation {
			count++
		}
	}
	return count
}

func TestACRInstanceCreateDefaultWaitUsesCreateWaiterTimeout(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{
		responses:             []map[string]any{fakeACRCreateResponse("cri-new", "order-1")},
		responseWhenExhausted: fakeACRInstance("cri-new", "my-instance", "PENDING", "Enterprise_Basic"),
	}
	runCLI := acrInstanceCaller(t, fake)

	started := time.Now()
	stdout, _, code := runCLI("acr", "instance", "create", "--name", "my-instance", "--region", "cn-beijing")
	elapsed := time.Since(started)
	if code != 3 {
		t.Fatalf("create default timeout exit %d, want 3; stdout=%s", code, stdout)
	}
	if got := errorCode(t, stdout); got != "WaitTimeout" {
		t.Fatalf("error.code = %q, want WaitTimeout; stdout=%s", got, stdout)
	}
	if elapsed < 590*time.Millisecond {
		t.Fatalf("create default wait elapsed = %s, want >= 590ms for the scaled 600s create waiter", elapsed)
	}
	probes := countSpecCalls(fake, "GetInstance")
	if probes < 1 || probes > 121 {
		t.Fatalf("GetInstance probes = %d, want [1,121] for the scaled 600s create waiter", probes)
	}
}

func TestACRInstanceCreateDefaultWaitSucceedsAfterLongPending(t *testing.T) {
	t.Parallel()
	responses := []map[string]any{fakeACRCreateResponse("cri-new", "order-1")}
	for pending := 0; pending < 64; pending++ {
		responses = append(responses, fakeACRInstance("cri-new", "my-instance", "PENDING", "Enterprise_Basic"))
	}
	fake := &fakeSpecCaller{
		responses:             responses,
		responseWhenExhausted: fakeACRInstance("cri-new", "my-instance", "RUNNING", "Enterprise_Basic"),
	}
	runCLI := acrInstanceCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "instance", "create", "--name", "my-instance", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("create long pending exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	instance, _ := decodeObject(t, stdout)["instance"].(map[string]any)
	if instance == nil || instance["id"] != "cri-new" || instance["status"] != "RUNNING" {
		t.Fatalf("create instance = %#v; stdout=%s", instance, stdout)
	}
	if probes := countSpecCalls(fake, "GetInstance"); probes < 65 {
		t.Fatalf("GetInstance probes = %d, want at least 65 (64 pending + running)", probes)
	}
}

func TestACRInstanceCreateExplicitTimeoutOverridesWaiter(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{
		responses:             []map[string]any{fakeACRCreateResponse("cri-new", "order-1")},
		responseWhenExhausted: fakeACRInstance("cri-new", "my-instance", "PENDING", "Enterprise_Basic"),
	}
	runCLI := acrInstanceCaller(t, fake)

	stdout, _, code := runCLI("acr", "instance", "create", "--name", "my-instance", "--timeout", "50ms", "--region", "cn-beijing")
	if code != 3 {
		t.Fatalf("create explicit timeout exit %d, want 3; stdout=%s", code, stdout)
	}
	if got := errorCode(t, stdout); got != "WaitTimeout" {
		t.Fatalf("error.code = %q, want WaitTimeout; stdout=%s", got, stdout)
	}
	probes := countSpecCalls(fake, "GetInstance")
	if probes < 1 || probes > 25 {
		t.Fatalf("GetInstance probes = %d, want [1,25] for explicit --timeout 50ms", probes)
	}
}

func TestACRInstanceDeleteDefaultWaitUsesDeleteWaiterTimeout(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{
		responses: []map[string]any{fakeACRRefundResponse("refund-order-1")},
		responseWhenExhausted: map[string]any{
			"RequestId":  "req-list",
			"TotalCount": 1,
			"Instances":  []any{fakeACRInstance("cri-123", "my-instance", "DELETING", "Enterprise_Basic")},
		},
	}
	runCLI := acrInstanceCaller(t, fake)

	started := time.Now()
	stdout, _, code := runCLI("acr", "instance", "delete", "cri-123", "--region", "cn-beijing")
	elapsed := time.Since(started)
	if code != 3 {
		t.Fatalf("delete default timeout exit %d, want 3; stdout=%s", code, stdout)
	}
	if got := errorCode(t, stdout); got != "WaitTimeout" {
		t.Fatalf("error.code = %q, want WaitTimeout; stdout=%s", got, stdout)
	}
	if elapsed < 290*time.Millisecond {
		t.Fatalf("delete default wait elapsed = %s, want >= 290ms for the scaled 300s delete waiter", elapsed)
	}
	probes := countSpecCalls(fake, "ListInstance")
	if probes < 1 || probes > 61 {
		t.Fatalf("ListInstance probes = %d, want [1,61] for the scaled 300s delete waiter", probes)
	}
}

func fakeACRBucketInfoResponse(accountID, location string) map[string]any {
	return map[string]any{
		"Bucket": map[string]any{
			"Owner":    map[string]any{"ID": accountID},
			"Location": location,
		},
	}
}

func acrDeleteOptionResponses() []map[string]any {
	return []map[string]any{
		fakeACRRefundResponse("refund-order-1"),
		{"RequestId": "req-list", "TotalCount": 0, "Instances": []any{}},
		fakeACRBucketInfoResponse("1234567890", "oss-cn-beijing"),
		{},
		{},
		{},
		{},
	}
}

func TestACRInstanceDeleteOptionUnknownValueRejectedBeforeCloud(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{}
	runCLI := acrInstanceCaller(t, fake)

	stdout, _, code := runCLI("acr", "instance", "delete", "cri-123", "--delete-option", "custom-bucket", "--region", "cn-beijing")
	if code != 1 {
		t.Fatalf("unknown delete-option exit %d, want 1; stdout=%s", code, stdout)
	}
	if got := errorCode(t, stdout); got != "InvalidParameter" {
		t.Fatalf("error.code = %q, want InvalidParameter; stdout=%s", got, stdout)
	}
	if len(fake.calls) != 0 {
		t.Fatalf("unknown delete-option must not call cloud APIs: %#v", fake.calls)
	}
}

func TestACRInstanceDeleteOptionConflictsNoWait(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{}
	runCLI := acrInstanceCaller(t, fake)

	stdout, _, code := runCLI("acr", "instance", "delete", "cri-123", "--delete-option", "default-oss-bucket", "--no-wait", "--region", "cn-beijing")
	if code != 1 {
		t.Fatalf("conflicting delete exit %d, want 1; stdout=%s", code, stdout)
	}
	if got := errorCode(t, stdout); got != "ConflictingParameters" {
		t.Fatalf("error.code = %q, want ConflictingParameters; stdout=%s", got, stdout)
	}
	if len(fake.calls) != 0 {
		t.Fatalf("conflicting delete must not call cloud APIs: %#v", fake.calls)
	}
}

func TestACRInstanceDeleteOptionCleanedReportsSeparately(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: acrDeleteOptionResponses(), pinnedAccountID: "1234567890"}
	runCLI := acrInstanceCaller(t, fake)

	stdout, stderr, code := runCLI("acr", "instance", "delete", "cri-123", "--delete-option", "default-oss-bucket", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("delete-option exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	wantOperations := []string{"RefundInstance", "ListInstance", "GetBucketInfo", "ListObjects", "ListObjectVersions", "ListMultipartUploads", "DeleteBucket"}
	if len(fake.calls) != len(wantOperations) {
		t.Fatalf("calls = %#v, want %#v", fake.calls, wantOperations)
	}
	for index, operation := range wantOperations {
		if fake.calls[index].operation != operation {
			t.Fatalf("calls = %#v, want %#v", fake.calls, wantOperations)
		}
	}
	ossRoutes := 0
	for _, route := range fake.routes {
		if route.apiProduct == "oss" {
			ossRoutes++
		}
	}
	if ossRoutes != 5 {
		t.Fatalf("oss routes = %d, want 5; routes=%#v", ossRoutes, fake.routes)
	}
	out := decodeObject(t, stdout)
	if out["id"] != "cri-123" || out["order_id"] != "refund-order-1" || out["deleted"] != true {
		t.Fatalf("refund output = %#v; stdout=%s", out, stdout)
	}
	results, _ := out["delete_option_results"].([]any)
	if len(results) != 1 {
		t.Fatalf("delete_option_results = %#v; stdout=%s", out["delete_option_results"], stdout)
	}
	result, _ := results[0].(map[string]any)
	if result["option"] != "default-oss-bucket" || result["status"] != "cleaned" || result["bucket"] != "cri-123-registry" {
		t.Fatalf("result = %#v; stdout=%s", result, stdout)
	}
	if _, ok := result["reason"]; ok {
		t.Fatalf("cleaned result must omit reason: %#v", result)
	}
}

func TestACRInstanceDeleteOptionRetainedNonEmptyExit0(t *testing.T) {
	t.Parallel()
	responses := acrDeleteOptionResponses()
	responses[3] = map[string]any{"Contents": map[string]any{"Key": "object"}, "KeyCount": "1"}
	fake := &fakeSpecCaller{responses: responses, pinnedAccountID: "1234567890"}
	runCLI := acrInstanceCaller(t, fake)

	stdout, _, code := runCLI("acr", "instance", "delete", "cri-123", "--delete-option", "default-oss-bucket", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("retained cleanup exit %d, want 0; stdout=%s", code, stdout)
	}
	if countSpecCalls(fake, "DeleteBucket") != 0 {
		t.Fatalf("non-empty bucket must not be deleted: %#v", fake.calls)
	}
	out := decodeObject(t, stdout)
	if out["order_id"] != "refund-order-1" || out["deleted"] != true {
		t.Fatalf("refund output = %#v; stdout=%s", out, stdout)
	}
	results, _ := out["delete_option_results"].([]any)
	result, _ := results[0].(map[string]any)
	if result["status"] != "retained" || result["reason"] != "bucket still contains objects" || result["bucket"] != "cri-123-registry" {
		t.Fatalf("result = %#v; stdout=%s", result, stdout)
	}
}

func TestACRInstanceDeleteOptionRetainedUnpinnedAccount(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: acrDeleteOptionResponses()}
	runCLI := acrInstanceCaller(t, fake)

	stdout, _, code := runCLI("acr", "instance", "delete", "cri-123", "--delete-option", "default-oss-bucket", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("retained cleanup exit %d, want 0; stdout=%s", code, stdout)
	}
	if countSpecCalls(fake, "DeleteBucket") != 0 || countSpecCalls(fake, "ListObjects") != 0 {
		t.Fatalf("unverified ownership must stop after GetBucketInfo: %#v", fake.calls)
	}
	out := decodeObject(t, stdout)
	results, _ := out["delete_option_results"].([]any)
	result, _ := results[0].(map[string]any)
	if result["status"] != "retained" || result["reason"] != "bucket ownership cannot be verified from the pinned account and bucket info" {
		t.Fatalf("result = %#v; stdout=%s", result, stdout)
	}
}

func TestACRInstanceDeleteOptionNoSuchBucketCleaned(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{
		responses: []map[string]any{
			fakeACRRefundResponse("refund-order-1"),
			{"RequestId": "req-list", "TotalCount": 0, "Instances": []any{}},
		},
		errors: []error{
			nil,
			nil,
			ecerrors.NotFound("NotFound", "cri-123-registry not found",
				ecerrors.WithRawCause("NoSuchBucket", "The specified bucket does not exist."), ecerrors.WithRequestID("req-missing")),
		},
		pinnedAccountID: "1234567890",
	}
	runCLI := acrInstanceCaller(t, fake)

	stdout, _, code := runCLI("acr", "instance", "delete", "cri-123", "--delete-option", "default-oss-bucket", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("NoSuchBucket cleanup exit %d, want 0; stdout=%s", code, stdout)
	}
	if len(fake.calls) != 3 {
		t.Fatalf("NoSuchBucket must stop cleanup after GetBucketInfo: %#v", fake.calls)
	}
	out := decodeObject(t, stdout)
	results, _ := out["delete_option_results"].([]any)
	result, _ := results[0].(map[string]any)
	if result["status"] != "cleaned" {
		t.Fatalf("result = %#v; stdout=%s", result, stdout)
	}
}

func TestACRInstanceDeleteOptionFailedKeepsRefundExit2(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{
		responses: acrDeleteOptionResponses(),
		errors: []error{
			nil, nil, nil, nil, nil, nil,
			ecerrors.Service("CloudAPIError", "access denied", false,
				ecerrors.WithRawCause("AccessDenied", "You have no right to access this object."), ecerrors.WithRequestID("req-denied")),
		},
		pinnedAccountID: "1234567890",
	}
	runCLI := acrInstanceCaller(t, fake)

	stdout, _, code := runCLI("acr", "instance", "delete", "cri-123", "--delete-option", "default-oss-bucket", "--region", "cn-beijing")
	if code != 2 {
		t.Fatalf("failed cleanup exit %d, want 2; stdout=%s", code, stdout)
	}
	if got := errorCode(t, stdout); got != "DeleteOptionCleanupFailed" {
		t.Fatalf("error.code = %q, want DeleteOptionCleanupFailed; stdout=%s", got, stdout)
	}
	out := decodeObject(t, stdout)
	errObj, _ := out["error"].(map[string]any)
	detail, _ := errObj["detail"].(string)
	for _, want := range []string{"id=cri-123", "order_id=refund-order-1", "bucket=cri-123-registry", "AccessDenied"} {
		if !strings.Contains(detail, want) {
			t.Fatalf("error detail %q missing %q; stdout=%s", detail, want, stdout)
		}
	}
	actions, _ := out["actions"].([]any)
	foundDeleteBucket := false
	for _, raw := range actions {
		action, _ := raw.(map[string]any)
		if action["action_name"] == "DeleteBucket" && action["code"] == "AccessDenied" && action["request_id"] == "req-denied" {
			foundDeleteBucket = true
		}
	}
	if !foundDeleteBucket {
		t.Fatalf("actions missing failed DeleteBucket: %#v; stdout=%s", actions, stdout)
	}
}

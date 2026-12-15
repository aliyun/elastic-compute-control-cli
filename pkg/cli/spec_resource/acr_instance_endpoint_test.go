package spec_resource

import (
	"strings"
	"testing"

	"github.com/aliyun/elastic-compute-control-cli/pkg/engine"
	"github.com/aliyun/elastic-compute-control-cli/pkg/spec"
)

func acrEndpointCaller(t *testing.T, fake *fakeSpecCaller) func(args ...string) (string, string, int) {
	t.Helper()
	return withCaller(func(_ string, _ string, resource spec.ResourceSpec, _ string, _ func(string) string) (engine.Caller, error) {
		if resource.Product != "acr" || resource.Resource != "endpoint" || resource.APIProduct != "cr" {
			t.Fatalf("resource = %#v, want acr/endpoint with cr API product", resource)
		}
		return fake, nil
	})
}

func fakeEndpointInternet(enable bool, aclEnable bool) map[string]any {
	return map[string]any{
		"RequestId":  "req-get-internet",
		"Code":       "success",
		"IsSuccess":  true,
		"Enable":     enable,
		"AclEnable":  aclEnable,
		"Status":     "RUNNING",
		"AclEntries": []any{map[string]any{"Entry": "127.0.0.1/32", "Comment": "default"}},
		"Domains":    []any{map[string]any{"Domain": "cri-123-registry.cn-beijing.cr.aliyuncs.com", "Type": "SYSTEM"}},
	}
}

func fakeEndpointInternetWithStatus(enable bool, aclEnable bool, status string) map[string]any {
	response := fakeEndpointInternet(enable, aclEnable)
	if status == "" {
		delete(response, "Status")
	} else {
		response["Status"] = status
	}
	return response
}

func fakeEndpointVpc(enable bool) map[string]any {
	return map[string]any{
		"RequestId":  "req-get-vpc",
		"Code":       "success",
		"IsSuccess":  true,
		"Enable":     enable,
		"ModuleName": "registry",
		"Domains":    []any{"cri-123-registry-vpc.cn-beijing.cr.aliyuncs.com"},
		"LinkedVpcs": []any{map[string]any{"VpcId": "vpc-1", "VswitchId": "vsw-1", "Ip": "10.0.1.5", "Status": "RUNNING", "DefaultAccess": false}},
	}
}

func fakeEndpointVpcWithLinks(links []any) map[string]any {
	response := fakeEndpointVpc(true)
	response["LinkedVpcs"] = links
	return response
}

func fakeLinkedVpc(vpcID string, vswitchID string, status string) map[string]any {
	return map[string]any{"VpcId": vpcID, "VswitchId": vswitchID, "Ip": "10.0.1.5", "Status": status, "DefaultAccess": false}
}

func TestACRInstanceEndpointPositionalTypeGuard(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		args []string
	}{
		{"get bogus", []string{"get", "bogus", "--instance", "cri-123"}},
		{"get inner", []string{"get", "inner", "--instance", "cri-123"}},
		{"get padded internet", []string{"get", " internet ", "--instance", "cri-123"}},
		{"update bogus", []string{"update", "bogus", "--instance", "cri-123", "--acl-entry", "+192.0.2.0/24"}},
		{"update inner", []string{"update", "inner", "--instance", "cri-123", "--linked-vpc", "+vpc=vpc-1,vswitch=vsw-1"}},
		{"update padded internet", []string{"update", " internet ", "--instance", "cri-123", "--acl-entry", "+192.0.2.0/24"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			fake := &fakeSpecCaller{}
			runCLI := acrEndpointCaller(t, fake)
			args := append([]string{"acr", "instance", "endpoint"}, tc.args...)
			args = append(args, "--region", "cn-beijing")
			stdout, _, code := runCLI(args...)
			if code != 1 {
				t.Fatalf("exit %d, want 1; stdout=%s", code, stdout)
			}
			if got := errorCode(t, stdout); got != "InvalidParameter" {
				t.Fatalf("error.code = %q, want InvalidParameter; stdout=%s", got, stdout)
			}
			errObj, _ := decodeObject(t, stdout)["error"].(map[string]any)
			if errObj["field"] != "endpoint_type" {
				t.Fatalf("error.field = %#v, want endpoint_type; stdout=%s", errObj["field"], stdout)
			}
			if len(fake.calls) != 0 {
				t.Fatalf("invalid endpoint_type must not call cloud: %#v", fake.calls)
			}
		})
	}
}

func TestACRInstanceEndpointParamIsolation(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		args []string
		code string
	}{
		{"internet rejects linked-vpc", []string{"update", "internet", "--instance", "cri-123", "--linked-vpc", "+vpc=vpc-1,vswitch=vsw-1"}, "MissingParameter"},
		{"vpc rejects acl-entry", []string{"update", "vpc", "--instance", "cri-123", "--acl-entry", "+192.0.2.0/24"}, "MissingParameter"},
		{"internet missing acl-entry", []string{"update", "internet", "--instance", "cri-123"}, "MissingParameter"},
		{"vpc missing linked-vpc", []string{"update", "vpc", "--instance", "cri-123"}, "MissingParameter"},
		{"mixed acl and vpc", []string{"update", "internet", "--instance", "cri-123", "--acl-entry", "+192.0.2.0/24", "--linked-vpc", "+vpc=vpc-1,vswitch=vsw-1"}, "ConflictingParameters"},
		{"create-dns-record with acl-entry", []string{"update", "internet", "--instance", "cri-123", "--acl-entry", "+192.0.2.0/24", "--create-dns-record"}, "ConflictingParameters"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			fake := &fakeSpecCaller{}
			runCLI := acrEndpointCaller(t, fake)
			args := append([]string{"acr", "instance", "endpoint"}, tc.args...)
			args = append(args, "--region", "cn-beijing")
			stdout, _, code := runCLI(args...)
			if code != 1 {
				t.Fatalf("exit %d, want 1; stdout=%s", code, stdout)
			}
			if got := errorCode(t, stdout); got != tc.code {
				t.Fatalf("error.code = %q, want %q; stdout=%s", got, tc.code, stdout)
			}
			if len(fake.calls) != 0 {
				t.Fatalf("isolation rejection must not call cloud: %#v", fake.calls)
			}
		})
	}
}

func TestACRInstanceEndpointGetDispatch(t *testing.T) {
	t.Parallel()
	t.Run("internet", func(t *testing.T) {
		t.Parallel()
		fake := &fakeSpecCaller{responses: []map[string]any{fakeEndpointInternet(true, true)}}
		runCLI := acrEndpointCaller(t, fake)
		stdout, stderr, code := runCLI("acr", "instance", "endpoint", "get", "internet", "--instance", "cri-123", "--region", "cn-beijing")
		if code != 0 {
			t.Fatalf("get exit %d stderr=%s stdout=%s", code, stderr, stdout)
		}
		if len(fake.calls) != 1 || fake.calls[0].operation != "GetInstanceEndpoint" {
			t.Fatalf("calls = %#v", fake.calls)
		}
		request := fake.calls[0].request
		if request["InstanceId"] != "cri-123" || request["EndpointType"] != "Internet" || request["ModuleName"] != "Registry" {
			t.Fatalf("get request = %#v", request)
		}
		endpoint, _ := decodeObject(t, stdout)["endpoint"].(map[string]any)
		if endpoint == nil || endpoint["endpoint_type"] != "internet" || endpoint["enable"] != true || endpoint["acl_enable"] != true || endpoint["instance"] != "cri-123" || endpoint["module"] != "Registry" {
			t.Fatalf("endpoint = %#v; stdout=%s", endpoint, stdout)
		}
	})
	t.Run("vpc", func(t *testing.T) {
		t.Parallel()
		fake := &fakeSpecCaller{responses: []map[string]any{fakeEndpointVpc(true)}}
		runCLI := acrEndpointCaller(t, fake)
		stdout, stderr, code := runCLI("acr", "instance", "endpoint", "get", "vpc", "--instance", "cri-123", "--module", "Chart", "--region", "cn-beijing")
		if code != 0 {
			t.Fatalf("get exit %d stderr=%s stdout=%s", code, stderr, stdout)
		}
		if len(fake.calls) != 1 || fake.calls[0].operation != "GetInstanceVpcEndpoint" {
			t.Fatalf("calls = %#v", fake.calls)
		}
		request := fake.calls[0].request
		if request["InstanceId"] != "cri-123" || request["ModuleName"] != "Chart" {
			t.Fatalf("get request = %#v", request)
		}
		if _, ok := request["EndpointType"]; ok {
			t.Fatalf("vpc get must not send EndpointType: %#v", request)
		}
		endpoint, _ := decodeObject(t, stdout)["endpoint"].(map[string]any)
		if endpoint == nil || endpoint["endpoint_type"] != "vpc" || endpoint["enable"] != true || endpoint["module"] != "Chart" {
			t.Fatalf("endpoint = %#v; stdout=%s", endpoint, stdout)
		}
		linked, _ := endpoint["linked_vpcs"].([]any)
		if len(linked) != 1 {
			t.Fatalf("linked_vpcs = %#v; stdout=%s", endpoint["linked_vpcs"], stdout)
		}
	})
	t.Run("internet uppercase", func(t *testing.T) {
		t.Parallel()
		fake := &fakeSpecCaller{responses: []map[string]any{fakeEndpointInternet(true, true)}}
		runCLI := acrEndpointCaller(t, fake)
		stdout, stderr, code := runCLI("acr", "instance", "endpoint", "get", "INTERNET", "--instance", "cri-123", "--region", "cn-beijing")
		if code != 0 {
			t.Fatalf("get exit %d stderr=%s stdout=%s", code, stderr, stdout)
		}
		if len(fake.calls) != 1 || fake.calls[0].operation != "GetInstanceEndpoint" {
			t.Fatalf("calls = %#v", fake.calls)
		}
		request := fake.calls[0].request
		if request["InstanceId"] != "cri-123" || request["EndpointType"] != "Internet" || request["ModuleName"] != "Registry" {
			t.Fatalf("get request = %#v", request)
		}
		endpoint, _ := decodeObject(t, stdout)["endpoint"].(map[string]any)
		if endpoint == nil || endpoint["enable"] != true || endpoint["instance"] != "cri-123" {
			t.Fatalf("endpoint = %#v; stdout=%s", endpoint, stdout)
		}
	})
}

func TestACRInstanceEndpointListNoPagination(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{{
		"RequestId": "req-list",
		"Code":      "success",
		"IsSuccess": true,
		"Endpoints": []any{
			map[string]any{"EndpointType": "internet", "Enable": true, "Status": "RUNNING", "AclEnable": true},
			map[string]any{"EndpointType": "vpc", "Enable": true, "Status": "RUNNING"},
			map[string]any{"EndpointType": "inner", "Enable": true},
		},
	}}}
	runCLI := acrEndpointCaller(t, fake)
	stdout, stderr, code := runCLI("acr", "instance", "endpoint", "list", "--instance", "cri-123", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("list exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 1 || fake.calls[0].operation != "ListInstanceEndpoint" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	request := fake.calls[0].request
	if request["InstanceId"] != "cri-123" || request["ModuleName"] != "Registry" {
		t.Fatalf("list request = %#v", request)
	}
	for _, field := range []string{"PageNo", "PageSize", "Summary"} {
		if _, ok := request[field]; ok {
			t.Fatalf("list request must not contain %s: %#v", field, request)
		}
	}
	out := decodeObject(t, stdout)
	endpoints, _ := out["endpoints"].([]any)
	if len(endpoints) != 3 {
		t.Fatalf("endpoints = %#v; stdout=%s", out["endpoints"], stdout)
	}
	if _, ok := out["total"]; ok {
		t.Fatalf("list must not fabricate total: %s", stdout)
	}
	pagination, _ := out["pagination"].(map[string]any)
	if pagination["has_more"] != false || pagination["returned"] != float64(3) {
		t.Fatalf("pagination = %#v; stdout=%s", pagination, stdout)
	}
}

func TestACRInstanceEndpointUpdateInternetBatchEntries(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-add", "Code": "success", "IsSuccess": true},
		{"RequestId": "req-del", "Code": "success", "IsSuccess": true},
		fakeEndpointInternet(true, true),
	}}
	runCLI := acrEndpointCaller(t, fake)
	stdout, stderr, code := runCLI("acr", "instance", "endpoint", "update", "internet", "--instance", "cri-123",
		"--acl-entry", "+192.0.2.0/24", "--acl-entry", "+entry=198.51.100.0/24,comment=ci", "--acl-entry", "-203.0.113.0/24", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("update exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 3 || fake.calls[0].operation != "CreateInstanceEndpointAclPolicy" || fake.calls[1].operation != "DeleteInstanceEndpointAclPolicy" || fake.calls[2].operation != "GetInstanceEndpoint" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	add := fake.calls[0].request
	if add["EndpointType"] != "Internet" || add["InstanceId"] != "cri-123" || add["ModuleName"] != "Registry" {
		t.Fatalf("add request = %#v", add)
	}
	if add["Entries"] != `[{"Entry":"192.0.2.0/24"},{"Entry":"198.51.100.0/24","Comment":"ci"}]` {
		t.Fatalf("add Entries must be the official JSON string: %#v", add)
	}
	for key := range add {
		if strings.HasPrefix(key, "Entries.") {
			t.Fatalf("add must not send repeatList dot key %q: %#v", key, add)
		}
	}
	del := fake.calls[1].request
	if del["Entries"] != `[{"Entry":"203.0.113.0/24"}]` {
		t.Fatalf("del Entries must be the official JSON string: %#v", del)
	}
}

func TestACRInstanceEndpointUpdateVpcPerItem(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-link1", "Code": "success", "IsSuccess": true},
		{"RequestId": "req-link2", "Code": "success", "IsSuccess": true},
		fakeEndpointVpcWithLinks([]any{
			fakeLinkedVpc("vpc-1", "vsw-1", "RUNNING"),
			fakeLinkedVpc("vpc-2", "vsw-2", "CREATING"),
		}),
		fakeEndpointVpcWithLinks([]any{
			fakeLinkedVpc("vpc-1", "vsw-1", "RUNNING"),
			fakeLinkedVpc("vpc-2", "vsw-2", "RUNNING"),
		}),
		fakeEndpointVpcWithLinks([]any{
			fakeLinkedVpc("vpc-1", "vsw-1", "RUNNING"),
			fakeLinkedVpc("vpc-2", "vsw-2", "RUNNING"),
		}),
	}}
	runCLI := acrEndpointCaller(t, fake)
	stdout, stderr, code := runCLI("acr", "instance", "endpoint", "update", "vpc", "--instance", "cri-123",
		"--linked-vpc", "+vpc=vpc-1,vswitch=vsw-1", "--linked-vpc", "+vpc=vpc-2,vswitch=vsw-2", "--create-dns-record=false", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("update exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 5 || fake.calls[0].operation != "CreateInstanceVpcEndpointLinkedVpc" || fake.calls[1].operation != "CreateInstanceVpcEndpointLinkedVpc" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	for _, call := range fake.calls[2:] {
		if call.operation != "GetInstanceVpcEndpoint" {
			t.Fatalf("waiter/readback must use GetInstanceVpcEndpoint: %#v", fake.calls)
		}
	}
	first := fake.calls[0].request
	if first["VpcId"] != "vpc-1" || first["VswitchId"] != "vsw-1" || first["InstanceId"] != "cri-123" || first["ModuleName"] != "Registry" || first["EnableCreateDNSRecordInPvzt"] != false {
		t.Fatalf("link request = %#v", first)
	}
	second := fake.calls[1].request
	if second["VpcId"] != "vpc-2" || second["VswitchId"] != "vsw-2" {
		t.Fatalf("link request 2 = %#v", second)
	}
	endpoint, _ := decodeObject(t, stdout)["endpoint"].(map[string]any)
	linked, _ := endpoint["linked_vpcs"].([]any)
	if len(linked) != 2 {
		t.Fatalf("final readback must show both linked VPCs: %#v; stdout=%s", endpoint["linked_vpcs"], stdout)
	}
	for _, item := range linked {
		link, _ := item.(map[string]any)
		if link["status"] != "RUNNING" {
			t.Fatalf("final readback must be steady RUNNING: %#v", link)
		}
	}
}

func TestACRInstanceEndpointUpdateVpcUnlink(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-unlink", "Code": "success", "IsSuccess": true},
		fakeEndpointVpcWithLinks([]any{fakeLinkedVpc("vpc-1", "vsw-1", "DELETING")}),
		fakeEndpointVpcWithLinks([]any{}),
		fakeEndpointVpcWithLinks([]any{}),
	}}
	runCLI := acrEndpointCaller(t, fake)
	stdout, stderr, code := runCLI("acr", "instance", "endpoint", "update", "vpc", "--instance", "cri-123",
		"--linked-vpc", "-vpc=vpc-1,vswitch=vsw-1", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("update exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 4 || fake.calls[0].operation != "DeleteInstanceVpcEndpointLinkedVpc" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	for _, call := range fake.calls[1:] {
		if call.operation != "GetInstanceVpcEndpoint" {
			t.Fatalf("waiter/readback must use GetInstanceVpcEndpoint: %#v", fake.calls)
		}
	}
	request := fake.calls[0].request
	if request["VpcId"] != "vpc-1" || request["VswitchId"] != "vsw-1" {
		t.Fatalf("unlink request = %#v", request)
	}
	if _, ok := request["EnableCreateDNSRecordInPvzt"]; ok {
		t.Fatalf("unlink must not send EnableCreateDNSRecordInPvzt: %#v", request)
	}
	endpoint, _ := decodeObject(t, stdout)["endpoint"].(map[string]any)
	linked, _ := endpoint["linked_vpcs"].([]any)
	if len(linked) != 0 {
		t.Fatalf("final readback must show the unlinked VPC absent: %#v; stdout=%s", endpoint["linked_vpcs"], stdout)
	}
}

func TestACRInstanceEndpointUpdateVpcNoWait(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-link", "Code": "success", "IsSuccess": true},
		fakeEndpointVpcWithLinks([]any{fakeLinkedVpc("vpc-1", "vsw-1", "CREATING")}),
	}}
	runCLI := acrEndpointCaller(t, fake)
	stdout, stderr, code := runCLI("acr", "instance", "endpoint", "update", "vpc", "--instance", "cri-123",
		"--linked-vpc", "+vpc=vpc-1,vswitch=vsw-1", "--no-wait", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("update no-wait exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 2 || fake.calls[0].operation != "CreateInstanceVpcEndpointLinkedVpc" || fake.calls[1].operation != "GetInstanceVpcEndpoint" {
		t.Fatalf("no-wait must link once and read back without waiter polling: %#v", fake.calls)
	}
}

func TestACRInstanceEndpointEnableDisableWaiter(t *testing.T) {
	t.Parallel()
	t.Run("enable", func(t *testing.T) {
		t.Parallel()
		fake := &fakeSpecCaller{responses: []map[string]any{
			{"RequestId": "req-enable", "Code": "success", "IsSuccess": true},
			fakeEndpointInternetWithStatus(true, false, "CREATING"),
			fakeEndpointInternetWithStatus(true, false, "RUNNING"),
			fakeEndpointInternetWithStatus(true, false, "RUNNING"),
		}}
		runCLI := acrEndpointCaller(t, fake)
		stdout, stderr, code := runCLI("acr", "instance", "endpoint", "enable", "--instance", "cri-123", "--module", "Chart", "--region", "cn-beijing")
		if code != 0 {
			t.Fatalf("enable exit %d stderr=%s stdout=%s", code, stderr, stdout)
		}
		if fake.calls[0].operation != "UpdateInstanceEndpointStatus" {
			t.Fatalf("calls = %#v", fake.calls)
		}
		request := fake.calls[0].request
		if request["Enable"] != true || request["EndpointType"] != "Internet" || request["ModuleName"] != "Chart" {
			t.Fatalf("enable request = %#v", request)
		}
		for _, call := range fake.calls[1:] {
			if call.operation != "GetInstanceEndpoint" {
				t.Fatalf("waiter/readback must use GetInstanceEndpoint: %#v", fake.calls)
			}
		}
		endpoint, _ := decodeObject(t, stdout)["endpoint"].(map[string]any)
		if endpoint == nil || endpoint["enable"] != true || endpoint["endpoint_type"] != "internet" || endpoint["status"] != "RUNNING" {
			t.Fatalf("endpoint = %#v; stdout=%s", endpoint, stdout)
		}
	})
	t.Run("disable", func(t *testing.T) {
		t.Parallel()
		fake := &fakeSpecCaller{responses: []map[string]any{
			{"RequestId": "req-disable", "Code": "success", "IsSuccess": true},
			fakeEndpointInternetWithStatus(false, false, "DELETING"),
			fakeEndpointInternetWithStatus(false, false, ""),
			fakeEndpointInternetWithStatus(false, false, ""),
		}}
		runCLI := acrEndpointCaller(t, fake)
		stdout, stderr, code := runCLI("acr", "instance", "endpoint", "disable", "--instance", "cri-123", "--region", "cn-beijing")
		if code != 0 {
			t.Fatalf("disable exit %d stderr=%s stdout=%s", code, stderr, stdout)
		}
		if fake.calls[0].request["Enable"] != false {
			t.Fatalf("disable request = %#v", fake.calls[0].request)
		}
		endpoint, _ := decodeObject(t, stdout)["endpoint"].(map[string]any)
		if endpoint == nil || endpoint["enable"] != false {
			t.Fatalf("endpoint = %#v; stdout=%s", endpoint, stdout)
		}
		if _, ok := endpoint["status"]; ok {
			t.Fatalf("disabled steady state must not carry status: %#v", endpoint)
		}
	})
	t.Run("enable no-wait skips readback", func(t *testing.T) {
		t.Parallel()
		fake := &fakeSpecCaller{responses: []map[string]any{
			{"RequestId": "req-enable", "Code": "success", "IsSuccess": true},
		}}
		runCLI := acrEndpointCaller(t, fake)
		stdout, stderr, code := runCLI("acr", "instance", "endpoint", "enable", "--instance", "cri-123", "--no-wait", "--region", "cn-beijing")
		if code != 0 {
			t.Fatalf("enable no-wait exit %d stderr=%s stdout=%s", code, stderr, stdout)
		}
		if len(fake.calls) != 1 || fake.calls[0].operation != "UpdateInstanceEndpointStatus" {
			t.Fatalf("no-wait must only call UpdateInstanceEndpointStatus: %#v", fake.calls)
		}
	})
}

func TestACRInstanceEndpointHelpSurface(t *testing.T) {
	t.Parallel()
	stdout, _, code := runCLI("acr", "instance", "endpoint", "list", "--help")
	if code != 0 {
		t.Fatalf("list help exit %d stdout=%s", code, stdout)
	}
	for _, notWant := range []string{"--limit", "--page", "--next-token"} {
		if strings.Contains(stdout, notWant) {
			t.Fatalf("list help should not have %s:\n%s", notWant, stdout)
		}
	}
	for _, want := range []string{"--instance", "--module"} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("list help missing %s:\n%s", want, stdout)
		}
	}
	stdout, _, code = runCLI("acr", "instance", "endpoint", "update", "--help")
	if code != 0 {
		t.Fatalf("update help exit %d stdout=%s", code, stdout)
	}
	for _, want := range []string{"--acl-entry", "--linked-vpc", "--create-dns-record", "<endpoint-type>", "--no-wait", "--timeout"} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("update help missing %s:\n%s", want, stdout)
		}
	}
}

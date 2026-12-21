package spec_resource

import (
	"testing"

	"github.com/aliyun/elastic-compute-control-cli/pkg/engine"
	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/spec"
)

func TestACRPrivateLinkEndpointCreateReceipt(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-create", "Code": "success", "Success": true, "EndpointId": "crep-test", "Status": "PENDING"},
	}}
	runCLI := acrPrivateLinkEndpointCaller(t, fake)
	stdout, stderr, code := runCLI("acr", "instance", "privatelink-endpoint", "create", "--instance", "cri-a", "--service", "creps-a", "--vpc", "vpc-a", "--sg", "sg-a", "--zone", "zone-id=cn-beijing-a,vswitch=vsw-a", "--zone", "zone-id=cn-beijing-b,vswitch=vsw-b", "--region", "cn-beijing", "--no-wait")
	if code != 0 || len(fake.calls) != 1 || fake.calls[0].operation != "CreatePrivateLinkEndpoint" || !hasAction(stdout, "CreatePrivateLinkEndpoint") {
		t.Fatalf("no-wait exit=%d stdout=%s stderr=%s calls=%+v", code, stdout, stderr, fake.calls)
	}
	endpoint, _ := decodeObject(t, stdout)["privatelink_endpoint"].(map[string]any)
	if endpoint["id"] != "crep-test" {
		t.Fatalf("missing acceptance ID: %s", stdout)
	}
}

func acrPrivateLinkEndpointCaller(t *testing.T, fake *fakeSpecCaller) func(...string) (string, string, int) {
	t.Helper()
	return withCaller(func(_ string, _ string, resource spec.ResourceSpec, _ string, _ func(string) string) (engine.Caller, error) {
		if resource.Resource != "privatelink-endpoint" {
			t.Fatalf("wrong resource %q", resource.Resource)
		}
		return fake, nil
	})
}

func TestACRPrivateLinkEndpointDeleteWait(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		probe error
		exit  int
	}{
		{"malformed", ecerrors.Service("CloudAPIError", "invalid response", false), 2},
		{"absent", ecerrors.NotFound("NotFound", "gone"), 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fake := &fakeSpecCaller{errors: []error{nil, nil, tc.probe}, responses: []map[string]any{
				{"RequestId": "req-del", "Success": true},
				{"EndpointId": "crep-a", "Status": "DELETING"},
			}}
			out, stderr, code := acrPrivateLinkEndpointCaller(t, fake)("acr", "instance", "privatelink-endpoint", "delete", "crep-a", "--instance", "cri-a", "--service", "creps-a", "--region", "cn-beijing")
			if code != tc.exit || len(fake.calls) != 3 || fake.calls[0].operation != "DeletePrivateLinkEndpoint" {
				t.Fatalf("exit=%d stdout=%s stderr=%s calls=%+v", code, out, stderr, fake.calls)
			}
			for _, c := range fake.calls[1:] {
				if c.operation != "GetPrivateLinkEndpoint" || c.request["EndpointId"] != "crep-a" || c.request["ServiceId"] != "creps-a" || c.request["InstanceId"] != "cri-a" {
					t.Fatal(c)
				}
			}
			deleted := out != "" && decodeObject(t, out)["deleted"] == true
			if deleted != (tc.exit == 0) {
				t.Fatal(out)
			}
		})
	}
}

func TestACRPrivateLinkEndpointPagination(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"Endpoints": []any{map[string]any{"EndpointId": "crep-a"}}, "NextToken": "token-1", "TotalCount": 2},
		{"Endpoints": []any{map[string]any{"EndpointId": "crep-b"}}, "NextToken": "", "TotalCount": 2},
	}}
	run := acrPrivateLinkEndpointCaller(t, fake)
	args := []string{"acr", "instance", "privatelink-endpoint", "list", "--instance", "cri-a", "--filter", "service=creps-a", "--limit", "1", "--region", "cn-beijing"}
	for i, id := range []string{"crep-a", "crep-b"} {
		out, stderr, code := run(args...)
		if code != 0 || len(fake.calls) != i+1 {
			t.Fatalf("exit=%d stdout=%s stderr=%s calls=%+v", code, out, stderr, fake.calls)
		}
		c := fake.calls[i]
		token, present := c.request["NextToken"]
		if c.operation != "ListPrivateLinkEndpoints" || c.request["InstanceId"] != "cri-a" || c.request["MaxResults"] != 1 || c.request["ServiceId"] != "creps-a" || present != (i == 1) || present && token != "token-1" {
			t.Fatal(c)
		}
		obj := decodeObject(t, out)
		pagination, _ := obj["pagination"].(map[string]any)
		items, _ := obj["privatelink_endpoints"].([]any)
		if len(items) != 1 || items[0].(map[string]any)["id"] != id || pagination["has_more"] != (i == 0) {
			t.Fatal(out)
		}
		if i == 0 {
			if pagination["next_token"] != "token-1" {
				t.Fatal(out)
			}
			args = append(args, "--next-token", "token-1")
		}
	}
}

func TestACRPrivateLinkEndpointCreateWait(t *testing.T) {
	t.Parallel()
	for _, status := range []string{"RUNNING", "FAILED"} {
		t.Run(status, func(t *testing.T) {
			detail := map[string]any{"EndpointId": "crep-a", "Status": status}
			fake := &fakeSpecCaller{responses: []map[string]any{
				{"EndpointId": "crep-a", "Status": "PENDING", "RequestId": "req-create"},
				{"EndpointId": "crep-a", "Status": "PENDING"},
				detail, detail,
			}}
			out, stderr, code := acrPrivateLinkEndpointCaller(t, fake)("acr", "instance", "privatelink-endpoint", "create", "--instance", "cri-a", "--service", "creps-a", "--vpc", "vpc-a", "--sg", "sg-a", "--zone", "zone-id=cn-beijing-a,vswitch=vsw-a", "--zone", "zone-id=cn-beijing-b,vswitch=vsw-b", "--region", "cn-beijing", "--timeout", "16s")
			if (code == 0) != (status == "RUNNING") || len(fake.calls) < 3 || status == "FAILED" && len(fake.calls) != 3 || fake.calls[0].operation != "CreatePrivateLinkEndpoint" {
				t.Fatalf("exit=%d stdout=%s stderr=%s calls=%+v", code, out, stderr, fake.calls)
			}
			for _, c := range fake.calls[1:] {
				if c.operation != "GetPrivateLinkEndpoint" || c.request["EndpointId"] != "crep-a" {
					t.Fatal(c)
				}
			}
			if code == 0 && decodeObject(t, out)["privatelink_endpoint"].(map[string]any)["status"] != status {
				t.Fatal(out)
			}
		})
	}
}

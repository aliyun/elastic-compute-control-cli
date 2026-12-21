package spec_resource

import (
	"testing"

	"github.com/aliyun/elastic-compute-control-cli/pkg/engine"
	"github.com/aliyun/elastic-compute-control-cli/pkg/spec"
)

func TestACRPrivateLinkEndpointCreateReceipt(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-create", "Code": "success", "Success": true, "EndpointId": "crep-test", "Status": "PENDING"},
	}}
	runCLI := withCaller(func(_ string, _ string, resource spec.ResourceSpec, _ string, _ func(string) string) (engine.Caller, error) {
		if resource.Resource != "privatelink-endpoint" {
			t.Fatalf("wrong resource %q", resource.Resource)
		}
		return fake, nil
	})
	stdout, stderr, code := runCLI("acr", "instance", "privatelink-endpoint", "create", "--instance", "cri-a", "--service", "creps-a", "--vpc", "vpc-a", "--sg", "sg-a", "--zone", "zone-id=cn-beijing-a,vswitch=vsw-a", "--zone", "zone-id=cn-beijing-b,vswitch=vsw-b", "--region", "cn-beijing", "--no-wait")
	if code != 0 || len(fake.calls) != 1 || fake.calls[0].operation != "CreatePrivateLinkEndpoint" || !hasAction(stdout, "CreatePrivateLinkEndpoint") {
		t.Fatalf("no-wait exit=%d stdout=%s stderr=%s calls=%+v", code, stdout, stderr, fake.calls)
	}
	endpoint, _ := decodeObject(t, stdout)["privatelink_endpoint"].(map[string]any)
	if endpoint["id"] != "crep-test" {
		t.Fatalf("missing acceptance ID: %s", stdout)
	}
}

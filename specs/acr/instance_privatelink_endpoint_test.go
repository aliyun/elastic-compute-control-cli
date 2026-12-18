package acr

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/spec"
	spechooks "github.com/aliyun/elastic-compute-control-cli/specs"
)

func TestACRInstancePrivatelinkEndpointSpecIsValid(t *testing.T) {
	if _, err := spec.LoadResourceWithParent("..", "acr", "privatelink-endpoint", "instance"); err != nil {
		t.Fatalf("instance-privatelink-endpoint spec must be valid for catalog inclusion: %v", err)
	}
}

func TestNormalizePrivatelinkZonesFoldsDotKeysToOfficialJSON(t *testing.T) {
	hook, ok := spechooks.BeforeOperationHook("acr", "privatelink-endpoint", "normalize_privatelink_zones")
	if !ok {
		t.Fatal("normalize_privatelink_zones hook must be registered")
	}
	request := map[string]any{
		"InstanceId":         "cri-123",
		"ServiceId":          "creps-123",
		"SecurityGroupId":    "sg-123",
		"VpcId":              "vpc-123",
		"Zones.2.ZoneId":     "cn-beijing-h",
		"Zones.10.VswitchId": "vsw-10",
		"Zones.2.VswitchId":  "vsw-2",
		"Zones.1.ZoneId":     "cn-beijing-g",
		"Zones.1.VswitchId":  "vsw-1",
		"Zones.10.ZoneId":    "cn-beijing-k",
	}
	result, err := hook(context.Background(), nil, request)
	if err != nil {
		t.Fatalf("hook error: %v", err)
	}
	if result["InstanceId"] != "cri-123" || result["ServiceId"] != "creps-123" ||
		result["SecurityGroupId"] != "sg-123" || result["VpcId"] != "vpc-123" {
		t.Fatalf("non-Zones parameters must pass through: %#v", result)
	}
	for key := range result {
		if key != "Zones" && strings.HasPrefix(key, "Zones.") {
			t.Fatalf("dot key %q must be folded into Zones: %#v", key, result)
		}
	}
	encoded, ok := result["Zones"].(string)
	if !ok {
		t.Fatalf("Zones must be a JSON string: %#v", result["Zones"])
	}
	var payload []map[string]any
	if err := json.Unmarshal([]byte(encoded), &payload); err != nil {
		t.Fatalf("Zones must be valid JSON: %v; %s", err, encoded)
	}
	want := []map[string]any{
		{"ZoneId": "cn-beijing-g", "VswitchId": "vsw-1"},
		{"ZoneId": "cn-beijing-h", "VswitchId": "vsw-2"},
		{"ZoneId": "cn-beijing-k", "VswitchId": "vsw-10"},
	}
	if len(payload) != len(want) {
		t.Fatalf("Zones payload = %s, want %d items in ascending index order", encoded, len(want))
	}
	for index, item := range payload {
		if item["ZoneId"] != want[index]["ZoneId"] || item["VswitchId"] != want[index]["VswitchId"] {
			t.Fatalf("Zones[%d] = %#v, want %#v", index, item, want[index])
		}
		if len(item) != len(want[index]) {
			t.Fatalf("Zones[%d] must only carry official keys: %#v", index, item)
		}
	}
	if request["Zones.1.ZoneId"] != "cn-beijing-g" {
		t.Fatalf("hook must not mutate the input request: %#v", request)
	}
}

func TestNormalizePrivatelinkZonesPassthroughWithoutDotKeys(t *testing.T) {
	hook, ok := spechooks.BeforeOperationHook("acr", "privatelink-endpoint", "normalize_privatelink_zones")
	if !ok {
		t.Fatal("normalize_privatelink_zones hook must be registered")
	}
	request := map[string]any{
		"InstanceId":      "cri-123",
		"ServiceId":       "creps-123",
		"SecurityGroupId": "sg-123",
		"VpcId":           "vpc-123",
	}
	result, err := hook(context.Background(), nil, request)
	if err != nil {
		t.Fatalf("hook error: %v", err)
	}
	if len(result) != len(request) {
		t.Fatalf("passthrough result = %#v, want %#v", result, request)
	}
	for key, value := range request {
		if result[key] != value {
			t.Fatalf("passthrough mismatch at %q: %#v", key, result)
		}
	}
	if _, exists := result["Zones"]; exists {
		t.Fatalf("passthrough must not fabricate Zones: %#v", result)
	}
}

func TestNormalizePrivatelinkZonesRejectsIncompleteZone(t *testing.T) {
	hook, ok := spechooks.BeforeOperationHook("acr", "privatelink-endpoint", "normalize_privatelink_zones")
	if !ok {
		t.Fatal("normalize_privatelink_zones hook must be registered")
	}
	for name, request := range map[string]map[string]any{
		"missing vswitch": {
			"InstanceId":     "cri-123",
			"Zones.1.ZoneId": "cn-beijing-g",
		},
		"missing zone id": {
			"InstanceId":        "cri-123",
			"Zones.1.VswitchId": "vsw-1",
		},
	} {
		_, err := hook(context.Background(), nil, request)
		if err == nil {
			t.Fatalf("%s must fail closed", name)
		}
		appErr, ok := err.(*ecerrors.AppError)
		if !ok || appErr.Payload().Code != "MissingParameter" {
			t.Fatalf("%s error = %#v, want MissingParameter client error", name, err)
		}
	}
}

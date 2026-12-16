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

func TestACRInstanceEndpointSpecIsValid(t *testing.T) {
	if _, err := spec.LoadResourceWithParent("..", "acr", "endpoint", "instance"); err != nil {
		t.Fatalf("instance-endpoint spec must be valid for catalog inclusion: %v", err)
	}
}

func TestNormalizeAclEntriesFoldsDotKeysToOfficialJSON(t *testing.T) {
	hook, ok := spechooks.BeforeOperationHook("acr", "endpoint", "normalize_acl_entries")
	if !ok {
		t.Fatal("normalize_acl_entries hook must be registered")
	}
	request := map[string]any{
		"InstanceId":        "cri-123",
		"EndpointType":      "Internet",
		"ModuleName":        "Registry",
		"Entries.2.Comment": "ci",
		"Entries.10.Entry":  "198.51.100.10/32",
		"Entries.2.Entry":   "198.51.100.0/24",
		"Entries.1.Entry":   "192.0.2.0/24",
	}
	result, err := hook(context.Background(), nil, request)
	if err != nil {
		t.Fatalf("hook error: %v", err)
	}
	if result["InstanceId"] != "cri-123" || result["EndpointType"] != "Internet" || result["ModuleName"] != "Registry" {
		t.Fatalf("non-Entries parameters must pass through: %#v", result)
	}
	for key := range result {
		if key != "Entries" && strings.HasPrefix(key, "Entries.") {
			t.Fatalf("dot key %q must be folded into Entries: %#v", key, result)
		}
	}
	encoded, ok := result["Entries"].(string)
	if !ok {
		t.Fatalf("Entries must be a JSON string: %#v", result["Entries"])
	}
	var payload []map[string]any
	if err := json.Unmarshal([]byte(encoded), &payload); err != nil {
		t.Fatalf("Entries must be valid JSON: %v; %s", err, encoded)
	}
	want := []map[string]any{
		{"Entry": "192.0.2.0/24"},
		{"Entry": "198.51.100.0/24", "Comment": "ci"},
		{"Entry": "198.51.100.10/32"},
	}
	if len(payload) != len(want) {
		t.Fatalf("Entries payload = %s, want %d items in ascending index order", encoded, len(want))
	}
	for index, item := range payload {
		if item["Entry"] != want[index]["Entry"] {
			t.Fatalf("Entries[%d] = %#v, want %#v", index, item, want[index])
		}
		if item["Comment"] != want[index]["Comment"] {
			t.Fatalf("Entries[%d] comment = %#v, want %#v (omitted when absent)", index, item["Comment"], want[index]["Comment"])
		}
		if len(item) != len(want[index]) {
			t.Fatalf("Entries[%d] must only carry official keys: %#v", index, item)
		}
	}
	if request["Entries.1.Entry"] != "192.0.2.0/24" {
		t.Fatalf("hook must not mutate the input request: %#v", request)
	}
}

func TestNormalizeAclEntriesPassthroughWithoutDotKeys(t *testing.T) {
	hook, ok := spechooks.BeforeOperationHook("acr", "endpoint", "normalize_acl_entries")
	if !ok {
		t.Fatal("normalize_acl_entries hook must be registered")
	}
	request := map[string]any{
		"InstanceId":   "cri-123",
		"EndpointType": "Internet",
		"ModuleName":   "Chart",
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
	if _, exists := result["Entries"]; exists {
		t.Fatalf("passthrough must not fabricate Entries: %#v", result)
	}
}

func TestNormalizeAclEntriesRejectsMissingEntry(t *testing.T) {
	hook, ok := spechooks.BeforeOperationHook("acr", "endpoint", "normalize_acl_entries")
	if !ok {
		t.Fatal("normalize_acl_entries hook must be registered")
	}
	request := map[string]any{
		"InstanceId":        "cri-123",
		"Entries.1.Comment": "no-entry",
	}
	_, err := hook(context.Background(), nil, request)
	if err == nil {
		t.Fatal("missing Entry must fail closed")
	}
	appErr, ok := err.(*ecerrors.AppError)
	if !ok || appErr.Payload().Code != "MissingParameter" {
		t.Fatalf("error = %#v, want MissingParameter client error", err)
	}
}

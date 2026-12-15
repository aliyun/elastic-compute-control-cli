package acr

import (
	"testing"

	"github.com/aliyun/elastic-compute-control-cli/pkg/spec"
)

func TestACRInstanceEndpointSpecIsValid(t *testing.T) {
	if _, err := spec.LoadResourceWithParent("..", "acr", "endpoint", "instance"); err != nil {
		t.Fatalf("instance-endpoint spec must be valid for catalog inclusion: %v", err)
	}
}

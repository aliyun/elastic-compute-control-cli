package cli

import (
	"strings"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/spec"
)

func acrEndpointTypePrecheck(resource spec.ResourceSpec, operation spec.Operation, args []string) error {
	if resource.Product != "acr" || resource.Resource != "endpoint" {
		return nil
	}
	field, ok := resource.Schema.Fields["endpoint_type"]
	if !ok || len(field.Enum) == 0 {
		return nil
	}
	positionalIndex := -1
	index := 0
	for _, ref := range operation.Input.Fields {
		if !ref.Positional && !ref.PositionalMany {
			continue
		}
		if ref.Name == "endpoint_type" {
			positionalIndex = index
		}
		index++
	}
	if positionalIndex < 0 || positionalIndex >= len(args) {
		return nil
	}
	value := strings.TrimSpace(args[positionalIndex])
	for _, allowed := range field.Enum {
		if strings.EqualFold(value, allowed) {
			return nil
		}
	}
	return ecerrors.Client("InvalidParameter", "<endpoint_type> must be one of "+strings.Join(field.Enum, ", "),
		ecerrors.WithField("endpoint_type"))
}

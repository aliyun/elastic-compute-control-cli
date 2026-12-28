package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/spec"
)

func acrBuildRecordLogsOffsetPrecheck(cmd *cobra.Command, resource spec.ResourceSpec, actionName string) error {
	if resource.Product != "acr" || resource.Resource != "build-record" || actionName != "logs" {
		return nil
	}
	control, ok := resource.Controls["offset"]
	if !ok || control.Min == nil {
		return nil
	}
	flag := cmd.Flags().Lookup("offset")
	if flag == nil || !flag.Changed {
		return nil
	}
	value, err := cmd.Flags().GetInt("offset")
	if err != nil || value >= *control.Min {
		return nil
	}
	return ecerrors.Client("InvalidParameter", fmt.Sprintf("--offset must be greater than or equal to %d", *control.Min),
		ecerrors.WithField("offset"))
}

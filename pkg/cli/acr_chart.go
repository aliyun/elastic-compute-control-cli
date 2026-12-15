package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/spec"
	spechooks "github.com/aliyun/elastic-compute-control-cli/specs"
)

var acrChartTypeValidationFields = map[string]string{
	"auto-create-repo":  "AutoCreateRepo",
	"default-repo-type": "DefaultRepoType",
	"namespace":         "RepoNamespaceName",
	"repo-type":         "RepoType",
	"summary":           "Summary",
}

func acrChartTypePrecheck(cmd *cobra.Command, resource spec.ResourceSpec) error {
	if resource.Product != "acr" || resource.Resource != "chart" {
		return nil
	}
	chartType := cmd.Flags().Lookup("chart-type")
	if chartType == nil || !chartType.Changed {
		return nil
	}
	value := strings.ToLower(chartType.Value.String())
	if value != "namespace" && value != "repository" {
		return nil
	}
	hook, ok := spechooks.BeforeOperationHook("acr", "chart", "validate_chart_type_params")
	if !ok {
		return ecerrors.Client("UnknownHook", fmt.Sprintf("before hook %q is not registered", "validate_chart_type_params"))
	}
	request := map[string]any{"ChartType": value}
	for flag, field := range acrChartTypeValidationFields {
		if cmd.Flags().Changed(flag) {
			request[field] = cmd.Flags().Lookup(flag).Value.String()
		}
	}
	_, err := hook(cmd.Context(), nil, request)
	return err
}

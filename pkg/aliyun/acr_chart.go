package aliyun

import (
	"strings"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
)

func (c *OpenAPICaller) isACRChart() bool {
	return c.Resource == "chart" && strings.EqualFold(c.Product, "cr")
}

func acrChartNamespaceAbsenceCode(code string) bool {
	return code == "CHART_NAMESPACE_NOT_EXIST"
}

func acrChartRepositoryAbsenceCode(code string) bool {
	return code == "CHART_REPO_NOT_EXIST"
}

func (c *OpenAPICaller) acrChartResponseError(req *openAPIRequest, response map[string]any) error {
	code, message, requestID, failed := openAPIBusinessFields(response)
	if failed {
		switch req.ApiName {
		case "GetChartNamespace", "UpdateChartNamespace", "DeleteChartNamespace":
			if acrChartNamespaceAbsenceCode(code) {
				return ecerrors.NotFound("NotFound", cloudNotFoundMessage(nil, code),
					ecerrors.WithRequestID(requestID),
					ecerrors.WithRawCause(code, message),
				)
			}
		case "GetChartRepository", "UpdateChartRepository", "DeleteChartRepository":
			if acrChartRepositoryAbsenceCode(code) {
				return ecerrors.NotFound("NotFound", cloudNotFoundMessage(nil, code),
					ecerrors.WithRequestID(requestID),
					ecerrors.WithRawCause(code, message),
				)
			}
		}
	}
	return openAPIBusinessError(response)
}

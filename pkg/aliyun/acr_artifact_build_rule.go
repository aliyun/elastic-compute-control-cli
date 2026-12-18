package aliyun

import (
	"strings"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
)

func (c *OpenAPICaller) isACRArtifactBuildRule() bool {
	return c.Resource == "artifact-build-rule" && strings.EqualFold(c.Product, "cr")
}

func acrArtifactBuildRuleAbsenceCode(code string) bool {
	return code == "BUILD_RULE_NOT_EXIST"
}

func (c *OpenAPICaller) acrArtifactBuildRuleResponseError(req *openAPIRequest, response map[string]any) error {
	code, message, requestID, failed := openAPIBusinessFields(response)
	switch req.ApiName {
	case "GetArtifactBuildRule":
		if failed && acrArtifactBuildRuleAbsenceCode(code) {
			return ecerrors.NotFound("NotFound", cloudNotFoundMessage(nil, code),
				ecerrors.WithRequestID(requestID),
				ecerrors.WithRawCause(code, message),
			)
		}
	}
	return openAPIBusinessError(response)
}

package aliyun

import (
	"strings"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
)

func (c *OpenAPICaller) isACRInstanceRule() bool {
	return c.Resource == "rule" && strings.EqualFold(c.Product, "cr")
}

// acrInstanceRuleAbsenceCode reports whether a business code signals that the
// requested rule does not exist. Codes are family-scoped so a code only maps
// to NotFound for the API family that owns it. The concrete codes follow the
// ACR _NOT_EXIST convention and are confirmed by live E2E observation.
func acrInstanceRuleAbsenceCode(apiName, code string) bool {
	switch {
	case strings.HasSuffix(apiName, "ScanRule"):
		return code == "SCAN_RULE_NOT_EXIST"
	case strings.HasSuffix(apiName, "Chain"):
		return code == "CHAIN_NOT_EXIST"
	case strings.Contains(apiName, "ArtifactSubscriptionRule"):
		return code == "ARTIFACT_SUBSCRIPTION_RULE_NOT_EXIST"
	case strings.Contains(apiName, "ArtifactLifecycleRule"):
		return code == "ARTIFACT_LIFECYCLE_RULE_NOT_EXIST"
	}
	return false
}

func (c *OpenAPICaller) acrInstanceRuleResponseError(req *openAPIRequest, response map[string]any) error {
	code, message, requestID, failed := openAPIBusinessFields(response)
	if failed && acrInstanceRuleAbsenceCode(req.ApiName, code) {
		switch req.ApiName {
		case "GetScanRule", "UpdateScanRule", "DeleteScanRule",
			"GetChain", "UpdateChain", "DeleteChain",
			"GetArtifactSubscriptionRule", "UpdateArtifactSubscriptionRule", "DeleteArtifactSubscriptionRule",
			"GetArtifactLifecycleRule", "UpdateArtifactLifecycleRule", "DeleteArtifactLifecycleRule":
			return ecerrors.NotFound("NotFound", cloudNotFoundMessage(nil, code),
				ecerrors.WithRequestID(requestID),
				ecerrors.WithRawCause(code, message),
			)
		}
	}
	return openAPIBusinessError(response)
}

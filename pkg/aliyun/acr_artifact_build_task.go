package aliyun

import (
	"strings"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/i18n"
)

func (c *OpenAPICaller) isACRArtifactBuildTask() bool {
	return c.Resource == "artifact-build-task" && strings.EqualFold(c.Product, "cr")
}

// acrArtifactBuildTaskResponseError normalizes cr HTTP200 business responses
// for the artifact-build-task resource family. A non-success Code passes
// through as a service error with the original code/message/request_id.
// Artifact build task APIs also report failure through IsSuccess=false even
// when Code is "success", so that boolean is checked independently. Absence
// codes are undocumented for this family, so no business code is normalized
// to NotFound before live E2E observes it.
func (c *OpenAPICaller) acrArtifactBuildTaskResponseError(response map[string]any) error {
	if err := openAPIBusinessError(response); err != nil {
		return err
	}
	if isSuccess, ok := response["IsSuccess"].(bool); ok && !isSuccess {
		code := strings.TrimSpace(callerStringMapValue(response, "Code"))
		message := strings.TrimSpace(callerStringMapValue(response, "Message"))
		if message == "" {
			message = i18n.NewLocalizer("en").Message("CloudAPIError")
		}
		requestID := strings.TrimSpace(callerStringMapValue(response, "RequestId"))
		return ecerrors.Service("CloudAPIError", message, false,
			ecerrors.WithRequestID(requestID),
			ecerrors.WithRawCause(code, message),
		)
	}
	return nil
}

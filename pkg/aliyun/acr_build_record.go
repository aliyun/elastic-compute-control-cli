package aliyun

import (
	"strings"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/i18n"
)

func (c *OpenAPICaller) isACRBuildRecord() bool {
	return c.Resource == "build-record" && strings.EqualFold(c.Product, "cr")
}

// acrBuildRecordResponseError normalizes cr HTTP200 business responses for the
// build-record resource family. A non-success Code passes through as a service
// error with the original code/message/request_id. Build-record APIs also
// report failure through IsSuccess=false even when Code is "success", so that
// boolean is checked independently. Absence codes are not documented for this
// family; no speculative NotFound mapping is applied until live E2E observes
// the concrete codes.
func (c *OpenAPICaller) acrBuildRecordResponseError(_ *openAPIRequest, response map[string]any) error {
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

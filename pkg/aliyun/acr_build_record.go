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
// boolean is checked independently. Absence codes are undocumented for this
// family, so only the codes observed by live E2E are normalized to NotFound.
func (c *OpenAPICaller) acrBuildRecordResponseError(req *openAPIRequest, response map[string]any) error {
	code, message, requestID, failed := openAPIBusinessFields(response)
	if failed && acrBuildRecordAbsenceCode(req.ApiName, code) {
		return ecerrors.NotFound("NotFound", cloudNotFoundMessage(nil, code),
			ecerrors.WithRequestID(requestID),
			ecerrors.WithRawCause(code, message),
		)
	}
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

// acrBuildRecordAbsenceCode scopes the live-observed absence codes to the APIs
// that report them: BUILD_NOT_EXIST for a missing build record and
// REPO_NOT_EXIST for a missing repository. Unobserved codes stay unnormalized.
func acrBuildRecordAbsenceCode(apiName, code string) bool {
	switch apiName {
	case "GetRepoBuildRecord", "GetRepoBuildRecordStatus":
		return code == "BUILD_NOT_EXIST"
	case "ListRepoBuildRecordLog":
		return code == "BUILD_NOT_EXIST" || code == "REPO_NOT_EXIST"
	case "ListRepoBuildRecord", "CancelRepoBuildRecord":
		return code == "REPO_NOT_EXIST"
	}
	return false
}

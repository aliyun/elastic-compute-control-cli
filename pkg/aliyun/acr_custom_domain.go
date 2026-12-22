package aliyun

import (
	"strings"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
)

func (c *OpenAPICaller) isACRCustomDomain() bool {
	return c.Resource == "custom-domain" && strings.EqualFold(c.Product, "cr")
}

func acrCustomDomainAbsenceCode(code string) bool {
	return code == "DOMAIN_NOT_EXIST"
}

func (c *OpenAPICaller) acrCustomDomainResponseError(req *openAPIRequest, response map[string]any) error {
	code, message, requestID, failed := openAPIBusinessFields(response)
	switch req.ApiName {
	case "GetInstanceCustomizedDomain", "UpdateInstanceCustomizedDomain", "DeleteInstanceCustomizedDomain":
		if failed && acrCustomDomainAbsenceCode(code) {
			return ecerrors.NotFound("NotFound", cloudNotFoundMessage(nil, code),
				ecerrors.WithRequestID(requestID),
				ecerrors.WithRawCause(code, message),
			)
		}
	}
	return openAPIBusinessError(response)
}

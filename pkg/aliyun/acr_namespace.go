package aliyun

import (
	"strings"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
)

func (c *OpenAPICaller) isACRNamespace() bool {
	return c.Resource == "namespace" && strings.EqualFold(c.Product, "cr")
}

func acrNamespaceAbsenceCode(code string) bool {
	return code == "NAMESPACE_NOT_EXIST"
}

func (c *OpenAPICaller) acrNamespaceResponseError(req *openAPIRequest, response map[string]any) error {
	code, message, requestID, failed := openAPIBusinessFields(response)
	switch req.ApiName {
	case "GetNamespace", "UpdateNamespace", "DeleteNamespace":
		if failed && acrNamespaceAbsenceCode(code) {
			return ecerrors.NotFound("NotFound", cloudNotFoundMessage(nil, code),
				ecerrors.WithRequestID(requestID),
				ecerrors.WithRawCause(code, message),
			)
		}
	}
	return openAPIBusinessError(response)
}

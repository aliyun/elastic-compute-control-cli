package aliyun

import (
	"fmt"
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
	code, message, requestID := openAPIBusinessFields(response)
	switch req.ApiName {
	case "GetNamespace", "UpdateNamespace", "DeleteNamespace":
		if acrNamespaceAbsenceCode(code) {
			return ecerrors.NotFound("NotFound", cloudNotFoundMessage(nil, code),
				ecerrors.WithRequestID(requestID),
				ecerrors.WithRawCause(code, message),
			)
		}
	}
	return openAPIBusinessError(response)
}

func openAPIBusinessFields(response map[string]any) (string, string, string) {
	code := strings.TrimSpace(fmt.Sprint(response["Code"]))
	message := strings.TrimSpace(fmt.Sprint(response["Message"]))
	if message == "" || message == "<nil>" {
		message = "Alibaba Cloud API returned an unsuccessful business response"
	}
	requestID := strings.TrimSpace(fmt.Sprint(response["RequestId"]))
	return code, message, requestID
}

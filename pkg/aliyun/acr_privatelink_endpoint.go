package aliyun

import (
	"strings"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
)

func (c *OpenAPICaller) isACRPrivatelinkEndpoint() bool {
	return c.Resource == "privatelink-endpoint" && strings.EqualFold(c.Product, "cr")
}

func acrPrivatelinkEndpointAbsenceCode(code string) bool {
	return code == "ENDPOINT_NOT_EXIST"
}

func (c *OpenAPICaller) acrPrivatelinkEndpointResponseError(req *openAPIRequest, response map[string]any) error {
	code, message, requestID, failed := openAPIBusinessFields(response)
	switch req.ApiName {
	case "GetPrivateLinkEndpoint", "DeletePrivateLinkEndpoint":
		if failed && acrPrivatelinkEndpointAbsenceCode(code) {
			return ecerrors.NotFound("NotFound", cloudNotFoundMessage(nil, code),
				ecerrors.WithRequestID(requestID),
				ecerrors.WithRawCause(code, message),
			)
		}
	}
	return openAPIBusinessError(response)
}

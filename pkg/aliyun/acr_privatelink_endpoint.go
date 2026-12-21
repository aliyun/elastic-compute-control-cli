package aliyun

import (
	"strings"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/i18n"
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
	if err := openAPIBusinessError(response); err != nil {
		return err
	}

	// The absent waiter treats an empty probe as proof of deletion. An
	// unsuccessful or unidentifiable detail response is not that proof.
	success, present := response["Success"]
	invalid := present && success != true
	if req.ApiName == "GetPrivateLinkEndpoint" {
		for _, key := range []string{"EndpointId", "InstanceId", "ServiceId"} {
			actual, present := response[key]
			if key == "EndpointId" || present {
				expected := req.QueryParams[key]
				if expected == "" || actual != expected {
					invalid = true
				}
			}
		}
	}
	if !invalid {
		return nil
	}
	message = strings.TrimSpace(callerStringMapValue(response, "Message"))
	if message == "" {
		message = i18n.NewLocalizer("en").Message("CloudAPIError")
	}
	return ecerrors.Service("CloudAPIError", message, false,
		ecerrors.WithRequestID(strings.TrimSpace(callerStringMapValue(response, "RequestId"))),
		ecerrors.WithRawCause(code, message),
	)
}

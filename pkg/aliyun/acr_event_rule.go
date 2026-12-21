package aliyun

import (
	"strings"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/i18n"
)

func (c *OpenAPICaller) isACREventRule() bool {
	return c.Resource == "event-rule" && strings.EqualFold(c.Product, "cr")
}

// validateACREventRuleInput runs before any cloud call for every acr.event-rule
// action. get/update/delete locate the rule by a positional RuleId whose prefix
// must be crecr-; a mismatch is a client error and produces no cloud call.
func validateACREventRuleInput(action string, input map[string]any) error {
	if action == "get" || action == "update" || action == "delete" {
		id, _ := input["id"].(string)
		if id != "" && !strings.HasPrefix(id, "crecr-") {
			return ecerrors.Client("InvalidEventRuleID",
				i18n.NewLocalizer("en").Message("InvalidEventRuleID"),
				ecerrors.WithField("id"))
		}
	}
	return nil
}

// acrEventRuleResponseError normalizes cr HTTP200 business responses for the
// event-rule resource family. A non-success Code passes through as a service
// error with the original code/message/request_id. The list APIs also report
// failure through IsSuccess=false even when Code is "success", so that boolean
// is checked independently. Precondition/capability failures (EventBridge not
// enabled, unsupported region, quota) are not rule absence and pass through.
func (c *OpenAPICaller) acrEventRuleResponseError(req *openAPIRequest, response map[string]any) error {
	code, message, requestID, failed := openAPIBusinessFields(response)
	if failed && acrEventRuleAbsenceCode(req.ApiName, code) {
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

// acrEventRuleAbsenceCode reports whether a business code signals that the
// requested event rule does not exist. The EventCenter APIs document no absence
// codes, so only codes observed by live E2E are normalized to NotFound; no
// speculative mapping is applied. get absence is derived client-side by
// find_event_rule, and delete absence is guarded by the existence preflight.
func acrEventRuleAbsenceCode(apiName, code string) bool {
	return false
}

package aliyun

import (
	"strings"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/i18n"
)

func (c *OpenAPICaller) isACRArtifactSubscriptionTask() bool {
	return c.Resource == "artifact-subscription-task" && strings.EqualFold(c.Product, "cr")
}

// acrArtifactSubscriptionTaskResponseError normalizes cr HTTP200 business
// responses for the artifact-subscription-task resource family. A non-success
// Code passes through as a service error with the original
// code/message/request_id. Subscription task APIs also report failure through
// IsSuccess=false even when Code is "success" or absent, so that boolean is
// checked independently. Absence codes stay service errors; no business code
// is normalized to NotFound before live E2E observes it.
func (c *OpenAPICaller) acrArtifactSubscriptionTaskResponseError(response map[string]any) error {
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

// validateACRArtifactSubscriptionTaskInput rejects malformed identifiers
// before any cloud call. Instance and rule prefixes are checked for create and
// instance for every action; only get carries a task ID.
func validateACRArtifactSubscriptionTaskInput(action string, input map[string]any) error {
	instance, _ := input["instance"].(string)
	if instance != "" && !strings.HasPrefix(instance, "cri-") {
		return ecerrors.Client("InvalidACRInstanceID",
			i18n.NewLocalizer("en").Message("InvalidACRInstanceID"), ecerrors.WithField("instance"))
	}
	if action == "create" {
		rule, _ := input["rule"].(string)
		if rule != "" && !strings.HasPrefix(rule, "crasr-") {
			return ecerrors.Client("InvalidACRSubscriptionRuleID",
				i18n.NewLocalizer("en").Message("InvalidACRSubscriptionRuleID"), ecerrors.WithField("rule"))
		}
	}
	if action == "get" {
		id, _ := input["id"].(string)
		if id != "" && !strings.HasPrefix(id, "crast-") {
			return ecerrors.Client("InvalidACRArtifactSubscriptionTaskID",
				i18n.NewLocalizer("en").Message("InvalidACRArtifactSubscriptionTaskID"), ecerrors.WithField("id"))
		}
	}
	return nil
}

package aliyun

import (
	"strings"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/i18n"
)

func (c *OpenAPICaller) isACRArtifactSubscriptionTask() bool {
	return c.Resource == "artifact-subscription-task" && strings.EqualFold(c.Product, "cr")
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

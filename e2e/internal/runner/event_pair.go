package runner

import (
	"fmt"

	"github.com/aliyun/elastic-compute-control-cli/e2e/internal/journalcmd"
)

// Never infer cross-service permission from an ordinary ACR delete grant.
func authorizeEventPair(data map[string]any) error {
	pre, _ := data["prerequisites"].(map[string]any)
	acr, _ := pre["acr"].(map[string]any)
	instance, _ := acr["instance"].(map[string]any)
	rule, _ := acr["event_rule"].(map[string]any)
	if rule["allow_pair_delete"] != true {
		return fmt.Errorf("acr.event_rule requires explicit allow_pair_delete for the approved pair")
	}
	cmd := fmt.Sprintf("ecctl acr event-rule delete %s --instance %s --cleanup-eventbridge --eventbridge-rule-name %s --eventbridge-fingerprint %s", rule["rule_id"], instance["instance_id"], rule["eventbridge_rule_name"], rule["eventbridge_fingerprint"])
	return journalcmd.ValidateDelete(cmd)
}

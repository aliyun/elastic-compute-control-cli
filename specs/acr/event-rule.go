package acr

import (
	"context"
	"encoding/json"
	"strings"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/i18n"
	spechooks "github.com/aliyun/elastic-compute-control-cli/specs"
)

func init() {
	spechooks.RegisterWorkflowHook("acr", "event-rule", "find_event_rule", findACREventRule)
	spechooks.RegisterBeforeOperation("acr", "event-rule", "validate_event_rule_update", validateACREventRuleUpdate)
	spechooks.RegisterBeforeOperation("acr", "event-rule", "ensure_event_rule_present", ensureACREventRulePresent)
}

// findACREventRule derives a read the spec schema cannot express: an exact
// RuleId match within the instance rule list. ListEventCenterRuleName is
// unpaginated, so a single full list is scanned client-side. A miss after
// exhausting the list yields an empty result so the workflow applies NotFound
// (get/update readback) or the hook waiter applies absent (delete).
func findACREventRule(ctx context.Context, caller spechooks.OperationCaller, input map[string]any, ids []string) (spechooks.WorkflowHookResult, error) {
	target := ""
	if len(ids) > 0 {
		target = stringValue(ids[0])
	}
	if target == "" {
		return spechooks.WorkflowHookResult{}, nil
	}
	rule, requestID, err := scanACREventRuleNames(ctx, caller, stringValue(input["instance"]), target)
	if err != nil {
		return spechooks.WorkflowHookResult{}, err
	}
	if rule == nil {
		return spechooks.WorkflowHookResult{}, nil
	}
	return spechooks.WorkflowHookResult{
		Items:     []map[string]any{acrEventRuleView(rule)},
		RequestID: requestID,
	}, nil
}

// scanACREventRuleNames lists the instance rules once and matches RuleId
// exactly. A miss returns a nil rule so callers decide between NotFound
// (derived get / update readback / delete preflight) and absent (delete waiter).
// Query failures pass through untouched so an HTTP200 business failure is never
// mistaken for absence.
func scanACREventRuleNames(ctx context.Context, caller spechooks.OperationCaller, instance, target string) (map[string]any, string, error) {
	response, err := caller.CallRaw(ctx, "ListEventCenterRuleName", map[string]any{
		"InstanceId": instance,
	})
	if err != nil {
		return nil, "", ecerrors.WithActions(err, []ecerrors.Action{ecerrors.ActionFromError("ListEventCenterRuleName", err)})
	}
	if err := acrRuleQueryError(response); err != nil {
		return nil, "", err
	}
	rules, err := acrRuleItems(response, "RuleNames")
	if err != nil {
		return nil, "", err
	}
	requestID := stringValue(response["RequestId"])
	for _, rule := range rules {
		if stringValue(rule["RuleId"]) == target {
			return rule, requestID, nil
		}
	}
	return nil, requestID, nil
}

func acrEventRuleView(rule map[string]any) map[string]any {
	view := map[string]any{}
	setACRRuleViewString(view, "rule_id", rule["RuleId"])
	setACRRuleViewString(view, "rule_name", rule["RuleName"])
	return view
}

// validateACREventRuleUpdate validates the event-config JSON structure the spec
// schema cannot express. The configuration must parse as a JSON object; when
// notifyMethod is present it must be http/https/dingding, and notifyConfig /
// notifyFilter must be objects. Per-method required notifyConfig keys are not
// documented, so no speculative key enforcement is applied; the server decides.
func validateACREventRuleUpdate(_ context.Context, _ spechooks.OperationCaller, request map[string]any) (map[string]any, error) {
	raw := stringValue(request["EventConfig"])
	if strings.TrimSpace(raw) == "" {
		return request, nil
	}
	var config map[string]any
	if err := json.Unmarshal([]byte(raw), &config); err != nil {
		return nil, ecerrors.Client("InvalidEventConfig",
			i18n.NewLocalizer("en").Message("InvalidEventConfig"),
			ecerrors.WithField("event-config"))
	}
	if method, present := config["notifyMethod"]; present {
		text, ok := method.(string)
		if !ok || (text != "http" && text != "https" && text != "dingding") {
			return nil, ecerrors.Client("InvalidEventNotifyMethod",
				i18n.NewLocalizer("en").Message("InvalidEventNotifyMethod"),
				ecerrors.WithField("event-config"))
		}
	}
	for _, key := range []string{"notifyConfig", "notifyFilter"} {
		if value, present := config[key]; present {
			if _, ok := value.(map[string]any); !ok {
				return nil, ecerrors.Client("InvalidEventConfigField",
					i18n.NewLocalizer("en").MessageData("InvalidEventConfigField", map[string]any{"Field": key}),
					ecerrors.WithField("event-config"))
			}
		}
	}
	return request, nil
}

// ensureACREventRulePresent preflights the delete target the spec schema cannot
// express: an exact RuleId match within the instance rule list. Without --force
// a miss returns NotFound before DeleteEventCenterRule is called; --force skips
// the preflight and lets the delete API decide. Force is a CLI control, not an
// API parameter, so it is stripped from the resolved request.
func ensureACREventRulePresent(ctx context.Context, caller spechooks.OperationCaller, request map[string]any) (map[string]any, error) {
	force, _ := request["Force"].(bool)
	resolved := make(map[string]any, len(request))
	for key, value := range request {
		if key != "Force" {
			resolved[key] = value
		}
	}
	if force {
		return resolved, nil
	}
	rule, requestID, err := scanACREventRuleNames(ctx, caller, stringValue(resolved["InstanceId"]), stringValue(resolved["RuleId"]))
	if err != nil {
		return nil, err
	}
	if rule != nil {
		return resolved, nil
	}
	err = ecerrors.NotFound("NotFound", i18n.NewLocalizer("en").Message("NotFound"), ecerrors.WithRequestID(requestID))
	return nil, ecerrors.WithActions(err, []ecerrors.Action{{ActionName: "ListEventCenterRuleName", RequestID: requestID}})
}

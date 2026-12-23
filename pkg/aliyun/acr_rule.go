package aliyun

import (
	"encoding/json"
	"strings"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/i18n"
)

func (c *OpenAPICaller) isACRRule() bool {
	return c.Resource == "rule" && strings.EqualFold(c.Product, "cr")
}

var acrRuleIDPrefixes = map[string]string{
	"build":        "crbr-",
	"trigger":      "crw-",
	"scan":         "crscnr-",
	"chain":        "chi-",
	"subscription": "crasr-",
	"lifecycle":    "cralr-",
	"sync":         "crsr-",
}

// acrRuleFieldSets lists the schema fields each rule type accepts. Structural
// fields (id/instance/rule_type) and CLI controls are always allowed; repository
// is listed only for the repository-scoped types so other types reject it.
var acrRuleFieldSets = map[string]map[string]bool{
	"build":                         acrRuleFieldSet("repository", "push_type", "push_name", "image_tag", "dockerfile_location", "dockerfile_name", "build_args", "platforms"),
	"trigger":                       acrRuleFieldSet("repository", "trigger_name", "trigger_url", "trigger_type", "trigger_tag"),
	"scan":                          acrRuleFieldSet("rule_name", "scan_type", "scan_scope", "trigger_type", "repo_tag_filter_pattern", "namespaces", "repo_names"),
	"chain":                         acrRuleFieldSet("rule_name", "namespace", "repo", "description", "chain_config", "scope_exclude"),
	"subscription":                  acrRuleFieldSet("source_provider", "source_namespace", "source_repo", "namespace", "repo", "tag_regexp", "tag_count", "tag_list", "override", "accelerate", "platform"),
	"lifecycle":                     acrRuleFieldSet("namespace", "repo", "tag_regexp", "scope", "auto", "schedule_time", "retention_tag_count", "enable_delete_tag", "enable_delete_untagged_manifest", "dry_run"),
	"sync":                          acrRuleFieldSet("rule_name", "namespace", "repo", "target_region", "target_instance", "target_namespace", "target_repo", "namespace_filter", "repo_filter", "tag_filter", "sync_scope", "sync_trigger", "target_user_id", "link_id", "priority"),
	acrStorageDomainRoutingRuleType: acrRuleFieldSet("route", "route_changes"),
}

const acrStorageDomainRoutingRuleType = "storage-domain-routing"

var acrRuleStructuralFields = map[string]bool{
	"id": true, "instance": true, "rule_type": true,
}

var acrRuleControlFields = map[string]bool{
	"limit": true, "page": true, "filter": true, "no_wait": true, "timeout": true,
	"all": true, "next_token": true, "api_param": true,
}

func acrRuleFieldSet(names ...string) map[string]bool {
	set := make(map[string]bool, len(names))
	for _, name := range names {
		set[name] = true
	}
	return set
}

// validateACRRuleInput runs before any cloud call for every acr.rule action. It
// rejects an unknown rule type, an ID prefix that does not match the type, a
// field that does not apply to the type, a trigger_type enum from the wrong
// family, and a trigger_tag whose shape does not match trigger_type.
func validateACRRuleInput(action string, input map[string]any) error {
	ruleType, _ := input["rule_type"].(string)
	allowed, known := acrRuleFieldSets[ruleType]
	if !known {
		return ecerrors.Client("InvalidRuleType",
			i18n.NewLocalizer("en").MessageData("InvalidRuleType", map[string]any{"RuleType": ruleType}),
			ecerrors.WithField(ruleType))
	}

	if action == "get" || action == "update" || action == "delete" {
		id, _ := input["id"].(string)
		prefix := acrRuleIDPrefixes[ruleType]
		if id != "" && !strings.HasPrefix(id, prefix) {
			return ecerrors.Client("InvalidRuleID", i18n.NewLocalizer("en").Message("InvalidRuleID"), ecerrors.WithField("id"))
		}
	}

	for field, value := range input {
		if acrRuleStructuralFields[field] || acrRuleControlFields[field] || allowed[field] {
			continue
		}
		if !acrRuleInputPresent(value) {
			continue
		}
		return ecerrors.Client("RuleTypeFieldMismatch",
			i18n.NewLocalizer("en").MessageData("RuleTypeFieldMismatch", map[string]any{"Field": "--" + strings.ReplaceAll(field, "_", "-"), "RuleType": ruleType}),
			ecerrors.WithField("--"+strings.ReplaceAll(field, "_", "-")), ecerrors.WithDetail(ruleType))
	}

	if ruleType == "trigger" || ruleType == "scan" {
		if err := validateACRRuleTriggerType(ruleType, input); err != nil {
			return err
		}
	}
	if ruleType == "trigger" {
		if err := validateACRRuleTriggerTag(action, input); err != nil {
			return err
		}
		if action == "list" {
			if page, ok := input["page"].(int); ok && page != 1 {
				return acrRulePaginationError("page", ruleType)
			}
			if limit, ok := input["limit"].(int); ok && limit != 100 {
				return acrRulePaginationError("limit", ruleType)
			}
		}
	}
	return nil
}

func acrRulePaginationError(field, ruleType string) error {
	flag := "--" + field
	return ecerrors.Client("RuleTypeFieldMismatch",
		i18n.NewLocalizer("en").MessageData("RuleTypeFieldMismatch", map[string]any{"Field": flag, "RuleType": ruleType}),
		ecerrors.WithField(flag), ecerrors.WithDetail(ruleType))
}

func validateACRRuleTriggerType(ruleType string, input map[string]any) error {
	triggerType, _ := input["trigger_type"].(string)
	if triggerType == "" {
		return nil
	}
	var valid bool
	switch ruleType {
	case "trigger":
		valid = triggerType == "ALL" || triggerType == "TAG_LIST" || triggerType == "TAG_REG_EXP"
	case "scan":
		valid = triggerType == "MANUAL" || triggerType == "AUTO"
	}
	if !valid {
		return ecerrors.Client("RuleTypeFieldMismatch",
			i18n.NewLocalizer("en").MessageData("RuleTypeFieldMismatch", map[string]any{"Field": "--trigger-type", "RuleType": ruleType}),
			ecerrors.WithField("--trigger-type"), ecerrors.WithDetail(ruleType))
	}
	return nil
}

func validateACRRuleTriggerTag(action string, input map[string]any) error {
	if action != "create" && action != "update" {
		return nil
	}
	triggerType, _ := input["trigger_type"].(string)
	triggerTag, _ := input["trigger_tag"].(string)
	switch triggerType {
	case "TAG_LIST":
		if triggerTag == "" {
			return ecerrors.Client("InvalidTriggerTag", i18n.NewLocalizer("en").Message("InvalidTriggerTag"), ecerrors.WithField("trigger-tag"))
		}
		var parsed []any
		if json.Unmarshal([]byte(triggerTag), &parsed) != nil {
			return ecerrors.Client("InvalidTriggerTag", i18n.NewLocalizer("en").Message("InvalidTriggerTag"), ecerrors.WithField("trigger-tag"))
		}
	case "TAG_REG_EXP":
		if triggerTag == "" {
			return ecerrors.Client("InvalidTriggerTag", i18n.NewLocalizer("en").Message("InvalidTriggerTag"), ecerrors.WithField("trigger-tag"))
		}
	}
	return nil
}

func acrRuleInputPresent(value any) bool {
	switch typed := value.(type) {
	case nil:
		return false
	case string:
		return typed != ""
	case []string:
		return len(typed) > 0
	case []any:
		return len(typed) > 0
	default:
		return true
	}
}

// acrRuleAbsenceCode reports whether a business code signals that the requested
// rule does not exist. Codes are family-scoped so a code only maps to NotFound
// for the API family that owns it; the concrete codes follow live E2E
// observation. build/trigger/sync absence is derived client-side by find_rule.
func acrRuleAbsenceCode(apiName, code string) bool {
	switch {
	case strings.HasSuffix(apiName, "ScanRule"):
		return code == "SCAN_RULE_NOT_EXIST"
	case strings.HasSuffix(apiName, "Chain"):
		return code == "CHAIN_NOT_EXIST"
	case strings.Contains(apiName, "ArtifactSubscriptionRule"):
		return code == "ARTIFACT_SUBSCRIPTION_RULE_NOT_EXIST"
	case strings.Contains(apiName, "ArtifactLifecycleRule"):
		return code == "ARTIFACT_LIFECYCLE_RULE_NOT_EXIST"
	case strings.Contains(apiName, "StorageDomainRoutingRule"):
		return code == acrStorageDomainRoutingRuleAbsenceCode
	}
	return false
}

const acrStorageDomainRoutingRuleAbsenceCode = "InvalidInstanceStorageDomainRoutingRule.NotFound"

// acrRuleResponseError normalizes cr HTTP200 business codes for the unified rule
// resource. Precondition/capability codes (SOURCE_REPO_NOT_EXIST, InvalidRepoId,
// SOURCE_ACCOUNT_NOT_AVAILABLE, INSATNCE_UNSUPPORT_CAPABILITY) are not rule
// absence and pass through as service errors with their original code/message.
func (c *OpenAPICaller) acrRuleResponseError(req *openAPIRequest, response map[string]any) error {
	code, message, requestID, failed := openAPIBusinessFields(response)
	if failed && acrRuleAbsenceCode(req.ApiName, code) && acrRuleAbsenceAPI(req.ApiName) {
		return ecerrors.NotFound("NotFound", cloudNotFoundMessage(nil, code),
			ecerrors.WithRequestID(requestID),
			ecerrors.WithRawCause(code, message),
		)
	}
	return openAPIBusinessError(response)
}

// acrRuleAbsenceAPI limits NotFound normalization to the read/update/delete
// operations that reference an existing rule ID. create/list failures pass
// through even when they carry a family absence code.
func acrRuleAbsenceAPI(apiName string) bool {
	switch apiName {
	case "GetScanRule", "UpdateScanRule", "DeleteScanRule",
		"GetChain", "UpdateChain", "DeleteChain",
		"GetArtifactSubscriptionRule", "UpdateArtifactSubscriptionRule", "DeleteArtifactSubscriptionRule",
		"GetArtifactLifecycleRule", "UpdateArtifactLifecycleRule", "DeleteArtifactLifecycleRule",
		"GetStorageDomainRoutingRule", "UpdateStorageDomainRoutingRule", "DeleteStorageDomainRoutingRule":
		return true
	}
	return false
}

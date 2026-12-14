package acr

import (
	"context"
	"encoding/json"
	"sort"
	"strings"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/i18n"
	spechooks "github.com/aliyun/elastic-compute-control-cli/specs"
)

func init() {
	spechooks.RegisterBeforeOperation("acr", "rule", "validate_rule_create", validateACRRuleCreate)
	spechooks.RegisterBeforeOperation("acr", "rule", "validate_rule_update", validateACRRuleUpdate)
	spechooks.RegisterBeforeOperation("acr", "rule", "preserve_chain_update_fields", preserveACRChainUpdateFields)
	spechooks.RegisterBeforeOperation("acr", "rule", "find_sync_rule", findACRSyncRule)
	spechooks.RegisterBeforeOperation("acr", "rule", "reject_sync_update", rejectACRSyncUpdate)
	spechooks.RegisterBeforeOperation("acr", "rule", "reject_invalid_list_filter", rejectACRInvalidListFilter)
}

var acrRuleParamFlags = map[string]string{
	"RuleName":                     "--rule-name",
	"NamespaceName":                "--namespace",
	"RepoName":                     "--repo",
	"TagRegexp":                    "--tag-regexp",
	"ScanType":                     "--scan-type",
	"ScanScope":                    "--scan-scope",
	"TriggerType":                  "--trigger-type",
	"RepoTagFilterPattern":         "--repo-tag-filter-pattern",
	"Namespaces":                   "--namespaces",
	"RepoNames":                    "--repo-names",
	"Description":                  "--description",
	"ChainConfig":                  "--chain-config",
	"ScopeExclude":                 "--scope-exclude",
	"SourceProvider":               "--source-provider",
	"SourceNamespaceName":          "--source-namespace",
	"SourceRepoName":               "--source-repo",
	"TagCount":                     "--tag-count",
	"TagList":                      "--tag-list",
	"Override":                     "--override",
	"Accelerate":                   "--accelerate",
	"Platform":                     "--platform",
	"Scope":                        "--scope",
	"Auto":                         "--auto",
	"ScheduleTime":                 "--schedule-time",
	"RetentionTagCount":            "--retention-tag-count",
	"EnableDeleteTag":              "--enable-delete-tag",
	"EnableDeleteUntaggedManifest": "--enable-delete-untagged-manifest",
	"DryRun":                       "--dry-run",
	"TargetRegionId":               "--target-region",
	"TargetInstanceId":             "--target-instance",
	"TargetNamespaceName":          "--target-namespace",
	"TargetRepoName":               "--target-repo",
	"NamespaceNameFilter":          "--namespace-filter",
	"RepoNameFilter":               "--repo-filter",
	"TagFilter":                    "--tag-filter",
	"SyncScope":                    "--sync-scope",
	"SyncTrigger":                  "--sync-trigger",
	"TargetUserId":                 "--target-user-id",
	"LinkId":                       "--link-id",
	"Priority":                     "--priority",
}

var acrRuleStructuralParams = map[string]bool{
	"InstanceId": true,
	"RuleType":   true,
	"ScanRuleId": true,
	"ChainId":    true,
	"RuleId":     true,
	"SyncRuleId": true,
}

func acrRuleParamSet(names ...string) map[string]bool {
	set := make(map[string]bool, len(names))
	for _, name := range names {
		set[name] = true
	}
	return set
}

var acrRuleCreateAllowed = map[string]map[string]bool{
	"scan":         acrRuleParamSet("RuleName", "ScanScope", "TriggerType", "RepoTagFilterPattern", "ScanType", "Namespaces", "RepoNames"),
	"chain":        acrRuleParamSet("RuleName", "NamespaceName", "RepoName", "Description", "ChainConfig", "ScopeExclude"),
	"subscription": acrRuleParamSet("SourceProvider", "SourceNamespaceName", "SourceRepoName", "NamespaceName", "RepoName", "TagRegexp", "TagCount", "TagList", "Override", "Accelerate", "Platform"),
	"lifecycle":    acrRuleParamSet("NamespaceName", "RepoName", "TagRegexp", "Scope", "Auto", "ScheduleTime", "RetentionTagCount", "EnableDeleteTag", "EnableDeleteUntaggedManifest", "DryRun"),
	"sync":         acrRuleParamSet("RuleName", "NamespaceName", "RepoName", "TargetRegionId", "TargetInstanceId", "TargetNamespaceName", "TargetRepoName", "NamespaceNameFilter", "RepoNameFilter", "TagFilter", "SyncScope", "SyncTrigger", "TargetUserId", "LinkId", "Priority"),
}

var acrRuleUpdateAllowed = map[string]map[string]bool{
	"scan":         acrRuleParamSet("RuleName", "ScanScope", "TriggerType", "RepoTagFilterPattern", "Namespaces", "RepoNames"),
	"chain":        acrRuleParamSet("RuleName", "Description", "ChainConfig", "ScopeExclude"),
	"subscription": acrRuleParamSet("SourceProvider", "SourceNamespaceName", "SourceRepoName", "NamespaceName", "RepoName", "TagRegexp", "TagCount", "TagList", "Override", "Accelerate", "Platform"),
	"lifecycle":    acrRuleParamSet("NamespaceName", "RepoName", "TagRegexp", "Scope", "Auto", "ScheduleTime", "RetentionTagCount", "EnableDeleteTag", "EnableDeleteUntaggedManifest", "DryRun"),
}

func validateACRRuleCreate(_ context.Context, _ spechooks.OperationCaller, request map[string]any) (map[string]any, error) {
	return validateACRRuleInput(request, acrRuleCreateAllowed, "create")
}

func validateACRRuleUpdate(_ context.Context, _ spechooks.OperationCaller, request map[string]any) (map[string]any, error) {
	return validateACRRuleInput(request, acrRuleUpdateAllowed, "update")
}

func validateACRRuleInput(request map[string]any, allowedByType map[string]map[string]bool, mode string) (map[string]any, error) {
	ruleType := stringValue(request["RuleType"])
	allowed, known := allowedByType[ruleType]
	if !known {
		return nil, ecerrors.Client("InvalidRuleType",
			i18n.NewLocalizer("en").MessageData("InvalidRuleType", map[string]any{"RuleType": ruleType}),
			ecerrors.WithField(ruleType))
	}
	keys := make([]string, 0, len(request))
	for key := range request {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		if acrRuleStructuralParams[key] || allowed[key] {
			continue
		}
		flag := acrRuleParamFlags[key]
		if flag == "" {
			flag = key
		}
		return nil, ecerrors.Client("RuleTypeFieldMismatch",
			i18n.NewLocalizer("en").MessageData("RuleTypeFieldMismatch", map[string]any{"Field": flag, "RuleType": ruleType}),
			ecerrors.WithField(flag), ecerrors.WithDetail(ruleType))
	}
	if err := validateACRRuleConditions(ruleType, mode, request); err != nil {
		return nil, err
	}
	resolved := make(map[string]any, len(request))
	for key, value := range request {
		resolved[key] = value
	}
	delete(resolved, "RuleType")
	switch ruleType {
	case "chain":
		if value, ok := resolved["RuleName"]; ok {
			resolved["Name"] = value
			delete(resolved, "RuleName")
		}
		if value, ok := resolved["NamespaceName"]; ok {
			resolved["RepoNamespaceName"] = value
			delete(resolved, "NamespaceName")
		}
	case "sync":
		if value, ok := resolved["RuleName"]; ok {
			resolved["SyncRuleName"] = value
			delete(resolved, "RuleName")
		}
	}
	return resolved, nil
}

func validateACRRuleConditions(ruleType, mode string, request map[string]any) error {
	switch ruleType {
	case "scan":
		return validateACRScanConditions(request)
	case "subscription":
		return validateACRSubscriptionConditions(request, mode)
	case "lifecycle":
		return validateACRLifecycleConditions(request)
	case "sync":
		return validateACRSyncConditions(request)
	}
	return nil
}

func acrRuleClientError(id string) error {
	return ecerrors.Client(id, i18n.NewLocalizer("en").Message(id))
}

func acrRulePresent(request map[string]any, key string) bool {
	_, ok := request[key]
	return ok
}

func acrRuleBoolValue(value any) bool {
	boolean, _ := value.(bool)
	return boolean
}

func acrRuleListLen(value any) int {
	switch typed := value.(type) {
	case []string:
		return len(typed)
	case []any:
		return len(typed)
	default:
		return 0
	}
}

func validateACRScanConditions(request map[string]any) error {
	namespaces := acrRulePresent(request, "Namespaces")
	repoNames := acrRulePresent(request, "RepoNames")
	switch stringValue(request["ScanScope"]) {
	case "INSTANCE":
		if namespaces || repoNames {
			return acrRuleClientError("ScanScopeInstanceConflict")
		}
	case "NAMESPACE":
		if !namespaces || repoNames {
			return acrRuleClientError("ScanScopeNamespaceRequired")
		}
	case "REPO":
		if acrRuleListLen(request["Namespaces"]) != 1 || !repoNames {
			return acrRuleClientError("ScanScopeRepoRequired")
		}
	}
	return nil
}

func validateACRSubscriptionConditions(request map[string]any, mode string) error {
	tagList := acrRulePresent(request, "TagList")
	tagRegexp := acrRulePresent(request, "TagRegexp")
	tagCount := acrRulePresent(request, "TagCount")
	if mode == "create" {
		if stringValue(request["SourceProvider"]) != "DOCKER_HUB" && !acrRulePresent(request, "SourceNamespaceName") {
			return acrRuleClientError("SubscriptionSourceNamespaceRequired")
		}
		if tagList {
			if tagRegexp || tagCount {
				return acrRuleClientError("SubscriptionTagMatchConflict")
			}
			if acrRuleListLen(request["TagList"]) > 10 {
				return acrRuleClientError("SubscriptionTagListTooMany")
			}
		} else if !tagRegexp || !tagCount {
			return acrRuleClientError("SubscriptionTagMatchRequired")
		}
		return nil
	}
	if tagList && (tagRegexp || tagCount) {
		return acrRuleClientError("SubscriptionTagMatchConflict")
	}
	return nil
}

func validateACRLifecycleConditions(request map[string]any) error {
	if acrRuleBoolValue(request["EnableDeleteTag"]) && acrRuleBoolValue(request["EnableDeleteUntaggedManifest"]) {
		return acrRuleClientError("LifecycleDeleteConflict")
	}
	if acrRuleBoolValue(request["Auto"]) && !acrRulePresent(request, "ScheduleTime") {
		return acrRuleClientError("LifecycleScheduleRequired")
	}
	namespace := acrRulePresent(request, "NamespaceName")
	repo := acrRulePresent(request, "RepoName")
	switch stringValue(request["Scope"]) {
	case "REPO":
		if !namespace || !repo {
			return acrRuleClientError("LifecycleScopeRepoRequired")
		}
	case "NAMESPACE":
		if !namespace {
			return acrRuleClientError("LifecycleScopeNamespaceRequired")
		}
	case "INSTANCE":
		if namespace || repo {
			return acrRuleClientError("LifecycleScopeInstanceConflict")
		}
	}
	return nil
}

func validateACRSyncConditions(request map[string]any) error {
	syncScope := stringValue(request["SyncScope"])
	switch syncScope {
	case "REPO":
		if !acrRulePresent(request, "NamespaceName") || !acrRulePresent(request, "RepoName") ||
			!acrRulePresent(request, "TargetNamespaceName") || !acrRulePresent(request, "TargetRepoName") {
			return acrRuleClientError("SyncScopeRepoRequired")
		}
	case "NAMESPACE":
		if !acrRulePresent(request, "NamespaceName") || !acrRulePresent(request, "TargetNamespaceName") {
			return acrRuleClientError("SyncScopeNamespaceRequired")
		}
	}
	if acrRulePresent(request, "NamespaceNameFilter") && syncScope != "INSTANCE" {
		return acrRuleClientError("SyncNamespaceFilterScope")
	}
	if acrRulePresent(request, "RepoNameFilter") && syncScope != "INSTANCE" && syncScope != "NAMESPACE" {
		return acrRuleClientError("SyncRepoFilterScope")
	}
	return nil
}

func preserveACRChainUpdateFields(ctx context.Context, caller spechooks.OperationCaller, request map[string]any) (map[string]any, error) {
	chainID := stringValue(request["ChainId"])
	if chainID == "" {
		return request, nil
	}
	needsName := !acrRulePresent(request, "Name")
	needsDescription := !acrRulePresent(request, "Description")
	needsChainConfig := !acrRulePresent(request, "ChainConfig")
	needsScopeExclude := !acrRulePresent(request, "ScopeExclude")
	if !needsName && !needsDescription && !needsChainConfig && !needsScopeExclude {
		return request, nil
	}
	response, err := caller.CallRaw(ctx, "GetChain", map[string]any{
		"InstanceId": request["InstanceId"],
		"ChainId":    chainID,
	})
	if err != nil {
		return nil, ecerrors.WithActions(err, []ecerrors.Action{ecerrors.ActionFromError("GetChain", err)})
	}
	resolved := make(map[string]any, len(request))
	for key, value := range request {
		resolved[key] = value
	}
	if needsName {
		if name := stringValue(response["Name"]); name != "" {
			resolved["Name"] = name
		}
	}
	if needsDescription {
		if description := stringValue(response["Description"]); description != "" {
			resolved["Description"] = description
		}
	}
	if needsChainConfig {
		if config, ok := response["ChainConfig"]; ok && config != nil {
			encoded, err := json.Marshal(config)
			if err != nil {
				return nil, ecerrors.Service("InvalidRuleResponse", i18n.NewLocalizer("en").Message("InvalidRuleResponse"), false,
					ecerrors.WithRequestID(stringValue(response["RequestId"])))
			}
			resolved["ChainConfig"] = string(encoded)
		}
	}
	if needsScopeExclude {
		if scopeExclude, ok := response["ScopeExclude"]; ok && scopeExclude != nil {
			resolved["ScopeExclude"] = scopeExclude
		}
	}
	return resolved, nil
}

const maxACRSyncRulePages = 100

func findACRSyncRule(ctx context.Context, caller spechooks.OperationCaller, request map[string]any) (map[string]any, error) {
	target := stringValue(request["SyncRuleId"])
	if target == "" {
		return nil, ecerrors.Client("MissingParameter", "missing required request input")
	}
	instanceID := request["InstanceId"]
	offset := 0
	for page := 1; page <= maxACRSyncRulePages; page++ {
		response, err := caller.CallRaw(ctx, "ListRepoSyncRule", map[string]any{
			"InstanceId": instanceID,
			"PageNo":     page,
			"PageSize":   100,
		})
		if err != nil {
			return nil, ecerrors.WithActions(err, []ecerrors.Action{ecerrors.ActionFromError("ListRepoSyncRule", err)})
		}
		items, _ := response["SyncRules"].([]any)
		for _, rawItem := range items {
			item, ok := rawItem.(map[string]any)
			if !ok {
				continue
			}
			if stringValue(item["SyncRuleId"]) == target {
				resolved := make(map[string]any, len(request))
				for key, value := range request {
					resolved[key] = value
				}
				delete(resolved, "SyncRuleId")
				resolved["PageNo"] = offset + 1
				resolved["PageSize"] = 1
				return resolved, nil
			}
			offset++
		}
		if len(items) < 100 {
			break
		}
	}
	return nil, ecerrors.NotFound("NotFound", target+" not found")
}

func rejectACRSyncUpdate(_ context.Context, _ spechooks.OperationCaller, _ map[string]any) (map[string]any, error) {
	return nil, acrRuleClientError("SyncRuleUpdateUnsupported")
}

var acrRuleListFilterOwners = map[string][]string{
	"ScanType":         {"scan"},
	"EnableDeleteTag":  {"lifecycle"},
	"TargetInstanceId": {"sync"},
	"TargetRegionId":   {"sync"},
	"NamespaceName":    {"chain", "sync"},
	"RepoName":         {"chain", "sync"},
}

func rejectACRInvalidListFilter(_ context.Context, _ spechooks.OperationCaller, request map[string]any) (map[string]any, error) {
	ruleType := stringValue(request["RuleType"])
	keys := make([]string, 0, len(request))
	for key := range request {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		owners, ok := acrRuleListFilterOwners[key]
		if !ok {
			continue
		}
		allowed := false
		for _, owner := range owners {
			if owner == ruleType {
				allowed = true
				break
			}
		}
		if !allowed {
			flag := acrRuleParamFlags[key]
			filterField := "--filter " + strings.TrimPrefix(flag, "--")
			return nil, ecerrors.Client("RuleTypeFilterMismatch",
				i18n.NewLocalizer("en").MessageData("RuleTypeFilterMismatch", map[string]any{"Field": filterField, "RuleType": ruleType}),
				ecerrors.WithField(filterField), ecerrors.WithDetail(ruleType))
		}
	}
	return nil, ecerrors.Client("RuleTypeFilterMismatch",
		i18n.NewLocalizer("en").MessageData("RuleTypeFilterMismatch", map[string]any{"Field": "--filter", "RuleType": ruleType}),
		ecerrors.WithField("--filter"), ecerrors.WithDetail(ruleType))
}

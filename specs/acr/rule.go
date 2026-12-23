package acr

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/i18n"
	spechooks "github.com/aliyun/elastic-compute-control-cli/specs"
)

func init() {
	spechooks.RegisterWorkflowHook("acr", "rule", "find_rule", findACRRule)
	spechooks.RegisterBeforeOperation("acr", "rule", "validate_rule_create", validateACRRuleCreate)
	spechooks.RegisterBeforeOperation("acr", "rule", "validate_rule_update", validateACRRuleUpdate)
	spechooks.RegisterBeforeOperation("acr", "rule", "preserve_chain_update_fields", preserveACRChainUpdateFields)
	spechooks.RegisterBeforeOperation("acr", "rule", "reject_sync_update", rejectACRSyncUpdate)
	spechooks.RegisterBeforeOperation("acr", "rule", "reject_invalid_list_filter", rejectACRInvalidListFilter)
	spechooks.RegisterBeforeOperation("acr", "rule", "resolve_storage_domain_routes", resolveACRStorageDomainRoutes)
	spechooks.RegisterBeforeOperation("acr", "rule", "preserve_storage_domain_routes", preserveACRStorageDomainRoutes)
	spechooks.RegisterBeforeOperation("acr", "rule", "reject_storage_domain_routing_list", rejectACRStorageDomainRoutingList)
	spechooks.RegisterAfterProbe("acr", "rule", "normalize_storage_domain_routing_detail", normalizeACRStorageDomainRoutingDetail)
}

const (
	maxACRRulePages     = 100
	acrRuleScanPageSize = 100
)

// findACRRule derives a read the spec schema cannot express: an exact rule-ID
// match within the owning scope. build pages ListRepoBuildRule, trigger reads
// the unpaginated ListRepoTrigger, and sync pages ListRepoSyncRule. A miss after
// exhausting the scope yields an empty result so the workflow applies NotFound.
func findACRRule(ctx context.Context, caller spechooks.OperationCaller, input map[string]any, ids []string) (spechooks.WorkflowHookResult, error) {
	target := ""
	if len(ids) > 0 {
		target = stringValue(ids[0])
	}
	instance := stringValue(input["instance"])
	switch stringValue(input["rule_type"]) {
	case "build":
		return findACRBuildRule(ctx, caller, instance, stringValue(input["repository"]), target)
	case "trigger":
		return findACRTrigger(ctx, caller, instance, stringValue(input["repository"]), target)
	case "sync":
		return findACRSyncRule(ctx, caller, instance, target)
	default:
		return spechooks.WorkflowHookResult{}, ecerrors.Client("InvalidRuleType",
			i18n.NewLocalizer("en").MessageData("InvalidRuleType", map[string]any{"RuleType": stringValue(input["rule_type"])}),
			ecerrors.WithField("rule-type"))
	}
}

func findACRBuildRule(ctx context.Context, caller spechooks.OperationCaller, instance, repository, target string) (spechooks.WorkflowHookResult, error) {
	if target == "" {
		return spechooks.WorkflowHookResult{}, nil
	}
	for page := 1; page <= maxACRRulePages; page++ {
		response, err := caller.CallRaw(ctx, "ListRepoBuildRule", map[string]any{
			"InstanceId": instance,
			"RepoId":     repository,
			"PageNo":     page,
			"PageSize":   acrRuleScanPageSize,
		})
		if err != nil {
			return spechooks.WorkflowHookResult{}, ecerrors.WithActions(err, []ecerrors.Action{ecerrors.ActionFromError("ListRepoBuildRule", err)})
		}
		if err := acrRuleQueryError(response); err != nil {
			return spechooks.WorkflowHookResult{}, err
		}
		rules, err := acrRuleItems(response, "BuildRules")
		if err != nil {
			return spechooks.WorkflowHookResult{}, err
		}
		for _, rule := range rules {
			if stringValue(rule["BuildRuleId"]) == target {
				return spechooks.WorkflowHookResult{
					Items:     []map[string]any{acrBuildRuleView(rule)},
					RequestID: stringValue(response["RequestId"]),
				}, nil
			}
		}
		if len(rules) < acrRuleScanPageSize {
			return spechooks.WorkflowHookResult{}, nil
		}
		if total, ok := parseRepositoryTagCount(response["TotalCount"]); ok && int64(page*acrRuleScanPageSize) >= total {
			return spechooks.WorkflowHookResult{}, nil
		}
	}
	return spechooks.WorkflowHookResult{}, ecerrors.Service("IncompletePagination", i18n.NewLocalizer("en").Message("IncompletePagination"), false)
}

func findACRTrigger(ctx context.Context, caller spechooks.OperationCaller, instance, repository, target string) (spechooks.WorkflowHookResult, error) {
	if target == "" {
		return spechooks.WorkflowHookResult{}, nil
	}
	response, err := caller.CallRaw(ctx, "ListRepoTrigger", map[string]any{
		"InstanceId": instance,
		"RepoId":     repository,
	})
	if err != nil {
		return spechooks.WorkflowHookResult{}, ecerrors.WithActions(err, []ecerrors.Action{ecerrors.ActionFromError("ListRepoTrigger", err)})
	}
	if err := acrRuleQueryError(response); err != nil {
		return spechooks.WorkflowHookResult{}, err
	}
	triggers, err := acrRuleItems(response, "Triggers")
	if err != nil {
		return spechooks.WorkflowHookResult{}, err
	}
	for _, trigger := range triggers {
		if stringValue(trigger["TriggerId"]) == target {
			return spechooks.WorkflowHookResult{
				Items:     []map[string]any{acrTriggerView(trigger)},
				RequestID: stringValue(response["RequestId"]),
			}, nil
		}
	}
	return spechooks.WorkflowHookResult{}, nil
}

func findACRSyncRule(ctx context.Context, caller spechooks.OperationCaller, instance, target string) (spechooks.WorkflowHookResult, error) {
	if target == "" {
		return spechooks.WorkflowHookResult{}, nil
	}
	for page := 1; page <= maxACRRulePages; page++ {
		response, err := caller.CallRaw(ctx, "ListRepoSyncRule", map[string]any{
			"InstanceId": instance,
			"PageNo":     page,
			"PageSize":   acrRuleScanPageSize,
		})
		if err != nil {
			return spechooks.WorkflowHookResult{}, ecerrors.WithActions(err, []ecerrors.Action{ecerrors.ActionFromError("ListRepoSyncRule", err)})
		}
		if err := acrRuleQueryError(response); err != nil {
			return spechooks.WorkflowHookResult{}, err
		}
		rules, err := acrRuleItems(response, "SyncRules")
		if err != nil {
			return spechooks.WorkflowHookResult{}, err
		}
		for _, rule := range rules {
			if stringValue(rule["SyncRuleId"]) == target {
				return spechooks.WorkflowHookResult{
					Items:     []map[string]any{acrSyncRuleView(rule)},
					RequestID: stringValue(response["RequestId"]),
				}, nil
			}
		}
		if len(rules) < acrRuleScanPageSize {
			return spechooks.WorkflowHookResult{}, nil
		}
		if total, ok := parseRepositoryTagCount(response["TotalCount"]); ok && int64(page*acrRuleScanPageSize) >= total {
			return spechooks.WorkflowHookResult{}, nil
		}
	}
	return spechooks.WorkflowHookResult{}, ecerrors.Service("IncompletePagination", i18n.NewLocalizer("en").Message("IncompletePagination"), false)
}

func acrRuleItems(response map[string]any, key string) ([]map[string]any, error) {
	rawItems, present := response[key]
	if !present || rawItems == nil {
		return nil, invalidACRRuleResponse(response)
	}
	items, ok := rawItems.([]any)
	if !ok {
		return nil, invalidACRRuleResponse(response)
	}
	objects := make([]map[string]any, 0, len(items))
	for _, rawItem := range items {
		item, ok := rawItem.(map[string]any)
		if !ok {
			return nil, invalidACRRuleResponse(response)
		}
		objects = append(objects, item)
	}
	return objects, nil
}

func acrBuildRuleView(rule map[string]any) map[string]any {
	view := map[string]any{}
	setACRRuleViewString(view, "id", rule["BuildRuleId"])
	setACRRuleViewString(view, "push_type", rule["PushType"])
	setACRRuleViewString(view, "push_name", rule["PushName"])
	setACRRuleViewString(view, "image_tag", rule["ImageTag"])
	setACRRuleViewString(view, "dockerfile_location", rule["DockerfileLocation"])
	setACRRuleViewString(view, "dockerfile_name", rule["DockerfileName"])
	setACRRuleViewValue(view, "build_args", rule["BuildArgs"])
	setACRRuleViewValue(view, "platforms", rule["Platforms"])
	setACRRuleViewString(view, "dest_artifact_type", rule["DestArtifactType"])
	return view
}

func acrTriggerView(trigger map[string]any) map[string]any {
	view := map[string]any{}
	setACRRuleViewString(view, "id", trigger["TriggerId"])
	setACRRuleViewString(view, "trigger_name", trigger["TriggerName"])
	setACRRuleViewString(view, "trigger_url", trigger["TriggerUrl"])
	setACRRuleViewString(view, "trigger_type", trigger["TriggerType"])
	setACRRuleViewString(view, "trigger_tag", trigger["TriggerTag"])
	setACRRuleViewString(view, "repo_event", trigger["RepoEvent"])
	return view
}

func acrSyncRuleView(rule map[string]any) map[string]any {
	view := map[string]any{}
	setACRRuleViewString(view, "id", rule["SyncRuleId"])
	setACRRuleViewString(view, "rule_name", rule["SyncRuleName"])
	setACRRuleViewString(view, "instance", rule["LocalInstanceId"])
	setACRRuleViewString(view, "namespace", rule["LocalNamespaceName"])
	setACRRuleViewString(view, "repo", rule["LocalRepoName"])
	setACRRuleViewString(view, "local_instance", rule["LocalInstanceId"])
	setACRRuleViewString(view, "local_namespace", rule["LocalNamespaceName"])
	setACRRuleViewString(view, "local_repo", rule["LocalRepoName"])
	setACRRuleViewString(view, "local_region", rule["LocalRegionId"])
	setACRRuleViewString(view, "namespace_filter", rule["NamespaceNameFilter"])
	setACRRuleViewString(view, "repo_filter", rule["RepoNameFilter"])
	setACRRuleViewString(view, "tag_filter", rule["TagFilter"])
	setACRRuleViewString(view, "sync_scope", rule["SyncScope"])
	setACRRuleViewString(view, "sync_trigger", rule["SyncTrigger"])
	setACRRuleViewString(view, "target_region", rule["TargetRegionId"])
	setACRRuleViewString(view, "target_instance", rule["TargetInstanceId"])
	setACRRuleViewString(view, "target_namespace", rule["TargetNamespaceName"])
	setACRRuleViewString(view, "target_repo", rule["TargetRepoName"])
	setACRRuleViewString(view, "link_id", rule["LinkId"])
	setACRRuleViewString(view, "sync_direction", rule["SyncDirection"])
	setACRRuleViewValue(view, "priority", rule["Priority"])
	setACRRuleViewValue(view, "cross_user", rule["CrossUser"])
	setACRRuleViewValue(view, "create_time", rule["CreateTime"])
	setACRRuleViewValue(view, "modified_time", rule["ModifiedTime"])
	return view
}

func setACRRuleViewString(view map[string]any, key string, value any) {
	if text := stringValue(value); text != "" {
		view[key] = text
	}
}

func setACRRuleViewValue(view map[string]any, key string, value any) {
	switch typed := value.(type) {
	case []any:
		if len(typed) > 0 {
			view[key] = typed
		}
	case []string:
		if len(typed) > 0 {
			view[key] = typed
		}
	case nil:
	default:
		view[key] = value
	}
}

func acrRuleQueryError(response map[string]any) error {
	requestID := stringValue(response["RequestId"])
	if rawCode, ok := response["Code"]; ok {
		code := strings.TrimSpace(fmt.Sprint(rawCode))
		switch strings.ToLower(code) {
		case "", "0", "200", "ok", "success", "successful":
		default:
			message := strings.TrimSpace(fmt.Sprint(response["Message"]))
			if message == "" || message == "<nil>" {
				message = "Alibaba Cloud API returned an unsuccessful business response"
			}
			return ecerrors.Service("CloudAPIError", message, false,
				ecerrors.WithRequestID(requestID), ecerrors.WithRawCause(code, message))
		}
	}
	if isSuccess, ok := response["IsSuccess"].(bool); ok && !isSuccess {
		return ecerrors.Service("CloudAPIError", "Alibaba Cloud API returned an unsuccessful business response", false,
			ecerrors.WithRequestID(requestID))
	}
	return nil
}

func invalidACRRuleResponse(response map[string]any) error {
	return ecerrors.Service("InvalidRuleResponse",
		i18n.NewLocalizer("en").Message("InvalidRuleResponse"), false,
		ecerrors.WithRequestID(stringValue(response["RequestId"])))
}

func validateACRRuleCreate(_ context.Context, _ spechooks.OperationCaller, request map[string]any) (map[string]any, error) {
	return resolveACRRuleRequest(request, "create")
}

func validateACRRuleUpdate(_ context.Context, _ spechooks.OperationCaller, request map[string]any) (map[string]any, error) {
	return resolveACRRuleRequest(request, "update")
}

// resolveACRRuleRequest validates the value-conditional constraints the spec
// schema cannot express for the instance rule families, renames the shared
// schema fields to each API's parameter names, and strips the RuleType carrier.
// Field applicability and ID-prefix checks run earlier at input level.
func resolveACRRuleRequest(request map[string]any, mode string) (map[string]any, error) {
	ruleType := stringValue(request["RuleType"])
	switch ruleType {
	case "scan", "chain", "subscription", "lifecycle", "sync":
	default:
		return nil, ecerrors.Client("InvalidRuleType",
			i18n.NewLocalizer("en").MessageData("InvalidRuleType", map[string]any{"RuleType": ruleType}),
			ecerrors.WithField(ruleType))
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
	if tagList && acrRuleListLen(request["TagList"]) > 10 {
		return acrRuleClientError("SubscriptionTagListTooMany")
	}
	return nil
}

func validateACRLifecycleConditions(request map[string]any) error {
	if acrRuleBoolValue(request["EnableDeleteTag"]) && acrRuleBoolValue(request["EnableDeleteUntaggedManifest"]) {
		return acrRuleClientError("LifecycleDeleteConflict")
	}
	if acrRulePresent(request, "EnableDeleteTag") && acrRuleBoolValue(request["EnableDeleteTag"]) && !acrRulePresent(request, "RetentionTagCount") {
		return acrRuleClientError("LifecycleRetentionTagCountRequired")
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

var acrRuleFilterFlags = map[string]string{
	"ScanType":         "scan-type",
	"EnableDeleteTag":  "enable-delete-tag",
	"TargetInstanceId": "target-instance",
	"TargetRegionId":   "target-region",
	"NamespaceName":    "namespace",
	"RepoName":         "repo",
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
			filterField := "--filter " + acrRuleFilterFlags[key]
			return nil, ecerrors.Client("RuleTypeFilterMismatch",
				i18n.NewLocalizer("en").MessageData("RuleTypeFilterMismatch", map[string]any{"Field": filterField, "RuleType": ruleType}),
				ecerrors.WithField(filterField), ecerrors.WithDetail(ruleType))
		}
	}
	return nil, ecerrors.Client("RuleTypeFilterMismatch",
		i18n.NewLocalizer("en").MessageData("RuleTypeFilterMismatch", map[string]any{"Field": "--filter", "RuleType": ruleType}),
		ecerrors.WithField("--filter"), ecerrors.WithDetail(ruleType))
}

const acrStorageDomainRoutingType = "storage-domain-routing"

type acrStorageDomainRoute struct {
	endpointType   string
	instanceDomain string
	storageDomain  string
}

func (route acrStorageDomainRoute) naturalKey() string {
	return route.endpointType + "\n" + route.instanceDomain
}

type acrStorageDomainRouteChange struct {
	add   bool
	route acrStorageDomainRoute
}

func resolveACRStorageDomainRoutes(_ context.Context, _ spechooks.OperationCaller, request map[string]any) (map[string]any, error) {
	if err := requireACRStorageDomainRoutingType(request); err != nil {
		return nil, err
	}
	routes, err := acrStorageDomainRoutesFromInput(request["Routes"])
	if err != nil {
		return nil, err
	}
	if len(routes) == 0 {
		// StorageDomainRouteRequired is a hook-level defensive message. The CLI
		// require_when on create (rule_type=storage-domain-routing -> route) fires
		// first, so a missing --route surfaces as MissingParameter before this hook.
		return nil, acrRuleClientError("StorageDomainRouteRequired")
	}
	if err := rejectDuplicateACRStorageDomainKeys(routes); err != nil {
		return nil, err
	}
	resolved := cloneACRRuleRequest(request)
	delete(resolved, "RuleType")
	resolved["Routes"] = acrStorageDomainRoutePayload(routes)
	return resolved, nil
}

func preserveACRStorageDomainRoutes(ctx context.Context, caller spechooks.OperationCaller, request map[string]any) (map[string]any, error) {
	if err := requireACRStorageDomainRoutingType(request); err != nil {
		return nil, err
	}
	changes, err := acrStorageDomainRouteChanges(request["RouteChanges"])
	if err != nil {
		return nil, err
	}
	if len(changes) == 0 {
		// StorageDomainRouteChangeRequired is a hook-level defensive message. The CLI
		// require_when on update (rule_type=storage-domain-routing -> route_changes)
		// fires first, so a missing --route surfaces as MissingParameter before this hook.
		return nil, acrRuleClientError("StorageDomainRouteChangeRequired")
	}
	changed := make([]acrStorageDomainRoute, 0, len(changes))
	for _, change := range changes {
		changed = append(changed, change.route)
	}
	if err := rejectDuplicateACRStorageDomainKeys(changed); err != nil {
		return nil, err
	}
	response, err := caller.CallRaw(ctx, "GetStorageDomainRoutingRule", map[string]any{
		"InstanceId": request["InstanceId"],
		"RuleId":     request["RuleId"],
	})
	if err != nil {
		return nil, ecerrors.WithActions(err, []ecerrors.Action{ecerrors.ActionFromError("GetStorageDomainRoutingRule", err)})
	}
	getAction := ecerrors.Action{ActionName: "GetStorageDomainRoutingRule", RequestID: stringValue(response["RequestId"])}
	if err := acrRuleQueryError(response); err != nil {
		return nil, ecerrors.WithActions(err, []ecerrors.Action{getAction})
	}
	routes, err := acrStorageDomainRoutesFromResponse(response)
	if err != nil {
		return nil, ecerrors.WithActions(err, []ecerrors.Action{getAction})
	}
	for _, change := range changes {
		index := indexACRStorageDomainRoute(routes, change.route.naturalKey())
		if change.add {
			if index < 0 {
				routes = append(routes, change.route)
				continue
			}
			routes[index].storageDomain = change.route.storageDomain
			continue
		}
		if index < 0 {
			return nil, ecerrors.WithActions(acrRuleClientError("StorageDomainRouteKeyMissing"), []ecerrors.Action{getAction})
		}
		routes = append(routes[:index], routes[index+1:]...)
	}
	resolved := cloneACRRuleRequest(request)
	delete(resolved, "RuleType")
	delete(resolved, "RouteChanges")
	resolved["Routes"] = acrStorageDomainRoutePayload(routes)
	return resolved, nil
}

func rejectACRStorageDomainRoutingList(_ context.Context, _ spechooks.OperationCaller, _ map[string]any) (map[string]any, error) {
	return nil, acrRuleClientError("StorageDomainRoutingListUnsupported")
}

// normalizeACRStorageDomainRoutingDetail enforces the storage-domain-routing Get
// identity contract the spec schema cannot express conditionally on the input.
// The shared probe omits a response-level id so an instance-level Get (omitted
// RuleId) that succeeds with valid non-empty Routes but a missing or empty RuleId
// still surfaces the routes without fabricating an ID. A by-ID read, post-write
// readback, or delete wait (requested id non-empty) keeps the original semantics:
// an item without an id is dropped so the workflow reports NotFound. An empty
// response (no id and no routes) is dropped for both forms.
func normalizeACRStorageDomainRoutingDetail(_ context.Context, _ spechooks.OperationCaller, input map[string]any, items []map[string]any) (spechooks.AfterProbeResult, error) {
	requestedID := stringValue(input["id"])
	kept := make([]map[string]any, 0, len(items))
	for _, item := range items {
		if stringValue(item["id"]) != "" {
			kept = append(kept, item)
			continue
		}
		if requestedID == "" && len(acrRuleAnySlice(item["routes"])) > 0 {
			kept = append(kept, item)
		}
	}
	return spechooks.AfterProbeResult{Items: kept, Filtered: true}, nil
}

func requireACRStorageDomainRoutingType(request map[string]any) error {
	if stringValue(request["RuleType"]) == acrStorageDomainRoutingType {
		return nil
	}
	return ecerrors.Client("InvalidRuleType",
		i18n.NewLocalizer("en").MessageData("InvalidRuleType", map[string]any{"RuleType": stringValue(request["RuleType"])}),
		ecerrors.WithField(stringValue(request["RuleType"])))
}

func cloneACRRuleRequest(request map[string]any) map[string]any {
	resolved := make(map[string]any, len(request))
	for key, value := range request {
		resolved[key] = value
	}
	return resolved
}

func rejectDuplicateACRStorageDomainKeys(routes []acrStorageDomainRoute) error {
	seen := make(map[string]bool, len(routes))
	for _, route := range routes {
		key := route.naturalKey()
		if seen[key] {
			return acrRuleClientError("StorageDomainRouteKeyDuplicate")
		}
		seen[key] = true
	}
	return nil
}

func indexACRStorageDomainRoute(routes []acrStorageDomainRoute, key string) int {
	for index, route := range routes {
		if route.naturalKey() == key {
			return index
		}
	}
	return -1
}

func acrStorageDomainRoutePayload(routes []acrStorageDomainRoute) []any {
	payload := make([]any, 0, len(routes))
	for _, route := range routes {
		payload = append(payload, map[string]any{
			"EndpointType":   route.endpointType,
			"InstanceDomain": route.instanceDomain,
			"StorageDomain":  route.storageDomain,
		})
	}
	return payload
}

func acrStorageDomainRoutesFromInput(value any) ([]acrStorageDomainRoute, error) {
	routes := make([]acrStorageDomainRoute, 0)
	for _, item := range acrRuleAnySlice(value) {
		entry, ok := item.(map[string]any)
		if !ok {
			return nil, acrRuleClientError("StorageDomainRouteFieldsRequired")
		}
		route := acrStorageDomainRoute{
			endpointType:   stringValue(entry["endpoint_type"]),
			instanceDomain: stringValue(entry["instance_domain"]),
			storageDomain:  stringValue(entry["storage_domain"]),
		}
		if err := validateACRStorageDomainRoute(route, true); err != nil {
			return nil, err
		}
		routes = append(routes, route)
	}
	return routes, nil
}

func acrStorageDomainRoutesFromResponse(response map[string]any) ([]acrStorageDomainRoute, error) {
	raw, present := response["Routes"]
	if !present || raw == nil {
		return make([]acrStorageDomainRoute, 0), nil
	}
	items, ok := raw.([]any)
	if !ok {
		return nil, invalidACRRuleResponse(response)
	}
	routes := make([]acrStorageDomainRoute, 0, len(items))
	for _, item := range items {
		entry, ok := item.(map[string]any)
		if !ok {
			return nil, invalidACRRuleResponse(response)
		}
		route := acrStorageDomainRoute{
			endpointType:   stringValue(entry["EndpointType"]),
			instanceDomain: stringValue(entry["InstanceDomain"]),
			storageDomain:  stringValue(entry["StorageDomain"]),
		}
		if err := validateACRStorageDomainRoute(route, true); err != nil {
			return nil, invalidACRRuleResponse(response)
		}
		routes = append(routes, route)
	}
	return routes, nil
}

func validateACRStorageDomainRoute(route acrStorageDomainRoute, requireStorageDomain bool) error {
	if route.endpointType == "" || route.instanceDomain == "" || (requireStorageDomain && route.storageDomain == "") {
		return acrRuleClientError("StorageDomainRouteFieldsRequired")
	}
	if route.endpointType != "Internet" && route.endpointType != "VPC" {
		return acrRuleClientError("StorageDomainRouteEndpointType")
	}
	return nil
}

func acrStorageDomainRouteChanges(value any) ([]acrStorageDomainRouteChange, error) {
	changes := make([]acrStorageDomainRouteChange, 0)
	for _, raw := range acrRuleStringSlice(value) {
		change, err := parseACRStorageDomainRouteChange(raw)
		if err != nil {
			return nil, err
		}
		changes = append(changes, change)
	}
	return changes, nil
}

func parseACRStorageDomainRouteChange(raw string) (acrStorageDomainRouteChange, error) {
	text := strings.TrimSpace(raw)
	if len(text) < 2 || (text[0] != '+' && text[0] != '-') {
		return acrStorageDomainRouteChange{}, acrRuleClientError("StorageDomainRouteChangeInvalid")
	}
	add := text[0] == '+'
	fields := map[string]string{}
	for _, assignment := range strings.Split(strings.TrimSpace(text[1:]), ",") {
		key, value, ok := strings.Cut(assignment, "=")
		key = strings.ReplaceAll(strings.TrimSpace(key), "-", "_")
		if !ok || key == "" {
			return acrStorageDomainRouteChange{}, acrRuleClientError("StorageDomainRouteChangeInvalid")
		}
		if key != "endpoint_type" && key != "instance_domain" && key != "storage_domain" {
			return acrStorageDomainRouteChange{}, acrRuleClientError("StorageDomainRouteChangeInvalid")
		}
		if _, exists := fields[key]; exists {
			return acrStorageDomainRouteChange{}, acrRuleClientError("StorageDomainRouteChangeInvalid")
		}
		fields[key] = strings.TrimSpace(value)
	}
	route := acrStorageDomainRoute{
		endpointType:   fields["endpoint_type"],
		instanceDomain: fields["instance_domain"],
		storageDomain:  fields["storage_domain"],
	}
	if !add && route.storageDomain != "" {
		return acrStorageDomainRouteChange{}, acrRuleClientError("StorageDomainRouteDeleteValue")
	}
	if err := validateACRStorageDomainRoute(route, add); err != nil {
		return acrStorageDomainRouteChange{}, err
	}
	return acrStorageDomainRouteChange{add: add, route: route}, nil
}

func acrRuleAnySlice(value any) []any {
	switch typed := value.(type) {
	case []any:
		return typed
	case []map[string]any:
		items := make([]any, 0, len(typed))
		for _, item := range typed {
			items = append(items, item)
		}
		return items
	default:
		return nil
	}
}

func acrRuleStringSlice(value any) []string {
	switch typed := value.(type) {
	case string:
		if strings.TrimSpace(typed) == "" {
			return nil
		}
		return []string{typed}
	case []string:
		return typed
	case []any:
		items := make([]string, 0, len(typed))
		for _, item := range typed {
			items = append(items, stringValue(item))
		}
		return items
	default:
		return nil
	}
}

package i18n

import (
	"os"
	"strings"
	"sync"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"

	"github.com/nicksnyder/go-i18n/v2/i18n"
	"golang.org/x/text/language"
)

type Localizer struct {
	localizer *i18n.Localizer
	language  string
}

type MessageSpec struct {
	ID   string
	Text map[string]string
}

type localizerCacheEntry struct {
	version   uint64
	localizer *Localizer
}

var (
	messageMu       sync.RWMutex
	registeredSpecs = map[string]map[string]string{}
	messageVersion  uint64

	localizerMu    sync.Mutex
	localizerCache = map[string]localizerCacheEntry{}
)

func RegisterMessage(spec MessageSpec) {
	if spec.ID == "" {
		return
	}
	localizerMu.Lock()
	defer localizerMu.Unlock()

	messageMu.Lock()
	registeredSpecs[spec.ID] = copyText(spec.Text)
	messageVersion++
	messageMu.Unlock()

	localizerCache = map[string]localizerCacheEntry{}
}

func NewLocalizer(tags ...string) *Localizer {
	explicit := ""
	if len(tags) > 0 && tags[0] != "" {
		explicit = tags[0]
	}
	tag := ResolveLanguage(explicit, os.Getenv)

	localizerMu.Lock()
	defer localizerMu.Unlock()

	version := registeredMessageVersion()
	if cached, ok := localizerCache[tag]; ok && cached.version == version {
		return cached.localizer
	}
	specs, version := registeredMessagesSnapshot()
	localizer := buildLocalizer(tag, specs)
	localizerCache[tag] = localizerCacheEntry{version: version, localizer: localizer}
	return localizer
}

func registeredMessageVersion() uint64 {
	messageMu.RLock()
	defer messageMu.RUnlock()
	return messageVersion
}

func registeredMessagesSnapshot() (map[string]map[string]string, uint64) {
	messageMu.RLock()
	defer messageMu.RUnlock()
	return copyRegisteredMessages(registeredSpecs), messageVersion
}

func buildLocalizer(tag string, specs map[string]map[string]string) *Localizer {
	bundle := i18n.NewBundle(language.English)
	bundle.AddMessages(language.English,
		&i18n.Message{ID: "CloudAPIError", Other: "cloud API request failed"},
		&i18n.Message{ID: "InvalidTeamResponse", Other: "the Team API returned an invalid response"},
		&i18n.Message{ID: "InvalidTemplateCacheResponse", Other: "the FC Template Cache API returned an invalid response"},
		&i18n.Message{ID: "InvalidTemplateCacheInput", Other: "FC template cache parameters are invalid"},
		&i18n.Message{ID: "TemplateCacheNotFound", Other: "template cache not found"},
		&i18n.Message{ID: "InvalidNativeFCTemplateResponse", Other: "the native FC Template API returned an invalid response"},
		&i18n.Message{ID: "InvalidFCTemplateConfig", Other: "native FC template configuration does not match this API's schema"},
		&i18n.Message{ID: "InvalidFCTemplateWaitTimeout", Other: "native FC template waiting requires --timeout greater than zero; use --no-wait to return after acceptance"},
		&i18n.Message{ID: "FCTemplateBuildFailed", Other: "native FC template build failed; see the sanitized reason in details"},
		&i18n.Message{ID: "FCTemplateNotFound", Other: "native FC template not found"},
		&i18n.Message{ID: "FCTemplateRequiresOpenAPI", Other: "this flag requires --openapi for a native FC template"},
		&i18n.Message{ID: "FCTemplateIncompatibleFlag", Other: "this E2B flag cannot be used with --openapi"},
		&i18n.Message{ID: "TeamNotFound", Other: "team not found"},
		&i18n.Message{ID: "QuotaNotFound", Other: "team quota not found"},
		&i18n.Message{ID: "InvalidQuotaResponse", Other: "the FC Quota API returned an invalid response"},
		&i18n.Message{ID: "InvalidVolumeResponse", Other: "the FC Volume API returned an invalid response"},
		&i18n.Message{ID: "InvalidVolumeInput", Other: "FC volume parameters are invalid"},
		&i18n.Message{ID: "VolumeRequiresSignedCredential", Other: "FC volume requires signed AK or STS credentials"},
		&i18n.Message{ID: "InvalidVolumeTimeout", Other: "FC volume create and delete require --timeout greater than zero"},
		&i18n.Message{ID: "VolumeNotFound", Other: "volume not found"},
		&i18n.Message{ID: "ApiKeyNotFound", Other: "API key not found"},
		&i18n.Message{ID: "InvalidApiKeyResponse", Other: "the FC API Key API returned an invalid response"},
		&i18n.Message{ID: "InvalidRepositoryResponse", Other: "the ACR Repository API returned an invalid response"},
		&i18n.Message{ID: "RepositoryNotEmpty", Other: "repository {{.RepoId}} still contains images; delete them first or rerun with --force to confirm cascade deletion"},
		&i18n.Message{ID: "InvalidChartResponse", Other: "the ACR Chart API returned an invalid response"},
		&i18n.Message{ID: "ChartTypeIncompatibleField", Other: "{{.Field}} is not valid for the selected --chart-type"},
		&i18n.Message{ID: "DeleteOptionCleanupFailed", Other: "instance was refunded, but residual resource cleanup failed; the refund order and bucket are preserved in the error detail"},
		&i18n.Message{ID: "ACRDeleteOptionOwnershipUnverified", Other: "bucket ownership cannot be verified from the pinned account and bucket info"},
		&i18n.Message{ID: "ACRDeleteOptionOwnershipMismatch", Other: "bucket owner or region does not match the refunded instance's account and configured region"},
		&i18n.Message{ID: "ACRDeleteOptionObjectsPresent", Other: "bucket still contains objects"},
		&i18n.Message{ID: "ACRDeleteOptionVersionsPresent", Other: "bucket still contains object versions"},
		&i18n.Message{ID: "ACRDeleteOptionDeleteMarkersPresent", Other: "bucket still contains delete markers"},
		&i18n.Message{ID: "ACRDeleteOptionMultipartUploadsPresent", Other: "bucket still has pending multipart uploads"},
		&i18n.Message{ID: "ACRDeleteOptionBucketNotEmpty", Other: "OSS server reported the bucket is not empty"},
		&i18n.Message{ID: "ACRPrivateLinkEndpointEmptyUnverified", Other: "the ListPrivateLinkEndpoints response does not prove the endpoint service is empty; refusing to delete (use --force to skip the check)"},
		&i18n.Message{ID: "InvalidRuleResponse", Other: "the ACR rule API returned an invalid response"},
		&i18n.Message{ID: "InvalidRuleType", Other: "unknown rule type {{.RuleType}}"},
		&i18n.Message{ID: "InvalidRuleID", Other: "the rule ID prefix does not match --rule-type: build crbr-, trigger crw-, scan crscnr-, chain chi-, subscription crasr-, lifecycle cralr-, sync crsr-"},
		&i18n.Message{ID: "InvalidACRInstanceID", Other: "--instance must be an ACR enterprise edition instance ID starting with cri-"},
		&i18n.Message{ID: "InvalidACRSubscriptionRuleID", Other: "--rule must be an artifact subscription rule ID starting with crasr-"},
		&i18n.Message{ID: "InvalidACRArtifactSubscriptionTaskID", Other: "the artifact subscription task ID must start with crast-"},
		&i18n.Message{ID: "InvalidArtifactSubscriptionTaskResponse", Other: "the ACR artifact subscription task API returned an invalid response"},
		&i18n.Message{ID: "InvalidSyncTaskID", Other: "the sync task ID must start with rst-"},
		&i18n.Message{ID: "SyncTaskManualTargetRequired", Other: "{{.Flag}} is required when --rule is not specified"},
		&i18n.Message{ID: "InvalidTriggerTag", Other: "--trigger-tag must match --trigger-type: TAG_LIST requires a JSON array string, TAG_REG_EXP requires a regular expression, ALL takes an empty tag"},
		&i18n.Message{ID: "RuleTypeFieldMismatch", Other: "{{.Field}} is not valid for rule type {{.RuleType}}"},
		&i18n.Message{ID: "RuleTypeFilterMismatch", Other: "{{.Field}} is not valid for rule type {{.RuleType}}"},
		&i18n.Message{ID: "ScanScopeInstanceConflict", Other: "namespaces and repo_names must be empty when scan_scope is INSTANCE"},
		&i18n.Message{ID: "ScanScopeNamespaceRequired", Other: "namespaces is required and repo_names must be empty when scan_scope is NAMESPACE"},
		&i18n.Message{ID: "ScanScopeRepoRequired", Other: "namespaces must contain exactly one namespace and repo_names is required when scan_scope is REPO"},
		&i18n.Message{ID: "SubscriptionSourceNamespaceRequired", Other: "source_namespace is required when source_provider is not DOCKER_HUB"},
		&i18n.Message{ID: "SubscriptionTagMatchConflict", Other: "tag_list cannot be combined with tag_regexp or tag_count"},
		&i18n.Message{ID: "SubscriptionTagListTooMany", Other: "tag_list accepts at most 10 tags"},
		&i18n.Message{ID: "SubscriptionTagMatchRequired", Other: "provide either tag_list or both tag_regexp and tag_count"},
		&i18n.Message{ID: "LifecycleDeleteConflict", Other: "enable_delete_tag and enable_delete_untagged_manifest cannot both be true"},
		&i18n.Message{ID: "LifecycleRetentionTagCountRequired", Other: "retention_tag_count is required when enable_delete_tag is true"},
		&i18n.Message{ID: "LifecycleScheduleRequired", Other: "schedule_time is required when auto is true"},
		&i18n.Message{ID: "LifecycleScopeRepoRequired", Other: "namespace and repo are required when scope is REPO"},
		&i18n.Message{ID: "LifecycleScopeNamespaceRequired", Other: "namespace is required when scope is NAMESPACE"},
		&i18n.Message{ID: "LifecycleScopeInstanceConflict", Other: "namespace and repo must be empty when scope is INSTANCE"},
		&i18n.Message{ID: "SyncScopeRepoRequired", Other: "namespace, repo, target_namespace and target_repo are required when sync_scope is REPO"},
		&i18n.Message{ID: "SyncScopeNamespaceRequired", Other: "namespace and target_namespace are required when sync_scope is NAMESPACE"},
		&i18n.Message{ID: "SyncNamespaceFilterScope", Other: "namespace_filter is only effective when sync_scope is INSTANCE"},
		&i18n.Message{ID: "SyncRepoFilterScope", Other: "repo_filter is only effective when sync_scope is INSTANCE or NAMESPACE"},
		&i18n.Message{ID: "SyncRuleUpdateUnsupported", Other: "sync rules cannot be updated; delete the old rule and create a new one"},
		&i18n.Message{ID: "StorageDomainRouteRequired", Other: "storage-domain-routing create requires at least one --route entry"},
		&i18n.Message{ID: "StorageDomainRouteFieldsRequired", Other: "each --route entry requires endpoint-type, instance-domain and storage-domain"},
		&i18n.Message{ID: "StorageDomainRouteEndpointType", Other: "--route endpoint-type must be Internet or VPC"},
		&i18n.Message{ID: "StorageDomainRouteKeyDuplicate", Other: "duplicate route key (endpoint-type, instance-domain) in --route"},
		&i18n.Message{ID: "StorageDomainRouteKeyMissing", Other: "the route (endpoint-type, instance-domain) to remove is not present in the current routes"},
		&i18n.Message{ID: "StorageDomainRouteDeleteValue", Other: "- route changes accept only endpoint-type and instance-domain; storage-domain is not allowed"},
		&i18n.Message{ID: "StorageDomainRouteChangeInvalid", Other: "--route changes must start with + or - followed by key=value pairs using endpoint-type, instance-domain and storage-domain"},
		&i18n.Message{ID: "StorageDomainRouteChangeRequired", Other: "storage-domain-routing update requires at least one --route + or - change"},
		&i18n.Message{ID: "StorageDomainRoutingListUnsupported", Other: "storage-domain-routing rules have no list API; use get with or without a rule ID"},
		&i18n.Message{ID: "InvalidEventRuleID", Other: "the event rule ID must start with crecr-"},
		&i18n.Message{ID: "EventPairFlags", Other: "Specify --cleanup-eventbridge, the original rule name and fingerprint together. Do not use --force or --no-wait."},
		&i18n.Message{ID: "EventPairMismatch", Other: "Cannot verify the original ACR and EventBridge pair. Check the pinned account, region, instance, original rule and fingerprint."},
		&i18n.Message{ID: "EventPairPending", Other: "Paired rule cleanup is unconfirmed. Keep the original snapshot and verify both services before retrying."},
		&i18n.Message{ID: "InvalidEventConfig", Other: "--event-config must be a valid JSON object"},
		&i18n.Message{ID: "InvalidEventNotifyMethod", Other: "--event-config notifyMethod must be http, https, or dingding"},
		&i18n.Message{ID: "InvalidEventConfigField", Other: "--event-config {{.Field}} must be a JSON object"},
		&i18n.Message{ID: "InvalidEventRecordFilter", Other: "{{.Field}} is only valid in --records event history mode"},
		&i18n.Message{ID: "InvalidEventRecordPagination", Other: "{{.Field}} is only valid in --with-records event history mode"},
		&i18n.Message{ID: "VolumeInitialWaitFailed", Other: "volume reached failure state {{.State}}"},
		&i18n.Message{ID: "TeamReadOnly", Other: "the team is read-only and cannot be changed or deleted"},
		&i18n.Message{ID: "TeamRenameNotAllowed", Other: "the team name cannot be changed"},
		&i18n.Message{ID: "InvalidAllPages", Other: "fetching all pages requires a supported list from its first page"},
		&i18n.Message{ID: "IncompletePagination", Other: "the list changed or returned incomplete pages; retry the query"},
		&i18n.Message{ID: "CloudAPIErrorWithActions", Other: "API call failed; see actions for details"},
		&i18n.Message{ID: "CleanupPrerequisiteNotFound", Other: "cleanup prerequisite was not found; the requested resource was not deleted"},
		&i18n.Message{ID: "CleanupTargetVerificationFailed", Other: "could not verify that the requested resource no longer exists"},
		&i18n.Message{ID: "ConfigWriteFailed", Other: "failed to write config"},
		&i18n.Message{ID: "ConfigDescriptionTelemetryEnabled", Other: "Enable best-effort product telemetry, including owning Alibaba Cloud account IDs and RAM user or role IDs."},
		&i18n.Message{ID: "ConflictingParameters", Other: "parameters conflict"},
		&i18n.Message{ID: "CredentialReauthenticationRequired", Other: "credential must be authenticated again"},
		&i18n.Message{ID: "CredentialAccountMismatch", Other: "credential account does not match the configured account"},
		&i18n.Message{ID: "CredentialIdentityChanged", Other: "credential identity changed during the operation"},
		&i18n.Message{ID: "CredentialStatePersistenceFailed", Other: "renewed credential state could not be persisted safely"},
		&i18n.Message{ID: "CredentialSourceDisabled", Other: "credential source is disabled"},
		&i18n.Message{ID: "UnsafeCredentialDebug", Other: "credential-bearing commands cannot run with Dara request debugging enabled"},
		&i18n.Message{ID: "DeprecatedOperation", Other: "call operation is deprecated"},
		&i18n.Message{ID: "DependencyConflict", Other: "resource has dependencies"},
		&i18n.Message{ID: "DependencyViolation", Other: "resource has dependencies"},
		&i18n.Message{ID: "HiddenRetryTimeout", Other: "hidden state grace period timed out"},
		&i18n.Message{ID: "InternalError", Other: "internal error"},
		&i18n.Message{ID: "APIJSONSchemaMismatch", Other: "--{{.Path}} does not match the API JSON schema"},
		&i18n.Message{ID: "APIJSONUnsupportedMember", Other: "unsupported API JSON member --{{.Path}}"},
		&i18n.Message{ID: "APIJSONUnambiguousObjectRequired", Other: "--{{.Path}} must be one unambiguous JSON object"},
		&i18n.Message{ID: "InvalidConfig", Other: "config is invalid"},
		&i18n.Message{ID: "InvalidCount", Other: "count must be greater than zero"},
		&i18n.Message{ID: "InvalidCredentials", Other: "credentials are invalid"},
		&i18n.Message{ID: "InvalidDryRunAmount", Other: "ECS dry-run only supports a single instance"},
		&i18n.Message{ID: "InvalidFilter", Other: "filter is invalid"},
		&i18n.Message{ID: "InvalidIDs", Other: "IDs must be comma-separated, not JSON arrays"},
		&i18n.Message{ID: "InvalidLimit", Other: "limit must be greater than zero"},
		&i18n.Message{ID: "InvalidSandboxBackend", Other: "ECCTL_SANDBOX_BACKEND must be auto, e2b, fc, or acs"},
		&i18n.Message{ID: "InvalidSandboxCA", Other: "Cannot load the sandbox CA file or system certificate pool; provide a readable PEM certificate file"},
		&i18n.Message{ID: "UnsupportedACSOperation", Other: "The selected ACS compatibility profile does not support this operation or parameter"},
		&i18n.Message{ID: "InvalidSandboxResponse", Other: "The sandbox API response does not match the requested operation"},
		&i18n.Message{ID: "UnsupportedACSTemplateDeletion", Other: "SandboxSet-backed templates must be managed through Kubernetes; snapshot templates can be deleted through this API"},
		&i18n.Message{ID: "InvalidACSTemplateLimit", Other: "ACS template limit must be between 1 and 100"},
		&i18n.Message{ID: "InvalidACSTemplateToken", Other: "Invalid ACS template pagination token; restart listing without next_token for this endpoint"},
		&i18n.Message{ID: "InvalidACSTemplateResponse", Other: "ACS template listing must return one complete JSON array with unique non-empty templateID values and no server pagination token"},
		&i18n.Message{ID: "InvalidFCTemplateLimit", Other: "FC template limit must be between 1 and 100"},
		&i18n.Message{ID: "InvalidFCTemplateToken", Other: "Invalid FC template pagination token; restart listing without next_token for this endpoint"},
		&i18n.Message{ID: "InvalidFCTemplateResponse", Other: "FC template listing must return one complete JSON array without duplicate fields, with unique, non-empty templateID values and no server pagination token"},
		&i18n.Message{ID: "E2BBackendUnidentifiedDetail", Other: "FC was not identified for API host {{.Host}} ({{.Reason}}); the native E2B endpoint was used without fallback"},
		&i18n.Message{ID: "InvalidOSSUtilOutput", Other: "OSS call returned invalid JSON output"},
		&i18n.Message{ID: "InvalidPage", Other: "page must be greater than zero"},
		&i18n.Message{ID: "InvalidParameter", Other: "parameter is invalid"},
		&i18n.Message{ID: "InvalidRegion", Other: "region is not supported"},
		&i18n.Message{ID: "InvalidResourceSpec", Other: "resource spec is invalid"},
		&i18n.Message{ID: "InvalidTag", Other: "tag must be key=value"},
		&i18n.Message{ID: "InvalidUserDataFile", Other: "user data file is invalid"},
		&i18n.Message{ID: "InvalidWaiter", Other: "waiter probe is required"},
		&i18n.Message{ID: "LiveOperationUnavailable", Other: "live operation is not implemented"},
		&i18n.Message{ID: "MissingCredentials", Other: "Alibaba Cloud credentials are required"},
		&i18n.Message{ID: "MissingOperation", Other: "call operation is required"},
		&i18n.Message{ID: "MissingParameter", Other: "required parameter is missing"},
		&i18n.Message{ID: "MissingRegion", Other: "region is required"},
		&i18n.Message{ID: "MissingRuleID", Other: "rule ID is required"},
		&i18n.Message{ID: "MissingSchema", Other: "schema name is required"},
		&i18n.Message{ID: "MissingStatus", Other: "status is required"},
		&i18n.Message{ID: "MissingTransitionID", Other: "transition response is missing resource ID"},
		&i18n.Message{ID: "NoUpdateFieldsSpecified", Other: "at least one update field is required"},
		&i18n.Message{ID: "NotFound", Other: "resource not found"},
		&i18n.Message{ID: "NotFoundWithResource", Other: "{{.Resource}} not found"},
		&i18n.Message{ID: "OSSUtilAPIUnavailable", Other: "OSS call operation is unavailable"},
		&i18n.Message{ID: "OSSUtilUnavailable", Other: "OSS call runtime is unavailable"},
		&i18n.Message{ID: "OSSUtilVersionUnsupported", Other: "OSS call runtime version is unsupported"},
		&i18n.Message{ID: "OAuthLoginFailed", Other: "OAuth login failed"},
		&i18n.Message{ID: "OAuthLoginCanceled", Other: "OAuth login was canceled"},
		&i18n.Message{ID: "OAuthLoginDenied", Other: "OAuth authorization was denied"},
		&i18n.Message{ID: "OAuthLoginTimeout", Other: "OAuth login timed out"},
		&i18n.Message{ID: "OAuthServiceUnavailable", Other: "OAuth service is unavailable"},
		&i18n.Message{ID: "OAuthCallbackUnavailable", Other: "OAuth callback is unavailable"},
		&i18n.Message{ID: "OAuthAccountMismatch", Other: "OAuth account does not match"},
		&i18n.Message{ID: "OAuthAccountConfirmationRequired", Other: "OAuth account confirmation is required"},
		&i18n.Message{ID: "OAuthManualAuthorizationRequired", Other: "manual OAuth authorization is required"},
		&i18n.Message{ID: "OAuthPersistenceUncertain", Other: "OAuth state persistence is uncertain"},
		&i18n.Message{ID: "ProfileNotFound", Other: "profile is not configured"},
		&i18n.Message{ID: "UnsupportedCredentialMode", Other: "credential mode is not supported"},
		&i18n.Message{ID: "SuggestionCallGenerateRequestWithSchema", Other: "Run `ecctl call --schema <product> <operation> --generate-request`."},
		&i18n.Message{ID: "SuggestionCallListProducts", Other: "Run `ecctl call --list` to list supported products."},
		&i18n.Message{ID: "SuggestionCallListProductAPIs", Other: "Run `ecctl call --list {{.Product}}` to list supported APIs."},
		&i18n.Message{ID: "SuggestionCallSchemaProductOperation", Other: "Run `ecctl call --schema <product> <operation>`."},
		&i18n.Message{ID: "SuggestionCallUseListForms", Other: "Run `ecctl call --list` or `ecctl call --list <product>`."},
		&i18n.Message{ID: "SuggestionCredentialReauthenticationRequired", Other: "For native OAuth, rerun `ecctl configure --mode OAuth`; for Aliyun-compatible OAuth or CloudSSO, rerun `aliyun configure`, then retry."},
		&i18n.Message{ID: "SuggestionCredentialAccountMismatch", Other: "Verify the account in the selected CloudSSO profile or RAM role ARN, then authenticate the intended account again."},
		&i18n.Message{ID: "SuggestionDeleteOptionCleanupFailed", Other: "The refund succeeded; inspect the retained bucket, empty it manually if needed, then delete it with `ecctl call oss DeleteBucket --Bucket <bucket> --region <region>`. The refund order_id and bucket are in the error detail."},
		&i18n.Message{ID: "SuggestionCredentialIdentityChanged", Other: "Verify the selected credential source still returns the same account, user, or role, then start a new command."},
		&i18n.Message{ID: "SuggestionCredentialStatePersistenceFailed", Other: "Check that the private ecctl credential directory is writable only by the current user, then re-authenticate the profile."},
		&i18n.Message{ID: "SuggestionCredentialSourceDisabled", Other: "Unset `ALIBABA_CLOUD_DISABLE_EXTERNAL_PROCESS` only if this command is allowed to use External or CredentialsURI credentials."},
		&i18n.Message{ID: "SuggestionUnsafeCredentialDebug", Other: "Remove `dara` from the `DEBUG` environment variable, then retry."},
		&i18n.Message{ID: "SuggestionMissingParameter", Other: "Run the command with `--help` to see required parameters."},
		&i18n.Message{ID: "SuggestionMissingRegion", Other: "Pass `--region <region>` or run `ecctl configure set region <region>`."},
		&i18n.Message{ID: "SuggestionOSSUtilAPIUnavailable", Other: "Install or upgrade aliyun CLI so that the bundled OSSUtil 2.x runtime supports this API."},
		&i18n.Message{ID: "SuggestionOSSUtilUnavailable", Other: "Install or upgrade aliyun CLI so that `aliyun ossutil version` reports a 2.x release."},
		&i18n.Message{ID: "SuggestionOSSUtilVersionUnsupported", Other: "Install or upgrade aliyun CLI so that `aliyun ossutil version` reports a 2.x release."},
		&i18n.Message{ID: "SuggestionOAuthLogin", Other: "Rerun the original ecctl configure command and complete authorization in the browser."},
		&i18n.Message{ID: "SuggestionOAuthCallback", Other: "Free one of the loopback ports 12345-12349, then rerun the original ecctl configure command."},
		&i18n.Message{ID: "SuggestionOAuthExpectedAccount", Other: "Rerun with `--expected-account-id <16-digit-account-id>` for the intended Alibaba Cloud account."},
		&i18n.Message{ID: "SuggestionOAuthManual", Other: "Rerun with `--manual` in a private terminal to print the one-time authorization URL."},
		&i18n.Message{ID: "SuggestionOAuthPersistenceUncertain", Other: "Rerun the same command; ecctl will reconcile the pending OAuth transaction before starting another login."},
		&i18n.Message{ID: "SuggestionUnknownFlag", Other: "Flag {{.Flag}} is not supported. IDs are positional arguments, not flags. Run `ecctl --help` or the command with `--help` to see the correct syntax."},
		&i18n.Message{ID: "SuggestionUnknownCommand", Other: "Run `ecctl --help` to list supported commands."},
		&i18n.Message{ID: "SuggestionUnknownCommandDefaultResource", Other: "Try `ecctl {{.Product}} {{.Action}}` for the default {{.Product}} resource. Run `ecctl --help` to list supported commands."},
		&i18n.Message{ID: "SuggestionUnknownCommandListActions", Other: "Run `ecctl schema --list {{.Product}}` to see supported actions for `{{.Product}}.{{.Resource}}`. Run `ecctl --help` to list supported commands."},
		&i18n.Message{ID: "SuggestionUnknownCommandListResources", Other: "Run `ecctl schema --list {{.Product}}` to see supported resources. Run `ecctl --help` to list supported commands."},
		&i18n.Message{ID: "SuggestionUnknownConfigKey", Other: "Run `ecctl configure list` to list supported config keys."},
		&i18n.Message{ID: "SuggestionUnknownSchema", Other: "Run `ecctl schema --list` to list supported schemas."},
		&i18n.Message{ID: "SuggestionUnsupportedOutputMode", Other: "Use `--output json`, `--output text`, or `--json`."},
		&i18n.Message{ID: "SuggestionUnknownTopic", Other: "Run `ecctl examples` to list available topics."},
		&i18n.Message{ID: "RootLong", Other: "Agent-first Elastic Computing Controller."},
		&i18n.Message{ID: "SchemaAPICallPurpose.Operation", Other: "Perform the resource operation."},
		&i18n.Message{ID: "SchemaAPICallPurpose.Wait", Other: "Poll until the resource reaches the target state."},
		&i18n.Message{ID: "SchemaAPICallPurpose.Readback", Other: "Read the resource view."},
		&i18n.Message{ID: "SchemaAPICallPurpose.CachedReadback", Other: "Return the final resource view."},
		&i18n.Message{ID: "SchemaAPICallCondition.Always", Other: "Every time the command runs."},
		&i18n.Message{ID: "SchemaAPICallCondition.When", Other: "When {{.Condition}}."},
		&i18n.Message{ID: "SchemaAPICallCondition.WhenAfterCode", Other: "When {{.Condition}}."},
		&i18n.Message{ID: "SchemaAPICallCondition.Specified", Other: "`{{.Flag}}` is specified"},
		&i18n.Message{ID: "SchemaAPICallCondition.NotSpecified", Other: "`{{.Flag}}` is not specified"},
		&i18n.Message{ID: "SchemaAPICallCondition.ExplicitlySpecified", Other: "`{{.Flag}}` is explicitly specified"},
		&i18n.Message{ID: "SchemaAPICallCondition.NotExplicitlySpecified", Other: "`{{.Flag}}` is not explicitly specified"},
		&i18n.Message{ID: "SchemaAPICallCondition.ExplicitNonEmpty", Other: "When `{{.Flag}}` is explicitly set to a non-empty value."},
		&i18n.Message{ID: "SchemaAPICallCondition.ExplicitEmpty", Other: "When `{{.Flag}}` is explicitly set to an empty value."},
		&i18n.Message{ID: "SchemaAPICallCondition.Single", Other: "exactly one `{{.Flag}}` value is provided"},
		&i18n.Message{ID: "SchemaAPICallCondition.Multiple", Other: "multiple `{{.Flag}}` values are provided"},
		&i18n.Message{ID: "SchemaAPICallCondition.Equals", Other: "`{{.Flag}}`{{if .Field}} field `{{.Field}}`{{end}} equals `{{.Value}}`"},
		&i18n.Message{ID: "SchemaAPICallCondition.NotEquals", Other: "`{{.Flag}}`{{if .Field}} field `{{.Field}}`{{end}} does not equal `{{.Value}}`"},
		&i18n.Message{ID: "SchemaAPICallCondition.StartsWith", Other: "`{{.Flag}}` starts with `{{.Prefix}}`"},
		&i18n.Message{ID: "SchemaAPICallCondition.NotStartsWith", Other: "`{{.Flag}}` does not start with `{{.Prefix}}`"},
		&i18n.Message{ID: "SchemaAPICallCondition.ContextAvailable", Other: "the preceding step produced `{{.Name}}`"},
		&i18n.Message{ID: "SchemaAPICallCondition.ContextUnavailable", Other: "the preceding step did not produce `{{.Name}}`"},
		&i18n.Message{ID: "SchemaAPICallCondition.ContextEquals", Other: "`{{.Name}}`{{if .Field}} field `{{.Field}}`{{end}} from the preceding step equals `{{.Value}}`"},
		&i18n.Message{ID: "SchemaAPICallCondition.ContextNotEquals", Other: "`{{.Name}}`{{if .Field}} field `{{.Field}}`{{end}} from the preceding step does not equal `{{.Value}}`"},
		&i18n.Message{ID: "SchemaAPICallCondition.ContainsPrefix", Other: "`{{.Flag}}` contains a value prefixed with `{{.Prefix}}`"},
		&i18n.Message{ID: "SchemaAPICallCondition.NotContainsPrefix", Other: "`{{.Flag}}` does not contain a value prefixed with `{{.Prefix}}`"},
		&i18n.Message{ID: "SchemaAPICallCondition.ContainsMatchingPrefix", Other: "`{{.Flag}}` contains a value starting with `{{.Prefix}}`"},
		&i18n.Message{ID: "SchemaAPICallCondition.ContainsNonMatchingPrefix", Other: "`{{.Flag}}` contains a value that does not start with `{{.Prefix}}`"},
		&i18n.Message{ID: "SchemaAPICallCondition.ContainsUnmatchedPrefix", Other: "`{{.Flag}}` contains an unmatched value starting with `{{.Prefix}}`"},
		&i18n.Message{ID: "SchemaAPICallCondition.ImageLookup", Other: "When `{{.Flag}}` is not empty and does not end with `.vhd`."},
		&i18n.Message{ID: "SchemaAPICallCondition.And", Other: "{{.Left}} and {{.Right}}"},
		&i18n.Message{ID: "SchemaAPICallCondition.AndAfterCode", Other: "{{.Left}} and {{.Right}}"},
		&i18n.Message{ID: "SchemaAPICallCondition.AndAfterCodeBeforeCode", Other: "{{.Left}} and {{.Right}}"},
		&i18n.Message{ID: "SchemaAPICallCondition.AndAfterGroup", Other: "{{.Left}} and {{.Right}}"},
		&i18n.Message{ID: "SchemaAPICallCondition.AndAfterGroupBeforeCode", Other: "{{.Left}} and {{.Right}}"},
		&i18n.Message{ID: "SchemaAPICallCondition.AndBeforeCode", Other: "{{.Left}} and {{.Right}}"},
		&i18n.Message{ID: "SchemaAPICallCondition.Or", Other: "{{.Left}} or {{.Right}}"},
		&i18n.Message{ID: "SchemaAPICallCondition.OrAfterCode", Other: "{{.Left}} or {{.Right}}"},
		&i18n.Message{ID: "SchemaAPICallCondition.OrAfterCodeBeforeCode", Other: "{{.Left}} or {{.Right}}"},
		&i18n.Message{ID: "SchemaAPICallCondition.OrAfterGroup", Other: "{{.Left}} or {{.Right}}"},
		&i18n.Message{ID: "SchemaAPICallCondition.OrAfterGroupBeforeCode", Other: "{{.Left}} or {{.Right}}"},
		&i18n.Message{ID: "SchemaAPICallCondition.OrBeforeCode", Other: "{{.Left}} or {{.Right}}"},
		&i18n.Message{ID: "SchemaAPICallCondition.Group", Other: "({{.Condition}})"},
		&i18n.Message{ID: "RootExample", Other: "  ecctl schema --list\n  ecctl vpc list\n  ecctl vpc create --name prod-vpc --cidr 10.0.0.0/16\n  ecctl ecs instance list --filter status=Running"},
		&i18n.Message{ID: "CommandLong.ecctl.capabilities", Other: "Print a machine-readable overview of CLI capabilities. Use `ecctl schema <product>.<resource>.<action>` to inspect supported flags, filters, and output contracts for a specific command."},
		&i18n.Message{ID: "CommandExample.ecctl.capabilities", Other: "  ecctl capabilities --output json\n  ecctl schema <product>.<resource>.<action>"},
		&i18n.Message{ID: "CommandLong.ecctl.call", Other: "Call Alibaba Cloud OpenAPI operations.\n\nUsage forms:\n  ecctl call --list [--filter <keyword>] [--limit <n>]\n  ecctl call --list <product> [--filter <keyword>] [--limit <n>]\n  ecctl call --schema <product> <operation> [--generate-request]\n  ecctl call <product> <operation> [OpenAPI parameters] [flags]\n\nOpenAPI parameters may be passed as --Parameter value or --Parameter=value.\nUse --request for a JSON object or @file when structured input is clearer."},
		&i18n.Message{ID: "CommandExample.ecctl.call", Other: "  ecctl call --list\n  ecctl call --list --filter ecs\n  ecctl call --list ecs\n  ecctl call --list ecs --filter Instance --limit 20\n  ecctl call --schema ecs DescribeInstances\n  ecctl call --schema ecs DescribeInstances --generate-request\n  ecctl call ecs DescribeInstances --region cn-hangzhou --request '{\"PageSize\":10}'\n  ecctl call ecs DescribeInstances --region cn-hangzhou --PageSize 10\n  ecctl call cs InstallClusterAddons --request @install-addons.json"},
		&i18n.Message{ID: "CommandExample.ecctl.configure", Other: "  ecctl configure --mode OAuth --profile production\n  ecctl configure get\n  ecctl configure set region cn-hangzhou\n  ecctl configure use production"},
		&i18n.Message{ID: "CommandExample.ecctl.configure.get", Other: "  ecctl configure get\n  ecctl configure get region\n  ecctl configure get access-key-secret --show-secret"},
		&i18n.Message{ID: "CommandExample.ecctl.configure.set", Other: "  ecctl configure set region cn-hangzhou\n  ecctl configure set access-key-id <value>\n  ecctl configure set lang zh-CN\n  ecctl configure set output text"},
		&i18n.Message{ID: "CommandExample.ecctl.configure.list", Other: "  ecctl configure list\n  ecctl configure list --show-secret"},
		&i18n.Message{ID: "CommandExample.ecctl.configure.use", Other: "  ecctl configure use default\n  ecctl configure use production\n  ecctl --profile prod configure get"},
		&i18n.Message{ID: "CommandExample.ecctl.examples", Other: "  ecctl examples\n  ecctl examples ecs\n  ecctl examples ecs.instance\n  ecctl examples ecs.instance.create\n  ecctl examples --all"},
		&i18n.Message{ID: "CommandLong.ecctl.configure.set", Other: "Supported settings: {{.Keys}}"},
		&i18n.Message{ID: "OAuthAuthorizationPrompt", Other: "Open this URL in a browser to authorize ecctl:"},
		&i18n.Message{ID: "OAuthAuthorizationSuccessPage", Other: "Authorization received. Return to the terminal to finish login."},
		&i18n.Message{ID: "OAuthAccountConfirmationPrompt", Other: "OAuth returned account {{.AccountID}} ({{.IdentityType}}). Type the complete account ID to confirm:"},
		&i18n.Message{ID: "CommandLong.ecctl.examples", Other: "Print example invocations for ecctl topics.\n\nTopic format:\n  <product>                            list product-level examples\n  <product>.<resource>                 list resource-level examples\n  <product>.<resource>.<action>        list action-level examples\n\nWith no topic, only product-level topics are listed and a hint shows how to drill\ndown. Pass --all to enumerate every topic (intended for completion/indexing\ntooling). Agents should drill down by topic instead of dumping the full catalog."},
		&i18n.Message{ID: "ExamplesDrillDownHint", Other: "Run `ecctl examples <topic>` to view example invocations. Topic format: <product> | <product>.<resource> | <product>.<resource>.<action>. Pass --all to list every available topic."},
		&i18n.Message{ID: "UnknownTopic", Other: "topic has no examples"},
		&i18n.Message{ID: "HelpUsage", Other: "Usage"},
		&i18n.Message{ID: "HelpExamples", Other: "Examples"},
		&i18n.Message{ID: "HelpAvailableCommands", Other: "Available Commands"},
		&i18n.Message{ID: "HelpOtherCommands", Other: "Other Commands"},
		&i18n.Message{ID: "HelpResourceFlags", Other: "Resource Flags"},
		&i18n.Message{ID: "HelpCommandFlags", Other: "Flags"},
		&i18n.Message{ID: "HelpGlobalFlags", Other: "Global Flags"},
		&i18n.Message{ID: "HelpFilterableFields", Other: "Filterable Fields"},
		&i18n.Message{ID: "HelpOtherHelpTopics", Other: "Additional help topics"},
		&i18n.Message{ID: "HelpUseCommandHelp", Other: "Use \"{{.CommandPath}} [command] --help\" for more information about a command."},
		&i18n.Message{ID: "HelpSchemaHint", Other: "Schemas:\n  ecctl schema {{.Action}}\n  ecctl schema {{.Action}} --full"},
		&i18n.Message{ID: "HelpFlagHelp", Other: "help for this command"},
		&i18n.Message{ID: "HelpRequiredLegend", Other: " (* required)"},
		&i18n.Message{ID: "HelpDefaultQuoted", Other: "(default \"{{.Value}}\")"},
		&i18n.Message{ID: "HelpDefaultValue", Other: "(default {{.Value}})"},
		&i18n.Message{ID: "HelpMaxValue", Other: " (max {{.Value}})"},
		&i18n.Message{ID: "InputStyleInlineObject", Other: "inline key=value, JSON object, or @file"},
		&i18n.Message{ID: "InputStyleObject", Other: "JSON object or @file"},
		&i18n.Message{ID: "InputStyleSeparator", Other: " or "},
		&i18n.Message{ID: "InputStyleSignedValue", Other: "+value assigns, -value unassigns"},
		&i18n.Message{ID: "CommandGroup.cloud_products", Other: "Cloud Product Commands:"},
		&i18n.Message{ID: "CommandGroup.tools", Other: "Auxiliary Commands:"},
		&i18n.Message{ID: "CommandGroup.resource_operations", Other: "Resource Operations:"},
		&i18n.Message{ID: "CommandGroup.resource_types", Other: "Resource Types:"},
		&i18n.Message{ID: "CommandShort.completion", Other: "Configure shell completion"},
		&i18n.Message{ID: "CommandShort.help", Other: "Help about any command"},
		&i18n.Message{ID: "CommandShort.ecctl", Other: "Agent-first Elastic Computing Controller"},
		&i18n.Message{ID: "CommandShort.ecctl.completion", Other: "Configure shell completion"},
		&i18n.Message{ID: "CommandShort.ecctl.completion.bash", Other: "Generate the autocompletion script for bash"},
		&i18n.Message{ID: "CommandShort.ecctl.completion.fish", Other: "Generate the autocompletion script for fish"},
		&i18n.Message{ID: "CommandShort.ecctl.completion.powershell", Other: "Generate the autocompletion script for powershell"},
		&i18n.Message{ID: "CommandShort.ecctl.completion.zsh", Other: "Install zsh completion"},
		&i18n.Message{ID: "CommandLong.ecctl.completion", Other: "Configure shell completion.\n\nRun ecctl completion zsh to save the completion script and configure loading in .zshrc automatically. Uses ZDOTDIR when set, otherwise your home directory. Repeated installation updates the existing setup without appending duplicates. Open a new zsh session or run the printed source command to enable completion in your current session.\n\nThe bash, fish and powershell subcommands generate scripts; see their help for loading instructions."},
		&i18n.Message{ID: "CommandLong.ecctl.completion.zsh", Other: "Install zsh completion by saving the script to .zfunc/_ecctl and adding a managed loading block to .zshrc. Both paths are relative to ZDOTDIR when set, otherwise your home directory. Existing shell settings and permissions are preserved. Repeated installation updates the script and loading block without appending duplicates.\n\nThe current session still needs to load the script. Open a new zsh session or run the source command printed after installation. The script initializes zsh completion if needed.\n\nUse --no-descriptions to install completion without candidate descriptions."},
		&i18n.Message{ID: "CommandExample.ecctl.completion.zsh", Other: "  ecctl completion zsh\n  ecctl completion zsh --no-descriptions"},
		&i18n.Message{ID: "CompletionInstalled", Other: "Zsh completion installed."},
		&i18n.Message{ID: "CompletionAlreadyInstalled", Other: "Zsh completion is already installed; no changes were needed."},
		&i18n.Message{ID: "CompletionInstructions", Other: "Open a new zsh session to load completion automatically. To enable it in the current session, run: {{.Command}}"},
		&i18n.Message{ID: "CompletionInstallFailed", Other: "could not install zsh completion"},
		&i18n.Message{ID: "SuggestionCompletionInstall", Other: "Check the reported path and file permissions. If ZDOTDIR is set but empty, run unset ZDOTDIR to use your home directory. If .zshrc contains an incomplete ecctl completion block, repair its markers, then run ecctl completion zsh again."},
		&i18n.Message{ID: "CommandShort.ecctl.call", Other: "Call Alibaba Cloud OpenAPI operations"},
		&i18n.Message{ID: "CommandShort.ecctl.capabilities", Other: "Describe machine-readable CLI capabilities"},
		&i18n.Message{ID: "CommandShort.ecctl.configure", Other: "Manage ecctl configuration"},
		&i18n.Message{ID: "CommandShort.ecctl.configure.get", Other: "Print active config"},
		&i18n.Message{ID: "CommandShort.ecctl.configure.list", Other: "List supported config keys"},
		&i18n.Message{ID: "CommandShort.ecctl.configure.set", Other: "Set config values"},
		&i18n.Message{ID: "CommandShort.ecctl.configure.use", Other: "Switch active profile"},
		&i18n.Message{ID: "CommandShort.ecctl.examples", Other: "List CLI invocation examples for products, resources, and actions"},
		&i18n.Message{ID: "CommandShort.ecctl.help", Other: "Help about any command"},
		&i18n.Message{ID: "CommandShort.ecctl.schema", Other: "Inspect command schemas"},
		&i18n.Message{ID: "CommandShort.ecctl.update", Other: "Check for and install ecctl updates"},
		&i18n.Message{ID: "CommandExample.ecctl.update", Other: "  ecctl update --check\n  ecctl update\n  ecctl update 0.2.0\n  ecctl update --force"},
		&i18n.Message{ID: "UpdateFailureWithReason", Other: "ecctl update failed: {{.Reason}}"},
		&i18n.Message{ID: "UpdateFailed", Other: "ecctl update failed"},
		&i18n.Message{ID: "SuggestionUpdateFailed", Other: "Run `ecctl update --check` and verify network access and installation permissions."},
		&i18n.Message{ID: "UpdateUnavailable", Other: "the ecctl update source is temporarily unavailable"},
		&i18n.Message{ID: "UpdateIntegrityFailed", Other: "ecctl update integrity verification failed"},
		&i18n.Message{ID: "UpdateInvalidTarget", Other: "the requested ecctl update version is not valid for this installation"},
		&i18n.Message{ID: "UpdatePermissionDenied", Other: "ecctl does not have permission to update this installation"},
		&i18n.Message{ID: "UpdateBusy", Other: "another ecctl update is still in progress"},
		&i18n.Message{ID: "UpdateTimeout", Other: "the ecctl update timed out"},
		&i18n.Message{ID: "UpdateCanceled", Other: "the ecctl update was canceled"},
		&i18n.Message{ID: "UpdateInstallFailed", Other: "the ecctl update could not be installed"},
		&i18n.Message{ID: "SuggestionUpdateUnavailable", Other: "Retry later and verify network access to Alibaba Cloud OSS and GitHub Releases."},
		&i18n.Message{ID: "SuggestionUpdateIntegrityFailed", Other: "Do not bypass verification; retry later and report the diagnostic detail if it persists."},
		&i18n.Message{ID: "SuggestionUpdateInvalidTarget", Other: "Run `ecctl update --check`, use a valid SemVer, and pass `--force` only for an intentional reinstall or downgrade."},
		&i18n.Message{ID: "SuggestionUpdatePermissionDenied", Other: "Verify write permission for the installation, or repair the Homebrew installation and retry."},
		&i18n.Message{ID: "SuggestionUpdateBusy", Other: "Close other ecctl processes, wait for any pending update to finish, and retry."},
		&i18n.Message{ID: "SuggestionUpdateTimeout", Other: "Retry when the network is stable; the update made no unverified installation changes."},
		&i18n.Message{ID: "SuggestionUpdateCanceled", Other: "Run `ecctl update` again when you are ready to continue."},
		&i18n.Message{ID: "SuggestionUpdateInstallFailed", Other: "Review the diagnostic detail, correct the installation problem, and retry `ecctl update`."},
		&i18n.Message{ID: "UpdateAvailableNotice", Other: "ecctl {{.LatestVersion}} is available (current: {{.CurrentVersion}}). Run `ecctl update`."},
		&i18n.Message{ID: "FlagUsage.AlibabaCloudRegion", Other: "Alibaba Cloud region"},
		&i18n.Message{ID: "FlagUsage.EcctlConfigPath", Other: "ecctl configuration file path"},
		&i18n.Message{ID: "FlagUsage.AuthenticationMode", Other: "authentication mode (supported: OAuth)"},
		&i18n.Message{ID: "FlagUsage.ExpectedAccountID", Other: "expected 16-digit Alibaba Cloud account ID"},
		&i18n.Message{ID: "FlagUsage.ConfigurationProfile", Other: "configuration profile"},
		&i18n.Message{ID: "FlagUsage.DefaultRegion", Other: "default region"},
		&i18n.Message{ID: "FlagUsage.DisableCompletionDescriptions", Other: "disable completion descriptions"},
		&i18n.Message{ID: "FlagUsage.DisableColor", Other: "disable color in human output"},
		&i18n.Message{ID: "FlagUsage.ForceJSON", Other: "force JSON output"},
		&i18n.Message{ID: "FlagUsage.AgentEnvelope", Other: "wrap JSON output in the Agent envelope"},
		&i18n.Message{ID: "FlagUsage.FilterProductsOrAPIs", Other: "filter products or APIs by keyword"},
		&i18n.Message{ID: "FlagUsage.GenerateOpenAPIRequest", Other: "generate a request JSON template from --schema"},
		&i18n.Message{ID: "FlagUsage.InspectOpenAPISchema", Other: "inspect an OpenAPI operation schema"},
		&i18n.Message{ID: "FlagUsage.ListSupported", Other: "list supported products or resources"},
		&i18n.Message{ID: "FlagUsage.ListSchemasForProduct", Other: "list schemas for a product"},
		&i18n.Message{ID: "FlagUsage.SchemaBrief", Other: "show required and common parameters only"},
		&i18n.Message{ID: "FlagUsage.SchemaFull", Other: "show all schema-visible parameters"},
		&i18n.Message{ID: "FlagUsage.ListSupportedProductsOrAPIs", Other: "list supported products or APIs"},
		&i18n.Message{ID: "FlagUsage.LimitProductsOrAPIs", Other: "maximum products or APIs to return"},
		&i18n.Message{ID: "FlagUsage.ListAllExamples", Other: "list every product/resource/action topic (default: products only)"},
		&i18n.Message{ID: "FlagUsage.DisplayLanguage", Other: "display language (supported: en, zh-CN)"},
		&i18n.Message{ID: "FlagUsage.OpenAPIRequest", Other: "request JSON object or @file containing a JSON object"},
		&i18n.Message{ID: "FlagUsage.OutputMode", Other: "output mode (json, text)"},
		&i18n.Message{ID: "FlagUsage.OAuthSiteType", Other: "OAuth site type (CN or INTL; default: CN)"},
		&i18n.Message{ID: "FlagUsage.OAuthManual", Other: "print the one-time OAuth URL instead of opening a browser"},
		&i18n.Message{ID: "FlagUsage.OpenAPIParameter", Other: "OpenAPI parameter {{.Name}}"},
		&i18n.Message{ID: "FlagUsage.ResourceFields", Other: "comma-separated resource fields to include"},
		&i18n.Message{ID: "FlagUsage.ShowSensitive", Other: "show sensitive config values"},
		&i18n.Message{ID: "FlagUsage.SkipRegionVerification", Other: "skip online verification of the region against the Alibaba Cloud Location service"},
		&i18n.Message{ID: "FlagUsage.Version", Other: "version for ecctl"},
		&i18n.Message{ID: "FlagUsage.CheckUpdateOnly", Other: "check for an update without installing it"},
		&i18n.Message{ID: "FlagUsage.ForceUpdate", Other: "reinstall the target version or allow a downgrade"},
		&i18n.Message{ID: "InvalidFields", Other: "fields selection is invalid"},
		&i18n.Message{ID: "UnknownAction", Other: "action is not supported"},
		&i18n.Message{ID: "UnknownCommand", Other: "command is not supported"},
		&i18n.Message{ID: "UnknownConfigKey", Other: "config key is not supported"},
		&i18n.Message{ID: "UnknownOperation", Other: "operation is not supported"},
		&i18n.Message{ID: "UnknownProbe", Other: "probe is not configured"},
		&i18n.Message{ID: "UnknownProduct", Other: "product is not supported"},
		&i18n.Message{ID: "UnknownSchema", Other: "schema is not supported"},
		&i18n.Message{ID: "UnknownTransition", Other: "transition is not configured"},
		&i18n.Message{ID: "UnknownWaiter", Other: "waiter is not configured"},
		&i18n.Message{ID: "SuggestionInvalidDryRunAmount", Other: "Rerun with --amount 1 and --min-amount 1 to validate this instance configuration."},
		&i18n.Message{ID: "UnsupportedAction", Other: "action is not supported"},
		&i18n.Message{ID: "UnsupportedEmit", Other: "emit mapping is not supported"},
		&i18n.Message{ID: "UnsupportedOperation", Other: "operation is not supported"},
		&i18n.Message{ID: "UnsupportedOSSParameter", Other: "parameter is not supported for OSS calls"},
		&i18n.Message{ID: "UnsupportedOutputMode", Other: "output mode is not supported"},
		&i18n.Message{ID: "UnsupportedProduct", Other: "product is not supported"},
		&i18n.Message{ID: "UnsupportedRuleSelector", Other: "rule selector is not supported"},
		&i18n.Message{ID: "WaitTimeout", Other: "wait timed out"},
	)
	bundle.AddMessages(language.MustParse("zh-Hans"),
		&i18n.Message{ID: "CloudAPIError", Other: "云 API 请求失败"},
		&i18n.Message{ID: "InvalidTeamResponse", Other: "团队 API 返回了无效响应"},
		&i18n.Message{ID: "InvalidTemplateCacheResponse", Other: "FC 模板缓存 API 返回了无效响应"},
		&i18n.Message{ID: "InvalidTemplateCacheInput", Other: "FC 模板缓存参数无效"},
		&i18n.Message{ID: "TemplateCacheNotFound", Other: "未找到模板缓存"},
		&i18n.Message{ID: "InvalidNativeFCTemplateResponse", Other: "原生 FC 模板 API 返回了无效响应"},
		&i18n.Message{ID: "InvalidFCTemplateConfig", Other: "原生 FC 模板配置不符合此 API 的 schema"},
		&i18n.Message{ID: "InvalidFCTemplateWaitTimeout", Other: "原生 FC 模板等待要求 --timeout 大于零；只返回受理结果请使用 --no-wait"},
		&i18n.Message{ID: "FCTemplateBuildFailed", Other: "原生 FC 模板构建失败；请查看 details 中已脱敏的原因"},
		&i18n.Message{ID: "FCTemplateNotFound", Other: "未找到原生 FC 模板"},
		&i18n.Message{ID: "FCTemplateRequiresOpenAPI", Other: "此参数需要 --openapi，以管理原生 FC 模板"},
		&i18n.Message{ID: "FCTemplateIncompatibleFlag", Other: "此 E2B 参数不能与 --openapi 同时使用"},
		&i18n.Message{ID: "TeamNotFound", Other: "团队不存在"},
		&i18n.Message{ID: "QuotaNotFound", Other: "未找到团队配额"},
		&i18n.Message{ID: "InvalidQuotaResponse", Other: "FC 配额 API 返回了无效响应"},
		&i18n.Message{ID: "InvalidVolumeResponse", Other: "FC 存储卷 API 返回了无效响应"},
		&i18n.Message{ID: "InvalidVolumeInput", Other: "FC 存储卷参数无效"},
		&i18n.Message{ID: "VolumeRequiresSignedCredential", Other: "FC 存储卷需要 AK 或 STS 签名凭据"},
		&i18n.Message{ID: "InvalidVolumeTimeout", Other: "FC 存储卷创建和删除要求 --timeout 大于零"},
		&i18n.Message{ID: "VolumeNotFound", Other: "未找到存储卷"},
		&i18n.Message{ID: "ApiKeyNotFound", Other: "未找到访问密钥"},
		&i18n.Message{ID: "InvalidApiKeyResponse", Other: "FC 访问密钥 API 返回了无效响应"},
		&i18n.Message{ID: "InvalidRepositoryResponse", Other: "ACR 镜像仓库 API 返回了无效响应"},
		&i18n.Message{ID: "RepositoryNotEmpty", Other: "仓库 {{.RepoId}} 仍包含镜像；请先删除镜像，或重新运行并加上 --force 以确认级联删除"},
		&i18n.Message{ID: "InvalidChartResponse", Other: "ACR Chart API 返回了无效响应"},
		&i18n.Message{ID: "ChartTypeIncompatibleField", Other: "{{.Field}} 不适用于所选的 --chart-type"},
		&i18n.Message{ID: "DeleteOptionCleanupFailed", Other: "实例已退订，但残留资源清理失败；退款订单与桶信息保留在错误详情中"},
		&i18n.Message{ID: "ACRDeleteOptionOwnershipUnverified", Other: "无法从 pin 账号与桶信息核验桶归属"},
		&i18n.Message{ID: "ACRDeleteOptionOwnershipMismatch", Other: "桶归属账号或地域与退订实例的账号及配置地域不一致"},
		&i18n.Message{ID: "ACRDeleteOptionObjectsPresent", Other: "桶内仍有对象"},
		&i18n.Message{ID: "ACRDeleteOptionVersionsPresent", Other: "桶内仍有对象历史版本"},
		&i18n.Message{ID: "ACRDeleteOptionDeleteMarkersPresent", Other: "桶内仍有删除标记"},
		&i18n.Message{ID: "ACRDeleteOptionMultipartUploadsPresent", Other: "桶内仍有未完成的分片上传"},
		&i18n.Message{ID: "ACRDeleteOptionBucketNotEmpty", Other: "OSS 服务端判定桶非空"},
		&i18n.Message{ID: "ACRPrivateLinkEndpointEmptyUnverified", Other: "ListPrivateLinkEndpoints 响应无法证明终端节点服务为空，已拒绝删除（可用 --force 跳过预检）"},
		&i18n.Message{ID: "InvalidRuleResponse", Other: "ACR 规则 API 返回了无效响应"},
		&i18n.Message{ID: "InvalidRuleType", Other: "未知规则类型 {{.RuleType}}"},
		&i18n.Message{ID: "InvalidRuleID", Other: "规则 ID 前缀与 --rule-type 不匹配：build crbr-、trigger crw-、scan crscnr-、chain chi-、subscription crasr-、lifecycle cralr-、sync crsr-"},
		&i18n.Message{ID: "InvalidACRInstanceID", Other: "--instance 必须是以 cri- 开头的 ACR 企业版实例 ID"},
		&i18n.Message{ID: "InvalidACRSubscriptionRuleID", Other: "--rule 必须是以 crasr- 开头的制品订阅规则 ID"},
		&i18n.Message{ID: "InvalidACRArtifactSubscriptionTaskID", Other: "制品订阅任务 ID 必须以 crast- 开头"},
		&i18n.Message{ID: "InvalidArtifactSubscriptionTaskResponse", Other: "ACR 制品订阅任务 API 返回了无效响应"},
		&i18n.Message{ID: "InvalidSyncTaskID", Other: "同步任务 ID 必须以 rst- 开头"},
		&i18n.Message{ID: "SyncTaskManualTargetRequired", Other: "未指定 --rule 时 {{.Flag}} 必填"},
		&i18n.Message{ID: "InvalidTriggerTag", Other: "--trigger-tag 必须与 --trigger-type 匹配：TAG_LIST 为 JSON 数组字符串，TAG_REG_EXP 为正则表达式，ALL 为空"},
		&i18n.Message{ID: "RuleTypeFieldMismatch", Other: "{{.Field}} 不适用于规则类型 {{.RuleType}}"},
		&i18n.Message{ID: "RuleTypeFilterMismatch", Other: "{{.Field}} 不适用于规则类型 {{.RuleType}}"},
		&i18n.Message{ID: "ScanScopeInstanceConflict", Other: "scan_scope 为 INSTANCE 时 namespaces 和 repo_names 必须为空"},
		&i18n.Message{ID: "ScanScopeNamespaceRequired", Other: "scan_scope 为 NAMESPACE 时 namespaces 必填且 repo_names 必须为空"},
		&i18n.Message{ID: "ScanScopeRepoRequired", Other: "scan_scope 为 REPO 时 namespaces 必须恰好一个命名空间且 repo_names 必填"},
		&i18n.Message{ID: "SubscriptionSourceNamespaceRequired", Other: "source_provider 不是 DOCKER_HUB 时 source_namespace 必填"},
		&i18n.Message{ID: "SubscriptionTagMatchConflict", Other: "tag_list 不能与 tag_regexp 或 tag_count 同时使用"},
		&i18n.Message{ID: "SubscriptionTagListTooMany", Other: "tag_list 最多 10 个版本"},
		&i18n.Message{ID: "SubscriptionTagMatchRequired", Other: "请提供 tag_list，或同时提供 tag_regexp 和 tag_count"},
		&i18n.Message{ID: "LifecycleDeleteConflict", Other: "enable_delete_tag 和 enable_delete_untagged_manifest 不能同时为 true"},
		&i18n.Message{ID: "LifecycleRetentionTagCountRequired", Other: "enable_delete_tag 为 true 时 retention_tag_count 必填"},
		&i18n.Message{ID: "LifecycleScheduleRequired", Other: "auto 为 true 时 schedule_time 必填"},
		&i18n.Message{ID: "LifecycleScopeRepoRequired", Other: "scope 为 REPO 时 namespace 和 repo 必填"},
		&i18n.Message{ID: "LifecycleScopeNamespaceRequired", Other: "scope 为 NAMESPACE 时 namespace 必填"},
		&i18n.Message{ID: "LifecycleScopeInstanceConflict", Other: "scope 为 INSTANCE 时 namespace 和 repo 必须为空"},
		&i18n.Message{ID: "SyncScopeRepoRequired", Other: "sync_scope 为 REPO 时 namespace、repo、target_namespace 和 target_repo 必填"},
		&i18n.Message{ID: "SyncScopeNamespaceRequired", Other: "sync_scope 为 NAMESPACE 时 namespace 和 target_namespace 必填"},
		&i18n.Message{ID: "SyncNamespaceFilterScope", Other: "namespace_filter 仅在 sync_scope 为 INSTANCE 时有效"},
		&i18n.Message{ID: "SyncRepoFilterScope", Other: "repo_filter 仅在 sync_scope 为 INSTANCE 或 NAMESPACE 时有效"},
		&i18n.Message{ID: "SyncRuleUpdateUnsupported", Other: "sync 规则不支持更新；请删除旧规则后创建新规则"},
		&i18n.Message{ID: "StorageDomainRouteRequired", Other: "storage-domain-routing 创建至少需要一条 --route 条目"},
		&i18n.Message{ID: "StorageDomainRouteFieldsRequired", Other: "每条 --route 条目必须包含 endpoint-type、instance-domain 和 storage-domain"},
		&i18n.Message{ID: "StorageDomainRouteEndpointType", Other: "--route 的 endpoint-type 必须为 Internet 或 VPC"},
		&i18n.Message{ID: "StorageDomainRouteKeyDuplicate", Other: "--route 中存在重复的路由键（endpoint-type、instance-domain）"},
		&i18n.Message{ID: "StorageDomainRouteKeyMissing", Other: "要删除的路由（endpoint-type、instance-domain）不在当前路由表中"},
		&i18n.Message{ID: "StorageDomainRouteDeleteValue", Other: "- 路由变更只接受 endpoint-type 和 instance-domain，不允许 storage-domain"},
		&i18n.Message{ID: "StorageDomainRouteChangeInvalid", Other: "--route 变更必须以 + 或 - 开头，后接 endpoint-type、instance-domain、storage-domain 的 key=value 对"},
		&i18n.Message{ID: "StorageDomainRouteChangeRequired", Other: "storage-domain-routing 更新至少需要一条 --route + 或 - 变更"},
		&i18n.Message{ID: "StorageDomainRoutingListUnsupported", Other: "storage-domain-routing 规则无列表接口；请使用 get（可带或省略规则 ID）"},
		&i18n.Message{ID: "InvalidEventRuleID", Other: "事件规则 ID 须以 crecr- 开头"},
		&i18n.Message{ID: "EventPairFlags", Other: "请同时指定 --cleanup-eventbridge、原规则名和指纹，不能使用 --force 或 --no-wait。"},
		&i18n.Message{ID: "EventPairMismatch", Other: "无法核验原 ACR 与 EventBridge 配对关系，请检查固定账号、地域、实例、原规则和指纹。"},
		&i18n.Message{ID: "EventPairPending", Other: "尚未确认配对规则已清理。请保留原始快照并在重试前核验两端状态。"},
		&i18n.Message{ID: "InvalidEventConfig", Other: "--event-config 须为合法 JSON 对象"},
		&i18n.Message{ID: "InvalidEventNotifyMethod", Other: "--event-config 的 notifyMethod 须为 http、https 或 dingding"},
		&i18n.Message{ID: "InvalidEventConfigField", Other: "--event-config 的 {{.Field}} 须为 JSON 对象"},
		&i18n.Message{ID: "InvalidEventRecordFilter", Other: "{{.Field}} 仅在 --records 事件历史模式有效"},
		&i18n.Message{ID: "InvalidEventRecordPagination", Other: "{{.Field}} 仅在 --with-records 事件历史模式有效"},
		&i18n.Message{ID: "VolumeInitialWaitFailed", Other: "存储卷进入失败状态 {{.State}}"},
		&i18n.Message{ID: "TeamReadOnly", Other: "该团队为只读，不能修改或删除"},
		&i18n.Message{ID: "TeamRenameNotAllowed", Other: "该团队不允许修改名称"},
		&i18n.Message{ID: "InvalidAllPages", Other: "获取所有页需要从受支持列表的第一页开始"},
		&i18n.Message{ID: "IncompletePagination", Other: "列表发生变化或返回了不完整的分页，请重新查询"},
		&i18n.Message{ID: "CloudAPIErrorWithActions", Other: "调用 API 报错，请查看 actions 中的具体报错"},
		&i18n.Message{ID: "CleanupPrerequisiteNotFound", Other: "清理前置资源不存在，指定资源尚未删除"},
		&i18n.Message{ID: "CleanupTargetVerificationFailed", Other: "无法确认指定资源已不存在"},
		&i18n.Message{ID: "ConfigWriteFailed", Other: "配置写入失败"},
		&i18n.Message{ID: "ConfigDescriptionTelemetryEnabled", Other: "启用尽力发送的产品遥测，包括所属阿里云账号 ID，以及 RAM 用户或角色 ID。"},
		&i18n.Message{ID: "ConflictingParameters", Other: "参数冲突"},
		&i18n.Message{ID: "CredentialReauthenticationRequired", Other: "凭证需要重新认证"},
		&i18n.Message{ID: "CredentialAccountMismatch", Other: "凭证账号与配置的账号不一致"},
		&i18n.Message{ID: "CredentialIdentityChanged", Other: "操作期间凭证身份发生变化"},
		&i18n.Message{ID: "CredentialStatePersistenceFailed", Other: "无法安全持久化续期后的凭证状态"},
		&i18n.Message{ID: "CredentialSourceDisabled", Other: "凭证来源已禁用"},
		&i18n.Message{ID: "UnsafeCredentialDebug", Other: "启用 Dara 请求调试时不能执行携带凭证的命令"},
		&i18n.Message{ID: "DeprecatedOperation", Other: "call 操作已废弃"},
		&i18n.Message{ID: "DependencyConflict", Other: "资源存在依赖"},
		&i18n.Message{ID: "DependencyViolation", Other: "资源存在依赖"},
		&i18n.Message{ID: "HiddenRetryTimeout", Other: "隐藏状态宽限期超时"},
		&i18n.Message{ID: "InternalError", Other: "内部错误"},
		&i18n.Message{ID: "APIJSONSchemaMismatch", Other: "--{{.Path}} 的值不符合 API JSON 结构"},
		&i18n.Message{ID: "APIJSONUnsupportedMember", Other: "不支持 API JSON 成员 --{{.Path}}"},
		&i18n.Message{ID: "APIJSONUnambiguousObjectRequired", Other: "--{{.Path}} 必须是单个无歧义的 JSON 对象"},
		&i18n.Message{ID: "InvalidConfig", Other: "配置无效"},
		&i18n.Message{ID: "InvalidCount", Other: "数量必须大于 0"},
		&i18n.Message{ID: "InvalidCredentials", Other: "凭证无效"},
		&i18n.Message{ID: "InvalidDryRunAmount", Other: "ECS dry-run 仅支持单实例预检"},
		&i18n.Message{ID: "InvalidFilter", Other: "过滤条件无效"},
		&i18n.Message{ID: "InvalidIDs", Other: "ID 必须是逗号分隔列表，不能是 JSON 数组"},
		&i18n.Message{ID: "InvalidLimit", Other: "limit 必须大于 0"},
		&i18n.Message{ID: "InvalidSandboxBackend", Other: "ECCTL_SANDBOX_BACKEND 必须是 auto、e2b、fc 或 acs"},
		&i18n.Message{ID: "InvalidSandboxCA", Other: "无法加载沙箱 CA 文件或系统证书池；请提供可读取的 PEM 证书文件"},
		&i18n.Message{ID: "UnsupportedACSOperation", Other: "当前 ACS 兼容模式不支持此操作或参数"},
		&i18n.Message{ID: "InvalidSandboxResponse", Other: "沙箱 API 响应与请求的操作不匹配"},
		&i18n.Message{ID: "UnsupportedACSTemplateDeletion", Other: "SandboxSet 模板需要通过 Kubernetes 管理；快照模板可以通过此 API 删除"},
		&i18n.Message{ID: "InvalidACSTemplateLimit", Other: "ACS 模板列表的 limit 必须介于 1 和 100 之间"},
		&i18n.Message{ID: "InvalidACSTemplateToken", Other: "ACS 模板分页 token 无效；请去掉 next_token 后重新查询当前端点"},
		&i18n.Message{ID: "InvalidACSTemplateResponse", Other: "ACS 模板列表必须返回单个完整 JSON 数组，每项 templateID 非空且唯一，并且不含服务端分页 token"},
		&i18n.Message{ID: "InvalidFCTemplateLimit", Other: "FC 模板列表的 limit 必须介于 1 和 100 之间"},
		&i18n.Message{ID: "InvalidFCTemplateToken", Other: "FC 模板分页 token 无效；请去掉 next_token 后重新查询当前端点"},
		&i18n.Message{ID: "InvalidFCTemplateResponse", Other: "FC 模板列表必须返回单个完整 JSON 数组，不含重复字段，每项 templateID 非空且唯一，并且不含服务端分页 token"},
		&i18n.Message{ID: "E2BBackendUnidentifiedDetail", Other: "未将 API 主机 {{.Host}} 识别为 FC（{{.Reason}}）；已使用原生 E2B 路径，未尝试回退"},
		&i18n.Message{ID: "InvalidOSSUtilOutput", Other: "OSS 调用返回了无效的 JSON 输出"},
		&i18n.Message{ID: "InvalidPage", Other: "page 必须大于 0"},
		&i18n.Message{ID: "InvalidParameter", Other: "参数无效"},
		&i18n.Message{ID: "InvalidRegion", Other: "地域不受支持"},
		&i18n.Message{ID: "InvalidResourceSpec", Other: "资源规格无效"},
		&i18n.Message{ID: "InvalidTag", Other: "标签必须是 key=value"},
		&i18n.Message{ID: "InvalidUserDataFile", Other: "user data 文件无效"},
		&i18n.Message{ID: "InvalidWaiter", Other: "必须提供 waiter probe"},
		&i18n.Message{ID: "LiveOperationUnavailable", Other: "暂未实现真实云资源操作"},
		&i18n.Message{ID: "MissingCredentials", Other: "必须提供阿里云凭证"},
		&i18n.Message{ID: "MissingOperation", Other: "必须提供 call 操作"},
		&i18n.Message{ID: "MissingParameter", Other: "缺少必填参数"},
		&i18n.Message{ID: "MissingRegion", Other: "必须提供地域"},
		&i18n.Message{ID: "MissingRuleID", Other: "必须提供规则 ID"},
		&i18n.Message{ID: "MissingSchema", Other: "必须提供 schema 名称"},
		&i18n.Message{ID: "MissingStatus", Other: "必须提供目标状态"},
		&i18n.Message{ID: "MissingTransitionID", Other: "转换响应缺少资源 ID"},
		&i18n.Message{ID: "NoUpdateFieldsSpecified", Other: "至少需要指定一个更新字段"},
		&i18n.Message{ID: "NotFound", Other: "资源不存在"},
		&i18n.Message{ID: "NotFoundWithResource", Other: "{{.Resource}} 资源不存在"},
		&i18n.Message{ID: "OSSUtilAPIUnavailable", Other: "OSS 调用操作不可用"},
		&i18n.Message{ID: "OSSUtilUnavailable", Other: "OSS 调用运行环境不可用"},
		&i18n.Message{ID: "OSSUtilVersionUnsupported", Other: "OSS 调用运行环境版本不受支持"},
		&i18n.Message{ID: "OAuthLoginFailed", Other: "OAuth 登录失败"},
		&i18n.Message{ID: "OAuthLoginCanceled", Other: "OAuth 登录已取消"},
		&i18n.Message{ID: "OAuthLoginDenied", Other: "OAuth 授权被拒绝"},
		&i18n.Message{ID: "OAuthLoginTimeout", Other: "OAuth 登录超时"},
		&i18n.Message{ID: "OAuthServiceUnavailable", Other: "OAuth 服务暂时不可用"},
		&i18n.Message{ID: "OAuthCallbackUnavailable", Other: "OAuth 回调不可用"},
		&i18n.Message{ID: "OAuthAccountMismatch", Other: "OAuth 账号不匹配"},
		&i18n.Message{ID: "OAuthAccountConfirmationRequired", Other: "需要确认 OAuth 账号"},
		&i18n.Message{ID: "OAuthManualAuthorizationRequired", Other: "需要手工完成 OAuth 授权"},
		&i18n.Message{ID: "OAuthPersistenceUncertain", Other: "OAuth 状态持久化结果不确定"},
		&i18n.Message{ID: "ProfileNotFound", Other: "配置档案未配置"},
		&i18n.Message{ID: "UnsupportedCredentialMode", Other: "不支持该凭证模式"},
		&i18n.Message{ID: "SuggestionCallGenerateRequestWithSchema", Other: "执行 `ecctl call --schema <product> <operation> --generate-request`。"},
		&i18n.Message{ID: "SuggestionCallListProducts", Other: "执行 `ecctl call --list` 查看支持的产品。"},
		&i18n.Message{ID: "SuggestionCallListProductAPIs", Other: "执行 `ecctl call --list {{.Product}}` 查看支持的 API。"},
		&i18n.Message{ID: "SuggestionCallSchemaProductOperation", Other: "执行 `ecctl call --schema <product> <operation>`。"},
		&i18n.Message{ID: "SuggestionCallUseListForms", Other: "执行 `ecctl call --list` 或 `ecctl call --list <product>`。"},
		&i18n.Message{ID: "SuggestionCredentialReauthenticationRequired", Other: "原生 OAuth 请重新执行 `ecctl configure --mode OAuth`；Aliyun-compatible OAuth 或 CloudSSO 请重新执行 `aliyun configure`，然后重试。"},
		&i18n.Message{ID: "SuggestionCredentialAccountMismatch", Other: "确认所选 CloudSSO profile 或 RAM 角色 ARN 中的账号正确，然后重新认证目标账号。"},
		&i18n.Message{ID: "SuggestionDeleteOptionCleanupFailed", Other: "退订已成功；请检查保留的桶，必要时人工清空后用 `ecctl call oss DeleteBucket --Bucket <bucket> --region <region>` 删除。退款订单号 order_id 与桶名见错误详情。"},
		&i18n.Message{ID: "SuggestionCredentialIdentityChanged", Other: "确认所选凭证来源仍返回同一账号、用户或角色，然后重新执行命令。"},
		&i18n.Message{ID: "SuggestionCredentialStatePersistenceFailed", Other: "确认 ecctl 私有凭证目录仅当前用户可写，然后重新认证该 profile。"},
		&i18n.Message{ID: "SuggestionCredentialSourceDisabled", Other: "仅在允许该命令使用 External 或 CredentialsURI 凭证时，取消设置 `ALIBABA_CLOUD_DISABLE_EXTERNAL_PROCESS`。"},
		&i18n.Message{ID: "SuggestionUnsafeCredentialDebug", Other: "从 `DEBUG` 环境变量中移除 `dara`，然后重试。"},
		&i18n.Message{ID: "SuggestionMissingParameter", Other: "使用 `--help` 查看该命令的必填参数。"},
		&i18n.Message{ID: "SuggestionMissingRegion", Other: "传入 `--region <region>`，或执行 `ecctl configure set region <region>`。"},
		&i18n.Message{ID: "SuggestionOSSUtilAPIUnavailable", Other: "安装或升级 aliyun CLI，确保其内置的 OSSUtil 2.x 运行环境支持此 API。"},
		&i18n.Message{ID: "SuggestionOSSUtilUnavailable", Other: "安装或升级 aliyun CLI，确保 `aliyun ossutil version` 返回 2.x 版本。"},
		&i18n.Message{ID: "SuggestionOSSUtilVersionUnsupported", Other: "安装或升级 aliyun CLI，确保 `aliyun ossutil version` 返回 2.x 版本。"},
		&i18n.Message{ID: "SuggestionOAuthLogin", Other: "重新执行原始 ecctl configure 命令，并在浏览器中完成授权。"},
		&i18n.Message{ID: "SuggestionOAuthCallback", Other: "释放本机 12345-12349 中的一个回调端口，然后重新执行原始 ecctl configure 命令。"},
		&i18n.Message{ID: "SuggestionOAuthExpectedAccount", Other: "使用目标阿里云账号的 `--expected-account-id <16位账号ID>` 重新执行命令。"},
		&i18n.Message{ID: "SuggestionOAuthManual", Other: "请在私有终端中使用 `--manual` 重新执行命令，以输出一次性授权地址。"},
		&i18n.Message{ID: "SuggestionOAuthPersistenceUncertain", Other: "请重新执行同一命令；ecctl 会先恢复未完成的 OAuth 事务，再开始新的登录。"},
		&i18n.Message{ID: "SuggestionUnknownFlag", Other: "不支持 {{.Flag}} 参数。ID 是位置参数而非 flag，请执行 `ecctl --help` 或该命令的 `--help` 查看正确语法。"},
		&i18n.Message{ID: "SuggestionUnknownCommand", Other: "执行 `ecctl --help` 查看支持的命令。"},
		&i18n.Message{ID: "SuggestionUnknownCommandDefaultResource", Other: "执行 `ecctl {{.Product}} {{.Action}}` 操作默认 {{.Product}} 资源。执行 `ecctl --help` 查看支持的命令。"},
		&i18n.Message{ID: "SuggestionUnknownCommandListActions", Other: "执行 `ecctl schema --list {{.Product}}` 查看 `{{.Product}}.{{.Resource}}` 支持的操作。执行 `ecctl --help` 查看支持的命令。"},
		&i18n.Message{ID: "SuggestionUnknownCommandListResources", Other: "执行 `ecctl schema --list {{.Product}}` 查看支持的资源。执行 `ecctl --help` 查看支持的命令。"},
		&i18n.Message{ID: "SuggestionUnknownConfigKey", Other: "执行 `ecctl configure list` 查看支持的配置项。"},
		&i18n.Message{ID: "SuggestionUnknownSchema", Other: "执行 `ecctl schema --list` 查看支持的 schema。"},
		&i18n.Message{ID: "SuggestionUnsupportedOutputMode", Other: "使用 `--output json`、`--output text` 或 `--json`。"},
		&i18n.Message{ID: "SuggestionUnknownTopic", Other: "执行 `ecctl examples` 查看可用主题。"},
		&i18n.Message{ID: "RootLong", Other: "Agent 优先的弹性计算控制器。"},
		&i18n.Message{ID: "SchemaAPICallPurpose.Operation", Other: "执行资源操作。"},
		&i18n.Message{ID: "SchemaAPICallPurpose.Wait", Other: "轮询等待资源达到目标状态。"},
		&i18n.Message{ID: "SchemaAPICallPurpose.Readback", Other: "读取资源视图。"},
		&i18n.Message{ID: "SchemaAPICallPurpose.CachedReadback", Other: "返回最终资源视图。"},
		&i18n.Message{ID: "SchemaAPICallCondition.Always", Other: "每次执行命令时"},
		&i18n.Message{ID: "SchemaAPICallCondition.When", Other: "{{.Condition}}时"},
		&i18n.Message{ID: "SchemaAPICallCondition.WhenAfterCode", Other: "{{.Condition}} 时"},
		&i18n.Message{ID: "SchemaAPICallCondition.Specified", Other: "指定 `{{.Flag}}`"},
		&i18n.Message{ID: "SchemaAPICallCondition.NotSpecified", Other: "未指定 `{{.Flag}}`"},
		&i18n.Message{ID: "SchemaAPICallCondition.ExplicitlySpecified", Other: "显式指定 `{{.Flag}}`"},
		&i18n.Message{ID: "SchemaAPICallCondition.NotExplicitlySpecified", Other: "未显式指定 `{{.Flag}}`"},
		&i18n.Message{ID: "SchemaAPICallCondition.ExplicitNonEmpty", Other: "显式将 `{{.Flag}}` 设置为非空值时"},
		&i18n.Message{ID: "SchemaAPICallCondition.ExplicitEmpty", Other: "显式将 `{{.Flag}}` 设置为空时"},
		&i18n.Message{ID: "SchemaAPICallCondition.Single", Other: "只提供一个 `{{.Flag}}` 值"},
		&i18n.Message{ID: "SchemaAPICallCondition.Multiple", Other: "提供多个 `{{.Flag}}` 值"},
		&i18n.Message{ID: "SchemaAPICallCondition.Equals", Other: "`{{.Flag}}`{{if .Field}} 的 `{{.Field}}` 字段{{else}} {{end}}等于 `{{.Value}}`"},
		&i18n.Message{ID: "SchemaAPICallCondition.NotEquals", Other: "`{{.Flag}}`{{if .Field}} 的 `{{.Field}}` 字段{{else}} {{end}}不等于 `{{.Value}}`"},
		&i18n.Message{ID: "SchemaAPICallCondition.StartsWith", Other: "`{{.Flag}}` 以 `{{.Prefix}}` 开头"},
		&i18n.Message{ID: "SchemaAPICallCondition.NotStartsWith", Other: "`{{.Flag}}` 不以 `{{.Prefix}}` 开头"},
		&i18n.Message{ID: "SchemaAPICallCondition.ContextAvailable", Other: "前序步骤已生成 `{{.Name}}`"},
		&i18n.Message{ID: "SchemaAPICallCondition.ContextUnavailable", Other: "前序步骤未生成 `{{.Name}}`"},
		&i18n.Message{ID: "SchemaAPICallCondition.ContextEquals", Other: "前序步骤 `{{.Name}}`{{if .Field}} 的 `{{.Field}}` 字段{{end}}等于 `{{.Value}}`"},
		&i18n.Message{ID: "SchemaAPICallCondition.ContextNotEquals", Other: "前序步骤 `{{.Name}}`{{if .Field}} 的 `{{.Field}}` 字段{{end}}不等于 `{{.Value}}`"},
		&i18n.Message{ID: "SchemaAPICallCondition.ContainsPrefix", Other: "`{{.Flag}}` 中包含以 `{{.Prefix}}` 为前缀的值"},
		&i18n.Message{ID: "SchemaAPICallCondition.NotContainsPrefix", Other: "`{{.Flag}}` 中不包含以 `{{.Prefix}}` 为前缀的值"},
		&i18n.Message{ID: "SchemaAPICallCondition.ContainsMatchingPrefix", Other: "`{{.Flag}}` 中包含以 `{{.Prefix}}` 开头的值"},
		&i18n.Message{ID: "SchemaAPICallCondition.ContainsNonMatchingPrefix", Other: "`{{.Flag}}` 中包含不以 `{{.Prefix}}` 开头的值"},
		&i18n.Message{ID: "SchemaAPICallCondition.ContainsUnmatchedPrefix", Other: "`{{.Flag}}` 中包含以 `{{.Prefix}}` 开头且尚未匹配的值"},
		&i18n.Message{ID: "SchemaAPICallCondition.ImageLookup", Other: "当 `{{.Flag}}` 非空且不以 `.vhd` 结尾时"},
		&i18n.Message{ID: "SchemaAPICallCondition.And", Other: "{{.Left}}且{{.Right}}"},
		&i18n.Message{ID: "SchemaAPICallCondition.AndAfterCode", Other: "{{.Left}} 且{{.Right}}"},
		&i18n.Message{ID: "SchemaAPICallCondition.AndAfterCodeBeforeCode", Other: "{{.Left}} 且 {{.Right}}"},
		&i18n.Message{ID: "SchemaAPICallCondition.AndAfterGroup", Other: "{{.Left}}且{{.Right}}"},
		&i18n.Message{ID: "SchemaAPICallCondition.AndAfterGroupBeforeCode", Other: "{{.Left}}且 {{.Right}}"},
		&i18n.Message{ID: "SchemaAPICallCondition.AndBeforeCode", Other: "{{.Left}}且 {{.Right}}"},
		&i18n.Message{ID: "SchemaAPICallCondition.Or", Other: "{{.Left}}或{{.Right}}"},
		&i18n.Message{ID: "SchemaAPICallCondition.OrAfterCode", Other: "{{.Left}} 或{{.Right}}"},
		&i18n.Message{ID: "SchemaAPICallCondition.OrAfterCodeBeforeCode", Other: "{{.Left}} 或 {{.Right}}"},
		&i18n.Message{ID: "SchemaAPICallCondition.OrAfterGroup", Other: "{{.Left}}或{{.Right}}"},
		&i18n.Message{ID: "SchemaAPICallCondition.OrAfterGroupBeforeCode", Other: "{{.Left}}或 {{.Right}}"},
		&i18n.Message{ID: "SchemaAPICallCondition.OrBeforeCode", Other: "{{.Left}}或 {{.Right}}"},
		&i18n.Message{ID: "SchemaAPICallCondition.Group", Other: "（{{.Condition}}）"},
		&i18n.Message{ID: "RootExample", Other: "  ecctl schema --list\n  ecctl vpc list\n  ecctl vpc create --name prod-vpc --cidr 10.0.0.0/16\n  ecctl ecs instance list --filter status=Running"},
		&i18n.Message{ID: "CommandLong.ecctl.capabilities", Other: "输出 CLI 的机器可读能力概览。查看具体命令支持的参数、过滤器和输出契约，请使用 `ecctl schema <product>.<resource>.<action>`。"},
		&i18n.Message{ID: "CommandExample.ecctl.capabilities", Other: "  ecctl capabilities --output json\n  ecctl schema <product>.<resource>.<action>"},
		&i18n.Message{ID: "CommandLong.ecctl.call", Other: "调用阿里云 OpenAPI 操作。\n\n调用形态:\n  ecctl call --list [--filter <keyword>] [--limit <n>]\n  ecctl call --list <product> [--filter <keyword>] [--limit <n>]\n  ecctl call --schema <product> <operation> [--generate-request]\n  ecctl call <product> <operation> [OpenAPI 参数] [flags]\n\nOpenAPI 参数可用 --Parameter value 或 --Parameter=value 传入。\n结构化输入更清晰时可继续使用 --request JSON 对象或 @file。"},
		&i18n.Message{ID: "CommandExample.ecctl.call", Other: "  ecctl call --list\n  ecctl call --list --filter ecs\n  ecctl call --list ecs\n  ecctl call --list ecs --filter Instance --limit 20\n  ecctl call --schema ecs DescribeInstances\n  ecctl call --schema ecs DescribeInstances --generate-request\n  ecctl call ecs DescribeInstances --region cn-hangzhou --request '{\"PageSize\":10}'\n  ecctl call ecs DescribeInstances --region cn-hangzhou --PageSize 10\n  ecctl call cs InstallClusterAddons --request @install-addons.json"},
		&i18n.Message{ID: "CommandExample.ecctl.configure", Other: "  ecctl configure --mode OAuth --profile production\n  ecctl configure get\n  ecctl configure set region cn-hangzhou\n  ecctl configure use production"},
		&i18n.Message{ID: "CommandExample.ecctl.configure.get", Other: "  ecctl configure get\n  ecctl configure get region\n  ecctl configure get access-key-secret --show-secret"},
		&i18n.Message{ID: "CommandExample.ecctl.configure.set", Other: "  ecctl configure set region cn-hangzhou\n  ecctl configure set access-key-id <value>\n  ecctl configure set lang zh-CN\n  ecctl configure set output text"},
		&i18n.Message{ID: "CommandExample.ecctl.configure.list", Other: "  ecctl configure list\n  ecctl configure list --show-secret"},
		&i18n.Message{ID: "CommandExample.ecctl.configure.use", Other: "  ecctl configure use default\n  ecctl configure use production\n  ecctl --profile prod configure get"},
		&i18n.Message{ID: "CommandExample.ecctl.examples", Other: "  ecctl examples\n  ecctl examples ecs\n  ecctl examples ecs.instance\n  ecctl examples ecs.instance.create\n  ecctl examples --all"},
		&i18n.Message{ID: "CommandLong.ecctl.configure.set", Other: "支持的设置项: {{.Keys}}"},
		&i18n.Message{ID: "OAuthAuthorizationPrompt", Other: "请在浏览器中打开以下地址，授权 ecctl："},
		&i18n.Message{ID: "OAuthAuthorizationSuccessPage", Other: "已收到授权，请返回终端等待登录完成。"},
		&i18n.Message{ID: "OAuthAccountConfirmationPrompt", Other: "OAuth 返回账号 {{.AccountID}}（{{.IdentityType}}）。请输入完整账号 ID 进行确认："},
		&i18n.Message{ID: "CommandLong.ecctl.examples", Other: "打印 ecctl 主题的调用示例。\n\n主题格式：\n  <product>                            列出产品级示例\n  <product>.<resource>                 列出资源级示例\n  <product>.<resource>.<action>        列出动作级示例\n\n不传主题时，仅列出产品级主题并提示如何下钻；传 --all 列出全部主题（供补全/索引工具使用）。\nAgent 建议按主题逐层下钻，避免一次拉全量。"},
		&i18n.Message{ID: "ExamplesDrillDownHint", Other: "执行 `ecctl examples <topic>` 查看具体的调用示例。主题格式：<product> | <product>.<resource> | <product>.<resource>.<action>。使用 --all 列出全部主题。"},
		&i18n.Message{ID: "UnknownTopic", Other: "主题不存在或没有示例"},
		&i18n.Message{ID: "HelpUsage", Other: "用法"},
		&i18n.Message{ID: "HelpExamples", Other: "示例"},
		&i18n.Message{ID: "HelpAvailableCommands", Other: "可用命令"},
		&i18n.Message{ID: "HelpOtherCommands", Other: "其他命令"},
		&i18n.Message{ID: "HelpResourceFlags", Other: "资源参数"},
		&i18n.Message{ID: "HelpCommandFlags", Other: "参数"},
		&i18n.Message{ID: "HelpGlobalFlags", Other: "全局参数"},
		&i18n.Message{ID: "HelpFilterableFields", Other: "可过滤字段"},
		&i18n.Message{ID: "HelpOtherHelpTopics", Other: "其他帮助主题"},
		&i18n.Message{ID: "HelpUseCommandHelp", Other: "使用 \"{{.CommandPath}} [command] --help\" 查看命令的更多信息。"},
		&i18n.Message{ID: "HelpSchemaHint", Other: "Schema:\n  ecctl schema {{.Action}}\n  ecctl schema {{.Action}} --full"},
		&i18n.Message{ID: "HelpFlagHelp", Other: "显示此命令的帮助"},
		&i18n.Message{ID: "HelpRequiredLegend", Other: "（* 必填）"},
		&i18n.Message{ID: "HelpDefaultQuoted", Other: "(默认 \"{{.Value}}\")"},
		&i18n.Message{ID: "HelpDefaultValue", Other: "(默认 {{.Value}})"},
		&i18n.Message{ID: "HelpMaxValue", Other: "（最大值：{{.Value}}）"},
		&i18n.Message{ID: "InputStyleInlineObject", Other: "内联 key=value、JSON 对象或 @file"},
		&i18n.Message{ID: "InputStyleObject", Other: "JSON 对象或 @file"},
		&i18n.Message{ID: "InputStyleSeparator", Other: " 或 "},
		&i18n.Message{ID: "InputStyleSignedValue", Other: "+值表示分配，-值表示回收"},
		&i18n.Message{ID: "CommandGroup.cloud_products", Other: "云产品命令:"},
		&i18n.Message{ID: "CommandGroup.tools", Other: "辅助命令:"},
		&i18n.Message{ID: "CommandGroup.resource_operations", Other: "资源操作:"},
		&i18n.Message{ID: "CommandGroup.resource_types", Other: "资源类型:"},
		&i18n.Message{ID: "CommandShort.completion", Other: "配置 shell 自动补全"},
		&i18n.Message{ID: "CommandShort.help", Other: "显示命令帮助"},
		&i18n.Message{ID: "CommandShort.ecctl", Other: "Agent 优先的弹性计算控制器"},
		&i18n.Message{ID: "CommandShort.ecctl.completion", Other: "配置 shell 自动补全"},
		&i18n.Message{ID: "CommandShort.ecctl.completion.bash", Other: "生成 bash 自动补全脚本"},
		&i18n.Message{ID: "CommandShort.ecctl.completion.fish", Other: "生成 fish 自动补全脚本"},
		&i18n.Message{ID: "CommandShort.ecctl.completion.powershell", Other: "生成 powershell 自动补全脚本"},
		&i18n.Message{ID: "CommandShort.ecctl.completion.zsh", Other: "安装 zsh 自动补全"},
		&i18n.Message{ID: "CommandLong.ecctl.completion", Other: "配置 shell 自动补全。\n\n执行 ecctl completion zsh 会自动保存补全脚本并配置 .zshrc 加载。设置了 ZDOTDIR 时使用该目录，否则使用用户主目录。重复安装会更新已有配置，不会重复追加。安装后打开新的 zsh 终端，或执行结果中的 source 命令，在当前终端启用补全。\n\nbash、fish 和 powershell 子命令生成补全脚本，加载方式请查看各子命令帮助。"},
		&i18n.Message{ID: "CommandLong.ecctl.completion.zsh", Other: "安装 zsh 自动补全：将脚本保存到 .zfunc/_ecctl，并在 .zshrc 中添加受管理的加载配置段。设置了 ZDOTDIR 时，这两个路径位于该目录下，否则位于用户主目录下。保留已有 shell 设置和文件权限。重复执行会更新脚本和加载配置，不会重复追加。\n\n当前终端仍需加载脚本：打开新的 zsh 终端，或执行安装结果中的 source 命令。脚本会在需要时初始化 zsh 补全系统。\n\n使用 --no-descriptions 可安装不含候选项描述的补全脚本。"},
		&i18n.Message{ID: "CommandExample.ecctl.completion.zsh", Other: "  ecctl completion zsh\n  ecctl completion zsh --no-descriptions"},
		&i18n.Message{ID: "CompletionInstalled", Other: "已安装 zsh 自动补全。"},
		&i18n.Message{ID: "CompletionAlreadyInstalled", Other: "zsh 自动补全已安装，无需修改。"},
		&i18n.Message{ID: "CompletionInstructions", Other: "打开新的 zsh 终端会自动加载补全。要在当前终端启用，请执行：{{.Command}}"},
		&i18n.Message{ID: "CompletionInstallFailed", Other: "无法安装 zsh 自动补全"},
		&i18n.Message{ID: "SuggestionCompletionInstall", Other: "检查错误中的路径和文件权限；如果 ZDOTDIR 已设置但为空，请执行 unset ZDOTDIR 以使用用户主目录；如果 .zshrc 中的 ecctl 补全配置段不完整，请修复起止标记后重新执行 ecctl completion zsh。"},
		&i18n.Message{ID: "CommandShort.ecctl.call", Other: "调用阿里云 OpenAPI 操作"},
		&i18n.Message{ID: "CommandShort.ecctl.capabilities", Other: "描述机器可读的 CLI 能力"},
		&i18n.Message{ID: "CommandShort.ecctl.configure", Other: "管理 ecctl 配置"},
		&i18n.Message{ID: "CommandShort.ecctl.configure.get", Other: "打印当前配置"},
		&i18n.Message{ID: "CommandShort.ecctl.configure.list", Other: "列出支持的配置项"},
		&i18n.Message{ID: "CommandShort.ecctl.configure.set", Other: "设置配置值"},
		&i18n.Message{ID: "CommandShort.ecctl.configure.use", Other: "切换当前配置档案"},
		&i18n.Message{ID: "CommandShort.ecctl.examples", Other: "列举产品/资源/动作的 CLI 调用示例"},
		&i18n.Message{ID: "CommandShort.ecctl.help", Other: "显示命令帮助"},
		&i18n.Message{ID: "CommandShort.ecctl.schema", Other: "查看产品命令 Schema"},
		&i18n.Message{ID: "CommandShort.ecctl.update", Other: "检查并安装 ecctl 更新"},
		&i18n.Message{ID: "CommandExample.ecctl.update", Other: "  ecctl update --check\n  ecctl update\n  ecctl update 0.2.0\n  ecctl update --force"},
		&i18n.Message{ID: "UpdateFailureWithReason", Other: "ecctl 更新失败：{{.Reason}}"},
		&i18n.Message{ID: "UpdateFailed", Other: "ecctl 更新失败"},
		&i18n.Message{ID: "SuggestionUpdateFailed", Other: "执行 `ecctl update --check`，并检查网络连接和安装目录权限。"},
		&i18n.Message{ID: "UpdateUnavailable", Other: "ecctl 更新源暂时不可用"},
		&i18n.Message{ID: "UpdateIntegrityFailed", Other: "ecctl 更新完整性校验失败"},
		&i18n.Message{ID: "UpdateInvalidTarget", Other: "请求的 ecctl 版本不适用于当前安装"},
		&i18n.Message{ID: "UpdatePermissionDenied", Other: "ecctl 没有更新当前安装所需的权限"},
		&i18n.Message{ID: "UpdateBusy", Other: "另一个 ecctl 更新仍在进行"},
		&i18n.Message{ID: "UpdateTimeout", Other: "ecctl 更新超时"},
		&i18n.Message{ID: "UpdateCanceled", Other: "ecctl 更新已取消"},
		&i18n.Message{ID: "UpdateInstallFailed", Other: "无法安装 ecctl 更新"},
		&i18n.Message{ID: "SuggestionUpdateUnavailable", Other: "请稍后重试，并检查到阿里云 OSS 和 GitHub Releases 的网络连接。"},
		&i18n.Message{ID: "SuggestionUpdateIntegrityFailed", Other: "不要绕过校验；请稍后重试，如持续失败请反馈 detail 中的诊断信息。"},
		&i18n.Message{ID: "SuggestionUpdateInvalidTarget", Other: "执行 `ecctl update --check`，使用有效的语义化版本；仅在明确需要重装或降级时使用 `--force`。"},
		&i18n.Message{ID: "SuggestionUpdatePermissionDenied", Other: "请检查安装目录写权限；如果由 Homebrew 安装，请修复 Homebrew 安装后重试。"},
		&i18n.Message{ID: "SuggestionUpdateBusy", Other: "请关闭其他 ecctl 进程，等待待处理更新结束后重试。"},
		&i18n.Message{ID: "SuggestionUpdateTimeout", Other: "请在网络稳定后重试；本次更新没有执行未经校验的安装变更。"},
		&i18n.Message{ID: "SuggestionUpdateCanceled", Other: "准备好继续时，请重新执行 `ecctl update`。"},
		&i18n.Message{ID: "SuggestionUpdateInstallFailed", Other: "请查看 detail 中的诊断信息，修复安装问题后重新执行 `ecctl update`。"},
		&i18n.Message{ID: "UpdateAvailableNotice", Other: "ecctl {{.LatestVersion}} 已发布（当前版本：{{.CurrentVersion}}）。执行 `ecctl update` 更新。"},
		&i18n.Message{ID: "FlagUsage.AlibabaCloudRegion", Other: "阿里云地域"},
		&i18n.Message{ID: "FlagUsage.EcctlConfigPath", Other: "ecctl 配置文件路径"},
		&i18n.Message{ID: "FlagUsage.AuthenticationMode", Other: "认证模式（支持：OAuth）"},
		&i18n.Message{ID: "FlagUsage.ExpectedAccountID", Other: "预期的 16 位阿里云账号 ID"},
		&i18n.Message{ID: "FlagUsage.ConfigurationProfile", Other: "配置档案"},
		&i18n.Message{ID: "FlagUsage.DefaultRegion", Other: "默认地域"},
		&i18n.Message{ID: "FlagUsage.DisableCompletionDescriptions", Other: "禁用补全描述"},
		&i18n.Message{ID: "FlagUsage.DisableColor", Other: "禁用人类可读输出中的颜色"},
		&i18n.Message{ID: "FlagUsage.ForceJSON", Other: "强制 JSON 输出"},
		&i18n.Message{ID: "FlagUsage.AgentEnvelope", Other: "使用 Agent envelope 包装 JSON 输出"},
		&i18n.Message{ID: "FlagUsage.FilterProductsOrAPIs", Other: "按关键词过滤产品或 API"},
		&i18n.Message{ID: "FlagUsage.GenerateOpenAPIRequest", Other: "根据 --schema 生成请求 JSON 模板"},
		&i18n.Message{ID: "FlagUsage.InspectOpenAPISchema", Other: "查看 OpenAPI 接口 schema"},
		&i18n.Message{ID: "FlagUsage.ListSupported", Other: "列出支持的产品或资源"},
		&i18n.Message{ID: "FlagUsage.ListSchemasForProduct", Other: "列出指定产品的 schema"},
		&i18n.Message{ID: "FlagUsage.SchemaBrief", Other: "仅显示必填和常用参数"},
		&i18n.Message{ID: "FlagUsage.SchemaFull", Other: "显示所有 schema 可见参数"},
		&i18n.Message{ID: "FlagUsage.ListSupportedProductsOrAPIs", Other: "列出支持的产品或 API"},
		&i18n.Message{ID: "FlagUsage.LimitProductsOrAPIs", Other: "最多返回的产品或 API 数量"},
		&i18n.Message{ID: "FlagUsage.ListAllExamples", Other: "列出全部产品/资源/动作主题（默认仅列出产品）"},
		&i18n.Message{ID: "FlagUsage.DisplayLanguage", Other: "显示语言（支持：en, zh-CN）"},
		&i18n.Message{ID: "FlagUsage.OpenAPIRequest", Other: "请求 JSON 对象，或包含 JSON 对象的 @file"},
		&i18n.Message{ID: "FlagUsage.OutputMode", Other: "输出模式（json, text）"},
		&i18n.Message{ID: "FlagUsage.OAuthSiteType", Other: "OAuth 站点类型（CN 或 INTL；默认 CN）"},
		&i18n.Message{ID: "FlagUsage.OAuthManual", Other: "输出一次性 OAuth 地址，不自动打开浏览器"},
		&i18n.Message{ID: "FlagUsage.OpenAPIParameter", Other: "OpenAPI 参数 {{.Name}}"},
		&i18n.Message{ID: "FlagUsage.ResourceFields", Other: "要包含的资源字段，使用逗号分隔"},
		&i18n.Message{ID: "FlagUsage.ShowSensitive", Other: "显示敏感配置值"},
		&i18n.Message{ID: "FlagUsage.SkipRegionVerification", Other: "跳过通过阿里云 Location 服务对地域的在线校验"},
		&i18n.Message{ID: "FlagUsage.Version", Other: "显示 ecctl 版本"},
		&i18n.Message{ID: "FlagUsage.CheckUpdateOnly", Other: "仅检查更新，不执行安装"},
		&i18n.Message{ID: "FlagUsage.ForceUpdate", Other: "重新安装目标版本，或允许降级"},
		&i18n.Message{ID: "InvalidFields", Other: "字段裁剪参数无效"},
		&i18n.Message{ID: "UnknownAction", Other: "动作不受支持"},
		&i18n.Message{ID: "UnknownCommand", Other: "命令不受支持"},
		&i18n.Message{ID: "UnknownConfigKey", Other: "配置项不受支持"},
		&i18n.Message{ID: "UnknownOperation", Other: "操作不受支持"},
		&i18n.Message{ID: "UnknownProbe", Other: "probe 未配置"},
		&i18n.Message{ID: "UnknownProduct", Other: "产品不受支持"},
		&i18n.Message{ID: "UnknownSchema", Other: "schema 不受支持"},
		&i18n.Message{ID: "UnknownTransition", Other: "transition 未配置"},
		&i18n.Message{ID: "UnknownWaiter", Other: "waiter 未配置"},
		&i18n.Message{ID: "SuggestionInvalidDryRunAmount", Other: "请改用 --amount 1 和 --min-amount 1 验证该实例配置。"},
		&i18n.Message{ID: "UnsupportedAction", Other: "动作不受支持"},
		&i18n.Message{ID: "UnsupportedEmit", Other: "emit 映射不受支持"},
		&i18n.Message{ID: "UnsupportedOperation", Other: "操作不受支持"},
		&i18n.Message{ID: "UnsupportedOSSParameter", Other: "OSS 调用不支持该参数"},
		&i18n.Message{ID: "UnsupportedOutputMode", Other: "输出模式不受支持"},
		&i18n.Message{ID: "UnsupportedProduct", Other: "产品不受支持"},
		&i18n.Message{ID: "UnsupportedRuleSelector", Other: "规则选择器不受支持"},
		&i18n.Message{ID: "WaitTimeout", Other: "等待超时"},
	)
	addRegisteredMessages(bundle, specs)
	return &Localizer{localizer: i18n.NewLocalizer(bundle, tag, "en"), language: tag}
}

func addRegisteredMessages(bundle *i18n.Bundle, specs map[string]map[string]string) {
	for id, text := range specs {
		for tag, value := range text {
			if value == "" {
				continue
			}
			addRegisteredMessage(bundle, tag, id, value)
			if resolved := supportedLanguage(tag); resolved != "" && resolved != tag {
				addRegisteredMessage(bundle, resolved, id, value)
			}
		}
	}
}

func addRegisteredMessage(bundle *i18n.Bundle, tag string, id string, value string) {
	parsed, err := language.Parse(strings.ReplaceAll(tag, "_", "-"))
	if err != nil {
		return
	}
	bundle.AddMessages(parsed, &i18n.Message{ID: id, Other: value})
}

func copyRegisteredMessages(source map[string]map[string]string) map[string]map[string]string {
	copied := make(map[string]map[string]string, len(source))
	for id, text := range source {
		copied[id] = copyText(text)
	}
	return copied
}

func copyText(source map[string]string) map[string]string {
	copied := make(map[string]string, len(source))
	for key, value := range source {
		copied[key] = value
	}
	return copied
}

func ResolveLanguage(explicit string, getenv func(string) string) string {
	if lang := supportedLanguage(explicit); lang != "" {
		return lang
	}
	if explicit != "" {
		return "en"
	}
	if getenv != nil {
		for _, name := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
			value := getenv(name)
			if value == "" {
				continue
			}
			if lang := supportedLanguage(value); lang != "" {
				return lang
			}
			return "en"
		}
	}
	return "en"
}

func supportedLanguage(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	if idx := strings.IndexAny(value, ".@"); idx >= 0 {
		value = value[:idx]
	}
	value = strings.ToLower(strings.ReplaceAll(value, "_", "-"))
	switch {
	case value == "c" || value == "posix":
		return "en"
	case value == "en" || strings.HasPrefix(value, "en-"):
		return "en"
	case value == "zh" || strings.HasPrefix(value, "zh-"):
		return "zh-Hans"
	default:
		return ""
	}
}

func (l *Localizer) Message(id string) string {
	return l.MessageData(id, nil)
}

func (l *Localizer) MessageOrDefault(id string, fallback string) string {
	message := l.Message(id)
	if message == "" || message == id {
		return fallback
	}
	return message
}

func (l *Localizer) CommandShort(path string, fallback string) string {
	return l.MessageOrDefault("CommandShort."+messageKey(path), fallback)
}

func (l *Localizer) CommandExample(path string, fallback string) string {
	return l.MessageOrDefault("CommandExample."+messageKey(path), fallback)
}

func (l *Localizer) CommandLongData(path string, fallback string, data map[string]any) string {
	id := "CommandLong." + messageKey(path)
	message := l.MessageData(id, data)
	if message == "" || message == id {
		return fallback
	}
	return message
}

func (l *Localizer) CommandGroupTitle(id string, fallback string) string {
	return l.MessageOrDefault("CommandGroup."+messageKey(id), fallback)
}

func (l *Localizer) FlagUsage(usage string) string {
	id := flagUsageMessages[usage]
	if id == "" {
		return usage
	}
	return l.MessageOrDefault(id, usage)
}

func (l *Localizer) ShouldLocalizeHelp() bool {
	return l.language != "en"
}

func (l *Localizer) ErrorPayload(payload ecerrors.ErrorPayload, hasActions bool) ecerrors.ErrorPayload {
	if payload.Suggestion == "" {
		payload.Suggestion = l.ErrorSuggestion(payload.Code)
	}
	if payload.SuggestedAction == "" {
		payload.SuggestedAction = payload.Suggestion
	}
	if payload.Code == "CloudAPIError" && hasActions {
		payload.Message = l.Message("CloudAPIErrorWithActions")
		return payload
	}
	if payload.Code == "CloudAPIError" {
		return payload
	}
	if payload.Code == "WaitFailed" && payload.CurrentState != "" && payload.Message == NewLocalizer("en").MessageData("VolumeInitialWaitFailed", map[string]any{"State": payload.CurrentState}) {
		payload.Message = l.MessageData("VolumeInitialWaitFailed", map[string]any{"State": payload.CurrentState})
		return payload
	}
	if payload.Code == "RepositoryNotEmpty" && payload.Field != "" {
		payload.Message = l.MessageData("RepositoryNotEmpty", map[string]any{"RepoId": payload.Field})
		return payload
	}
	if payload.Code == "ChartTypeIncompatibleField" && payload.Field != "" {
		payload.Message = l.MessageData("ChartTypeIncompatibleField", map[string]any{"Field": payload.Field})
		return payload
	}
	if payload.Code == "InvalidRuleType" && payload.Field != "" {
		payload.Message = l.MessageData("InvalidRuleType", map[string]any{"RuleType": payload.Field})
		return payload
	}
	if (payload.Code == "RuleTypeFieldMismatch" || payload.Code == "RuleTypeFilterMismatch") && payload.Field != "" {
		payload.Message = l.MessageData(payload.Code, map[string]any{"Field": payload.Field, "RuleType": payload.Detail})
		return payload
	}
	if (payload.Code == "InvalidEventRecordFilter" || payload.Code == "InvalidEventRecordPagination") && payload.Field != "" {
		payload.Message = l.MessageData(payload.Code, map[string]any{"Field": payload.Field})
		return payload
	}
	// API-shaped input errors carry a catalog message ID and a separate path.
	if payload.Code == "InvalidParameter" && payload.Kind == string(ecerrors.CategoryClient) && payload.Field != "" {
		switch payload.Message {
		case "APIJSONSchemaMismatch", "APIJSONUnsupportedMember", "APIJSONUnambiguousObjectRequired":
			payload.Message = l.MessageData(payload.Message, map[string]any{"Path": payload.Field})
			return payload
		}
	}
	if !l.ShouldLocalizeHelp() {
		return payload
	}
	// Preserve provider-specific messages that share a stable generic error code.
	for _, id := range []string{"UnsupportedACSOperation", "InvalidSandboxResponse", "TeamNotFound", "QuotaNotFound", "TemplateCacheNotFound", "FCTemplateNotFound", "VolumeNotFound", "ApiKeyNotFound", "InvalidNativeFCTemplateResponse", "ACRPrivateLinkEndpointEmptyUnverified"} {
		if payload.Message == NewLocalizer("en").Message(id) {
			payload.Message = l.Message(id)
			return payload
		}
	}
	if payload.Code == "NotFound" {
		payload.Message = l.NotFoundMessage(payload.Message)
		return payload
	}
	message := l.Message(payload.Code)
	if message == payload.Code {
		return payload
	}
	if payload.Code == "MissingParameter" {
		if names := missingParameterNames(payload.Message); len(names) > 0 {
			message += ": " + strings.Join(names, ", ")
		}
	}
	payload.Message = message
	return payload
}

func (l *Localizer) ErrorSuggestion(code string) string {
	messageID := map[string]string{
		"CredentialAccountMismatch":          "SuggestionCredentialAccountMismatch",
		"DeleteOptionCleanupFailed":          "SuggestionDeleteOptionCleanupFailed",
		"CredentialReauthenticationRequired": "SuggestionCredentialReauthenticationRequired",
		"CredentialIdentityChanged":          "SuggestionCredentialIdentityChanged",
		"CredentialStatePersistenceFailed":   "SuggestionCredentialStatePersistenceFailed",
		"CredentialSourceDisabled":           "SuggestionCredentialSourceDisabled",
		"UnsafeCredentialDebug":              "SuggestionUnsafeCredentialDebug",
		"InvalidDryRunAmount":                "SuggestionInvalidDryRunAmount",
		"MissingParameter":                   "SuggestionMissingParameter",
		"MissingRegion":                      "SuggestionMissingRegion",
		"OSSUtilAPIUnavailable":              "SuggestionOSSUtilAPIUnavailable",
		"OSSUtilUnavailable":                 "SuggestionOSSUtilUnavailable",
		"OSSUtilVersionUnsupported":          "SuggestionOSSUtilVersionUnsupported",
		"OAuthPersistenceUncertain":          "SuggestionOAuthPersistenceUncertain",
		"UnknownCommand":                     "SuggestionUnknownCommand",
		"UnknownConfigKey":                   "SuggestionUnknownConfigKey",
		"UnknownSchema":                      "SuggestionUnknownSchema",
		"UnknownTopic":                       "SuggestionUnknownTopic",
		"UnsupportedOutputMode":              "SuggestionUnsupportedOutputMode",
		"UpdateFailed":                       "SuggestionUpdateFailed",
		"UpdateUnavailable":                  "SuggestionUpdateUnavailable",
		"UpdateIntegrityFailed":              "SuggestionUpdateIntegrityFailed",
		"UpdateInvalidTarget":                "SuggestionUpdateInvalidTarget",
		"UpdatePermissionDenied":             "SuggestionUpdatePermissionDenied",
		"UpdateBusy":                         "SuggestionUpdateBusy",
		"UpdateTimeout":                      "SuggestionUpdateTimeout",
		"UpdateCanceled":                     "SuggestionUpdateCanceled",
		"UpdateInstallFailed":                "SuggestionUpdateInstallFailed",
	}[code]
	if messageID == "" {
		return ""
	}
	message := l.Message(messageID)
	if message == messageID {
		return ""
	}
	return message
}

func (l *Localizer) MessageData(id string, data map[string]any) string {
	message, err := l.localizer.Localize(&i18n.LocalizeConfig{MessageID: id})
	if data != nil {
		message, err = l.localizer.Localize(&i18n.LocalizeConfig{MessageID: id, TemplateData: data})
	}
	if err != nil {
		return id
	}
	return message
}

func (l *Localizer) NotFoundMessage(message string) string {
	resource, ok := strings.CutSuffix(message, " not found")
	if ok && resource != "" && resource != "resource" {
		return l.MessageData("NotFoundWithResource", map[string]any{"Resource": resource})
	}
	return l.Message("NotFound")
}

func missingParameterNames(message string) []string {
	fields := strings.FieldsFunc(message, func(r rune) bool {
		return r == ' ' || r == ',' || r == ':'
	})
	names := make([]string, 0, len(fields))
	for _, field := range fields {
		if strings.HasPrefix(field, "--") || (strings.HasPrefix(field, "<") && strings.HasSuffix(field, ">")) {
			names = append(names, field)
		}
	}
	return names
}

func messageKey(value string) string {
	value = strings.ReplaceAll(value, "-", "_")
	return strings.Join(strings.Fields(value), ".")
}

var flagUsageMessages = map[string]string{
	"Alibaba Cloud region":                                                              "FlagUsage.AlibabaCloudRegion",
	"ecctl configuration file path":                                                     "FlagUsage.EcctlConfigPath",
	"authentication mode (supported: OAuth)":                                            "FlagUsage.AuthenticationMode",
	"expected 16-digit Alibaba Cloud account ID":                                        "FlagUsage.ExpectedAccountID",
	"configuration profile":                                                             "FlagUsage.ConfigurationProfile",
	"default region":                                                                    "FlagUsage.DefaultRegion",
	"disable completion descriptions":                                                   "FlagUsage.DisableCompletionDescriptions",
	"disable color in human output":                                                     "FlagUsage.DisableColor",
	"force JSON output":                                                                 "FlagUsage.ForceJSON",
	"wrap JSON output in the Agent envelope":                                            "FlagUsage.AgentEnvelope",
	"filter products or APIs by keyword":                                                "FlagUsage.FilterProductsOrAPIs",
	"generate a request JSON template from --schema":                                    "FlagUsage.GenerateOpenAPIRequest",
	"inspect an OpenAPI operation schema":                                               "FlagUsage.InspectOpenAPISchema",
	"list supported products or resources":                                              "FlagUsage.ListSupported",
	"list schemas for a product":                                                        "FlagUsage.ListSchemasForProduct",
	"show required and common parameters only":                                          "FlagUsage.SchemaBrief",
	"show all schema-visible parameters":                                                "FlagUsage.SchemaFull",
	"list supported products or APIs":                                                   "FlagUsage.ListSupportedProductsOrAPIs",
	"maximum products or APIs to return":                                                "FlagUsage.LimitProductsOrAPIs",
	"list every product/resource/action topic (default: products only)":                 "FlagUsage.ListAllExamples",
	"display language (supported: en, zh-CN)":                                           "FlagUsage.DisplayLanguage",
	"request JSON object or @file containing a JSON object":                             "FlagUsage.OpenAPIRequest",
	"output mode (json, text)":                                                          "FlagUsage.OutputMode",
	"OAuth site type (CN or INTL; default: CN)":                                         "FlagUsage.OAuthSiteType",
	"print the one-time OAuth URL instead of opening a browser":                         "FlagUsage.OAuthManual",
	"show sensitive config values":                                                      "FlagUsage.ShowSensitive",
	"skip online verification of the region against the Alibaba Cloud Location service": "FlagUsage.SkipRegionVerification",
	"version for ecctl":                                                                 "FlagUsage.Version",
	"check for an update without installing it":                                         "FlagUsage.CheckUpdateOnly",
	"reinstall the target version or allow a downgrade":                                 "FlagUsage.ForceUpdate",
}

func resetLocalizerCacheForTest() {
	localizerMu.Lock()
	defer localizerMu.Unlock()
	localizerCache = map[string]localizerCacheEntry{}
}

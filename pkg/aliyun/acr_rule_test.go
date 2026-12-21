package aliyun

import (
	"errors"
	"testing"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
)

func TestACRRuleAbsenceBusinessCodeNormalizesNotFound(t *testing.T) {
	cases := []struct {
		apiName string
		code    string
	}{
		{"GetScanRule", "SCAN_RULE_NOT_EXIST"},
		{"UpdateScanRule", "SCAN_RULE_NOT_EXIST"},
		{"DeleteScanRule", "SCAN_RULE_NOT_EXIST"},
		{"GetChain", "CHAIN_NOT_EXIST"},
		{"UpdateChain", "CHAIN_NOT_EXIST"},
		{"DeleteChain", "CHAIN_NOT_EXIST"},
		{"GetArtifactSubscriptionRule", "ARTIFACT_SUBSCRIPTION_RULE_NOT_EXIST"},
		{"UpdateArtifactSubscriptionRule", "ARTIFACT_SUBSCRIPTION_RULE_NOT_EXIST"},
		{"DeleteArtifactSubscriptionRule", "ARTIFACT_SUBSCRIPTION_RULE_NOT_EXIST"},
		{"GetArtifactLifecycleRule", "ARTIFACT_LIFECYCLE_RULE_NOT_EXIST"},
		{"UpdateArtifactLifecycleRule", "ARTIFACT_LIFECYCLE_RULE_NOT_EXIST"},
		{"DeleteArtifactLifecycleRule", "ARTIFACT_LIFECYCLE_RULE_NOT_EXIST"},
		{"GetStorageDomainRoutingRule", "InvalidInstanceStorageDomainRoutingRule.NotFound"},
		{"UpdateStorageDomainRoutingRule", "InvalidInstanceStorageDomainRoutingRule.NotFound"},
		{"DeleteStorageDomainRoutingRule", "InvalidInstanceStorageDomainRoutingRule.NotFound"},
	}
	for _, tc := range cases {
		t.Run(tc.apiName, func(t *testing.T) {
			caller := &OpenAPICaller{Product: "cr", Resource: "rule"}
			response := map[string]any{"Code": tc.code, "Message": "rule not exist", "RequestId": "req-243"}
			err := caller.resourceResponseError(&openAPIRequest{ApiName: tc.apiName}, response)
			var appErr *ecerrors.AppError
			if !errors.As(err, &appErr) {
				t.Fatalf("absence did not produce an app error: %v", err)
			}
			if appErr.Payload().Kind != string(ecerrors.CategoryNotFound) || appErr.Payload().Code != "NotFound" || appErr.ExitCode() != 4 {
				t.Fatalf("absence not normalized to NotFound: %+v", appErr.Payload())
			}
			action := ecerrors.ActionFromError(tc.apiName, err)
			if action.Code != tc.code || action.RequestID != "req-243" {
				t.Fatalf("raw provider evidence lost: %+v", action)
			}
		})
	}
}

func TestACRRuleBusinessErrorScopeAndPassthrough(t *testing.T) {
	cases := []struct {
		name     string
		product  string
		resource string
		apiName  string
		response map[string]any
		wantKind string
	}{
		{"create passthrough", "cr", "rule", "CreateScanRule", map[string]any{"Code": "SCAN_RULE_NOT_EXIST"}, string(ecerrors.CategoryService)},
		{"list passthrough", "cr", "rule", "ListScanRule", map[string]any{"Code": "SCAN_RULE_NOT_EXIST"}, string(ecerrors.CategoryService)},
		{"other failure code", "cr", "rule", "GetScanRule", map[string]any{"Code": "InternalError", "RequestId": "req-500"}, string(ecerrors.CategoryService)},
		{"cross family code not absence", "cr", "rule", "GetChain", map[string]any{"Code": "SCAN_RULE_NOT_EXIST"}, string(ecerrors.CategoryService)},
		{"subscription code not lifecycle absence", "cr", "rule", "GetArtifactLifecycleRule", map[string]any{"Code": "ARTIFACT_SUBSCRIPTION_RULE_NOT_EXIST"}, string(ecerrors.CategoryService)},
		{"lifecycle code not subscription absence", "cr", "rule", "GetArtifactSubscriptionRule", map[string]any{"Code": "ARTIFACT_LIFECYCLE_RULE_NOT_EXIST"}, string(ecerrors.CategoryService)},
		{"storage routing other code", "cr", "rule", "GetStorageDomainRoutingRule", map[string]any{"Code": "InternalError", "RequestId": "req-500"}, string(ecerrors.CategoryService)},
		{"storage routing create passthrough", "cr", "rule", "CreateStorageDomainRoutingRule", map[string]any{"Code": "InvalidInstanceStorageDomainRoutingRule.NotFound"}, string(ecerrors.CategoryService)},
		{"scan absence not storage routing absence", "cr", "rule", "GetScanRule", map[string]any{"Code": "InvalidInstanceStorageDomainRoutingRule.NotFound"}, string(ecerrors.CategoryService)},
		{"legacy generic code not absence", "cr", "rule", "GetArtifactSubscriptionRule", map[string]any{"Code": "RULE_NOT_EXIST"}, string(ecerrors.CategoryService)},
		{"capability code passthrough", "cr", "rule", "ListChain", map[string]any{"Code": "INSATNCE_UNSUPPORT_CAPABILITY"}, string(ecerrors.CategoryService)},
		{"source binding code passthrough", "cr", "rule", "CreateRepoBuildRule", map[string]any{"Code": "InvalidRepoId"}, string(ecerrors.CategoryService)},
		{"build absence derived not mapped", "cr", "rule", "DeleteRepoBuildRule", map[string]any{"Code": "RULE_NOT_EXIST"}, string(ecerrors.CategoryService)},
		{"namespace resource untouched", "cr", "namespace", "GetScanRule", map[string]any{"Code": "SCAN_RULE_NOT_EXIST"}, string(ecerrors.CategoryService)},
		{"other product untouched", "ecs", "rule", "GetScanRule", map[string]any{"Code": "SCAN_RULE_NOT_EXIST"}, string(ecerrors.CategoryService)},
		{"product code case", "CR", "rule", "GetScanRule", map[string]any{"Code": "SCAN_RULE_NOT_EXIST"}, string(ecerrors.CategoryNotFound)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			caller := &OpenAPICaller{Product: tc.product, Resource: tc.resource}
			err := caller.resourceResponseError(&openAPIRequest{ApiName: tc.apiName}, tc.response)
			var appErr *ecerrors.AppError
			if !errors.As(err, &appErr) || appErr.Payload().Kind != tc.wantKind {
				t.Fatalf("business error scope changed: %v", err)
			}
			if tc.wantKind == string(ecerrors.CategoryService) && appErr.Payload().Code != "CloudAPIError" {
				t.Fatalf("service passthrough code changed: %+v", appErr.Payload())
			}
		})
	}
	caller := &OpenAPICaller{Product: "cr", Resource: "rule"}
	for _, code := range []any{"", "success", 0, 200, "ok"} {
		if err := caller.resourceResponseError(&openAPIRequest{ApiName: "CreateScanRule"}, map[string]any{"Code": code}); err != nil {
			t.Fatalf("success business code rejected: %v", err)
		}
	}
}

func TestValidateACRRuleInputIDPrefix(t *testing.T) {
	cases := []struct {
		ruleType string
		good     string
		bad      string
	}{
		{"build", "crbr-1", "crw-1"},
		{"trigger", "crw-1", "crbr-1"},
		{"scan", "crscnr-1", "cralr-1"},
		{"chain", "chi-1", "crscnr-1"},
		{"subscription", "crasr-1", "cralr-1"},
		{"lifecycle", "cralr-1", "crasr-1"},
		{"sync", "crsr-1", "crbr-1"},
	}
	for _, tc := range cases {
		t.Run(tc.ruleType, func(t *testing.T) {
			input := map[string]any{"rule_type": tc.ruleType, "instance": "cri-1", "id": tc.good}
			if err := validateACRRuleInput("get", input); err != nil {
				t.Fatalf("valid prefix rejected: %v", err)
			}
			input["id"] = tc.bad
			err := validateACRRuleInput("get", input)
			var appErr *ecerrors.AppError
			if !errors.As(err, &appErr) || appErr.Payload().Code != "InvalidRuleID" {
				t.Fatalf("bad prefix err = %v, want InvalidRuleID", err)
			}
		})
	}
}

func TestValidateACRRuleInputFieldApplicability(t *testing.T) {
	cases := []struct {
		name     string
		ruleType string
		field    string
		value    any
	}{
		{"scan rejects sync_scope", "scan", "sync_scope", "REPO"},
		{"build rejects trigger_name", "build", "trigger_name", "t1"},
		{"trigger rejects push_type", "trigger", "push_type", "GIT_BRANCH"},
		{"lifecycle rejects repository", "lifecycle", "repository", "crr-1"},
		{"sync rejects scan_type", "sync", "scan_type", "VUL"},
		{"subscription rejects chain_config", "subscription", "chain_config", "{}"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			input := map[string]any{"rule_type": tc.ruleType, "instance": "cri-1", tc.field: tc.value}
			err := validateACRRuleInput("create", input)
			var appErr *ecerrors.AppError
			if !errors.As(err, &appErr) || appErr.Payload().Code != "RuleTypeFieldMismatch" {
				t.Fatalf("err = %v, want RuleTypeFieldMismatch", err)
			}
		})
	}
	if err := validateACRRuleInput("create", map[string]any{"rule_type": "build", "instance": "cri-1", "repository": "crr-1", "push_type": "GIT_BRANCH"}); err != nil {
		t.Fatalf("build repository must be allowed: %v", err)
	}
}

func TestValidateACRRuleInputTriggerTypeAndTag(t *testing.T) {
	if err := validateACRRuleInput("create", map[string]any{"rule_type": "scan", "instance": "cri-1", "trigger_type": "ALL"}); err == nil {
		t.Fatal("scan must reject trigger-style trigger_type ALL")
	}
	if err := validateACRRuleInput("create", map[string]any{"rule_type": "trigger", "instance": "cri-1", "trigger_type": "MANUAL"}); err == nil {
		t.Fatal("trigger must reject scan-style trigger_type MANUAL")
	}
	if err := validateACRRuleInput("create", map[string]any{"rule_type": "trigger", "instance": "cri-1", "trigger_type": "TAG_LIST"}); err == nil {
		t.Fatal("TAG_LIST without tag must be rejected")
	}
	if err := validateACRRuleInput("create", map[string]any{"rule_type": "trigger", "instance": "cri-1", "trigger_type": "TAG_LIST", "trigger_tag": "not-json"}); err == nil {
		t.Fatal("TAG_LIST with non-array tag must be rejected")
	}
	if err := validateACRRuleInput("create", map[string]any{"rule_type": "trigger", "instance": "cri-1", "trigger_type": "TAG_LIST", "trigger_tag": `["v1","v2"]`}); err != nil {
		t.Fatalf("TAG_LIST with array tag must be allowed: %v", err)
	}
	if err := validateACRRuleInput("create", map[string]any{"rule_type": "trigger", "instance": "cri-1", "trigger_type": "ALL"}); err != nil {
		t.Fatalf("ALL without tag must be allowed: %v", err)
	}
}

func TestValidateACRRuleInputTriggerPagination(t *testing.T) {
	if err := validateACRRuleInput("list", map[string]any{"rule_type": "trigger", "instance": "cri-1", "repository": "crr-1", "page": 1, "limit": 100}); err != nil {
		t.Fatalf("default trigger pagination must be allowed: %v", err)
	}
	if err := validateACRRuleInput("list", map[string]any{"rule_type": "trigger", "instance": "cri-1", "repository": "crr-1", "page": 2}); err == nil {
		t.Fatal("trigger list must reject non-default page")
	}
	if err := validateACRRuleInput("list", map[string]any{"rule_type": "trigger", "instance": "cri-1", "repository": "crr-1", "limit": 30}); err == nil {
		t.Fatal("trigger list must reject non-default limit")
	}
}

func TestValidateACRRuleInputUnknownType(t *testing.T) {
	err := validateACRRuleInput("get", map[string]any{"rule_type": "bogus", "instance": "cri-1"})
	var appErr *ecerrors.AppError
	if !errors.As(err, &appErr) || appErr.Payload().Code != "InvalidRuleType" {
		t.Fatalf("err = %v, want InvalidRuleType", err)
	}
}

func TestValidateACRRuleInputSkipsAbsentForeignValues(t *testing.T) {
	for _, value := range []any{nil, "", []string{}, []any{}} {
		input := map[string]any{"rule_type": "build", "instance": "cri-1", "trigger_name": value}
		if err := validateACRRuleInput("create", input); err != nil {
			t.Fatalf("absent value %#v must be skipped, got %v", value, err)
		}
	}
	for _, value := range []any{[]string{"t1"}, []any{"t1"}, 42} {
		input := map[string]any{"rule_type": "build", "instance": "cri-1", "trigger_name": value}
		err := validateACRRuleInput("create", input)
		var appErr *ecerrors.AppError
		if !errors.As(err, &appErr) || appErr.Payload().Code != "RuleTypeFieldMismatch" {
			t.Fatalf("present value %#v must be rejected, got %v", value, err)
		}
	}
}

func TestValidateACRRuleInputTriggerRegExpTag(t *testing.T) {
	err := validateACRRuleInput("create", map[string]any{
		"rule_type": "trigger", "instance": "cri-1", "trigger_type": "TAG_REG_EXP",
	})
	var appErr *ecerrors.AppError
	if !errors.As(err, &appErr) || appErr.Payload().Code != "InvalidTriggerTag" {
		t.Fatalf("err = %v, want InvalidTriggerTag", err)
	}
	if err := validateACRRuleInput("create", map[string]any{
		"rule_type": "trigger", "instance": "cri-1", "trigger_type": "TAG_REG_EXP", "trigger_tag": "v.*",
	}); err != nil {
		t.Fatalf("TAG_REG_EXP with tag must be allowed: %v", err)
	}
}

// storage-domain-routing has no verified ID prefix yet, so get/update/delete
// accept any non-empty rule ID and read back/clean up with the create-returned ID.
func TestValidateACRRuleInputStorageDomainRoutingAcceptsUnverifiedPrefix(t *testing.T) {
	for _, id := range []string{"crsdr-1", "crasr-1", "other-1"} {
		for _, action := range []string{"get", "update", "delete"} {
			input := map[string]any{"rule_type": "storage-domain-routing", "instance": "cri-1", "id": id}
			if err := validateACRRuleInput(action, input); err != nil {
				t.Fatalf("%s with id %q rejected: %v", action, id, err)
			}
		}
	}
	if err := validateACRRuleInput("create", map[string]any{
		"rule_type": "storage-domain-routing", "instance": "cri-1",
		"route": []any{map[string]any{"endpoint_type": "Internet", "instance_domain": "a", "storage_domain": "b"}},
	}); err != nil {
		t.Fatalf("create with route rejected: %v", err)
	}
	if err := validateACRRuleInput("update", map[string]any{
		"rule_type": "storage-domain-routing", "instance": "cri-1", "id": "crsdr-1",
		"route_changes": []string{"+endpoint-type=Internet,instance-domain=a,storage-domain=b"},
	}); err != nil {
		t.Fatalf("update with route_changes rejected: %v", err)
	}
	if err := validateACRRuleInput("create", map[string]any{
		"rule_type": "storage-domain-routing", "instance": "cri-1", "sync_scope": "REPO",
	}); err == nil {
		t.Fatal("storage-domain-routing must reject foreign fields")
	}
}

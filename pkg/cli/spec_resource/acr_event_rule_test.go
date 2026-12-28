package spec_resource

import (
	"strings"
	"testing"

	"github.com/aliyun/elastic-compute-control-cli/pkg/engine"
	"github.com/aliyun/elastic-compute-control-cli/pkg/spec"
)

func acrEventRuleCaller(t *testing.T, fake *fakeSpecCaller) func(args ...string) (string, string, int) {
	t.Helper()
	return withCaller(func(_ string, _ string, resource spec.ResourceSpec, _ string, _ func(string) string) (engine.Caller, error) {
		if resource.Product != "acr" || resource.Resource != "event-rule" || resource.Parent != "" || resource.APIProduct != "cr" {
			t.Fatalf("resource = %#v, want acr/event-rule with no parent and cr API product", resource)
		}
		return fake, nil
	})
}

func fakeACREventRuleNames(rules ...map[string]any) map[string]any {
	items := make([]any, 0, len(rules))
	for _, rule := range rules {
		items = append(items, rule)
	}
	return map[string]any{"RequestId": "req-list", "Code": "success", "IsSuccess": true, "RuleNames": items}
}

func fakeACREventRuleName(id, name string) map[string]any {
	return map[string]any{"RuleId": id, "RuleName": name}
}

func TestACREventRuleHelpExposesOperationsAndControls(t *testing.T) {
	t.Parallel()
	stdout, stderr, code := runCLI("acr", "event-rule", "--help")
	if code != 0 {
		t.Fatalf("event-rule help exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	for _, want := range []string{"list", "get", "update", "delete"} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("event-rule help missing %q:\n%s", want, stdout)
		}
	}
	if strings.Contains(stdout, "create") {
		t.Fatalf("event-rule must not expose create:\n%s", stdout)
	}
	stdout, stderr, code = runCLI("acr", "event-rule", "list", "--help")
	if code != 0 {
		t.Fatalf("list help exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	for _, want := range []string{"--records", "--filter", "--limit", "--page"} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("list help missing %q:\n%s", want, stdout)
		}
	}
	if strings.Contains(stdout, "--next-token") {
		t.Fatalf("list must not expose --next-token:\n%s", stdout)
	}
	stdout, stderr, code = runCLI("acr", "event-rule", "get", "--help")
	if code != 0 {
		t.Fatalf("get help exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	for _, want := range []string{"--with-records", "--limit", "--page"} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("get help missing %q:\n%s", want, stdout)
		}
	}
	stdout, stderr, code = runCLI("acr", "event-rule", "update", "--help")
	if code != 0 {
		t.Fatalf("update help exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	for _, want := range []string{"--rule-name", "--event-channel", "--event-type", "--event-scope", "--namespaces", "--repo-names", "--repo-tag-filter-pattern", "--event-config", "--no-wait", "--timeout"} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("update help missing %q:\n%s", want, stdout)
		}
	}
}

func TestACREventRuleClientValidationProducesNoCloudCall(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		args []string
		code string
	}{
		{"empty update", []string{"acr", "event-rule", "update", "crecr-1", "--instance", "cri-1"}, "MissingParameter"},
		{"namespace scope without namespaces", []string{"acr", "event-rule", "update", "crecr-1", "--instance", "cri-1", "--event-scope", "NAMESPACE"}, "MissingParameter"},
		{"repo scope without repo names", []string{"acr", "event-rule", "update", "crecr-1", "--instance", "cri-1", "--event-scope", "REPO", "--namespaces", "ns-1"}, "MissingParameter"},
		{"invalid event config json", []string{"acr", "event-rule", "update", "crecr-1", "--instance", "cri-1", "--event-config", `{"notifyMethod":"http",}`}, "InvalidEventConfig"},
		{"null event config", []string{"acr", "event-rule", "update", "crecr-1", "--instance", "cri-1", "--event-config", `null`}, "InvalidEventConfig"},
		{"array event config", []string{"acr", "event-rule", "update", "crecr-1", "--instance", "cri-1", "--event-config", `[{"notifyMethod":"http"}]`}, "InvalidEventConfig"},
		{"string event config", []string{"acr", "event-rule", "update", "crecr-1", "--instance", "cri-1", "--event-config", `"dingding"`}, "InvalidEventConfig"},
		{"number event config", []string{"acr", "event-rule", "update", "crecr-1", "--instance", "cri-1", "--event-config", `5`}, "InvalidEventConfig"},
		{"bool event config", []string{"acr", "event-rule", "update", "crecr-1", "--instance", "cri-1", "--event-config", `true`}, "InvalidEventConfig"},
		{"invalid notify method", []string{"acr", "event-rule", "update", "crecr-1", "--instance", "cri-1", "--event-config", `{"notifyMethod":"ftp"}`}, "InvalidEventNotifyMethod"},
		{"notify config not object", []string{"acr", "event-rule", "update", "crecr-1", "--instance", "cri-1", "--event-config", `{"notifyMethod":"http","notifyConfig":[]}`}, "InvalidEventConfigField"},
		{"list event-type filter without records", []string{"acr", "event-rule", "list", "--instance", "cri-1", "--filter", "event-type=cr:Artifact:BuildCompleted"}, "InvalidEventRecordFilter"},
		{"list rule-id filter without records", []string{"acr", "event-rule", "list", "--instance", "cri-1", "--filter", "rule-id=crecr-1"}, "InvalidEventRecordFilter"},
		{"list repo-namespace filter without records", []string{"acr", "event-rule", "list", "--instance", "cri-1", "--filter", "repo-namespace=ns-1"}, "InvalidEventRecordFilter"},
		{"list repo filter without records", []string{"acr", "event-rule", "list", "--instance", "cri-1", "--filter", "repo=repo-1"}, "InvalidEventRecordFilter"},
		{"get page without with-records", []string{"acr", "event-rule", "get", "crecr-1", "--instance", "cri-1", "--page", "2"}, "InvalidEventRecordPagination"},
		{"get limit without with-records", []string{"acr", "event-rule", "get", "crecr-1", "--instance", "cri-1", "--limit", "50"}, "InvalidEventRecordPagination"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fake := &fakeSpecCaller{}
			runCLI := acrEventRuleCaller(t, fake)
			args := append([]string{"--region", "cn-beijing"}, tc.args...)
			stdout, stderr, code := runCLI(args...)
			if code != 1 || errorCode(t, stdout) != tc.code || stderr != "" {
				t.Fatalf("validation exit %d code=%s stderr=%s stdout=%s", code, errorCode(t, stdout), stderr, stdout)
			}
			if len(fake.calls) != 0 {
				t.Fatalf("client validation reached provider: %#v", fake.calls)
			}
		})
	}
}

func TestACREventRuleGetDerivedAndRecordsView(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		fakeACREventRuleNames(fakeACREventRuleName("crecr-1", "target")),
		{
			"RequestId": "req-records", "Code": "success", "IsSuccess": true,
			"PageNo": 1, "PageSize": 100, "TotalCount": 1,
			"Records": []any{map[string]any{
				"RecordId": "crecrr-1", "RuleId": "crecr-1", "InstanceId": "cri-1", "RuleName": "target",
				"Namespace": "ns-1", "RepoName": "repo-1", "Tag": "v1", "EventType": "cr:Artifact:BuildCompleted",
				"EventChannel": "EVENT_BRIDGE", "EventNotifyId": "notify-1", "EventNotifyMethod": "dingding",
				"CreateTime": 1766000000000, "UpdateTime": 1766000001000,
			}},
		},
	}}
	runCLI := acrEventRuleCaller(t, fake)
	stdout, stderr, code := runCLI("acr", "event-rule", "get", "crecr-1", "--instance", "cri-1", "--with-records", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("get exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 2 || fake.calls[0].operation != "ListEventCenterRuleName" || fake.calls[1].operation != "ListEventCenterRecord" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	if fake.calls[1].request["RuleId"] != "crecr-1" || fake.calls[1].request["InstanceId"] != "cri-1" {
		t.Fatalf("history request must pin the rule: %#v", fake.calls[1].request)
	}
	doc := decodeObject(t, stdout)
	rule, _ := doc["event_rule"].(map[string]any)
	if rule == nil || rule["rule_id"] != "crecr-1" || rule["rule_name"] != "target" {
		t.Fatalf("event_rule = %#v; stdout=%s", rule, stdout)
	}
	records, _ := rule["records"].([]any)
	if len(records) != 1 {
		t.Fatalf("records = %#v", rule["records"])
	}
	record, _ := records[0].(map[string]any)
	if record["record_id"] != "crecrr-1" || record["create_time"] != float64(1766000000000) || record["event_notify_method"] != "dingding" {
		t.Fatalf("record = %#v", record)
	}
	if rule["records_total"] != float64(1) || rule["records_page"] != float64(1) || rule["records_page_size"] != float64(100) {
		t.Fatalf("history pagination = %#v", rule)
	}
}

func TestACREventRuleListRecordsFiltersAndPagination(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{
			"RequestId": "req-records", "Code": "success", "IsSuccess": true,
			"PageNo": 2, "PageSize": 1, "TotalCount": 3,
			"Records": []any{map[string]any{"RecordId": "crecrr-2", "RuleId": "crecr-1", "CreateTime": 1766000000000}},
		},
	}}
	runCLI := acrEventRuleCaller(t, fake)
	stdout, stderr, code := runCLI("acr", "event-rule", "list", "--instance", "cri-1", "--records",
		"--filter", "rule-id=crecr-1", "--filter", "event-type=cr:Artifact:BuildCompleted",
		"--filter", "repo-namespace=ns-1", "--filter", "repo=repo-1",
		"--page", "2", "--limit", "1", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("list records exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	request := fake.calls[0].request
	if request["PageNo"] != 2 || request["PageSize"] != 1 || request["RuleId"] != "crecr-1" ||
		request["EventType"] != "cr:Artifact:BuildCompleted" || request["RepoNamespaceName"] != "ns-1" || request["RepoName"] != "repo-1" {
		t.Fatalf("records request = %#v", request)
	}
	doc := decodeObject(t, stdout)
	records, _ := doc["event_records"].([]any)
	if len(records) != 1 {
		t.Fatalf("event_records = %#v; stdout=%s", doc["event_records"], stdout)
	}
	if doc["total"] != float64(3) {
		t.Fatalf("total = %#v", doc["total"])
	}
	pagination, _ := doc["pagination"].(map[string]any)
	if pagination["page"] != float64(2) || pagination["limit"] != float64(1) || pagination["returned"] != float64(1) || pagination["has_more"] != true {
		t.Fatalf("pagination = %#v", pagination)
	}
}

func TestACREventRuleGetPaginationModes(t *testing.T) {
	t.Parallel()
	t.Run("explicit defaults without records", func(t *testing.T) {
		fake := &fakeSpecCaller{responses: []map[string]any{
			fakeACREventRuleNames(fakeACREventRuleName("crecr-1", "target")),
		}}
		runCLI := acrEventRuleCaller(t, fake)
		stdout, stderr, code := runCLI("acr", "event-rule", "get", "crecr-1", "--instance", "cri-1",
			"--page", "1", "--limit", "100", "--region", "cn-beijing")
		if code != 0 {
			t.Fatalf("get exit %d stderr=%s stdout=%s", code, stderr, stdout)
		}
		if len(fake.calls) != 1 || fake.calls[0].operation != "ListEventCenterRuleName" {
			t.Fatalf("calls = %#v", fake.calls)
		}
	})
	t.Run("non-default pagination with records", func(t *testing.T) {
		fake := &fakeSpecCaller{responses: []map[string]any{
			fakeACREventRuleNames(fakeACREventRuleName("crecr-1", "target")),
			{
				"RequestId": "req-records", "Code": "success", "IsSuccess": true,
				"PageNo": 2, "PageSize": 1, "TotalCount": 3,
				"Records": []any{map[string]any{"RecordId": "crecrr-2", "RuleId": "crecr-1"}},
			},
		}}
		runCLI := acrEventRuleCaller(t, fake)
		stdout, stderr, code := runCLI("acr", "event-rule", "get", "crecr-1", "--instance", "cri-1",
			"--with-records", "--page", "2", "--limit", "1", "--region", "cn-beijing")
		if code != 0 {
			t.Fatalf("get exit %d stderr=%s stdout=%s", code, stderr, stdout)
		}
		if len(fake.calls) != 2 || fake.calls[1].operation != "ListEventCenterRecord" {
			t.Fatalf("calls = %#v", fake.calls)
		}
		if fake.calls[1].request["PageNo"] != 2 || fake.calls[1].request["PageSize"] != 1 {
			t.Fatalf("history request = %#v", fake.calls[1].request)
		}
		doc := decodeObject(t, stdout)
		rule, _ := doc["event_rule"].(map[string]any)
		if rule == nil || rule["records_page"] != float64(2) || rule["records_page_size"] != float64(1) {
			t.Fatalf("event_rule = %#v; stdout=%s", rule, stdout)
		}
	})
}

func TestACREventRuleUpdateReadbackKeepsCleanView(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-update", "Code": 200, "RuleId": "crecr-1"},
		fakeACREventRuleNames(fakeACREventRuleName("crecr-1", "renamed")),
		fakeACREventRuleNames(fakeACREventRuleName("crecr-1", "renamed")),
	}}
	runCLI := acrEventRuleCaller(t, fake)
	stdout, stderr, code := runCLI("acr", "event-rule", "update", "crecr-1", "--instance", "cri-1",
		"--rule-name", "renamed", "--event-type", "cr:Artifact:BuildCompleted", "--event-scope", "INSTANCE", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("update exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 3 || fake.calls[0].operation != "UpdateEventCenterRule" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	if fake.calls[0].request["RuleName"] != "renamed" || fake.calls[0].request["EventType"] != "cr:Artifact:BuildCompleted" || fake.calls[0].request["EventScope"] != "INSTANCE" {
		t.Fatalf("update request = %#v", fake.calls[0].request)
	}
	doc := decodeObject(t, stdout)
	rule, _ := doc["event_rule"].(map[string]any)
	if rule == nil || rule["rule_id"] != "crecr-1" || rule["rule_name"] != "renamed" {
		t.Fatalf("event_rule = %#v; stdout=%s", rule, stdout)
	}
	if len(rule) != 2 {
		t.Fatalf("update readback must stay the clean rule view: %#v", rule)
	}
}

func TestACREventRuleDeletePreflightAndAbsent(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		fakeACREventRuleNames(fakeACREventRuleName("crecr-1", "target")),
		{"RequestId": "req-del", "Code": "success", "IsSuccess": true},
		fakeACREventRuleNames(),
	}}
	runCLI := acrEventRuleCaller(t, fake)
	stdout, stderr, code := runCLI("acr", "event-rule", "delete", "crecr-1", "--instance", "cri-1", "--region", "cn-beijing")
	if code != 0 {
		t.Fatalf("delete exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	wantOps := []string{"ListEventCenterRuleName", "DeleteEventCenterRule", "ListEventCenterRuleName"}
	if len(fake.calls) != len(wantOps) {
		t.Fatalf("calls = %#v, want %#v", fake.calls, wantOps)
	}
	for index, op := range wantOps {
		if fake.calls[index].operation != op {
			t.Fatalf("calls = %#v, want %#v", fake.calls, wantOps)
		}
	}
	if _, ok := fake.calls[1].request["Force"]; ok {
		t.Fatalf("delete request leaked Force: %#v", fake.calls[1].request)
	}
	doc := decodeObject(t, stdout)
	if doc["deleted"] != true {
		t.Fatalf("deleted = %#v; stdout=%s", doc["deleted"], stdout)
	}
}

func TestACREventRulePairFlags(t *testing.T) {
	rule := fakeACREventRuleNames(fakeACREventRuleName("crecr-1", "original"))
	empty := fakeACREventRuleNames()
	eb := map[string]any{"Code": "Success", "Success": true, "RequestId": "req-eb", "Data": map[string]any{
		"RuleARN": "acs:eventbridge:cn-beijing:1234:eventbus/default/rule/original", "EventBusName": "default", "RuleName": "original", "CreatedTimestamp": float64(12345),
		"FilterPattern": `{"source":["acs.cr"],"type":["cr:Artifact:BuildCompleted"],"data":{"InstanceId":["cri-1"]}}`,
		"Targets":       []any{map[string]any{"Type": "acs.dingtalk", "Endpoint": "private-secret", "Id": "1"}},
	}}
	fake := &fakeSpecCaller{pinnedAccountID: "1234", responses: []map[string]any{rule, rule, eb}}
	run := acrEventRuleCaller(t, fake)
	out, stderr, code := run("acr", "event-rule", "get", "crecr-1", "--instance", "cri-1", "--with-eventbridge", "--region", "cn-beijing")
	if code != 0 || strings.Contains(out+stderr, "private-secret") {
		t.Fatalf("get snapshot %d %s %s", code, out, stderr)
	}
	view := decodeObject(t, out)["event_rule"].(map[string]any)
	if view["eventbridge_rule_name"] != "original" || len(view["eventbridge_fingerprint"].(string)) != 64 {
		t.Fatalf("snapshot incomplete %v", view)
	}
	base := []string{"acr", "event-rule", "delete", "crecr-1", "--instance", "cri-1", "--region", "cn-beijing"}
	extra := []string{"--cleanup-eventbridge", "--eventbridge-rule-name", "original", "--eventbridge-fingerprint", view["eventbridge_fingerprint"].(string)}
	for _, bad := range [][]string{extra[:1], extra[1:], append(extra, "--force"), append(extra, "--no-wait")} {
		fake.calls = nil
		if _, _, exit := run(append(base, bad...)...); exit == 0 || len(fake.calls) != 0 {
			t.Fatalf("unsafe flags %v exit %d calls=%v", bad, exit, fake.calls)
		}
	}
	listed := map[string]any{"RequestId": "eb-list", "Code": "Success", "Success": true, "Data": map[string]any{"Total": 1, "Rules": []any{eb["Data"]}}}
	gone := map[string]any{"RequestId": "eb-absent", "Code": "Success", "Success": true, "Data": map[string]any{"Total": 0, "Rules": []any{}}}
	fake.responses = []map[string]any{rule, listed, eb, rule, {"RequestId": "acr-del", "Code": "success"}, empty, empty, listed, eb, {"RequestId": "eb-del", "Code": "Success", "Success": true}, gone, empty}
	out, stderr, code = run(append(base, extra...)...)
	if code != 0 || strings.Contains(out+stderr, "private-secret") {
		t.Fatalf("delete pair %d %s %s", code, out, stderr)
	}
	doc := decodeObject(t, out)
	result := doc["event_rule"].(map[string]any)
	var called []string
	for _, a := range doc["actions"].([]any) {
		action := a.(map[string]any)
		if action["request_id"] != nil {
			called = append(called, action["action_name"].(string))
		}
	}
	names := strings.Join(called, ",")
	if !strings.Contains(names, "GetRule") || !strings.Contains(names, "DeleteEventCenterRule") || !strings.Contains(names, "DeleteRule,ListRules") || strings.Index(names, "GetRule") > strings.Index(names, "DeleteEventCenterRule") {
		t.Fatalf("incomplete API receipts: %s", names)
	}
	if doc["deleted"] != true || result["eventbridge_absent"] != true || result["acr_absent"] != true {
		t.Fatalf("missing receipt %s", out)
	}
}

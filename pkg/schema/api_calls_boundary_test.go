package schema

import (
	"reflect"
	"testing"

	"github.com/aliyun/elastic-compute-control-cli/pkg/spec"
)

func TestAPICallDescriptionsDoNotCacheAcrossUnavailableWorkflowSteps(t *testing.T) {
	resource := spec.ResourceSpec{Probes: map[string]spec.Probe{"read": {API: "ReadThing"}, "empty": {}}, Waiters: map[string]spec.Waiter{"wait": {Probe: "missing"}}}
	for _, step := range []spec.WorkflowStep{{Binding: "missing"}, {Wait: "missing"}, {Wait: "wait"}, {Probe: "missing"}, {Probe: "empty"}} {
		calls := operationAPICalls(resource, spec.Operation{Workflow: []spec.WorkflowStep{{Probe: "read"}, step, {Probe: "read"}}}, "en")
		if len(calls) != 2 || calls[1].Cached {
			t.Fatalf("unavailable workflow step retained API cache: %+v", calls)
		}
	}
	if calls := operationAPICalls(resource, spec.Operation{Call: spec.OperationCall{Probe: "read"}}, "en"); len(calls) != 1 || calls[0].API != "ReadThing" || calls[0].Phase != "readback" {
		t.Fatalf("single-probe readback trace=%+v", calls)
	}
	if calls := operationAPICalls(resource, spec.Operation{Call: spec.OperationCall{Probe: "missing"}}, "en"); len(calls) != 0 {
		t.Fatalf("missing probe invented API calls: %+v", calls)
	}
}

func TestHookWorkflowStepsDescribeRepeatedReadbackCallsAndBreakProbeCache(t *testing.T) {
	resource := spec.ResourceSpec{Probes: map[string]spec.Probe{"read": {API: "ReadThing"}}}
	hookStep := spec.WorkflowStep{
		Hook: "find_rule",
		When: `input.rule_type != ""`,
		APICalls: []spec.HookAPICall{
			{Hook: "find_rule", API: "ListRepoBuildRule", Phase: "readback", Condition: `input.rule_type == "build"`, Purpose: spec.LocalizedText{"en": "Locate the build rule."}},
			{Hook: "find_rule", API: "ListRepoTrigger", Phase: "readback", Condition: `input.rule_type == "trigger"`, Purpose: spec.LocalizedText{"en": "Locate the trigger."}},
		},
	}
	calls := operationAPICalls(resource, spec.Operation{Workflow: []spec.WorkflowStep{{Probe: "read"}, hookStep, {Probe: "read"}}}, "en")
	if len(calls) != 4 {
		t.Fatalf("hook api calls missing from trace: %+v", calls)
	}
	for index, want := range []struct{ api, condition string }{
		{"ListRepoBuildRule", `input.rule_type != "" && input.rule_type == "build"`},
		{"ListRepoTrigger", `input.rule_type != "" && input.rule_type == "trigger"`},
	} {
		call := calls[index+1]
		if call.API != want.api || call.Phase != "readback" || !call.Repeated || call.Cached {
			t.Fatalf("hook call %d = %+v", index, call)
		}
		if call.Condition != want.condition {
			t.Fatalf("hook call %d lost step condition: %+v", index, call)
		}
	}
	if calls[1].Purpose != "Locate the build rule." || calls[2].Purpose != "Locate the trigger." {
		t.Fatalf("hook purposes = %+v", calls[1:3])
	}
	if calls[3].Cached {
		t.Fatalf("probe after hook reused stale cache: %+v", calls[3])
	}
}

func TestProbeHookAPICallsDescribeDerivedFilterCalls(t *testing.T) {
	resource := spec.ResourceSpec{
		Probes: map[string]spec.Probe{"list": {
			API: "ListRepository",
			Hooks: spec.ProbeHooks{
				After:          []string{"filter_repositories_by_tag"},
				RecordAPICalls: true,
				APICalls: []spec.HookAPICall{{
					Hook:      "filter_repositories_by_tag",
					API:       "ListRepoTag",
					Phase:     "derive",
					Condition: `input.tag != ""`,
					Purpose: spec.LocalizedText{
						"en":    "Keep only repositories that hold the requested tag.",
						"zh-CN": "仅保留含有指定镜像版本的仓库。",
					},
				}},
			},
		}},
	}
	input := spec.OperationInput{Controls: spec.OperationFields{{Name: "filter"}}}
	filters := map[string]spec.Filter{"tag": {Target: "tag"}}
	operations := map[string]spec.Operation{
		"workflow": {Input: input, Filters: filters, Workflow: []spec.WorkflowStep{{Probe: "list", Many: true}}},
		"call":     {Input: input, Filters: filters, Call: spec.OperationCall{Probe: "list", Many: true}},
	}
	for name, operation := range operations {
		for _, tc := range []struct {
			lang        string
			purpose     string
			description string
		}{
			{"en", "Keep only repositories that hold the requested tag.", "When `--filter tag=` is specified."},
			{"zh-CN", "仅保留含有指定镜像版本的仓库。", "指定 `--filter tag=` 时"},
		} {
			calls := operationAPICalls(resource, operation, tc.lang)
			if len(calls) != 2 {
				t.Fatalf("%s/%s probe hook api calls missing from trace: %+v", name, tc.lang, calls)
			}
			if calls[0].API != "ListRepository" || calls[0].Phase != "readback" || calls[0].Condition != "" {
				t.Fatalf("%s/%s probe readback changed: %+v", name, tc.lang, calls[0])
			}
			derived := calls[1]
			if derived.API != "ListRepoTag" || derived.Phase != "derive" || !derived.Repeated || derived.Cached {
				t.Fatalf("%s/%s derived call = %+v", name, tc.lang, derived)
			}
			if derived.Condition != `input.tag != ""` || derived.ConditionDescription != tc.description {
				t.Fatalf("%s/%s derived condition = %+v, want %q", name, tc.lang, derived, tc.description)
			}
			if derived.Purpose != tc.purpose {
				t.Fatalf("%s/%s derived purpose = %q, want %q", name, tc.lang, derived.Purpose, tc.purpose)
			}
		}
	}
}

func TestAPIConditionsPreserveQuotedDisjunctionsAndDryRunAlternatives(t *testing.T) {
	for _, condition := range []string{`input.name == "escaped\" || still quoted"`, `input.name == 'escaped\' || still quoted'`} {
		if apiConditionHasTopLevelDisjunction(condition) {
			t.Fatalf("quoted disjunction grouped as executable expression: %s", condition)
		}
	}
	for _, expression := range []string{"context.id", "input.", "input.nested.id", "input.absent"} {
		if guaranteedAPISelectorInput(spec.Operation{}, expression) {
			t.Fatalf("optional selector assumed exhaustive: %s", expression)
		}
	}
	if !bindingRequestUsesDryRun([]any{map[string]any{"DryRun": "$.dry_run"}}) {
		t.Fatal("nested dry-run request not described")
	}
	if got := appendUniqueAPICondition([]string{"input.first"}, "input.first"); !reflect.DeepEqual(got, []string{"input.first"}) {
		t.Fatalf("duplicate condition=%v", got)
	}
	if got := dryRunStateAPICondition([]string{"input.first", "input.second"}, "input.other"); got != "!(input.dry_run && (input.first || input.second))" {
		t.Fatalf("alternative dry-run condition=%s", got)
	}
}

func TestProbeHookAPICallsAreNotDescribedWhenReadbackIsCached(t *testing.T) {
	resource := spec.ResourceSpec{
		Probes: map[string]spec.Probe{"state": {
			API: "DescribeThing",
			Hooks: spec.ProbeHooks{
				After:          []string{"derive_state"},
				RecordAPICalls: true,
				APICalls: []spec.HookAPICall{{
					Hook:    "derive_state",
					API:     "ListDerived",
					Phase:   "derive",
					Purpose: spec.LocalizedText{"en": "Derive state from related resources."},
				}},
			},
		}},
		Waiters: map[string]spec.Waiter{"ready": {Probe: "state"}},
	}
	operation := spec.Operation{Workflow: []spec.WorkflowStep{{Wait: "ready"}, {Probe: "state"}}}
	calls := operationAPICalls(resource, operation, "en")
	if len(calls) != 2 {
		t.Fatalf("cached probe hook api calls leaked into trace: %+v", calls)
	}
	if calls[0].API != "DescribeThing" || calls[0].Phase != "wait" || calls[0].Cached {
		t.Fatalf("wait call = %+v", calls[0])
	}
	cached := calls[1]
	if cached.API != "DescribeThing" || cached.Phase != "readback" || !cached.Cached || cached.Repeated {
		t.Fatalf("cached readback call = %+v", cached)
	}
	if cached.Purpose != "Return the final resource view." {
		t.Fatalf("cached readback purpose = %q", cached.Purpose)
	}

	repeated := operationAPICalls(resource, spec.Operation{Workflow: []spec.WorkflowStep{{Wait: "ready"}, {Probe: "state"}, {Probe: "state"}}}, "en")
	if len(repeated) != 3 || !repeated[1].Cached || !repeated[2].Cached {
		t.Fatalf("cached probe state was not preserved across skipped hooks: %+v", repeated)
	}

	uncached := operationAPICalls(resource, spec.Operation{Workflow: []spec.WorkflowStep{{Probe: "state"}}}, "en")
	if len(uncached) != 2 || uncached[0].Cached || uncached[1].API != "ListDerived" || uncached[1].Phase != "derive" || !uncached[1].Repeated {
		t.Fatalf("uncached probe hook api calls missing from trace: %+v", uncached)
	}
}

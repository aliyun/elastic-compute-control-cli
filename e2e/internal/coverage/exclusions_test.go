package coverage

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// writeExclusionFixture declares ecs/instance (excluded) and ecs/disk. The only
// case is a disk lifecycle that also reads the instance list as a cross-resource
// dependency step, mirroring the ACR sibling-prerequisite model.
func writeExclusionFixture(t *testing.T) (root, specs, cases string) {
	t.Helper()
	root = t.TempDir()
	specs = filepath.Join(root, "specs")
	cases = filepath.Join(root, "cases")
	mustMkdir(t, filepath.Join(specs, "ecs"))
	mustMkdir(t, filepath.Join(cases, "ecs"))
	mustWrite(t, filepath.Join(specs, "ecs", "instance.yaml"), `
product: ecs
resource: instance
operations:
  create: {}
  delete: {}
  list: {}
`)
	mustWrite(t, filepath.Join(specs, "ecs", "disk.yaml"), `
product: ecs
resource: disk
operations:
  create: {}
  list: {}
`)
	mustWrite(t, filepath.Join(cases, "ecs", "disk.yaml"), `
resource: ecs/disk
steps:
  - name: create
    run: ecctl ecs disk create --name x
  - name: list
    run: ecctl ecs disk list
  - name: read sibling instance
    run: ecctl ecs instance list
`)
	return root, specs, cases
}

func exclusionFixturePublicSurface() PublicSurface {
	return PublicSurface{
		ResourceCount: 2,
		Capabilities: map[Capability]bool{
			{Resource: "ecs/instance", Verb: "create"}: true,
			{Resource: "ecs/instance", Verb: "delete"}: true,
			{Resource: "ecs/instance", Verb: "list"}:   true,
			{Resource: "ecs/disk", Verb: "create"}:     true,
			{Resource: "ecs/disk", Verb: "list"}:       true,
		},
	}
}

func diskOperation(t *testing.T, cases, status, reason string) RegistryOperation {
	t.Helper()
	casePath := filepath.Join(cases, "ecs", "disk.yaml")
	return RegistryOperation{
		Status:      status,
		Case:        normalizeCasePath(casePath),
		Fingerprint: mustFingerprint(t, casePath),
		Time:        parseTime.Format(time.RFC3339Nano),
		Reason:      reason,
	}
}

func writeExclusionRegistry(t *testing.T, path string, exclusions []RegistryExclusion, diskOps map[string]RegistryOperation) *Registry {
	t.Helper()
	registry := &Registry{
		Version:    RegistryVersion,
		Exclusions: exclusions,
		Resources:  map[string]RegistryProduct{"ecs": {"disk": {Operations: diskOps}}},
	}
	summary, err := SummarizePublicSurface(registry, exclusionFixturePublicSurface())
	if err != nil {
		t.Fatal(err)
	}
	registry.Summary = summary
	if err := WriteRegistryFile(path, registry); err != nil {
		t.Fatal(err)
	}
	return registry
}

func validExclusion() RegistryExclusion {
	return RegistryExclusion{Resource: "ecs/instance", Reason: "paid operations", Approval: "maintainer design approval"}
}

func TestExclusionCheckAcceptsWithdrawnResourceAndSiblingStep(t *testing.T) {
	root, specs, cases := writeExclusionFixture(t)
	registryPath := filepath.Join(root, "coverage.yaml")
	writeExclusionRegistry(t, registryPath, []RegistryExclusion{validExclusion()}, map[string]RegistryOperation{
		"create": diskOperation(t, cases, StatusLivePass, ReasonLiveVerified),
		"list":   diskOperation(t, cases, StatusOffline, ReasonNotRun),
	})

	report, err := CheckRegistryFile(specs, cases, registryPath, RegistryCheckOptions{PublicSurface: &PublicSurface{ResourceCount: 2, Capabilities: exclusionFixturePublicSurface().Capabilities}})
	if err != nil {
		t.Fatal(err)
	}
	if report.Invalid != 0 {
		t.Fatalf("excluded resource with sibling step must be valid: %+v", report.Errors)
	}
	// 5 public operations: 3 excluded (missing_cases) + 1 live-pass + 1 offline.
	if report.Declared != 5 || report.Entries != 2 {
		t.Fatalf("unexpected counts: %+v", report)
	}
}

func TestExclusionFailOnNotLiveSkipsExcluded(t *testing.T) {
	root, specs, cases := writeExclusionFixture(t)
	registryPath := filepath.Join(root, "coverage.yaml")
	writeExclusionRegistry(t, registryPath, []RegistryExclusion{validExclusion()}, map[string]RegistryOperation{
		"create": diskOperation(t, cases, StatusLivePass, ReasonLiveVerified),
		"list":   diskOperation(t, cases, StatusLivePass, ReasonLiveVerified),
	})

	report, err := CheckRegistryFile(specs, cases, registryPath, RegistryCheckOptions{FailOnNotLive: true})
	if err != nil {
		t.Fatal(err)
	}
	if report.Invalid != 0 {
		t.Fatalf("--fail-on-not-live must skip excluded capabilities: %+v", report.Errors)
	}
}

func TestExclusionCheckRejectsInvalidExclusions(t *testing.T) {
	cases := []struct {
		name      string
		exclusion RegistryExclusion
		code      string
	}{
		{"empty reason", RegistryExclusion{Resource: "ecs/instance", Reason: "", Approval: "a"}, "invalid_exclusion_reason"},
		{"empty approval", RegistryExclusion{Resource: "ecs/instance", Reason: "r", Approval: ""}, "invalid_exclusion_approval"},
		{"whitespace reason", RegistryExclusion{Resource: "ecs/instance", Reason: "   ", Approval: "a"}, "invalid_exclusion_reason"},
		{"whitespace approval", RegistryExclusion{Resource: "ecs/instance", Reason: "r", Approval: "\t "}, "invalid_exclusion_approval"},
		{"unknown resource", RegistryExclusion{Resource: "ecs/missing", Reason: "r", Approval: "a"}, "unknown_exclusion_resource"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root, specs, casesDir := writeExclusionFixture(t)
			registryPath := filepath.Join(root, "coverage.yaml")
			writeExclusionRegistry(t, registryPath, []RegistryExclusion{tc.exclusion}, map[string]RegistryOperation{
				"create": diskOperation(t, casesDir, StatusLivePass, ReasonLiveVerified),
				"list":   diskOperation(t, casesDir, StatusLivePass, ReasonLiveVerified),
			})
			report, err := CheckRegistryFile(specs, casesDir, registryPath, RegistryCheckOptions{})
			if err != nil {
				t.Fatal(err)
			}
			if !reportHasCode(report, tc.code) {
				t.Fatalf("expected code %s, got %+v", tc.code, report.Errors)
			}
		})
	}
}

func TestExclusionCheckRejectsDuplicate(t *testing.T) {
	root, specs, cases := writeExclusionFixture(t)
	registryPath := filepath.Join(root, "coverage.yaml")
	writeExclusionRegistry(t, registryPath, []RegistryExclusion{validExclusion(), validExclusion()}, map[string]RegistryOperation{
		"create": diskOperation(t, cases, StatusLivePass, ReasonLiveVerified),
		"list":   diskOperation(t, cases, StatusLivePass, ReasonLiveVerified),
	})
	report, err := CheckRegistryFile(specs, cases, registryPath, RegistryCheckOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !reportHasCode(report, "duplicate_exclusion") {
		t.Fatalf("expected duplicate_exclusion, got %+v", report.Errors)
	}
}

func TestExclusionCheckRejectsExcludedResourceEntry(t *testing.T) {
	root, specs, cases := writeExclusionFixture(t)
	registryPath := filepath.Join(root, "coverage.yaml")
	registry := writeExclusionRegistry(t, registryPath, []RegistryExclusion{validExclusion()}, map[string]RegistryOperation{
		"create": diskOperation(t, cases, StatusLivePass, ReasonLiveVerified),
		"list":   diskOperation(t, cases, StatusLivePass, ReasonLiveVerified),
	})
	// Re-introduce an entry for the excluded resource.
	instanceCase := filepath.Join(cases, "ecs", "disk.yaml")
	registry.Resources["ecs"]["instance"] = RegistryResource{Operations: map[string]RegistryOperation{
		"list": {Status: StatusLivePass, Case: normalizeCasePath(instanceCase), Fingerprint: mustFingerprint(t, instanceCase), Time: parseTime.Format(time.RFC3339Nano), Reason: ReasonLiveVerified},
	}}
	if err := WriteRegistryFile(registryPath, registry); err != nil {
		t.Fatal(err)
	}
	report, err := CheckRegistryFile(specs, cases, registryPath, RegistryCheckOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !reportHasCode(report, "excluded_resource_entry") {
		t.Fatalf("expected excluded_resource_entry, got %+v", report.Errors)
	}
}

func TestInitRegistryPreservesExclusionsAndSkipsExcluded(t *testing.T) {
	root, specs, cases := writeExclusionFixture(t)
	registryPath := filepath.Join(root, "coverage.yaml")
	existing := writeExclusionRegistry(t, registryPath, []RegistryExclusion{validExclusion()}, map[string]RegistryOperation{
		"create": diskOperation(t, cases, StatusLivePass, ReasonLiveVerified),
		"list":   diskOperation(t, cases, StatusOffline, ReasonNotRun),
	})

	reg, err := InitRegistry(specs, cases, existing, exclusionFixturePublicSurface())
	if err != nil {
		t.Fatal(err)
	}
	if len(reg.Exclusions) != 1 || reg.Exclusions[0].Resource != "ecs/instance" {
		t.Fatalf("init must preserve exclusions: %#v", reg.Exclusions)
	}
	if _, ok := reg.Resources["ecs"]["instance"]; ok {
		t.Fatalf("init must not generate entries for excluded resource")
	}
	if reg.Summary.Operations != 5 || reg.Summary.MissingCases != 3 || reg.Summary.Passed != 1 || reg.Summary.NotPassed != 1 {
		t.Fatalf("summary arithmetic must count excluded ops as missing_cases: %+v", reg.Summary)
	}
}

func TestInitRegistryRejectsPrimaryCaseCoveringExcludedResource(t *testing.T) {
	root, specs, cases := writeExclusionFixture(t)
	// A case whose primary resource is the excluded instance.
	mustWrite(t, filepath.Join(cases, "ecs", "instance.yaml"), `
resource: ecs/instance
steps:
  - name: list
    run: ecctl ecs instance list
`)
	registryPath := filepath.Join(root, "coverage.yaml")
	existing := writeExclusionRegistry(t, registryPath, []RegistryExclusion{validExclusion()}, map[string]RegistryOperation{
		"create": diskOperation(t, cases, StatusLivePass, ReasonLiveVerified),
		"list":   diskOperation(t, cases, StatusLivePass, ReasonLiveVerified),
	})
	if _, err := InitRegistry(specs, cases, existing, exclusionFixturePublicSurface()); err == nil {
		t.Fatalf("init must reject a primary case covering an excluded resource")
	}
}

func TestAnalyzeWithExclusionsExemptsOperationAndResourceGaps(t *testing.T) {
	_, specs, cases := writeExclusionFixture(t)
	excluded := map[string]bool{"ecs/instance": true}

	// The disk case covers disk create/list and reads instance list as a sibling
	// step; instance create/delete remain uncovered but are excluded.
	report, err := AnalyzeWithExclusions(specs, cases, nil, excluded)
	if err != nil {
		t.Fatal(err)
	}
	for _, gap := range report.Gaps {
		if gap.Resource == "ecs/instance" {
			t.Fatalf("excluded resource must be exempt from operation gaps: %+v", report.Gaps)
		}
	}
	for _, resource := range report.ResourceGaps {
		if resource == "ecs/instance" {
			t.Fatalf("excluded resource must be exempt from resource gaps: %+v", report.ResourceGaps)
		}
	}
	// Without exclusions the instance create/delete gaps reappear.
	unexcluded, err := AnalyzeWithExclusions(specs, cases, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, gap := range unexcluded.Gaps {
		if gap.Resource == "ecs/instance" && gap.Verb == "create" {
			found = true
		}
	}
	if !found {
		t.Fatalf("without exclusions instance create must be a gap: %+v", unexcluded.Gaps)
	}
}

func TestLoadExclusionsRejectsInvalidFields(t *testing.T) {
	cases := []struct {
		name      string
		exclusion RegistryExclusion
		field     string
	}{
		{"missing reason", RegistryExclusion{Resource: "ecs/instance", Approval: "a"}, "reason"},
		{"missing approval", RegistryExclusion{Resource: "ecs/instance", Reason: "r"}, "approval"},
		{"whitespace reason", RegistryExclusion{Resource: "ecs/instance", Reason: "   ", Approval: "a"}, "reason"},
		{"whitespace approval", RegistryExclusion{Resource: "ecs/instance", Reason: "r", Approval: "\t "}, "approval"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root, _, casesDir := writeExclusionFixture(t)
			registryPath := filepath.Join(root, "coverage.yaml")
			writeExclusionRegistry(t, registryPath, []RegistryExclusion{tc.exclusion}, map[string]RegistryOperation{
				"create": diskOperation(t, casesDir, StatusLivePass, ReasonLiveVerified),
				"list":   diskOperation(t, casesDir, StatusOffline, ReasonNotRun),
			})
			excluded, err := LoadExclusions(registryPath)
			if err == nil {
				t.Fatalf("LoadExclusions must reject %s, got %v", tc.name, excluded)
			}
			if !strings.Contains(err.Error(), tc.exclusion.Resource) || !strings.Contains(err.Error(), tc.field) {
				t.Fatalf("error must name resource and field, got: %v", err)
			}
		})
	}
}

func TestLoadExclusionsAcceptsValidExclusion(t *testing.T) {
	root, _, casesDir := writeExclusionFixture(t)
	registryPath := filepath.Join(root, "coverage.yaml")
	writeExclusionRegistry(t, registryPath, []RegistryExclusion{validExclusion()}, map[string]RegistryOperation{
		"create": diskOperation(t, casesDir, StatusLivePass, ReasonLiveVerified),
		"list":   diskOperation(t, casesDir, StatusOffline, ReasonNotRun),
	})
	excluded, err := LoadExclusions(registryPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(excluded) != 1 || !excluded["ecs/instance"] {
		t.Fatalf("valid exclusion must load, got %v", excluded)
	}
}

func TestExclusionCheckReportsEveryBlankField(t *testing.T) {
	root, specs, cases := writeExclusionFixture(t)
	registryPath := filepath.Join(root, "coverage.yaml")
	writeExclusionRegistry(t, registryPath, []RegistryExclusion{{Resource: "ecs/instance", Reason: " ", Approval: "\t"}}, map[string]RegistryOperation{
		"create": diskOperation(t, cases, StatusLivePass, ReasonLiveVerified),
		"list":   diskOperation(t, cases, StatusOffline, ReasonNotRun),
	})
	report, err := CheckRegistryFile(specs, cases, registryPath, RegistryCheckOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !reportHasCode(report, "invalid_exclusion_reason") || !reportHasCode(report, "invalid_exclusion_approval") {
		t.Fatalf("registry check must report both blank fields: %+v", report.Errors)
	}
}

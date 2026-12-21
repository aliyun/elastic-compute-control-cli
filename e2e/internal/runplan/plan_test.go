package runplan

import (
	"strings"
	"testing"

	"github.com/aliyun/elastic-compute-control-cli/e2e/internal/fixtureconfig"
	"github.com/aliyun/elastic-compute-control-cli/e2e/internal/scenario"
)

func profile(id string, bundles ...string) fixtureconfig.RegionProfile {
	prerequisites := make(map[string]map[string]any, len(bundles))
	for _, bundle := range bundles {
		prerequisites[bundle] = completeBundle(bundle)
	}
	return fixtureconfig.RegionProfile{ID: id, Prerequisites: prerequisites}
}

func TestSuiteUsesRegionalSandboxExcludesGlobalE2B(t *testing.T) {
	for _, resource := range []string{"sandbox/template", "sandbox/sandbox"} {
		if !SuiteUsesRegionalSandbox(&scenario.Suite{Resource: resource, SandboxE2B: true}) {
			t.Fatalf("Speed Edition %s must use Hangzhou", resource)
		}
	}
	if SuiteUsesRegionalSandbox(&scenario.Suite{Resource: "sandbox/sandbox"}) {
		t.Fatal("global E2B sandbox was assigned a product region")
	}
	if SuiteUsesRegionalSandbox(&scenario.Suite{Resource: "sandbox/template", Steps: []scenario.Step{{Run: "ecctl sandbox template create --name e2b-template"}}}) {
		t.Fatal("global E2B Template was assigned a product region")
	}
	if !SuiteUsesRegionalSandbox(&scenario.Suite{Resource: "sandbox/template", Steps: []scenario.Step{{Run: "ecctl sandbox template create --openapi --name native-template"}}}) {
		t.Fatal("native Template lost its product region")
	}
	if !SuiteUsesRegionalSandbox(&scenario.Suite{Resource: "sandbox/volume"}) || !SuiteUsesRegionalSandbox(&scenario.Suite{Resource: "ecs/instance", Covers: []string{"sandbox/volume"}}) {
		t.Fatal("regional sandbox coverage lost its region constraint")
	}
}

func completeBundle(name string) map[string]any {
	switch name {
	case "test.primary":
		return map[string]any{"resource_id": "primary"}
	case "test.optional":
		return map[string]any{"instance_id": "i-test"}
	case "lingjun.cluster":
		return map[string]any{"node_group_ids": []any{"ng-a", "ng-b"}}
	default:
		return map[string]any{"id": name + "-id"}
	}
}

func TestBuildGroupsSuitesByRegionRequirementSignature(t *testing.T) {
	suites := []*scenario.Suite{
		{Path: "ecs/image.yaml", Resource: "ecs/image", RequiresPrerequisites: []string{"test.primary"}},
		{Path: "ecs/instance.yaml", Resource: "ecs/instance", RequiresPrerequisites: []string{"test.optional"}},
		{Path: "ecs/image-describe.yaml", Resource: "ecs/image", RequiresPrerequisites: []string{"test.primary"}},
	}
	profiles := []fixtureconfig.RegionProfile{
		profile("cn-hangzhou", "test.primary", "test.optional"),
		profile("cn-zhangjiakou", "test.primary"),
	}

	units, err := Build(Request{Suites: suites, Profiles: profiles})
	if err != nil {
		t.Fatal(err)
	}
	if len(units) != 2 {
		t.Fatalf("execution units = %d, want 2: %#v", len(units), units)
	}
	if got := len(units[0].Suites); got != 2 {
		t.Fatalf("image unit suites = %d, want 2", got)
	}
	if got := len(units[0].Assignments); got != 2 {
		t.Fatalf("image assignments = %d, want 2", got)
	}
	if got := len(units[1].Assignments); got != 1 || units[1].Assignments[0].Regions[PrimaryRole].ID != "cn-hangzhou" {
		t.Fatalf("renew assignments = %#v", units[1].Assignments)
	}
}

func TestBuildIsolatesCrossResourceQuotaLifecycle(t *testing.T) {
	suites := []*scenario.Suite{
		{Path: "sandbox/team-with-quota.yaml", Resource: "sandbox/team", Covers: []string{"sandbox/quota"}},
		{Path: "sandbox/team-reader.yaml", Resource: "sandbox/team"},
	}
	units, err := Build(Request{Suites: suites, Profiles: []fixtureconfig.RegionProfile{profile("cn-hangzhou")}})
	if err != nil {
		t.Fatal(err)
	}
	if len(units) != 2 || len(units[0].Suites) != 1 || units[0].Suites[0] != suites[0] || !strings.Contains(units[0].Signature, "cleanup=owned-quota") || len(units[1].Suites) != 1 || units[1].Suites[0] != suites[1] {
		t.Fatalf("cross-resource Quota lifecycle shared a cleanup scope: %+v", units)
	}
}

func TestBuildSeparatesSandboxCoverageAndVolumeCommandsFromPureECS(t *testing.T) {
	suites := []*scenario.Suite{
		{Path: "ecs/pure.yaml", Resource: "ecs/instance"},
		{Path: "ecs/covers-volume.yaml", Resource: "ecs/instance", Covers: []string{"sandbox/volume"}},
		{Path: "ecs/volume-command.yaml", Resource: "ecs/instance", Steps: []scenario.Step{{Run: "ecctl sandbox volume list --team-id team-1 --output=json"}}},
	}
	if SuiteUsesSandbox(suites[0]) || !SuiteUsesSandbox(suites[1]) || !SuiteUsesSandbox(suites[2]) {
		t.Fatal("sandbox use was not classified from coverage and commands")
	}
	units, err := Build(Request{Suites: suites, Profiles: []fixtureconfig.RegionProfile{profile("cn-zhangjiakou"), profile("cn-hangzhou")}})
	if err != nil {
		t.Fatal(err)
	}
	if len(units) != 2 || len(units[0].Suites) != 1 || units[0].Suites[0] != suites[0] || len(units[1].Suites) != 2 || !strings.Contains(units[1].Signature, "product=sandbox") {
		t.Fatalf("mixed sandbox use shared a pure ECS execution: %+v", units)
	}
}

func TestBuildCreatesOrderedDistinctCrossRegionAssignments(t *testing.T) {
	suite := &scenario.Suite{
		Path:                  "ecs/image-copy.yaml",
		Resource:              "ecs/image",
		RequiresPrerequisites: []string{"test.primary"},
		RegionRequirements: map[string]scenario.RegionRequirement{
			"destination": {RequiresPrerequisites: []string{"test.primary"}, DistinctFrom: PrimaryRole},
		},
	}
	profiles := []fixtureconfig.RegionProfile{
		profile("cn-hangzhou", "test.primary"),
		profile("cn-zhangjiakou", "test.primary"),
		profile("cn-heyuan", "test.primary"),
	}

	units, err := Build(Request{Suites: []*scenario.Suite{suite}, Profiles: profiles, PrimaryRegion: "cn-hangzhou"})
	if err != nil {
		t.Fatal(err)
	}
	assignments := units[0].Assignments
	if len(assignments) != 2 {
		t.Fatalf("assignments = %#v, want two destinations", assignments)
	}
	if got := assignments[0].Regions["destination"].ID; got != "cn-zhangjiakou" {
		t.Fatalf("first destination = %q", got)
	}
	if got := assignments[1].Regions["destination"].ID; got != "cn-heyuan" {
		t.Fatalf("second destination = %q", got)
	}
}

func TestBuildFailsBeforeExecutionWhenNoCompleteAssignmentExists(t *testing.T) {
	suite := &scenario.Suite{
		Path:                  "ack/permission.yaml",
		Resource:              "ack/permission",
		RequiresPrerequisites: []string{"lingjun.cluster"},
	}

	_, err := Build(Request{
		Suites:   []*scenario.Suite{suite},
		Profiles: []fixtureconfig.RegionProfile{profile("cn-hangzhou", "test.optional")},
	})
	if err == nil {
		t.Fatal("expected planning to fail")
	}
	if !strings.Contains(err.Error(), "lingjun.cluster") || !strings.Contains(err.Error(), "ack/permission.yaml") {
		t.Fatalf("error = %q", err)
	}
}

func TestBuildIncludesSelectedStackPrerequisites(t *testing.T) {
	suite := &scenario.Suite{Path: "ack/cluster.yaml", Resource: "ack/ack"}

	units, err := Build(Request{
		Suites: []*scenario.Suite{suite},
		Profiles: []fixtureconfig.RegionProfile{
			profile("cn-hangzhou", "lingjun.cluster"),
			profile("cn-zhangjiakou"),
		},
		StackPrerequisites: map[string][]string{
			"ack/cluster.yaml": {"lingjun.cluster"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := len(units[0].Assignments); got != 1 || units[0].Assignments[0].Regions[PrimaryRole].ID != "cn-hangzhou" {
		t.Fatalf("assignments = %#v", units[0].Assignments)
	}
}

func TestBuildSeparatesDynamicCapabilitySignatures(t *testing.T) {
	suites := []*scenario.Suite{
		{Path: "ecs/instance.yaml", Resource: "ecs/instance"},
		{
			Path: "ecs/eni.yaml", Resource: "ecs/eni",
			ParameterConstraints: scenario.ParameterConstraints{ECS: scenario.ECSParameterConstraints{MinENIQuantity: 2, MinENIPrivateIPAddressQuantity: 6}},
		},
		{
			Path: "ecs/snapshot-group.yaml", Resource: "ecs/snapshot-group",
			ParameterConstraints: scenario.ParameterConstraints{ECS: scenario.ECSParameterConstraints{AllowedSystemDiskCategories: []string{"cloud_essd", "cloud_auto"}}},
		},
		{
			Path: "ecs/disk.yaml", Resource: "ecs/disk",
			ParameterConstraints: scenario.ParameterConstraints{ECS: scenario.ECSParameterConstraints{AllowedDataDiskCategories: []string{"cloud_essd"}}},
		},
		{Path: "ack/upgrade.yaml", Resource: "ack/ack", RequiresParams: []string{"ack.upgrade_version"}},
	}

	units, err := Build(Request{Suites: suites, Profiles: []fixtureconfig.RegionProfile{profile("cn-hangzhou")}})
	if err != nil {
		t.Fatal(err)
	}
	if len(units) != 5 {
		t.Fatalf("execution units = %d, want one per capability signature: %#v", len(units), units)
	}
	for _, unit := range units {
		if len(unit.Suites) != 1 {
			t.Fatalf("capability unit unexpectedly mixed suites: %#v", unit)
		}
	}
}

func TestBuildPrefersButDoesNotRequireStepPrerequisites(t *testing.T) {
	suite := &scenario.Suite{
		Path: "ecs/instance.yaml", Resource: "ecs/instance",
		Steps: []scenario.Step{
			{Name: "ordinary", Run: "ecctl ecs instance list"},
			{Name: "renew", Run: "ecctl ecs instance renew i-test", RequiresPrerequisites: []string{"test.optional"}},
		},
	}
	units, err := Build(Request{
		Suites: []*scenario.Suite{suite},
		Profiles: []fixtureconfig.RegionProfile{
			profile("cn-no-renew"),
			profile("cn-renew", "test.optional"),
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := len(units[0].Assignments); got != 2 {
		t.Fatalf("assignments = %d, want both profiles", got)
	}
	if got := units[0].Assignments[0].Regions[PrimaryRole].ID; got != "cn-renew" {
		t.Fatalf("first assignment = %q, want optional prerequisite profile", got)
	}
	if got := units[0].Requirements[PrimaryRole]; len(got) != 0 {
		t.Fatalf("hard requirements = %#v, want none", got)
	}
}

func TestACRPrivateLinkRegion(t *testing.T) {
	ordinary := &scenario.Suite{Path: "ordinary.yaml", Resource: "ecs/instance"}
	paid := &scenario.Suite{Path: "paid.yaml", Resource: "acr/privatelink-endpoint", Needs: []string{"acr_privatelink_instance"}}
	req := Request{Suites: []*scenario.Suite{ordinary, paid}, Profiles: []fixtureconfig.RegionProfile{profile("cn-hangzhou"), profile("cn-beijing")}}
	units, err := Build(req)
	if err != nil || len(units) != 2 || len(units[0].Assignments) != 2 || len(units[1].Assignments) != 1 || units[1].Assignments[0].Regions[PrimaryRole].ID != "cn-beijing" {
		t.Fatalf("units=%+v err=%v", units, err)
	}
	req.PrimaryRegion = "cn-hangzhou"
	if _, err := Build(req); err == nil {
		t.Fatal("accepted conflicting override")
	}
	req.PrimaryRegion = ""
	req.Profiles = req.Profiles[:1]
	if _, err := Build(req); err == nil {
		t.Fatal("accepted missing Beijing profile")
	}
}

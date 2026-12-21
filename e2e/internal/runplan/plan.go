// Package runplan builds cloud-free E2E execution units from selected cases
// and configured region profiles.
package runplan

import (
	"fmt"
	"sort"
	"strings"

	"github.com/google/shlex"

	"github.com/aliyun/elastic-compute-control-cli/e2e/internal/fixtureconfig"
	"github.com/aliyun/elastic-compute-control-cli/e2e/internal/journalcmd"
	"github.com/aliyun/elastic-compute-control-cli/e2e/internal/scenario"
)

const PrimaryRole = "primary"

// The paid ACR PrivateLink fixtures and their client network must share
// the allowlisted region, including when other suites can run elsewhere.
func usesACRPrivateLink(suite *scenario.Suite) bool {
	for _, id := range suite.Needs {
		if id == "acr_privatelink_instance" || id == "acr_privatelink_service" {
			return true
		}
	}
	return suite.Resource == "acr/privatelink-endpoint"
}

// SuiteUsesVolumeFixture marks a suite whose assignment must include the
// Hangzhou Volume fixture, including cross-resource coverage and commands.
func SuiteUsesVolumeFixture(suite *scenario.Suite) bool {
	if suite.Resource == "sandbox/volume" {
		return true
	}
	for _, covered := range suite.Covers {
		if covered == "sandbox/volume" {
			return true
		}
	}
	for _, step := range suite.Steps {
		if step.Local == nil {
			action, err := journalcmd.VolumeCommandAction(step.Run)
			if action != "" || err != nil {
				return true
			}
		}
	}
	return false
}

// SuiteUsesSandbox includes additional coverage and executable first-class
// Volume steps, not only the suite's primary resource label.
func SuiteUsesSandbox(suite *scenario.Suite) bool {
	if strings.HasPrefix(suite.Resource, "sandbox/") {
		return true
	}
	for _, covered := range suite.Covers {
		if strings.HasPrefix(covered, "sandbox/") {
			return true
		}
	}
	for _, step := range suite.Steps {
		if step.Local != nil {
			continue
		}
		action, err := journalcmd.VolumeCommandAction(step.Run)
		if action != "" || err != nil {
			return true
		}
	}
	return false
}

// SuiteUsesRegionalSandbox selects Hangzhou for owned Speed Edition fixtures
// while allowing independent E2B cases to use their own endpoint.
func SuiteUsesRegionalSandbox(suite *scenario.Suite) bool {
	regional := func(resource string) bool {
		return strings.HasPrefix(resource, "sandbox/") && resource != "sandbox/sandbox" && resource != "sandbox/template"
	}
	if suite.SandboxE2B || regional(suite.Resource) {
		return true
	}
	for _, covered := range suite.Covers {
		if regional(covered) {
			return true
		}
	}
	for _, step := range suite.Steps {
		if step.Local != nil {
			continue
		}
		if args, err := shlex.Split(step.Run); err != nil {
			return true
		} else {
			for index := 0; index+1 < len(args); index++ {
				if (args[index] == "sandbox" || args[index] == "sbx") && args[index+1] == "template" {
					for _, arg := range args {
						if arg == "--openapi" || arg == "--openapi=true" {
							return true
						}
					}
				}
			}
		}
		action, err := journalcmd.VolumeCommandAction(step.Run)
		if action != "" || err != nil {
			return true
		}
	}
	return false
}

// Request is the complete input needed to plan a run before cloud access.
type Request struct {
	Suites                     []*scenario.Suite
	Profiles                   []fixtureconfig.RegionProfile
	PrimaryRegion              string
	OfflinePreview             bool                // render only; do not admit a live Volume fixture
	StackPrerequisites         map[string][]string // case path -> suite-level stack bundle requirements
	OptionalStackPrerequisites map[string][]string // case path -> step-level stack bundle requirements
}

// ExecutionUnit groups cases that have the same region-role requirement
// signature. Assignments are ordered fallback candidates for this unit.
type ExecutionUnit struct {
	ID           string
	Signature    string
	Suites       []*scenario.Suite
	Requirements map[string][]string
	Optional     map[string][]string
	DistinctFrom map[string]string
	Assignments  []Assignment
}

// Assignment is one complete role-to-region profile mapping.
type Assignment struct {
	Regions map[string]fixtureconfig.RegionProfile
}

// Build validates every selected case has at least one complete assignment.
// It returns no partial plan when any unit is unschedulable.
func Build(request Request) ([]ExecutionUnit, error) {
	if len(request.Suites) == 0 {
		return nil, fmt.Errorf("no cases selected")
	}
	if len(request.Profiles) == 0 {
		return nil, fmt.Errorf("no region profiles configured")
	}

	unitIndex := map[string]int{}
	units := make([]ExecutionUnit, 0)
	for _, suite := range request.Suites {
		requirements := map[string][]string{
			PrimaryRole: uniqueSorted(append(
				append([]string(nil), suite.RequiresPrerequisites...),
				request.StackPrerequisites[suite.Path]...,
			)),
		}
		if request.OfflinePreview && SuiteUsesVolumeFixture(suite) {
			// The fixture is created during a live run. Offline rendering uses
			// placeholder captures and cannot prove cloud ownership.
			requirements[PrimaryRole] = withoutPrerequisite(requirements[PrimaryRole], "volume.fixture_ownership")
		}
		optional := map[string][]string{
			PrimaryRole: optionalPrimaryRequirements(suite, request.OptionalStackPrerequisites[suite.Path], requirements[PrimaryRole]),
		}
		distinct := map[string]string{}
		for role, requirement := range suite.RegionRequirements {
			requirements[role] = uniqueSorted(requirement.RequiresPrerequisites)
			if requirement.DistinctFrom != "" {
				distinct[role] = requirement.DistinctFrom
			}
		}
		signature := requirementSignature(requirements, distinct)
		if usesACRPrivateLink(suite) {
			signature += ";fixture=acr-privatelink-beijing"
		}
		// Region selection applies to an entire execution unit. Keep the
		// regional product separate from global E2B and other products.
		if SuiteUsesRegionalSandbox(suite) {
			signature += ";product=sandbox-regional"
		} else if SuiteUsesSandbox(suite) {
			signature += ";product=sandbox-global"
		}
		if SuiteUsesVolumeFixture(suite) {
			signature += ";fixture=volume-hangzhou"
		}
		if capability := dynamicCapabilitySignature(suite); capability != "" {
			signature += ";capabilities=[" + capability + "]"
		}
		// Quota update requires its owned Team to be the only active cleanup
		// entry. A separate execution gives it a fresh journal and cleanup scope
		// even when another unit retains a run-lifetime shared-stack fixture.
		exclusiveQuotaCleanup := suite.Resource == "sandbox/quota"
		for _, covered := range suite.Covers {
			if covered == "sandbox/quota" {
				exclusiveQuotaCleanup = true
				break
			}
		}
		if exclusiveQuotaCleanup {
			signature += ";cleanup=owned-quota"
		} else {
			if index, ok := unitIndex[signature]; ok {
				units[index].Suites = append(units[index].Suites, suite)
				units[index].Optional[PrimaryRole] = uniqueSorted(append(units[index].Optional[PrimaryRole], optional[PrimaryRole]...))
				continue
			}
			unitIndex[signature] = len(units)
		}
		units = append(units, ExecutionUnit{
			Signature:    signature,
			Suites:       []*scenario.Suite{suite},
			Requirements: requirements,
			Optional:     optional,
			DistinctFrom: distinct,
		})
	}

	for i := range units {
		units[i].ID = fmt.Sprintf("execution-%02d", i+1)
		primary := strings.TrimSpace(request.PrimaryRegion)
		if usesACRPrivateLink(units[i].Suites[0]) {
			if primary != "" && primary != "cn-beijing" {
				return nil, fmt.Errorf("ACR PrivateLink requires cn-beijing, got %s", primary)
			}
			primary = "cn-beijing"
		}
		units[i].Assignments = buildAssignments(units[i], request.Profiles, primary)
		if len(units[i].Assignments) == 0 {
			paths := make([]string, len(units[i].Suites))
			for j, suite := range units[i].Suites {
				paths[j] = suite.Path
			}
			return nil, fmt.Errorf("no complete region assignment for %s (%s): %s", strings.Join(paths, ", "), units[i].Signature, describeRequirements(units[i].Requirements))
		}
	}
	return units, nil
}

func withoutPrerequisite(values []string, excluded string) []string {
	kept := make([]string, 0, len(values))
	for _, value := range values {
		if value != excluded {
			kept = append(kept, value)
		}
	}
	return kept
}

func optionalPrimaryRequirements(suite *scenario.Suite, stack, hard []string) []string {
	values := append([]string(nil), stack...)
	for _, step := range suite.Steps {
		values = append(values, step.RequiresPrerequisites...)
	}
	hardSet := map[string]bool{}
	for _, requirement := range hard {
		hardSet[requirement] = true
	}
	optional := make([]string, 0, len(values))
	for _, requirement := range uniqueSorted(values) {
		if !hardSet[requirement] {
			optional = append(optional, requirement)
		}
	}
	return optional
}

func dynamicCapabilitySignature(suite *scenario.Suite) string {
	var parts []string
	ecs := suite.ParameterConstraints.ECS
	if ecs.MinENIQuantity > 0 {
		parts = append(parts, fmt.Sprintf("ecs.min-eni=%d", ecs.MinENIQuantity))
	}
	if ecs.MinENIPrivateIPAddressQuantity > 0 {
		parts = append(parts, fmt.Sprintf("ecs.min-eni-private-ip=%d", ecs.MinENIPrivateIPAddressQuantity))
	}
	if len(ecs.AllowedSystemDiskCategories) > 0 {
		categories := make([]string, 0, len(ecs.AllowedSystemDiskCategories))
		for _, category := range ecs.AllowedSystemDiskCategories {
			categories = append(categories, strings.ToLower(strings.TrimSpace(category)))
		}
		sort.Strings(categories)
		parts = append(parts, "ecs.system-disk="+strings.Join(categories, ","))
	}
	if len(ecs.AllowedDataDiskCategories) > 0 {
		categories := make([]string, 0, len(ecs.AllowedDataDiskCategories))
		for _, category := range ecs.AllowedDataDiskCategories {
			categories = append(categories, strings.ToLower(strings.TrimSpace(category)))
		}
		sort.Strings(categories)
		parts = append(parts, "ecs.data-disk="+strings.Join(categories, ","))
	}
	for _, requirement := range suite.RequiresParams {
		if requirement == "ack.upgrade_version" {
			parts = append(parts, "ack.upgrade=true")
			break
		}
	}
	return strings.Join(parts, ";")
}

func buildAssignments(unit ExecutionUnit, profiles []fixtureconfig.RegionProfile, primaryRegion string) []Assignment {
	roles := sortedRoles(unit.Requirements)
	assignments := make([]Assignment, 0)
	selected := make(map[string]fixtureconfig.RegionProfile, len(roles))
	var visit func(int)
	visit = func(index int) {
		if index == len(roles) {
			regions := make(map[string]fixtureconfig.RegionProfile, len(selected))
			for role, profile := range selected {
				regions[role] = profile
			}
			assignments = append(assignments, Assignment{Regions: regions})
			return
		}
		role := roles[index]
		for _, profile := range profiles {
			if role == PrimaryRole && primaryRegion != "" && profile.ID != primaryRegion {
				continue
			}
			if !profile.HasPrerequisites(unit.Requirements[role]) {
				continue
			}
			if violatesDistinct(role, profile, selected, unit.DistinctFrom) {
				continue
			}
			selected[role] = profile
			visit(index + 1)
			delete(selected, role)
		}
	}
	visit(0)
	sort.SliceStable(assignments, func(i, j int) bool {
		return optionalAssignmentScore(assignments[i], unit.Optional) > optionalAssignmentScore(assignments[j], unit.Optional)
	})
	return assignments
}

func optionalAssignmentScore(assignment Assignment, optional map[string][]string) int {
	score := 0
	for role, requirements := range optional {
		profile, ok := assignment.Regions[role]
		if !ok {
			continue
		}
		for _, requirement := range requirements {
			if profile.HasPrerequisites([]string{requirement}) {
				score++
			}
		}
	}
	return score
}

func violatesDistinct(role string, profile fixtureconfig.RegionProfile, selected map[string]fixtureconfig.RegionProfile, distinct map[string]string) bool {
	if otherRole := distinct[role]; otherRole != "" {
		if other, ok := selected[otherRole]; ok && other.ID == profile.ID {
			return true
		}
	}
	for existingRole, existing := range selected {
		if distinct[existingRole] == role && existing.ID == profile.ID {
			return true
		}
	}
	return false
}

func requirementSignature(requirements map[string][]string, distinct map[string]string) string {
	parts := make([]string, 0, len(requirements))
	for _, role := range sortedRoles(requirements) {
		part := role + "=[" + strings.Join(requirements[role], ",") + "]"
		if other := distinct[role]; other != "" {
			part += "!=" + other
		}
		parts = append(parts, part)
	}
	return strings.Join(parts, ";")
}

func describeRequirements(requirements map[string][]string) string {
	parts := make([]string, 0, len(requirements))
	for _, role := range sortedRoles(requirements) {
		parts = append(parts, role+"=["+strings.Join(requirements[role], ",")+"]")
	}
	return strings.Join(parts, ", ")
}

func sortedRoles(requirements map[string][]string) []string {
	roles := make([]string, 0, len(requirements))
	for role := range requirements {
		if role != PrimaryRole {
			roles = append(roles, role)
		}
	}
	sort.Strings(roles)
	return append([]string{PrimaryRole}, roles...)
}

func uniqueSorted(values []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		out = append(out, value)
	}
	sort.Strings(out)
	return out
}

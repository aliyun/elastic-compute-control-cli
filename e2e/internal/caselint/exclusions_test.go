package caselint

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func writeExclusionLintFixture(t *testing.T) (cases, inputs, coveragePath string) {
	t.Helper()
	root := t.TempDir()
	cases = filepath.Join(root, "cases")
	inputs = filepath.Join(root, "fixtures", "inputs")
	coveragePath = filepath.Join(root, "coverage.yaml")
	mustMkdir(t, filepath.Join(cases, "ecs"))
	mustMkdir(t, inputs)
	mustWrite(t, coveragePath, `
version: 3
exclusions:
  - resource: ecs/instance
    reason: paid operations
    approval: maintainer design approval
resources:
  ecs:
    disk:
      operations:
        list:
          status: offline
          case: cases/ecs/disk.yaml
          fingerprint: sha256:0000000000000000000000000000000000000000000000000000000000000000
          time: "2026-07-15T00:00:00Z"
          reason: not-run
`)
	return cases, inputs, coveragePath
}

func TestCheckAllowsSiblingStepReadingExcludedResource(t *testing.T) {
	cases, inputs, coveragePath := writeExclusionLintFixture(t)
	mustWrite(t, filepath.Join(cases, "ecs", "disk.yaml"), `
resource: ecs/disk
steps:
  - name: list disks
    run: ecctl ecs disk list
  - name: read sibling instance
    run: ecctl ecs instance list
`)
	rep, err := Check(Options{CasesDir: cases, InputsDir: inputs, CoveragePath: coveragePath})
	if err != nil {
		t.Fatal(err)
	}
	if rep.Invalid != 0 {
		t.Fatalf("sibling step reading an excluded resource must lint: %+v", rep.Errors)
	}
}

func TestCheckRejectsPrimaryCaseForExcludedResource(t *testing.T) {
	cases, inputs, coveragePath := writeExclusionLintFixture(t)
	mustWrite(t, filepath.Join(cases, "ecs", "disk.yaml"), `
resource: ecs/disk
steps:
  - name: list disks
    run: ecctl ecs disk list
`)
	mustWrite(t, filepath.Join(cases, "ecs", "instance.yaml"), `
resource: ecs/instance
steps:
  - name: list instances
    run: ecctl ecs instance list
`)
	rep, err := Check(Options{CasesDir: cases, InputsDir: inputs, CoveragePath: coveragePath})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, validationError := range rep.Errors {
		if validationError.Code == "excluded_primary_resource" {
			found = true
		}
	}
	if !found {
		t.Fatalf("a primary case for an excluded resource must be rejected: %+v", rep.Errors)
	}
}

func TestCheckRejectsCoversExcludedResource(t *testing.T) {
	cases, inputs, coveragePath := writeExclusionLintFixture(t)
	mustWrite(t, filepath.Join(cases, "ecs", "disk.yaml"), `
resource: ecs/disk
covers: [ecs/instance]
steps:
  - name: list disks
    run: ecctl ecs disk list
`)
	rep, err := Check(Options{CasesDir: cases, InputsDir: inputs, CoveragePath: coveragePath})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, validationError := range rep.Errors {
		if validationError.Code == "excluded_primary_resource" {
			found = true
		}
	}
	if !found {
		t.Fatalf("covering an excluded resource as primary must be rejected: %+v", rep.Errors)
	}
}

func TestCheckRejectsInvalidExclusionFields(t *testing.T) {
	cases := []struct {
		name     string
		reason   string
		approval string
		field    string
	}{
		{"missing reason", "", "maintainer design approval", "reason"},
		{"missing approval", "paid operations", "", "approval"},
		{"whitespace reason", "   ", "maintainer design approval", "reason"},
		{"whitespace approval", "paid operations", "\t ", "approval"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			casesDir, inputs, coveragePath := writeExclusionLintFixture(t)
			mustWrite(t, coveragePath, fmt.Sprintf(`
version: 3
exclusions:
  - resource: ecs/instance
    reason: %q
    approval: %q
resources:
  ecs:
    disk:
      operations:
        list:
          status: offline
          case: cases/ecs/disk.yaml
          fingerprint: sha256:0000000000000000000000000000000000000000000000000000000000000000
          time: "2026-07-15T00:00:00Z"
          reason: not-run
`, tc.reason, tc.approval))
			mustWrite(t, filepath.Join(casesDir, "ecs", "disk.yaml"), `
resource: ecs/disk
steps:
  - name: list disks
    run: ecctl ecs disk list
`)
			rep, err := Check(Options{CasesDir: casesDir, InputsDir: inputs, CoveragePath: coveragePath})
			if err == nil {
				t.Fatalf("lint must reject exclusion with %s: %+v", tc.name, rep)
			}
			if !strings.Contains(err.Error(), "ecs/instance") || !strings.Contains(err.Error(), tc.field) {
				t.Fatalf("error must name resource and field, got: %v", err)
			}
		})
	}
}

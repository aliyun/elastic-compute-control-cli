package workflowpolicy

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/goccy/go-yaml"
)

func TestCoverageGate(t *testing.T) {
	t.Parallel()
	requireAPISyncTools(t, "awk")
	script := filepath.Join("..", "..", ".github", "scripts", "check-coverage.awk")
	for _, tt := range []struct {
		name, profile string
		pass          bool
	}{
		{"exact threshold", "mode: set\nx.go:1.1,2.1 95 1\nx.go:3.1,4.1 5 0\n", true},
		{"above threshold", "mode: atomic\nx.go:1.1,2.1 96 2\nx.go:3.1,4.1 4 0\n", true},
		{"rounded threshold fails", "mode: count\nx.go:1.1,2.1 94999 10\nx.go:3.1,4.1 5001 0\n", false},
		{"all uncovered", "mode: set\nx.go:1.1,2.1 100 0\n", false},
		{"empty", "", false},
		{"header only", "mode: set\n", false},
		{"zero statements", "mode: set\nx.go:1.1,2.1 0 1\n", false},
		{"missing header", "x.go:1.1,2.1 100 1\n", false},
		{"invalid mode", "mode: invalid\nx.go:1.1,2.1 100 1\n", false},
		{"invalid block", "mode: set\nx.go:1.1,2.1 100 1\ninvalid\n", false},
		{"invalid counts", "mode: set\nx.go:1.1,2.1 -1 1\n", false},
		{"cross package hit", "mode: set\nx.go:1.1,2.1 100 0\nx.go:1.1,2.1 100 1\n", true},
		{"duplicate blocks do not inflate coverage", "mode: set\nx.go:1.1,2.1 90 1\nx.go:1.1,2.1 90 1\nx.go:3.1,4.1 10 0\n", false},
		{"inconsistent block", "mode: set\nx.go:1.1,2.1 100 1\nx.go:1.1,2.1 101 1\n", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cmd := exec.Command("awk", "-f", script)
			cmd.Stdin = strings.NewReader(tt.profile)
			out, err := cmd.CombinedOutput()
			if (err == nil) != tt.pass {
				t.Fatalf("pass = %v, want %v: %s", err == nil, tt.pass, out)
			}
		})
	}
}

func TestCoverageGateReportsBelowThresholdWithoutRoundingUp(t *testing.T) {
	t.Parallel()
	requireAPISyncTools(t, "awk")
	cmd := exec.Command("awk", "-f", filepath.Join("..", "..", ".github", "scripts", "check-coverage.awk"))
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	cmd.Stdin = strings.NewReader("mode: set\nx.go:1.1,2.1 18646 1\nx.go:3.1,4.1 982 0\n")
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("coverage below 95%% passed: %s", out)
	}
	if !strings.Contains(string(out), "94.996943% (18646/19628); required: 95%") {
		t.Fatalf("coverage report hides the shortfall: %s", out)
	}
}

func TestCIEnforcesCoverage(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile(filepath.Join("..", "..", ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	var workflow struct {
		Jobs map[string]apiSyncWorkflowJob `yaml:"jobs"`
	}
	if err := yaml.Unmarshal(raw, &workflow); err != nil {
		t.Fatal(err)
	}
	for _, step := range workflow.Jobs["full-tests"].Steps {
		if step.Run == "make ci-test" && step.If == "" {
			return
		}
	}
	t.Fatal("Full CI must unconditionally run make ci-test")
}

func TestCIEnforcesBranchCoverage(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile(filepath.Join("..", "..", ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	var workflow struct {
		Jobs map[string]apiSyncWorkflowJob `yaml:"jobs"`
	}
	if err := yaml.Unmarshal(raw, &workflow); err != nil {
		t.Fatal(err)
	}
	var tooling, gate, artifact bool
	for _, step := range workflow.Jobs["full-tests"].Steps {
		if step.Run == "node --test .github/scripts/branch-coverage.test.mjs" && step.If == "" {
			tooling = true
		}
		if step.Run == "make branch-coverage" && step.If == "" {
			gate = true
		}
		if step.Uses == "actions/upload-artifact@v4" && workflowString(step.With["path"]) == "reports/branch-coverage/" && strings.Contains(step.If, "!cancelled()") {
			artifact = true
		}
	}
	if !tooling || !gate || !artifact {
		t.Fatalf("CI branch coverage tooling=%t gate=%t failure artifacts=%t", tooling, gate, artifact)
	}
}

func TestCIReportsRequiredTestResultForBothPaths(t *testing.T) {
	t.Parallel()
	requireAPISyncTools(t, "bash")
	raw, err := os.ReadFile(filepath.Join("..", "..", ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	var workflow struct {
		Jobs struct {
			Test struct {
				Needs []string              `yaml:"needs"`
				If    string                `yaml:"if"`
				Steps []apiSyncWorkflowStep `yaml:"steps"`
			} `yaml:"test"`
		} `yaml:"jobs"`
	}
	if err := yaml.Unmarshal(raw, &workflow); err != nil {
		t.Fatal(err)
	}
	job := workflow.Jobs.Test
	if job.If != "always()" || !slices.Contains(job.Needs, "source-privacy") ||
		!slices.Contains(job.Needs, "full-tests") || !slices.Contains(job.Needs, "cask-install") || len(job.Steps) != 1 {
		t.Fatal("CI must report the required test result after either test path")
	}
	for _, tt := range []struct {
		name, fast, full, cask, privacy string
		success                         bool
	}{
		{"full tests pass", "false", "success", "skipped", "success", true},
		{"full tests fail", "false", "failure", "skipped", "success", false},
		{"full tests missing", "false", "skipped", "skipped", "success", false},
		{"cask install passes", "true", "skipped", "success", "success", true},
		{"cask install fails", "true", "skipped", "failure", "success", false},
		{"cask install missing", "true", "skipped", "skipped", "success", false},
		{"privacy failure blocks full tests", "false", "success", "skipped", "failure", false},
		{"privacy skipped blocks cask", "true", "skipped", "success", "skipped", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cmd := exec.Command("bash", "-c", job.Steps[0].Run)
			cmd.Env = append(os.Environ(), "FAST="+tt.fast, "FULL_RESULT="+tt.full,
				"CASK_RESULT="+tt.cask, "PRIVACY_RESULT="+tt.privacy)
			out, err := cmd.CombinedOutput()
			if (err == nil) != tt.success {
				t.Fatalf("required test success=%t, want %t: %s", err == nil, tt.success, out)
			}
		})
	}
}

func TestBranchCoverageMakeTargetsPropagateFailures(t *testing.T) {
	t.Parallel()
	requireAPISyncTools(t, "make")
	makefile, err := os.ReadFile(filepath.Join("..", "..", "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{"branch-coverage", "branch-coverage-report"} {
		for _, exit := range []string{"0", "1"} {
			t.Run(target+"/exit-"+exit, func(t *testing.T) {
				dir := t.TempDir()
				goStub := `#!/bin/sh
case "$1" in
env)
  case "$2" in
  GOHOSTOS) printf '%s\n' "$BRANCH_HOST_OS" ;;
  GOHOSTARCH) printf '%s\n' "$BRANCH_HOST_ARCH" ;;
  *) exit 99 ;;
  esac ;;
run) test "$2" = ./cmd/openapimeta-sync && test "$3" = -check ;;
*) exit 99 ;;
esac
`
				nodeStub := "#!/bin/sh\nprintf '%s\\n' \"$@\" > \"$BRANCH_TEST_ARGS\"\nexit \"$BRANCH_TEST_EXIT\"\n"
				for name, data := range map[string][]byte{"Makefile": makefile, "go": []byte(goStub), "node": []byte(nodeStub)} {
					if err := os.WriteFile(filepath.Join(dir, name), data, 0o700); err != nil {
						t.Fatal(err)
					}
				}
				argsPath := filepath.Join(dir, "args")
				cmd := exec.Command("make", "--no-print-directory", target)
				cmd.Dir = dir
				cmd.Env = append(os.Environ(), "MAKEFLAGS=", "PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"),
					"BRANCH_TEST_ARGS="+argsPath, "BRANCH_TEST_EXIT="+exit, "BRANCH_HOST_OS="+runtime.GOOS, "BRANCH_HOST_ARCH="+runtime.GOARCH)
				out, err := cmd.CombinedOutput()
				if (err == nil) != (exit == "0") {
					t.Fatalf("collector exit %s was not propagated: %v\n%s", exit, err, out)
				}
				args, err := os.ReadFile(argsPath)
				if err != nil {
					t.Fatal(err)
				}
				want := ".github/scripts/branch-coverage.mjs\n"
				if target == "branch-coverage-report" {
					want += "--report-only\n"
				}
				want += "./internal/...\n./pkg/...\n./cmd/...\n./specs/...\n"
				if string(args) != want {
					t.Fatalf("wrong branch collection scope or gate: %q, want %q", args, want)
				}
			})
		}
	}
}

func TestCoverageMakeTargetPropagatesFailures(t *testing.T) {
	t.Parallel()
	requireAPISyncTools(t, "make", "awk")
	makefile, err := os.ReadFile(filepath.Join("..", "..", "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	script, err := os.ReadFile(filepath.Join("..", "..", ".github", "scripts", "check-coverage.awk"))
	if err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{"coverage", "ci-test"} {
		for _, tt := range []struct {
			name, listExit, testExit, profile string
			pass                              bool
		}{
			{"threshold passes", "0", "0", "mode: set\nx.go:1.1,2.1 95 1\nx.go:3.1,4.1 5 0\n", true},
			{"coverage fails", "0", "0", "mode: set\nx.go:1.1,2.1 94 1\nx.go:3.1,4.1 6 0\n", false},
			{"tests fail despite full coverage", "0", "1", "mode: set\nx.go:1.1,2.1 100 1\n", false},
			{"listing fails despite stale profile", "1", "0", "", false},
		} {
			t.Run(target+"/"+tt.name, func(t *testing.T) {
				dir := t.TempDir()
				for _, path := range []string{"bin", "reports", ".github/scripts"} {
					if err := os.MkdirAll(filepath.Join(dir, path), 0o700); err != nil {
						t.Fatal(err)
					}
				}
				for path, raw := range map[string][]byte{"Makefile": makefile, ".github/scripts/check-coverage.awk": script, "reports/coverage.out": []byte("mode: set\nx.go:1.1,2.1 100 1\n")} {
					if err := os.WriteFile(filepath.Join(dir, path), raw, 0o600); err != nil {
						t.Fatal(err)
					}
				}
				stub := `#!/bin/sh
case "$1" in
env)
  case "$2" in
  GOHOSTOS) printf '%s\n' "$COVERAGE_TEST_HOST_OS" ;;
  GOHOSTARCH) printf '%s\n' "$COVERAGE_TEST_HOST_ARCH" ;;
  *) exit 99 ;;
  esac ;;
run)
  case "$2" in
  ./cmd/openapimeta-sync) test "$3" = -check ;;
  gotest.tools/gotestsum@v1.13.0)
    test "$3" = --junitfile && test "$4" = reports/testcase.xml || exit 99
    printf '<testsuites/>\n' > reports/testcase.xml
    printf '%s' "$PROFILE" > reports/coverage.out
    printf '%s\n' "$@" > test-args
    exit "$TEST_EXIT" ;;
  github.com/boumenot/gocover-cobertura@v1.5.0)
    test "$3" = -strict || exit 99
    cat >/dev/null
    printf '<coverage/>\n' ;;
  *) exit 99 ;;
  esac ;;
tool) test "$2" = cover ;;
list) printf '%s\n' example/pkg example/cmd/specgen; exit "$LIST_EXIT" ;;
test) printf '%s' "$PROFILE" > reports/coverage.out; printf '%s\n' "$@" > test-args; exit "$TEST_EXIT" ;;
*) exit 99 ;;
esac
`
				if err := os.WriteFile(filepath.Join(dir, "bin", "go"), []byte(stub), 0o700); err != nil {
					t.Fatal(err)
				}
				cmd := exec.Command("make", "--no-print-directory", target)
				cmd.Dir = dir
				cmd.Env = append(os.Environ(), "MAKEFLAGS=", "PATH="+filepath.Join(dir, "bin")+string(os.PathListSeparator)+os.Getenv("PATH"), "LIST_EXIT="+tt.listExit, "TEST_EXIT="+tt.testExit, "PROFILE="+tt.profile,
					"COVERAGE_TEST_HOST_OS="+runtime.GOOS, "COVERAGE_TEST_HOST_ARCH="+runtime.GOARCH)
				out, err := cmd.CombinedOutput()
				if (err == nil) != tt.pass {
					t.Fatalf("pass=%t, want %t: %s", err == nil, tt.pass, out)
				}
				if tt.listExit != "0" {
					if _, err := os.Stat(filepath.Join(dir, "reports", "coverage.out")); !os.IsNotExist(err) {
						t.Fatalf("stale profile survived listing failure: %v", err)
					}
				} else {
					args, err := os.ReadFile(filepath.Join(dir, "test-args"))
					if err != nil || !strings.Contains(string(args), "-coverpkg=example/pkg\n") || strings.Contains(string(args), "specgen") {
						t.Fatalf("wrong test scope: %q, %v", args, err)
					}
					if target == "ci-test" {
						for _, report := range []string{"testcase.xml", "coverage.xml"} {
							if _, err := os.Stat(filepath.Join(dir, "reports", report)); err != nil {
								t.Fatalf("report missing after test exit %s: %s: %v", tt.testExit, report, err)
							}
						}
					}
				}
			})
		}
	}
}

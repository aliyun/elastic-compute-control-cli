package runner

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/aliyun/elastic-compute-control-cli/e2e/internal/report"
	"github.com/aliyun/elastic-compute-control-cli/e2e/internal/scenario"
)

// ListRepoSyncTask is newest-first, so paginating while another step creates a
// task can shift the head between page 1 and page 2 and repeat the same task ID.
// The lifecycle case must therefore fence both pagination reads behind every
// task-creating step.
func TestSyncTaskPaginationStepsDependOnEveryTaskCreator(t *testing.T) {
	suite, err := scenario.Load(filepath.Join("..", "..", "cases", "acr", "sync-task-lifecycle.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	index := make(map[string]scenario.Step, len(suite.Steps))
	for _, step := range suite.Steps {
		index[step.Name] = step
	}
	var creators []string
	for _, step := range suite.Steps {
		if !strings.Contains(step.Run, "ecctl acr sync-task create") {
			continue
		}
		if step.Exit != nil && *step.Exit != 0 {
			continue
		}
		creators = append(creators, step.Name)
	}
	if len(creators) == 0 {
		t.Fatalf("no sync-task creator steps found in lifecycle case")
	}
	for _, page := range []string{"list first page", "list second page"} {
		step, ok := index[page]
		if !ok {
			t.Fatalf("pagination step %q is missing", page)
		}
		ancestors := transitiveDependencies(index, step)
		for _, creator := range creators {
			if !ancestors[creator] {
				t.Fatalf("pagination step %q does not wait for task creator %q; concurrent creates can shift pages", page, creator)
			}
		}
	}
	if _, ok := index["list first page"].Capture["first_page_task_id"]; !ok {
		t.Fatalf("list first page no longer captures first_page_task_id")
	}
	second := index["list second page"]
	distinctID := false
	for _, assertion := range second.Assert {
		if strings.Contains(assertion, "first_page_task_id") && strings.Contains(assertion, "!=") {
			distinctID = true
		}
	}
	if !distinctID {
		t.Fatalf("list second page no longer asserts a distinct task ID: %v", second.Assert)
	}
}

func transitiveDependencies(index map[string]scenario.Step, step scenario.Step) map[string]bool {
	ancestors := map[string]bool{}
	queue := append([]string(nil), step.DependsOn...)
	for len(queue) > 0 {
		name := queue[0]
		queue = queue[1:]
		if ancestors[name] {
			continue
		}
		ancestors[name] = true
		queue = append(queue, index[name].DependsOn...)
	}
	return ancestors
}

// Create-command completion does not guarantee ListRepoSyncTask visibility:
// the list index can lag a terminal task, insert it at the head between two
// page reads and repeat the page-1 ID (live L6 failure). Both pagination reads
// must therefore also depend on a bounded stabilization poll that only passes
// once every created task is visible in a single list read.
func TestSyncTaskListVisibilityStabilizationFence(t *testing.T) {
	suite, err := scenario.Load(filepath.Join("..", "..", "cases", "acr", "sync-task-lifecycle.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	index := make(map[string]scenario.Step, len(suite.Steps))
	for _, step := range suite.Steps {
		index[step.Name] = step
	}
	var creators []scenario.Step
	for _, step := range suite.Steps {
		if !strings.Contains(step.Run, "ecctl acr sync-task create") {
			continue
		}
		if step.Exit != nil && *step.Exit != 0 {
			continue
		}
		creators = append(creators, step)
	}
	if len(creators) == 0 {
		t.Fatalf("no sync-task creator steps found in lifecycle case")
	}
	stable, ok := index["list visibility stable"]
	if !ok {
		t.Fatalf("list visibility stabilization step is missing")
	}
	if stable.Poll == nil {
		t.Fatalf("list visibility stable must declare a bounded poll, got none")
	}
	if _, _, err := stable.Poll.Durations(); err != nil {
		t.Fatalf("list visibility stable poll budget is invalid: %v", err)
	}
	if !strings.Contains(stable.Run, "ecctl acr sync-task list") {
		t.Fatalf("list visibility stable must poll the list command, got %q", stable.Run)
	}
	if strings.TrimSpace(stable.Teardown) != "" {
		t.Fatalf("list visibility stable must not declare teardown")
	}
	ancestors := transitiveDependencies(index, stable)
	for _, creator := range creators {
		if !ancestors[creator.Name] {
			t.Fatalf("list visibility stable does not wait for task creator %q", creator.Name)
		}
		capture := ""
		for name, path := range creator.Capture {
			if path == "id" {
				capture = name
			}
		}
		if capture == "" {
			t.Fatalf("task creator %q does not capture its task id", creator.Name)
		}
		mentioned := false
		for _, assertion := range stable.Assert {
			if strings.Contains(assertion, "{{."+capture+"}}") {
				mentioned = true
			}
		}
		if !mentioned {
			t.Fatalf("list visibility stable does not assert visibility of %q (capture %s): %v", creator.Name, capture, stable.Assert)
		}
	}
	for _, page := range []string{"list first page", "list second page"} {
		step, ok := index[page]
		if !ok {
			t.Fatalf("pagination step %q is missing", page)
		}
		if !transitiveDependencies(index, step)["list visibility stable"] {
			t.Fatalf("pagination step %q does not wait for list visibility stabilization", page)
		}
	}
}

// The index-lag race is distinct from a concurrent create: every create has
// completed before page 1, yet the newest task only enters the list between
// the two page reads. Without stabilization the head shifts and page 2 repeats
// the page-1 ID; with the stabilization poll the pages stay distinct.
func TestSyncTaskListIndexLagRaceReproducesAndStabilizationPollFixes(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake uses a bash script")
	}
	for _, test := range []struct {
		name            string
		steps           string
		wantFirstPage   string
		wantSecondPage  string
		wantDistinctIDs bool
		wantStabilize   string
	}{
		{
			name: "index lag without stabilization repeats the head task ID",
			steps: `
  - name: create seed
    run: ecctl acr sync-task create --id rst-seed
  - name: create lagged
    depends_on: [create seed]
    run: ecctl acr sync-task create --id rst-lagged --lag-index
  - name: list first page
    depends_on: [create lagged]
    run: ecctl acr sync-task list --page 1
  - name: list second page
    depends_on: [list first page]
    run: ecctl acr sync-task list --page 2
`,
			wantFirstPage:   "rst-seed",
			wantSecondPage:  "rst-seed",
			wantDistinctIDs: false,
		},
		{
			name: "stabilization poll waits for index visibility and keeps pages distinct",
			steps: `
  - name: create seed
    run: ecctl acr sync-task create --id rst-seed
  - name: create lagged
    depends_on: [create seed]
    run: ecctl acr sync-task create --id rst-lagged --lag-index
  - name: list visibility stable
    depends_on: [create lagged]
    run: ecctl acr sync-task list --stabilize
    poll:
      interval: 10ms
      timeout: 2s
    assert:
      - 'len($.tasks[?(@.id == "rst-lagged")]) == 1'
  - name: list first page
    depends_on: [list visibility stable]
    run: ecctl acr sync-task list --page 1
  - name: list second page
    depends_on: [list visibility stable, list first page]
    run: ecctl acr sync-task list --page 2
`,
			wantFirstPage:   "rst-lagged",
			wantSecondPage:  "rst-seed",
			wantDistinctIDs: true,
			wantStabilize:   "2",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			fake := filepath.Join(dir, "ecctl")
			if err := os.WriteFile(fake, []byte(`#!/usr/bin/env bash
set -euo pipefail
cmd="$*"
if [[ "$cmd" == *" create "* ]]; then
  id=""
  prev=""
  for arg in "$@"; do
    if [[ "$prev" == "--id" ]]; then id="$arg"; fi
    prev="$arg"
  done
  if [[ "$cmd" == *"--lag-index"* ]]; then
    printf '%s\n' "$id" > "$FAKE_DIR/pending"
  else
    printf '%s\n' "$id" >> "$FAKE_DIR/tasks"
  fi
  exit 0
fi
if [[ "$cmd" == *" list "* ]]; then
  count=0
  if [[ -f "$FAKE_DIR/list.count" ]]; then count="$(cat "$FAKE_DIR/list.count")"; fi
  count=$((count+1))
  printf '%s\n' "$count" > "$FAKE_DIR/list.count"
  if [[ -f "$FAKE_DIR/pending" && "$count" -ge 2 ]]; then
    { cat "$FAKE_DIR/pending"; cat "$FAKE_DIR/tasks"; } > "$FAKE_DIR/tasks.new"
    mv "$FAKE_DIR/tasks.new" "$FAKE_DIR/tasks"
    mv "$FAKE_DIR/pending" "$FAKE_DIR/indexed"
  fi
  if [[ "$cmd" == *"--stabilize"* ]]; then
    printf 'stabilize=%s\n' "$count" >> "$FAKE_OUT"
    json='{"tasks":['
    first=1
    while IFS= read -r line; do
      if [[ "$first" -eq 0 ]]; then json+=','; fi
      json+='{"id":"'"$line"'"}'
      first=0
    done < "$FAKE_DIR/tasks"
    json+=']}'
    printf '%s\n' "$json"
    exit 0
  fi
  page=""
  prev=""
  for arg in "$@"; do
    if [[ "$prev" == "--page" ]]; then page="$arg"; fi
    prev="$arg"
  done
  task="$(sed -n "${page}p" "$FAKE_DIR/tasks")"
  printf 'page%s=%s\n' "$page" "$task" >> "$FAKE_OUT"
  printf '{"id":"%s","page":%s}\n' "$task" "$page"
  exit 0
fi
exit 1
`), 0o755); err != nil {
				t.Fatal(err)
			}
			casesDir := filepath.Join(dir, "cases")
			if err := os.MkdirAll(casesDir, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(casesDir, "sync-task.yaml"), []byte(
				"resource: acr/sync-task\nexecution: dag\nsteps:\n"+test.steps), 0o644); err != nil {
				t.Fatal(err)
			}
			stateDir := filepath.Join(dir, "state")
			if err := os.MkdirAll(stateDir, 0o755); err != nil {
				t.Fatal(err)
			}
			outPath := filepath.Join(dir, "pages.log")
			t.Setenv("FAKE_DIR", stateDir)
			t.Setenv("FAKE_OUT", outPath)
			run, err := Run(context.Background(), Options{
				CasesDir: casesDir, InputsDir: filepath.Join(dir, "inputs"),
				RunName: "test", RunID: "test", EcctlBin: fake, Parallel: 2, StepTimeout: 5 * time.Second,
			})
			if err != nil || run.Summary.Failed != 0 {
				t.Fatalf("run = %+v, err = %v", run, err)
			}
			pages := map[string]string{}
			data, err := os.ReadFile(outPath)
			if err != nil {
				t.Fatal(err)
			}
			for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
				key, value, ok := strings.Cut(line, "=")
				if !ok {
					t.Fatalf("unexpected page log line %q", line)
				}
				pages[key] = value
			}
			if pages["page1"] != test.wantFirstPage || pages["page2"] != test.wantSecondPage {
				t.Fatalf("pagination pages = %v, want page1=%q page2=%q", pages, test.wantFirstPage, test.wantSecondPage)
			}
			if distinct := pages["page1"] != pages["page2"]; distinct != test.wantDistinctIDs {
				t.Fatalf("pages distinct = %t, want %t: %v", distinct, test.wantDistinctIDs, pages)
			}
			if test.wantStabilize != "" && pages["stabilize"] != test.wantStabilize {
				t.Fatalf("stabilization list attempts = %q, want %q (poll must retry until the lagged task is indexed)", pages["stabilize"], test.wantStabilize)
			}
		})
	}
}

func TestSyncTaskPaginationRaceReproducesDuplicatePageAndFencedPagesStayStable(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake uses a bash script")
	}
	for _, test := range []struct {
		name            string
		steps           string
		wantFirstPage   string
		wantSecondPage  string
		wantDistinctIDs bool
	}{
		{
			name: "concurrent create without dependency repeats the head task ID",
			steps: `
  - name: create seed
    run: ecctl acr sync-task create --id rst-seed
  - name: list first page
    depends_on: [create seed]
    run: ecctl acr sync-task list --page 1
  - name: list second page
    depends_on: [list first page]
    run: ecctl acr sync-task list --page 2 --wait-insert
  - name: create concurrent
    depends_on: [list first page]
    run: ecctl acr sync-task create --id rst-concurrent --after-page1 --release-page2
`,
			wantFirstPage:   "rst-seed",
			wantSecondPage:  "rst-seed",
			wantDistinctIDs: false,
		},
		{
			name: "pagination declared after every creator keeps pages distinct",
			steps: `
  - name: create seed
    run: ecctl acr sync-task create --id rst-seed
  - name: create concurrent
    depends_on: [create seed]
    run: ecctl acr sync-task create --id rst-concurrent
  - name: list first page
    depends_on: [create seed, create concurrent]
    run: ecctl acr sync-task list --page 1
  - name: list second page
    depends_on: [list first page]
    run: ecctl acr sync-task list --page 2
`,
			wantFirstPage:   "rst-concurrent",
			wantSecondPage:  "rst-seed",
			wantDistinctIDs: true,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			fake := filepath.Join(dir, "ecctl")
			if err := os.WriteFile(fake, []byte(`#!/usr/bin/env bash
set -euo pipefail
cmd="$*"
if [[ "$cmd" == *" create "* ]]; then
  id=""
  prev=""
  for arg in "$@"; do
    if [[ "$prev" == "--id" ]]; then id="$arg"; fi
    prev="$arg"
  done
  if [[ "$cmd" == *"--after-page1"* ]]; then
    while [[ ! -f "$FAKE_DIR/page1.done" ]]; do sleep 0.01; done
  fi
  if [[ -f "$FAKE_DIR/tasks" ]]; then
    { printf '%s\n' "$id"; cat "$FAKE_DIR/tasks"; } > "$FAKE_DIR/tasks.new"
  else
    printf '%s\n' "$id" > "$FAKE_DIR/tasks.new"
  fi
  mv "$FAKE_DIR/tasks.new" "$FAKE_DIR/tasks"
  if [[ "$cmd" == *"--release-page2"* ]]; then touch "$FAKE_DIR/page2.ready"; fi
  exit 0
fi
if [[ "$cmd" == *" list "* ]]; then
  page=""
  prev=""
  for arg in "$@"; do
    if [[ "$prev" == "--page" ]]; then page="$arg"; fi
    prev="$arg"
  done
  if [[ "$cmd" == *"--wait-insert"* ]]; then
    while [[ ! -f "$FAKE_DIR/page2.ready" ]]; do sleep 0.01; done
  fi
  task=""
  if [[ -f "$FAKE_DIR/tasks" ]]; then task="$(sed -n "${page}p" "$FAKE_DIR/tasks")"; fi
  printf 'page%s=%s\n' "$page" "$task" >> "$FAKE_OUT"
  if [[ "$page" == "1" ]]; then touch "$FAKE_DIR/page1.done"; fi
  printf '{"id":"%s","page":%s}\n' "$task" "$page"
  exit 0
fi
exit 1
`), 0o755); err != nil {
				t.Fatal(err)
			}
			casesDir := filepath.Join(dir, "cases")
			if err := os.MkdirAll(casesDir, 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(casesDir, "sync-task.yaml"), []byte(
				"resource: acr/sync-task\nexecution: dag\nsteps:\n"+test.steps), 0o644); err != nil {
				t.Fatal(err)
			}
			stateDir := filepath.Join(dir, "state")
			if err := os.MkdirAll(stateDir, 0o755); err != nil {
				t.Fatal(err)
			}
			outPath := filepath.Join(dir, "pages.log")
			t.Setenv("FAKE_DIR", stateDir)
			t.Setenv("FAKE_OUT", outPath)
			run, err := Run(context.Background(), Options{
				CasesDir: casesDir, InputsDir: filepath.Join(dir, "inputs"),
				RunName: "test", RunID: "test", EcctlBin: fake, Parallel: 2, StepTimeout: 5 * time.Second,
			})
			if err != nil || run.Summary.Failed != 0 {
				t.Fatalf("run = %+v, err = %v", run, err)
			}
			pages := map[string]string{}
			data, err := os.ReadFile(outPath)
			if err != nil {
				t.Fatal(err)
			}
			for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
				key, value, ok := strings.Cut(line, "=")
				if !ok {
					t.Fatalf("unexpected page log line %q", line)
				}
				pages[key] = value
			}
			if pages["page1"] != test.wantFirstPage || pages["page2"] != test.wantSecondPage {
				t.Fatalf("pagination pages = %v, want page1=%q page2=%q", pages, test.wantFirstPage, test.wantSecondPage)
			}
			if distinct := pages["page1"] != pages["page2"]; distinct != test.wantDistinctIDs {
				t.Fatalf("pages distinct = %t, want %t: %v", distinct, test.wantDistinctIDs, pages)
			}
		})
	}
}

const syncTaskIndexRebuildFake = `#!/usr/bin/env bash
set -euo pipefail
cmd="$*"
if [[ "$cmd" == *" create "* ]]; then
  id=""
  prev=""
  for arg in "$@"; do
    if [[ "$prev" == "--id" ]]; then id="$arg"; fi
    prev="$arg"
  done
  if [[ "$cmd" == *"--lag-index"* ]]; then
    printf '%s\n' "$id" > "$FAKE_DIR/pending"
  elif [[ -f "$FAKE_DIR/tasks" ]]; then
    { printf '%s\n' "$id"; cat "$FAKE_DIR/tasks"; } > "$FAKE_DIR/tasks.new"
    mv "$FAKE_DIR/tasks.new" "$FAKE_DIR/tasks"
  else
    printf '%s\n' "$id" > "$FAKE_DIR/tasks"
  fi
  exit 0
fi
if [[ "$cmd" == *" list "* ]]; then
  count=0
  if [[ -f "$FAKE_DIR/list.count" ]]; then count="$(cat "$FAKE_DIR/list.count")"; fi
  count=$((count+1))
  printf '%s\n' "$count" > "$FAKE_DIR/list.count"
  if [[ -f "$FAKE_DIR/pending" && "$count" -ge "$FAKE_REBUILD_AT" ]]; then
    { cat "$FAKE_DIR/pending"; head -n 1 "$FAKE_DIR/tasks"; } > "$FAKE_DIR/tasks.new"
    mv "$FAKE_DIR/tasks.new" "$FAKE_DIR/tasks"
    mv "$FAKE_DIR/pending" "$FAKE_DIR/indexed"
  fi
  members="$(paste -sd, "$FAKE_DIR/tasks")"
  total="$(wc -l < "$FAKE_DIR/tasks" | tr -d ' ')"
  printf 'read=%s:%s\n' "$total" "$members" >> "$FAKE_OUT"
  json='{"sync_tasks":['
  first=1
  while IFS= read -r line; do
    if [[ "$first" -eq 0 ]]; then json+=','; fi
    json+='{"id":"'"$line"'"}'
    first=0
  done < "$FAKE_DIR/tasks"
  json+='],"total":'"$total"'}'
  if [[ "$cmd" == *"--stabilize"* ]]; then
    printf 'stabilize=%s\n' "$count" >> "$FAKE_OUT"
    printf '%s\n' "$json"
    exit 0
  fi
  page=""
  prev=""
  for arg in "$@"; do
    if [[ "$prev" == "--page" ]]; then page="$arg"; fi
    prev="$arg"
  done
  task="$(sed -n "${page}p" "$FAKE_DIR/tasks")"
  printf 'page%s=%s\n' "$page" "$task" >> "$FAKE_OUT"
  printf '{"sync_tasks":[{"id":"%s"}],"pagination":{"page":%s,"limit":1,"returned":1},"total":%s}\n' "$task" "$page" "$total"
  exit 0
fi
exit 1
`

func runSyncTaskFakeCase(t *testing.T, fakeScript, steps string) (*report.Run, map[string]string, []string) {
	t.Helper()
	dir := t.TempDir()
	fake := filepath.Join(dir, "ecctl")
	if err := os.WriteFile(fake, []byte(fakeScript), 0o755); err != nil {
		t.Fatal(err)
	}
	casesDir := filepath.Join(dir, "cases")
	if err := os.MkdirAll(casesDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(casesDir, "sync-task.yaml"), []byte(
		"resource: acr/sync-task\nexecution: dag\nsteps:\n"+steps), 0o644); err != nil {
		t.Fatal(err)
	}
	stateDir := filepath.Join(dir, "state")
	if err := os.MkdirAll(stateDir, 0o755); err != nil {
		t.Fatal(err)
	}
	outPath := filepath.Join(dir, "reads.log")
	t.Setenv("FAKE_DIR", stateDir)
	t.Setenv("FAKE_OUT", outPath)
	run, err := Run(context.Background(), Options{
		CasesDir: casesDir, InputsDir: filepath.Join(dir, "inputs"),
		RunName: "test", RunID: "test", EcctlBin: fake, Parallel: 2, StepTimeout: 5 * time.Second,
	})
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	keyValues := map[string]string{}
	var reads []string
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			t.Fatalf("unexpected read log line %q", line)
		}
		if key == "read" {
			reads = append(reads, value)
			continue
		}
		keyValues[key] = value
	}
	return run, keyValues, reads
}

func syncTaskCaseStep(t *testing.T, run *report.Run, name string) report.Step {
	t.Helper()
	if len(run.Cases) != 1 {
		t.Fatalf("cases = %d, want exactly 1: %+v", len(run.Cases), run.Cases)
	}
	for _, step := range run.Cases[0].Steps {
		if step.Name == name {
			return step
		}
	}
	t.Fatalf("step %q is missing from case %+v", name, run.Cases[0])
	return report.Step{}
}

// The index can also rebuild with a constant total: a stale member is swapped
// for the lagged task while the count stays the same. A stabilization check
// that only looks at the total passes before the swap and the pages repeat the
// head ID; asserting each created task ID is visible waits out the swap.
func TestSyncTaskListConstantTotalMembershipChangeNeedsMemberVisibilityAssertions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake uses a bash script")
	}
	for _, test := range []struct {
		name            string
		rebuildAt       string
		stabilizeChecks string
		secondPage      string
		wantFirstPage   string
		wantSecondPage  string
		wantDistinctIDs bool
		wantStabilize   string
	}{
		{
			name:      "total-only stabilization passes early and pages repeat the head task ID",
			rebuildAt: "3",
			stabilizeChecks: `    expect:
      $.sync_tasks: { type: array, len: 2 }
      $.total: { eq: 2 }
`,
			secondPage: `  - name: list second page
    depends_on: [list first page]
    run: ecctl acr sync-task list --page 2
`,
			wantFirstPage:   "rst-seed",
			wantSecondPage:  "rst-seed",
			wantDistinctIDs: false,
			wantStabilize:   "1",
		},
		{
			name:      "member visibility stabilization waits for the rebuild and keeps pages distinct",
			rebuildAt: "2",
			stabilizeChecks: `    expect:
      $.sync_tasks: { type: array, len: 2 }
      $.total: { eq: 2 }
    assert:
      - 'len($.sync_tasks[?(@.id == "rst-seed")]) == 1'
      - 'len($.sync_tasks[?(@.id == "rst-lagged")]) == 1'
`,
			secondPage: `  - name: list second page
    depends_on: [list visibility stable, list first page]
    run: ecctl acr sync-task list --page 2
    assert:
      - 'len($.sync_tasks[?(@.id != "{{.first_page_task_id}}")]) == 1'
`,
			wantFirstPage:   "rst-lagged",
			wantSecondPage:  "rst-seed",
			wantDistinctIDs: true,
			wantStabilize:   "2",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("FAKE_REBUILD_AT", test.rebuildAt)
			steps := `
  - name: create stale
    run: ecctl acr sync-task create --id rst-stale
  - name: create seed
    depends_on: [create stale]
    run: ecctl acr sync-task create --id rst-seed
  - name: create lagged
    depends_on: [create seed]
    run: ecctl acr sync-task create --id rst-lagged --lag-index
  - name: list visibility stable
    depends_on: [create lagged]
    run: ecctl acr sync-task list --stabilize
    poll:
      interval: 10ms
      timeout: 2s
` + test.stabilizeChecks + `  - name: list first page
    depends_on: [list visibility stable]
    run: ecctl acr sync-task list --page 1
    capture:
      first_page_task_id: $.sync_tasks[0].id
` + test.secondPage
			run, pages, reads := runSyncTaskFakeCase(t, syncTaskIndexRebuildFake, steps)
			if run.Summary.Failed != 0 {
				t.Fatalf("run failed: %+v", run.Summary)
			}
			if pages["page1"] != test.wantFirstPage || pages["page2"] != test.wantSecondPage {
				t.Fatalf("pagination pages = %v, want page1=%q page2=%q", pages, test.wantFirstPage, test.wantSecondPage)
			}
			if distinct := pages["page1"] != pages["page2"]; distinct != test.wantDistinctIDs {
				t.Fatalf("pages distinct = %t, want %t: %v", distinct, test.wantDistinctIDs, pages)
			}
			if pages["stabilize"] != test.wantStabilize {
				t.Fatalf("stabilization list attempts = %q, want %q", pages["stabilize"], test.wantStabilize)
			}
			if len(reads) < 2 {
				t.Fatalf("reads = %v, want at least two list reads", reads)
			}
			for _, read := range reads {
				total, _, ok := strings.Cut(read, ":")
				if !ok || total != "2" {
					t.Fatalf("read %q changed the total; the scenario must keep the total constant", read)
				}
			}
			if reads[0] != "2:rst-seed,rst-stale" || reads[len(reads)-1] != "2:rst-lagged,rst-seed" {
				t.Fatalf("reads = %v, want a constant-total membership swap from stale to lagged", reads)
			}
		})
	}
}

// If a created task never becomes visible, the bounded stabilization poll must
// exhaust its budget and fail the whole case; the pagination reads must be
// skipped instead of running against an incomplete result set.
func TestSyncTaskListVisibilityTimeoutFailsWholeCase(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake uses a bash script")
	}
	t.Setenv("FAKE_REBUILD_AT", "1000")
	steps := `
  - name: create seed
    run: ecctl acr sync-task create --id rst-seed
  - name: create lagged
    depends_on: [create seed]
    run: ecctl acr sync-task create --id rst-lagged --lag-index
  - name: list visibility stable
    depends_on: [create lagged]
    run: ecctl acr sync-task list --stabilize
    poll:
      interval: 10ms
      timeout: 150ms
    expect:
      $.sync_tasks: { type: array, len: 2 }
      $.total: { eq: 2 }
    assert:
      - 'len($.sync_tasks[?(@.id == "rst-seed")]) == 1'
      - 'len($.sync_tasks[?(@.id == "rst-lagged")]) == 1'
  - name: list first page
    depends_on: [list visibility stable]
    run: ecctl acr sync-task list --page 1
  - name: list second page
    depends_on: [list visibility stable, list first page]
    run: ecctl acr sync-task list --page 2
`
	run, pages, reads := runSyncTaskFakeCase(t, syncTaskIndexRebuildFake, steps)
	if run.Summary.Failed != 1 {
		t.Fatalf("summary = %+v, want exactly one failed case", run.Summary)
	}
	if run.Cases[0].Status != report.StatusFail {
		t.Fatalf("case status = %q, want fail", run.Cases[0].Status)
	}
	stable := syncTaskCaseStep(t, run, "list visibility stable")
	if stable.Status != report.StatusFail {
		t.Fatalf("stabilization status = %q, want fail: %+v", stable.Status, stable)
	}
	if stable.PollAttempts < 2 {
		t.Fatalf("poll_attempts = %d, want the bounded poll to retry before failing", stable.PollAttempts)
	}
	if !strings.Contains(stable.Error, "poll exhausted") {
		t.Fatalf("error = %q, want poll exhaustion diagnostics", stable.Error)
	}
	for _, page := range []string{"list first page", "list second page"} {
		step := syncTaskCaseStep(t, run, page)
		if step.Status != report.StatusSkipped {
			t.Fatalf("pagination step %q status = %q, want skipped after the stabilization timeout", page, step.Status)
		}
	}
	if _, ok := pages["page1"]; ok {
		t.Fatalf("page 1 ran despite the stabilization timeout: %v", pages)
	}
	if _, ok := pages["page2"]; ok {
		t.Fatalf("page 2 ran despite the stabilization timeout: %v", pages)
	}
	for _, read := range reads {
		if read != "1:rst-seed" {
			t.Fatalf("read = %q, want the lagged task to stay invisible for every attempt", read)
		}
	}
}

// When the result set is stable but the service really returns the same task
// on both pages, the lifecycle case's distinct-ID assertion must fail the
// whole case; stabilization passing is not enough to make the pages pass.
func TestSyncTaskStableDuplicateSecondPageFailsDistinctIDAssertion(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake uses a bash script")
	}
	fake := `#!/usr/bin/env bash
set -euo pipefail
cmd="$*"
if [[ "$cmd" == *" create "* ]]; then
  id=""
  prev=""
  for arg in "$@"; do
    if [[ "$prev" == "--id" ]]; then id="$arg"; fi
    prev="$arg"
  done
  if [[ -f "$FAKE_DIR/tasks" ]]; then
    { printf '%s\n' "$id"; cat "$FAKE_DIR/tasks"; } > "$FAKE_DIR/tasks.new"
    mv "$FAKE_DIR/tasks.new" "$FAKE_DIR/tasks"
  else
    printf '%s\n' "$id" > "$FAKE_DIR/tasks"
  fi
  exit 0
fi
if [[ "$cmd" == *" list "* ]]; then
  members="$(paste -sd, "$FAKE_DIR/tasks")"
  total="$(wc -l < "$FAKE_DIR/tasks" | tr -d ' ')"
  printf 'read=%s:%s\n' "$total" "$members" >> "$FAKE_OUT"
  if [[ "$cmd" == *"--stabilize"* ]]; then
    json='{"sync_tasks":['
    first=1
    while IFS= read -r line; do
      if [[ "$first" -eq 0 ]]; then json+=','; fi
      json+='{"id":"'"$line"'"}'
      first=0
    done < "$FAKE_DIR/tasks"
    json+='],"total":'"$total"'}'
    printf '%s\n' "$json"
    exit 0
  fi
  page=""
  prev=""
  for arg in "$@"; do
    if [[ "$prev" == "--page" ]]; then page="$arg"; fi
    prev="$arg"
  done
  task="$(head -n 1 "$FAKE_DIR/tasks")"
  printf 'page%s=%s\n' "$page" "$task" >> "$FAKE_OUT"
  printf '{"sync_tasks":[{"id":"%s"}],"pagination":{"page":%s,"limit":1,"returned":1},"total":%s}\n' "$task" "$page" "$total"
  exit 0
fi
exit 1
`
	steps := `
  - name: create first
    run: ecctl acr sync-task create --id rst-first
  - name: create second
    depends_on: [create first]
    run: ecctl acr sync-task create --id rst-second
  - name: list visibility stable
    depends_on: [create second]
    run: ecctl acr sync-task list --stabilize
    poll:
      interval: 10ms
      timeout: 2s
    expect:
      $.sync_tasks: { type: array, len: 2 }
      $.total: { eq: 2 }
    assert:
      - 'len($.sync_tasks[?(@.id == "rst-first")]) == 1'
      - 'len($.sync_tasks[?(@.id == "rst-second")]) == 1'
  - name: list first page
    depends_on: [list visibility stable]
    run: ecctl acr sync-task list --page 1
    expect:
      $.pagination.page: { eq: 1 }
      $.pagination.returned: { eq: 1 }
      $.sync_tasks: { type: array, len: 1 }
    capture:
      first_page_task_id: $.sync_tasks[0].id
  - name: list second page
    depends_on: [list visibility stable, list first page]
    run: ecctl acr sync-task list --page 2
    expect:
      $.pagination.page: { eq: 2 }
      $.pagination.returned: { eq: 1 }
      $.sync_tasks: { type: array, len: 1 }
    assert:
      - 'len($.sync_tasks[?(@.id != "{{.first_page_task_id}}")]) == 1'
`
	run, pages, reads := runSyncTaskFakeCase(t, fake, steps)
	if run.Summary.Failed != 1 {
		t.Fatalf("summary = %+v, want exactly one failed case", run.Summary)
	}
	if run.Cases[0].Status != report.StatusFail {
		t.Fatalf("case status = %q, want fail", run.Cases[0].Status)
	}
	if stable := syncTaskCaseStep(t, run, "list visibility stable"); stable.Status != report.StatusPass {
		t.Fatalf("stabilization status = %q, want pass on stable complete data: %+v", stable.Status, stable)
	}
	if first := syncTaskCaseStep(t, run, "list first page"); first.Status != report.StatusPass {
		t.Fatalf("first page status = %q, want pass: %+v", first.Status, first)
	}
	second := syncTaskCaseStep(t, run, "list second page")
	if second.Status != report.StatusFail {
		t.Fatalf("second page status = %q, want the distinct-ID assertion to fail on a real duplicate: %+v", second.Status, second)
	}
	if pages["page1"] != "rst-second" || pages["page2"] != "rst-second" {
		t.Fatalf("pages = %v, want the stable duplicate head ID on both pages", pages)
	}
	if len(reads) < 3 {
		t.Fatalf("reads = %v, want stabilization and both page reads", reads)
	}
	for _, read := range reads {
		if read != "2:rst-second,rst-first" {
			t.Fatalf("read = %q, want identical stable data on every read", read)
		}
	}
}

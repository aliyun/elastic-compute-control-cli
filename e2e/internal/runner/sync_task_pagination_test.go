package runner

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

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

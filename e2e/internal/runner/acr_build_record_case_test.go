package runner

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/aliyun/elastic-compute-control-cli/e2e/internal/scenario"
)

func loadACRBuildRecordSteps(t *testing.T) (map[string]scenario.Step, []scenario.Step) {
	t.Helper()
	suite, err := scenario.Load(filepath.Join("..", "..", "cases", "acr", "repository-build-record-lifecycle.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	index := make(map[string]scenario.Step, len(suite.Steps))
	for _, step := range suite.Steps {
		index[step.Name] = step
	}
	return index, suite.Steps
}

func acrBuildRecordCreators(steps []scenario.Step) []scenario.Step {
	var creators []scenario.Step
	for _, step := range steps {
		if !strings.Contains(step.Run, "ecctl acr repository build-record create") {
			continue
		}
		if step.Exit != nil && *step.Exit != 0 {
			continue
		}
		creators = append(creators, step)
	}
	return creators
}

func stepExpectMatcher(t *testing.T, step scenario.Step, path string) scenario.Matcher {
	t.Helper()
	for _, pm := range step.Expect {
		if pm.Path == path {
			return pm.Matcher
		}
	}
	t.Fatalf("step %q no longer expects %q", step.Name, path)
	return scenario.Matcher{}
}

func stepHasAssert(step scenario.Step, substr string) bool {
	for _, assertion := range step.Assert {
		if strings.Contains(assertion, substr) {
			return true
		}
	}
	return false
}

// ListRepoBuildRecord is newest-first, so paginating while another step creates
// a record can shift the head between page 1 and page 2 and repeat the same
// record ID. The lifecycle case must therefore fence every pagination read
// behind every record-creating step and keep its original page assertions.
func TestACRBuildRecordPaginationStepsDependOnEveryRecordCreator(t *testing.T) {
	index, steps := loadACRBuildRecordSteps(t)
	creators := acrBuildRecordCreators(steps)
	if len(creators) != 3 {
		t.Fatalf("expected 3 exit-0 build-record creators, got %d: %+v", len(creators), creators)
	}
	for _, page := range []string{"list build records first page", "list build records second page", "raw list confirms page mapping"} {
		step, ok := index[page]
		if !ok {
			t.Fatalf("pagination step %q is missing", page)
		}
		ancestors := transitiveDependencies(index, step)
		for _, creator := range creators {
			if !ancestors[creator.Name] {
				t.Fatalf("pagination step %q does not wait for record creator %q; a concurrent create can shift pages", page, creator.Name)
			}
		}
		if !ancestors["list visibility stable"] {
			t.Fatalf("pagination step %q does not wait for list visibility stabilization", page)
		}
	}

	first := index["list build records first page"]
	if m := stepExpectMatcher(t, first, "$.pagination.page"); !m.HasEq || fmt.Sprint(m.Eq) != "1" {
		t.Fatalf("list build records first page page assertion changed: %+v", m)
	}
	if m := stepExpectMatcher(t, first, "$.pagination.page_size"); !m.HasEq || fmt.Sprint(m.Eq) != "1" {
		t.Fatalf("list build records first page page_size assertion changed: %+v", m)
	}
	if m := stepExpectMatcher(t, first, "$.total"); m.Ge == nil || *m.Ge != 2 {
		t.Fatalf("list build records first page total assertion changed: %+v", m)
	}
	if m := stepExpectMatcher(t, first, "$.build_records"); m.Type != "array" || m.Len == nil || *m.Len != 1 {
		t.Fatalf("list build records first page build_records assertion changed: %+v", m)
	}
	if _, ok := first.Capture["first_page_record_id"]; !ok {
		t.Fatalf("list build records first page no longer captures first_page_record_id")
	}

	second := index["list build records second page"]
	if m := stepExpectMatcher(t, second, "$.pagination.page"); !m.HasEq || fmt.Sprint(m.Eq) != "2" {
		t.Fatalf("list build records second page page assertion changed: %+v", m)
	}
	if m := stepExpectMatcher(t, second, "$.total"); m.Ge == nil || *m.Ge != 2 {
		t.Fatalf("list build records second page total assertion changed: %+v", m)
	}
	if m := stepExpectMatcher(t, second, "$.build_records"); m.Type != "array" || m.Len == nil || *m.Len != 1 {
		t.Fatalf("list build records second page build_records assertion changed: %+v", m)
	}
	distinctID := false
	for _, assertion := range second.Assert {
		if strings.Contains(assertion, "first_page_record_id") && strings.Contains(assertion, "!=") {
			distinctID = true
		}
	}
	if !distinctID {
		t.Fatalf("list build records second page no longer asserts a distinct record ID: %v", second.Assert)
	}

	raw := index["raw list confirms page mapping"]
	for _, request := range []string{`"PageNo":2`, `"PageSize":1`} {
		if !strings.Contains(raw.Run, request) {
			t.Fatalf("raw list step no longer requests %q: %q", request, raw.Run)
		}
	}
	for _, assertion := range []string{`$.response.PageNo =~ "^2$"`, `$.response.PageSize =~ "^1$"`, "len($.response.BuildRecords) == 1", "$.response.IsSuccess == true"} {
		if !stepHasAssert(raw, assertion) {
			t.Fatalf("raw list step no longer asserts %q: %v", assertion, raw.Assert)
		}
	}
}

// Create-command completion does not guarantee ListRepoBuildRecord visibility:
// the list index can lag a record, insert it at the head between two page reads
// and repeat the page-1 ID. Both pagination reads must therefore also depend on
// a bounded stabilization poll that only passes once every created record is
// visible in a single list read.
func TestACRBuildRecordListVisibilityStabilizationFence(t *testing.T) {
	index, steps := loadACRBuildRecordSteps(t)
	creators := acrBuildRecordCreators(steps)
	if len(creators) == 0 {
		t.Fatalf("no build-record creator steps found in lifecycle case")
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
	if !strings.Contains(stable.Run, "ecctl acr repository build-record list") || !strings.Contains(stable.Run, "--limit 100") {
		t.Fatalf("list visibility stable must poll the full list command, got %q", stable.Run)
	}
	if strings.TrimSpace(stable.Teardown) != "" {
		t.Fatalf("list visibility stable must not declare teardown")
	}
	ancestors := transitiveDependencies(index, stable)
	for _, creator := range creators {
		if !ancestors[creator.Name] {
			t.Fatalf("list visibility stable does not wait for record creator %q", creator.Name)
		}
		capture := ""
		for name, path := range creator.Capture {
			if path == "id" {
				capture = name
			}
		}
		if capture == "" {
			t.Fatalf("record creator %q does not capture its record id", creator.Name)
		}
		if !stepHasAssert(stable, "{{."+capture+"}}") {
			t.Fatalf("list visibility stable does not assert visibility of %q (capture %s): %v", creator.Name, capture, stable.Assert)
		}
	}
	if m := stepExpectMatcher(t, stable, "$.total"); !m.HasEq || fmt.Sprint(m.Eq) != "3" {
		t.Fatalf("list visibility stable must require total==3, got %+v", m)
	}
	if m := stepExpectMatcher(t, stable, "$.build_records"); m.Type != "array" || m.Len == nil || *m.Len != 3 {
		t.Fatalf("list visibility stable must require all three records in one page, got %+v", m)
	}
	for _, page := range []string{"list build records first page", "list build records second page"} {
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
// completed before page 1, yet the newest record only enters the list between
// the two page reads. Without stabilization the head shifts and page 2 repeats
// the page-1 ID; with the stabilization poll the pages stay distinct.
func TestACRBuildRecordListIndexLagRaceReproducesAndStabilizationPollFixes(t *testing.T) {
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
			name: "index lag without stabilization repeats the head record ID",
			steps: `
  - name: create seed
    run: ecctl acr repository build-record create --rule seed
  - name: create lagged
    depends_on: [create seed]
    run: ecctl acr repository build-record create --rule lagged --lag-index
  - name: list build records first page
    depends_on: [create lagged]
    run: ecctl acr repository build-record list --page 1 --limit 1
    capture:
      first_page_record_id: $.build_records[0].id
  - name: list build records second page
    depends_on: [list build records first page]
    run: ecctl acr repository build-record list --page 2 --limit 1
    assert:
      - '$.build_records[0].id != "{{.first_page_record_id}}"'
`,
			wantFirstPage:   "br-seed",
			wantSecondPage:  "br-seed",
			wantDistinctIDs: false,
		},
		{
			name: "concurrent create after page 1 repeats the head record ID",
			steps: `
  - name: create seed
    run: ecctl acr repository build-record create --rule seed
  - name: list build records first page
    depends_on: [create seed]
    run: ecctl acr repository build-record list --page 1 --limit 1
    capture:
      first_page_record_id: $.build_records[0].id
  - name: list build records second page
    depends_on: [list build records first page]
    run: ecctl acr repository build-record list --page 2 --limit 1 --wait-insert
    assert:
      - '$.build_records[0].id != "{{.first_page_record_id}}"'
  - name: create concurrent
    depends_on: [list build records first page]
    run: ecctl acr repository build-record create --rule concurrent --after-page1 --release-page2
`,
			wantFirstPage:   "br-seed",
			wantSecondPage:  "br-seed",
			wantDistinctIDs: false,
		},
		{
			name: "stabilization poll waits for index visibility and keeps pages distinct",
			steps: `
  - name: create seed
    run: ecctl acr repository build-record create --rule seed
  - name: create lagged
    depends_on: [create seed]
    run: ecctl acr repository build-record create --rule lagged --lag-index
  - name: list visibility stable
    depends_on: [create lagged]
    run: ecctl acr repository build-record list --limit 100
    poll:
      interval: 10ms
      timeout: 2s
    expect:
      $.build_records: {type: array, len: 2}
      $.total: {eq: 2}
    assert:
      - 'len($.build_records[?(@.id == "br-lagged")]) == 1'
  - name: list build records first page
    depends_on: [list visibility stable]
    run: ecctl acr repository build-record list --page 1 --limit 1
    capture:
      first_page_record_id: $.build_records[0].id
  - name: list build records second page
    depends_on: [list visibility stable, list build records first page]
    run: ecctl acr repository build-record list --page 2 --limit 1
    assert:
      - '$.build_records[0].id != "{{.first_page_record_id}}"'
`,
			wantFirstPage:   "br-lagged",
			wantSecondPage:  "br-seed",
			wantDistinctIDs: true,
			wantStabilize:   "2",
		},
		{
			name: "fenced pagination declared after every creator keeps pages distinct",
			steps: `
  - name: create seed
    run: ecctl acr repository build-record create --rule seed
  - name: create concurrent
    depends_on: [create seed]
    run: ecctl acr repository build-record create --rule concurrent
  - name: list visibility stable
    depends_on: [create concurrent]
    run: ecctl acr repository build-record list --limit 100
    poll:
      interval: 10ms
      timeout: 2s
    expect:
      $.build_records: {type: array, len: 2}
      $.total: {eq: 2}
    assert:
      - 'len($.build_records[?(@.id == "br-concurrent")]) == 1'
  - name: list build records first page
    depends_on: [list visibility stable]
    run: ecctl acr repository build-record list --page 1 --limit 1
    capture:
      first_page_record_id: $.build_records[0].id
  - name: list build records second page
    depends_on: [list visibility stable, list build records first page]
    run: ecctl acr repository build-record list --page 2 --limit 1
    assert:
      - '$.build_records[0].id != "{{.first_page_record_id}}"'
`,
			wantFirstPage:   "br-concurrent",
			wantSecondPage:  "br-seed",
			wantDistinctIDs: true,
			wantStabilize:   "1",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			dir := t.TempDir()
			fake := filepath.Join(dir, "ecctl")
			if err := os.WriteFile(fake, []byte(`#!/usr/bin/env bash
set -euo pipefail
state="$FAKE_DIR"
cmd="$*"

prepend() {
  if [[ -f "$state/records" ]]; then
    { printf '%s\n' "$1"; cat "$state/records"; } > "$state/records.new"
  else
    printf '%s\n' "$1" > "$state/records.new"
  fi
  mv "$state/records.new" "$state/records"
}

promote_pending() {
  if [[ -f "$state/pending" ]]; then
    pending="$(cat "$state/pending")"
    rm -f "$state/pending"
    prepend "$pending"
  fi
}

if [[ "$cmd" == *" build-record create "* ]]; then
  rule=""
  prev=""
  for arg in "$@"; do
    if [[ "$prev" == "--rule" ]]; then rule="$arg"; fi
    prev="$arg"
  done
  id="br-$rule"
  if [[ "$cmd" == *"--lag-index"* ]]; then
    printf '%s\n' "$id" > "$state/pending"
  else
    if [[ "$cmd" == *"--after-page1"* ]]; then
      while [[ ! -f "$state/page1.done" ]]; do sleep 0.01; done
    fi
    prepend "$id"
    if [[ "$cmd" == *"--release-page2"* ]]; then touch "$state/page2.ready"; fi
  fi
  printf '{"build_record":{"id":"%s"}}\n' "$id"
  exit 0
fi

if [[ "$cmd" == *" build-record list "* ]]; then
  count=0
  if [[ -f "$state/list.count" ]]; then count="$(cat "$state/list.count")"; fi
  count=$((count+1))
  printf '%s\n' "$count" > "$state/list.count"
  page=""
  prev=""
  for arg in "$@"; do
    if [[ "$prev" == "--page" ]]; then page="$arg"; fi
    prev="$arg"
  done
  if [[ "$page" == "" ]]; then
    if (( count >= 2 )); then promote_pending; fi
    printf 'stabilize=%s\n' "$count" >> "$FAKE_OUT"
    total=$(wc -l < "$state/records" | tr -d ' ')
    json='{"build_records":['
    first=1
    while IFS= read -r line; do
      if [[ "$first" -eq 0 ]]; then json+=','; fi
      json+='{"id":"'"$line"'"}'
      first=0
    done < "$state/records"
    json+='],"total":'"$total"',"pagination":{"page":1,"page_size":'"$total"',"total":'"$total"'}}'
    printf '%s\n' "$json"
    exit 0
  fi
  if [[ "$cmd" == *"--wait-insert"* ]]; then
    while [[ ! -f "$state/page2.ready" ]]; do sleep 0.01; done
  fi
  if [[ "$page" == "2" ]]; then promote_pending; fi
  record="$(sed -n "${page}p" "$state/records" || true)"
  total=$(wc -l < "$state/records" | tr -d ' ')
  printf 'page%s=%s\n' "$page" "$record" >> "$FAKE_OUT"
  if [[ "$page" == "1" ]]; then touch "$state/page1.done"; fi
  printf '{"build_records":[{"id":"%s"}],"total":%s,"pagination":{"page":%s,"page_size":1,"total":%s}}\n' "$record" "$total" "$page" "$total"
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
			if err := os.WriteFile(filepath.Join(casesDir, "build-record.yaml"), []byte(
				"resource: acr/build-record\nexecution: dag\nsteps:\n"+test.steps), 0o644); err != nil {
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
			if err != nil {
				t.Fatal(err)
			}
			if test.wantDistinctIDs && run.Summary.Failed != 0 {
				t.Fatalf("fenced pagination run failed: %+v", run.Summary)
			}
			if !test.wantDistinctIDs && run.Summary.Failed == 0 {
				t.Fatalf("unfenced race run unexpectedly passed; the fake must reproduce the duplicate page")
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
				t.Fatalf("stabilization list attempts = %q, want %q (poll must retry until the lagged record is indexed)", pages["stabilize"], test.wantStabilize)
			}
		})
	}
}

// Both build-record logs reads must keep the non-empty page assertion and the
// exact tolerate boundary, and must additionally reject a page whose row count
// disagrees with page_size before the tolerated empty-page wait can apply.
func TestACRBuildRecordLogsStepsRequireConsistentPageSize(t *testing.T) {
	index, _ := loadACRBuildRecordSteps(t)
	for _, name := range []string{"read build logs", "read build logs from next offset"} {
		step, ok := index[name]
		if !ok {
			t.Fatalf("logs step %q is missing", name)
		}
		if step.Poll == nil {
			t.Fatalf("%s must declare a bounded poll", name)
		}
		if _, _, err := step.Poll.Durations(); err != nil {
			t.Fatalf("%s poll budget is invalid: %v", name, err)
		}
		if len(step.Poll.Tolerate) != 1 || strings.TrimSpace(step.Poll.Tolerate[0]) != "$.pagination.page_size >= 1" {
			t.Fatalf("%s poll.tolerate = %v, want only the non-empty page assertion", name, step.Poll.Tolerate)
		}
		if m := stepExpectMatcher(t, step, "$.pagination.page_size"); m.Type != "integer" || m.Ge == nil || *m.Ge != 0 {
			t.Fatalf("%s must require a non-negative integer page_size, got %+v", name, m)
		}
		if !stepHasAssert(step, "len($.build_record_logs) >= $.pagination.page_size") ||
			!stepHasAssert(step, "len($.build_record_logs) <= $.pagination.page_size") {
			t.Fatalf("%s must assert that the returned log rows match page_size: %v", name, step.Assert)
		}
		if !stepHasAssert(step, "$.pagination.page_size >= 1") {
			t.Fatalf("%s must keep the non-empty page assertion: %v", name, step.Assert)
		}
	}
}

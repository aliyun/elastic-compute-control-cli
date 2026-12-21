package runner

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	execpkg "github.com/aliyun/elastic-compute-control-cli/e2e/internal/exec"
	"github.com/aliyun/elastic-compute-control-cli/e2e/internal/scenario"
	"github.com/aliyun/elastic-compute-control-cli/e2e/internal/sweeper"
)

// Exercise the real DAG and restart path without credentials or cloud access.
func TestEventPairLifecycle(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fake uses bash")
	}
	for _, mode := range []string{"normal", "interrupted", "unapproved", "mismatch"} {
		t.Run(mode, func(t *testing.T) {
			dir := canonicalCleanupTestDir(t)
			fake := filepath.Join(dir, "ecctl")
			path := filepath.Join(dir, "journal.json")
			fp := strings.Repeat("a", 64)
			t.Setenv("PAIR_DIR", dir)
			t.Setenv("PAIR_MODE", mode)
			t.Setenv("PAIR_FP", fp)
			script := `#!/usr/bin/env bash
set -eu
cd "$PAIR_DIR"
echo "$*" >>calls
miss(){ echo '{"actions":[],"error":{"kind":"not_found","code":"NotFound"}}';exit 4; }
case "$3" in
list)
 if [[ "$*" == *--records* ]];then echo '{"event_records":[],"total":0,"pagination":{"page":1,"limit":1,"returned":0},"actions":[{"action_name":"ListEventCenterRecord"}]}'
 elif [[ -f deleted ]];then echo '{"event_rules":[]}'
 else echo '{"event_rules":[{"rule_id":"crecr-one","rule_name":"original"}],"actions":[{"action_name":"ListEventCenterRuleName"}]}';fi;;
get)
 if [[ "$4" != crecr-one || -f deleted ]]; then miss;fi
 echo '{"event_rule":{"rule_id":"crecr-one","rule_name":"original","eventbridge_rule_name":"original","eventbridge_fingerprint":"'"$PAIR_FP"'","eventbridge_event_type":"cr:Artifact:BuildCompleted","records":[],"records_total":0,"records_page":1,"records_page_size":100},"actions":[{"action_name":"ListEventCenterRuleName"},{"action_name":"ListEventCenterRecord"}]}';;
update)
 if [[ "$*" == *NAMESPACE* ]];then echo '{"error":{"kind":"client","code":"MissingParameter"}}';exit 1;fi
 if [[ "$*" == *--event-config* ]];then echo '{"error":{"kind":"client","code":"InvalidEventConfig"}}';exit 1;fi
 grep -q -- "--eventbridge-rule-name original" journal.json
 grep -q -- "$PAIR_FP" journal.json
 while [[ "$1" != --rule-name ]];do shift;done
 echo '{"event_rule":{"rule_id":"crecr-one","rule_name":"'"$2"'"},"actions":[{"action_name":"UpdateEventCenterRule"},{"action_name":"ListEventCenterRuleName"}]}';;
delete)
 [[ "$*" == *"--cleanup-eventbridge --eventbridge-rule-name original"* ]] || miss
 touch deleted
 if [[ "$PAIR_MODE" == interrupted && ! -f resume ]];then miss;fi
 echo '{"deleted":true,"event_rule":{"id":"crecr-one","acr_absent":true,"eventbridge_absent":true},"actions":[{"action_name":"DeleteEventCenterRule"},{"action_name":"ListEventCenterRuleName"}]}';;
*) exit 9;;
esac
`
			if err := os.WriteFile(fake, []byte(script), 0700); err != nil {
				t.Fatal(err)
			}
			suite, err := scenario.Load("../../cases/acr/event-rule-lifecycle.yaml")
			if err != nil {
				t.Fatal(err)
			}
			if mode == "mismatch" {
				fp = strings.Repeat("b", 64)
			}
			pre := map[string]any{"acr": map[string]any{"instance": map[string]any{"instance_id": "cri-test"}, "event_rule": map[string]any{"rule_id": "crecr-one", "eventbridge_rule_name": "original", "eventbridge_fingerprint": fp, "allow_pair_delete": mode != "unapproved"}}}
			r, err := Run(context.Background(), Options{Suites: []*scenario.Suite{suite}, RunID: "pairtest", RunName: "ecctl-e2e-pairtest", ExecutionID: "pair-exec", EcctlBin: fake, CleanupJournal: path, Surface: "public", Region: "cn-beijing", Regions: map[string]Region{"primary": {ID: "cn-beijing", Prerequisites: pre}}, InputsDir: dir})
			if err != nil {
				t.Fatal(err)
			}
			log, _ := os.ReadFile(filepath.Join(dir, "calls"))
			if mode == "mismatch" || mode == "unapproved" {
				if r.Summary.Passed != 0 || strings.Contains(string(log), " delete ") || strings.Contains(string(log), " update ") {
					t.Fatalf("unsafe preflight %s", log)
				}
				return
			}
			if !strings.Contains(string(log), "--rule-name") {
				t.Fatalf("no update %s %v", log, r.Cases)
			}
			if mode == "normal" {
				if r.Summary.Passed != 1 || len(readJournalEntries(t, path)) != 0 {
					t.Fatalf("incomplete %s %v", log, r.Cases)
				}
				return
			}
			if r.Summary.Failed == 0 || len(readJournalEntries(t, path)) != 1 {
				t.Fatal("single-resource NotFound lost pending cleanup")
			}
			cfg := execpkg.Config{Bin: fake, Region: "cn-beijing"}
			replay, err := sweeper.ReplayJournal(context.Background(), path, cfg)
			if err != nil || replay.Errors == 0 || len(readJournalEntries(t, path)) != 1 {
				t.Fatalf("exit 4 incorrectly consumed journal %v %v", err, replay)
			}
			if err := os.WriteFile(filepath.Join(dir, "resume"), nil, 0600); err != nil {
				t.Fatal(err)
			}
			replay, err = sweeper.ReplayJournal(context.Background(), path, cfg)
			if err != nil || replay.Deleted != 1 || len(readJournalEntries(t, path)) != 0 {
				t.Fatalf("restart %v %v", err, replay)
			}
		})
	}
}

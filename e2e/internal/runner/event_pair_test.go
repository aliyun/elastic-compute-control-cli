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
	const eventConfig = `{"notifyMethod":"https","notifyConfig":{"Url":"https://isolated.example.invalid/hook","Secret":"dummy-private-ER04"}}`
	for _, mode := range []string{"normal", "interrupted", "unapproved", "mismatch", "fingerprint-changed", "interrupted-after-update"} {
		t.Run(mode, func(t *testing.T) {
			dir := canonicalCleanupTestDir(t)
			fake := filepath.Join(dir, "ecctl")
			path := filepath.Join(dir, "journal.json")
			fp := strings.Repeat("a", 64)
			t.Setenv("PAIR_DIR", dir)
			t.Setenv("PAIR_MODE", mode)
			t.Setenv("PAIR_FP", fp)
			t.Setenv("PAIR_FP_ALT", strings.Repeat("c", 64))
			t.Setenv("PAIR_CONFIG", eventConfig)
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
 if [[ -f updated && "$PAIR_MODE" == interrupted-after-update ]];then echo '{"actions":[],"error":{"kind":"server","code":"InternalError"}}';exit 1;fi
 fp="$PAIR_FP"
 if [[ -f updated && "$PAIR_MODE" == fingerprint-changed ]];then fp="$PAIR_FP_ALT";fi
 echo '{"event_rule":{"rule_id":"crecr-one","rule_name":"original","eventbridge_rule_name":"original","eventbridge_fingerprint":"'"$fp"'","eventbridge_event_type":"cr:Artifact:BuildCompleted","records":[],"records_total":0,"records_page":1,"records_page_size":100},"actions":[{"action_name":"ListEventCenterRuleName"},{"action_name":"ListEventCenterRecord"}]}';;
update)
 if [[ "$*" == *NAMESPACE* ]];then echo '{"error":{"kind":"client","code":"MissingParameter"}}';exit 1;fi
 if [[ "$*" == *'http",}'* ]];then echo '{"error":{"kind":"client","code":"InvalidEventConfig"}}';exit 1;fi
 grep -q -- "--eventbridge-rule-name original" journal.json
 grep -q -- "$PAIR_FP" journal.json
 args="$*"
 while [[ "$1" != --rule-name ]];do shift;done
 name="$2"
 if [[ "$name" == original ]];then
  [[ "$args" == *"--event-channel EVENT_BRIDGE"* ]] || exit 9
  [[ "$args" == *"--event-config $PAIR_CONFIG"* ]] || exit 9
  touch updated
 else
  [[ "$args" != *--event-config* ]] || exit 9
 fi
 echo '{"event_rule":{"rule_id":"crecr-one","rule_name":"'"$name"'"},"actions":[{"action_name":"UpdateEventCenterRule"},{"action_name":"ListEventCenterRuleName"}]}';;
delete)
 [[ "$*" == *"--cleanup-eventbridge --eventbridge-rule-name original"* ]] || miss
 if [[ "$PAIR_MODE" == fingerprint-changed && -f updated ]];then echo '{"actions":[],"error":{"kind":"client","code":"EventPairMismatch"}}';exit 1;fi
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
			pre := map[string]any{"acr": map[string]any{"instance": map[string]any{"instance_id": "cri-test"}, "event_rule": map[string]any{"rule_id": "crecr-one", "eventbridge_rule_name": "original", "eventbridge_fingerprint": fp, "event_config": eventConfig, "allow_pair_delete": mode != "unapproved"}}}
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
			if !strings.Contains(string(log), "--event-channel EVENT_BRIDGE") || !strings.Contains(string(log), "--event-config "+eventConfig) {
				t.Fatalf("executed update lost the channel/config submission %s", log)
			}
			for _, step := range r.Cases[0].Steps {
				if step.Name == "update rule" && (strings.Contains(step.Command, "dummy-private-ER04") || strings.Contains(step.Command, "isolated.example.invalid")) {
					t.Fatalf("displayed update leaked the isolated config: %s", step.Command)
				}
			}
			if mode == "normal" {
				if r.Summary.Passed != 1 || len(readJournalEntries(t, path)) != 0 || !strings.Contains(string(log), "--rule-name original") {
					t.Fatalf("incomplete %s %v", log, r.Cases)
				}
				return
			}
			if mode == "fingerprint-changed" {
				if r.Summary.Failed == 0 || len(readJournalEntries(t, path)) != 1 {
					t.Fatalf("fingerprint change after update did not stop and keep the record: %s %v", log, r.Cases)
				}
				if _, err := os.Stat(filepath.Join(dir, "deleted")); err == nil {
					t.Fatal("fingerprint change after update must not force-delete the pair")
				}
				cfg := execpkg.Config{Bin: fake, Region: "cn-beijing"}
				replay, err := sweeper.ReplayJournal(context.Background(), path, cfg)
				if err != nil || replay.Errors == 0 || len(readJournalEntries(t, path)) != 1 {
					t.Fatalf("replay bypassed the changed fingerprint %v %v", err, replay)
				}
				return
			}
			if mode == "interrupted-after-update" {
				if r.Summary.Failed == 0 || len(readJournalEntries(t, path)) != 0 {
					t.Fatalf("post-update interruption lost the registered teardown: %s %v", log, r.Cases)
				}
				if _, err := os.Stat(filepath.Join(dir, "deleted")); err != nil {
					t.Fatalf("teardown did not run the registered delete: %v", err)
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

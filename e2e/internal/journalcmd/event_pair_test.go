package journalcmd

import (
	"strings"
	"testing"
)

func TestEventPairJournal(t *testing.T) {
	cmd := "ecctl acr event-rule delete crecr-1 --instance cri-1 --cleanup-eventbridge --eventbridge-rule-name ecctl-test --eventbridge-fingerprint " + strings.Repeat("a", 64)
	if err := ValidateDelete(cmd); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{cmd + " --force", cmd + " --profile another", cmd + " --region cn-test", cmd + " --no-wait", cmd[:len(cmd)-1], strings.Replace(cmd, "ecctl-test", "--help", 1), strings.Replace(cmd, " --cleanup-eventbridge", "", 1), "ecctl call eventbridge DeleteRule --RuleName ecctl-test"} {
		if ValidateDelete(bad) == nil {
			t.Fatalf("accepted %s", bad)
		}
	}
	rule := map[string]any{"id": "crecr-1", "acr_absent": true}
	doc := map[string]any{"deleted": true, "event_rule": rule}
	if ConfirmEventPair(cmd, 0, doc) == nil {
		t.Fatal("one-sided cleanup")
	}
	rule["eventbridge_absent"] = true
	if err := ConfirmEventPair(cmd, 0, doc); err != nil {
		t.Fatal(err)
	}
	if ConfirmEventPair(cmd, 4, doc) == nil {
		t.Fatal("NotFound")
	}
	rule["id"] = "other"
	if ConfirmEventPair(cmd, 0, doc) == nil {
		t.Fatal("unrelated rule")
	}
}

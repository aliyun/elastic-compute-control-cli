package acr

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"testing"
)

// The canonical tuple below is the acr-event-pair-v1 fingerprint protocol as
// delivered by the live-verified candidate. The expected digests are computed
// independently of the hook so a change to the canonical content, its field
// order or the digest algorithm fails here instead of silently invalidating a
// snapshot that an operator already captured.
const pairGoldenARN = "acs:eventbridge:cn-beijing:1234567890:eventbus/default/rule/ecctl-e2e-original"

func pairGoldenFilter() map[string]any {
	return map[string]any{
		"source": []any{"acs.cr"},
		"type":   []any{"cr:Artifact:BuildCompleted"},
		"data":   map[string]any{"InstanceId": []any{"cri-test"}, "BuildStatus": []any{"SUCCESS"}},
	}
}

func pairGoldenTargets() []any {
	return []any{map[string]any{"Id": "demo", "Type": "acs.dingtalk", "Endpoint": "redact-me"}}
}

func TestEventPairFingerprintGoldenVectors(t *testing.T) {
	for _, tc := range []struct {
		name        string
		mutate      func(map[string]any)
		canonical   string
		fingerprint string
	}{
		{
			name:        "base",
			mutate:      func(map[string]any) {},
			canonical:   `["acr-event-pair-v1","cri-test","crecr-test","` + pairGoldenARN + `",1700000000000,{"data":{"BuildStatus":["SUCCESS"],"InstanceId":["cri-test"]},"source":["acs.cr"],"type":["cr:Artifact:BuildCompleted"]},[{"Endpoint":"redact-me","Id":"demo","Type":"acs.dingtalk"}],"ENABLE",null]`,
			fingerprint: "7db8c27bdc42905abb041986b87920184aac03ef8d2d5f07d7a72d0eb313ffb8",
		},
		{
			name: "status-and-description",
			mutate: func(row map[string]any) {
				row["Status"] = "DISABLE"
				row["Description"] = "nightly build"
			},
			canonical:   `["acr-event-pair-v1","cri-test","crecr-test","` + pairGoldenARN + `",1700000000000,{"data":{"BuildStatus":["SUCCESS"],"InstanceId":["cri-test"]},"source":["acs.cr"],"type":["cr:Artifact:BuildCompleted"]},[{"Endpoint":"redact-me","Id":"demo","Type":"acs.dingtalk"}],"DISABLE","nightly build"]`,
			fingerprint: "c2b508f7e5cf4d3a3297f084f8578759cf0f54d6479b68eb9fd06723294d67dc",
		},
		{
			name: "unknown-filter-and-target-fields-stay-bound",
			mutate: func(row map[string]any) {
				row["FilterPattern"] = `{"source":["acs.cr"],"type":["cr:Artifact:BuildCompleted"],"prefix":["x"],"data":{"InstanceId":["cri-test"],"BuildStatus":["SUCCESS"]}}`
				row["Targets"] = []any{map[string]any{
					"Id": "demo", "Type": "acs.dingtalk", "Endpoint": "redact-me",
					"PushSelector": "PARAM_TRANSFORMER",
					"ParamList":    []any{map[string]any{"Form": "ORIGINAL", "ResourceKey": "URL", "Value": "v"}},
				}}
			},
			canonical:   `["acr-event-pair-v1","cri-test","crecr-test","` + pairGoldenARN + `",1700000000000,{"data":{"BuildStatus":["SUCCESS"],"InstanceId":["cri-test"]},"prefix":["x"],"source":["acs.cr"],"type":["cr:Artifact:BuildCompleted"]},[{"Endpoint":"redact-me","Id":"demo","ParamList":[{"Form":"ORIGINAL","ResourceKey":"URL","Value":"v"}],"PushSelector":"PARAM_TRANSFORMER","Type":"acs.dingtalk"}],"ENABLE",null]`,
			fingerprint: "4760a2947e5ecdbe43a3c8bac8ef25ce299192ee30d6bce27cc53f14d604e73d",
		},
		{
			name: "created-timestamp-string-normalizes-to-the-same-digest",
			mutate: func(row map[string]any) {
				row["CreatedTimestamp"] = "1700000000000"
			},
			canonical:   `["acr-event-pair-v1","cri-test","crecr-test","` + pairGoldenARN + `",1700000000000,{"data":{"BuildStatus":["SUCCESS"],"InstanceId":["cri-test"]},"source":["acs.cr"],"type":["cr:Artifact:BuildCompleted"]},[{"Endpoint":"redact-me","Id":"demo","Type":"acs.dingtalk"}],"ENABLE",null]`,
			fingerprint: "7db8c27bdc42905abb041986b87920184aac03ef8d2d5f07d7a72d0eb313ffb8",
		},
		{
			name: "target-dead-letter-queue-stays-bound",
			mutate: func(row map[string]any) {
				row["Targets"] = []any{map[string]any{
					"Id": "demo", "Type": "acs.dingtalk", "Endpoint": "redact-me",
					"DeadLetterQueue": map[string]any{"Arn": "acs:mns:cn-beijing:1234567890:/queues/q/messages"},
				}}
			},
			canonical:   `["acr-event-pair-v1","cri-test","crecr-test","` + pairGoldenARN + `",1700000000000,{"data":{"BuildStatus":["SUCCESS"],"InstanceId":["cri-test"]},"source":["acs.cr"],"type":["cr:Artifact:BuildCompleted"]},[{"DeadLetterQueue":{"Arn":"acs:mns:cn-beijing:1234567890:/queues/q/messages"},"Endpoint":"redact-me","Id":"demo","Type":"acs.dingtalk"}],"ENABLE",null]`,
			fingerprint: "3899f207c66e9df4e4b3101cf15cc938872bea49654bba86abf8c1bdfd5768a6",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sum := sha256.Sum256([]byte(tc.canonical))
			if hex.EncodeToString(sum[:]) != tc.fingerprint {
				t.Fatalf("golden vector is inconsistent: %x", sum)
			}
			c := pairFixture()
			tc.mutate(c.row)
			r, err := c.exec(t, "get", map[string]any{"with_eventbridge": true})
			if err != nil {
				t.Fatalf("snapshot failed: %v", err)
			}
			if got := r.Item["eventbridge_fingerprint"]; got != tc.fingerprint {
				t.Fatalf("fingerprint changed: got %v, want %s", got, tc.fingerprint)
			}
		})
	}
}

func TestEventPairSnapshotReturnsOnlyNonSecretMetadata(t *testing.T) {
	c := pairFixture()
	r, err := c.exec(t, "get", map[string]any{"with_eventbridge": true})
	if err != nil {
		t.Fatalf("snapshot failed: %v", err)
	}
	for _, key := range []string{"eventbridge_fingerprint", "eventbridge_rule_name", "eventbridge_created_ms", "eventbridge_event_type", "eventbridge_target_type"} {
		if r.Item[key] == nil {
			t.Fatalf("missing %s in %v", key, r.Item)
		}
	}
	rendered := fmt.Sprint(r.Item)
	for _, secret := range []string{"redact-me", pairGoldenARN, "1234567890"} {
		if strings.Contains(rendered, secret) {
			t.Fatalf("snapshot leaked %q: %s", secret, rendered)
		}
	}
	if strings.Join(c.calls, ",") != "ListEventCenterRuleName,ListEventCenterRuleName,GetRule" {
		t.Fatalf("snapshot call sequence changed: %v", c.calls)
	}
}

func TestEventPairSnapshotRejectsUnprovableDefinitions(t *testing.T) {
	for _, tc := range []struct {
		name   string
		mutate func(*pairCaller)
		code   string
	}{
		{"filter-not-json", func(c *pairCaller) { c.row["FilterPattern"] = "{" }, "EventPairMismatch"},
		{"filter-not-object", func(c *pairCaller) { c.row["FilterPattern"] = `["acs.cr"]` }, "EventPairMismatch"},
		{"source-multi", func(c *pairCaller) {
			c.row["FilterPattern"] = `{"source":["acs.cr","acs.ecs"],"type":["cr:Artifact:BuildCompleted"],"data":{"InstanceId":["cri-test"]}}`
		}, "EventPairMismatch"},
		{"source-other", func(c *pairCaller) {
			c.row["FilterPattern"] = `{"source":["acs.ecs"],"type":["cr:Artifact:BuildCompleted"],"data":{"InstanceId":["cri-test"]}}`
		}, "EventPairMismatch"},
		{"type-multi", func(c *pairCaller) {
			c.row["FilterPattern"] = `{"source":["acs.cr"],"type":["cr:Artifact:BuildCompleted","cr:Artifact:ScanCompleted"],"data":{"InstanceId":["cri-test"]}}`
		}, "EventPairMismatch"},
		{"type-unknown", func(c *pairCaller) {
			c.row["FilterPattern"] = `{"source":["acs.cr"],"type":["cr:Artifact:PushCompleted"],"data":{"InstanceId":["cri-test"]}}`
		}, "EventPairMismatch"},
		{"bus-other", func(c *pairCaller) { c.row["EventBusName"] = "custom" }, "EventPairMismatch"},
		{"rule-name-other", func(c *pairCaller) { c.row["RuleName"] = "other" }, "EventPairMismatch"},
		{"created-zero", func(c *pairCaller) { c.row["CreatedTimestamp"] = 0 }, "EventPairMismatch"},
		{"created-fractional", func(c *pairCaller) { c.row["CreatedTimestamp"] = 1.5 }, "EventPairMismatch"},
		{"targets-missing", func(c *pairCaller) { delete(c.row, "Targets") }, "EventPairMismatch"},
		{"targets-two", func(c *pairCaller) {
			c.row["Targets"] = append(pairGoldenTargets(), map[string]any{"Id": "second", "Type": "acs.dingtalk", "Endpoint": "redact-me"})
		}, "EventPairMismatch"},
		{"target-id-empty", func(c *pairCaller) {
			c.row["Targets"].([]any)[0].(map[string]any)["Id"] = ""
		}, "EventPairMismatch"},
		{"target-type-empty", func(c *pairCaller) {
			c.row["Targets"].([]any)[0].(map[string]any)["Type"] = ""
		}, "EventPairMismatch"},
		{"target-endpoint-empty", func(c *pairCaller) {
			c.row["Targets"].([]any)[0].(map[string]any)["Endpoint"] = ""
		}, "EventPairMismatch"},
		{"getrule-failed", func(c *pairCaller) { c.fail = "GetRule" }, "EventPairPending"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := pairFixture()
			tc.mutate(c)
			_, err := c.exec(t, "get", map[string]any{"with_eventbridge": true})
			if err == nil {
				t.Fatal("unprovable definition accepted")
			}
			if code := eventRuleAppError(t, err).Payload().Code; code != tc.code {
				t.Fatalf("error code changed: got %s, want %s", code, tc.code)
			}
			if strings.Contains(err.Error(), "redact-me") || strings.Contains(fmt.Sprint(c.calls), "Delete") {
				t.Fatalf("unsafe rejection: %v %v", err, c.calls)
			}
		})
	}
}

func TestEventPairCleanupKeepsOriginalFingerprintAfterRename(t *testing.T) {
	c := pairFixture()
	opts := c.snapshot(t)
	c.name = "renamed"
	c.calls = nil
	r, err := c.exec(t, "delete", opts)
	if err != nil || !r.Deleted || r.Item["eventbridge_absent"] != true || r.Item["acr_absent"] != true {
		t.Fatalf("paired cleanup failed after rename: %v %v", err, r.Item)
	}
	if strings.Join(c.calls, ",") != "ListEventCenterRuleName,ListRules,GetRule,ListEventCenterRuleName,DeleteEventCenterRule,ListEventCenterRuleName,ListEventCenterRuleName,ListRules,GetRule,DeleteRule,ListRules,ListEventCenterRuleName" {
		t.Fatalf("cleanup call sequence changed: %v", c.calls)
	}
	if r.Item["eventbridge_result"] != "deleted" {
		t.Fatalf("cleanup receipt changed: %v", r.Item)
	}
}

func TestEventPairSnapshotIsDeterministic(t *testing.T) {
	c := pairFixture()
	first, err := c.exec(t, "get", map[string]any{"with_eventbridge": true})
	if err != nil {
		t.Fatalf("first snapshot failed: %v", err)
	}
	second, err := c.exec(t, "get", map[string]any{"with_eventbridge": true})
	if err != nil || second.Item["eventbridge_fingerprint"] != first.Item["eventbridge_fingerprint"] {
		t.Fatalf("fingerprint is not deterministic: %v %v", err, second.Item)
	}
	c.row["Description"] = "changed"
	third, err := c.exec(t, "get", map[string]any{"with_eventbridge": true})
	if err != nil || third.Item["eventbridge_fingerprint"] == first.Item["eventbridge_fingerprint"] {
		t.Fatalf("definition change did not rebind the fingerprint: %v %v", err, third.Item)
	}
}

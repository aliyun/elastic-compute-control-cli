package acr

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/aliyun/elastic-compute-control-cli/pkg/engine"
)

type pairCaller struct {
	account, name string
	row           map[string]any
	calls         []string
	fail, post    string
}

func pairFixture() *pairCaller {
	return &pairCaller{account: "1234567890", name: "ecctl-e2e-original", row: map[string]any{
		"RuleName": "ecctl-e2e-original", "RuleARN": "acs:eventbridge:cn-beijing:1234567890:eventbus/default/rule/ecctl-e2e-original",
		"EventBusName": "default", "CreatedTimestamp": float64(1700000000000), "Status": "ENABLE",
		"FilterPattern": `{"source":["acs.cr"],"type":["cr:Artifact:BuildCompleted"],"data":{"InstanceId":["cri-test"],"BuildStatus":["SUCCESS"]}}`,
		"Targets":       []any{map[string]any{"Id": "demo", "Type": "acs.dingtalk", "Endpoint": "redact-me"}},
	}}
}

func (c *pairCaller) CallerForProduct(product, region string) (engine.Caller, error) {
	if product != "eventbridge" || region != "" {
		return nil, fmt.Errorf("unexpected product or region")
	}
	return c, nil
}
func (c *pairCaller) PinnedAccountID() string { return c.account }
func (c *pairCaller) Call(_ context.Context, op string, req map[string]any) (map[string]any, error) {
	c.calls = append(c.calls, op)
	if c.fail == op {
		return nil, errors.New("redact-me")
	}
	resp := map[string]any{"RequestId": fmt.Sprintf("req-%d", len(c.calls)), "Code": "Success", "Success": true}
	switch op {
	case "ListEventCenterRuleName":
		if c.name != "" {
			return eventRuleNamesResponse(eventRuleName("crecr-test", c.name)), nil
		}
		return eventRuleNamesResponse(), nil
	case "DeleteEventCenterRule":
		if !reflect.DeepEqual(req, map[string]any{"InstanceId": "cri-test", "RuleId": "crecr-test"}) {
			return nil, errors.New("unexpected delete request")
		}
		c.name = ""
		switch c.post {
		case "cascade":
			c.row = nil
		case "replace":
			c.row["CreatedTimestamp"] = 123
		case "fail":
			c.fail = "DeleteRule"
		}
	case "ListRules":
		if req["EventBusName"] != "default" {
			return nil, errors.New("wrong bus")
		}
		rows := []any{}
		if c.row != nil {
			rows = append(rows, c.row)
		}
		data := map[string]any{"Rules": rows, "Total": len(rows)}
		if c.fail == "truncated" {
			data["NextToken"] = "more"
			data["Total"] = 2
		}
		if c.fail == "empty" {
			delete(data, "Rules")
		}
		if c.fail == "business" {
			resp["Success"] = false
		}
		resp["Data"] = data
	case "GetRule", "DeleteRule":
		if !reflect.DeepEqual(req, map[string]any{"EventBusName": "default", "RuleName": "ecctl-e2e-original"}) {
			return nil, errors.New("wrong EB target")
		}
		if op == "GetRule" {
			resp["Data"] = c.row
		} else {
			c.row = nil
			if c.post == "timeout" {
				return nil, errors.New("lost response")
			}
		}
	default:
		return nil, fmt.Errorf("unexpected %s", op)
	}
	return resp, nil
}
func (c *pairCaller) exec(t *testing.T, action string, opts map[string]any) (engine.Result, error) {
	opts["id"] = "crecr-test"
	opts["instance"] = "cri-test"
	return engine.NewExecutor(loadEventRuleSpec(t), c).Execute(context.Background(), engine.Request{Action: action, Input: opts, Context: map[string]any{"region": "cn-beijing"}})
}
func (c *pairCaller) snapshot(t *testing.T) map[string]any {
	t.Helper()
	r, err := c.exec(t, "get", map[string]any{"with_eventbridge": true})
	if err != nil || r.Item["eventbridge_fingerprint"] == nil || r.Item["rule_name"] != c.name || strings.Contains(fmt.Sprint(r), "redact-me") {
		t.Fatalf("snapshot missing, unsafe or failed: %v", err)
	}
	c.calls = nil
	return map[string]any{"cleanup_eventbridge": true, "eventbridge_rule_name": c.name, "eventbridge_fingerprint": r.Item["eventbridge_fingerprint"]}
}
func TestEventPairCleanup(t *testing.T) {
	for _, mode := range []string{"unchanged", "rename", "cascade", "timeout", "fail", "replace"} {
		t.Run(mode, func(t *testing.T) {
			c := pairFixture()
			opts := c.snapshot(t)
			if mode == "rename" {
				c.name = "next"
			}
			c.post = mode
			r, err := c.exec(t, "delete", opts)
			if mode == "replace" || mode == "fail" {
				if err == nil || c.row == nil || c.name != "" || strings.Contains(err.Error(), "redact-me") {
					t.Fatalf("unsafe error %v, %v", err, c.calls)
				}
				if mode == "replace" {
					if strings.Contains(strings.Join(c.calls, " "), "DeleteRule") {
						t.Fatal("replacement deleted")
					}
					return
				}
				c.fail = ""
				c.post = ""
				r, err = c.exec(t, "delete", opts)
			}
			if err != nil || !r.Deleted || r.Item["eventbridge_absent"] != true || c.row != nil || c.name != "" {
				t.Fatalf("cleanup incomplete %v %v", err, c.calls)
			}
			want := "deleted"
			if mode == "cascade" {
				want = "already_absent"
			}
			if mode == "timeout" {
				want = "absence_reconciled"
			}
			if r.Item["eventbridge_result"] != want {
				t.Fatalf("missing %s receipt: %v", want, r.Item)
			}
			if mode == "cascade" && strings.Contains(strings.Join(c.calls, " "), "DeleteRule") {
				t.Fatal("cascade replayed")
			}
			if strings.Count(strings.Join(c.calls, " "), "DeleteEventCenterRule") != 1 {
				t.Fatalf("repeated ACR mutation %v", c.calls)
			}
			c.calls = nil
			if r, err = c.exec(t, "delete", opts); err != nil || !r.Deleted || strings.Contains(strings.Join(c.calls, " "), "Delete") {
				t.Fatalf("not idempotent %v %v", err, c.calls)
			}
		})
	}
}
func TestEventPairRejectsUnsafeCleanup(t *testing.T) {
	for _, mode := range []string{"recreated", "target", "instance", "event", "account", "unpinned", "truncated", "empty", "business", "GetRule", "ListRules", "no_wait", "force", "name", "fingerprint", "optin", "new-id"} {
		t.Run(mode, func(t *testing.T) {
			c := pairFixture()
			opts := c.snapshot(t)
			switch mode {
			case "recreated":
				c.row["CreatedTimestamp"] = 12
			case "target":
				c.row["Targets"].([]any)[0].(map[string]any)["Endpoint"] = "changed"
			case "event":
				c.row["FilterPattern"] = strings.Replace(c.row["FilterPattern"].(string), "BuildCompleted", "ScanCompleted", 1)
			case "instance":
				c.row["FilterPattern"] = strings.Replace(c.row["FilterPattern"].(string), "cri-test", "cri-other", 1)
			case "account":
				c.account = "1000"
			case "unpinned":
				c.account = ""
			case "force", "no_wait":
				opts[mode] = true
			case "name":
				opts["eventbridge_rule_name"] = "other"
			case "fingerprint":
				delete(opts, "eventbridge_fingerprint")
			case "optin":
				delete(opts, "cleanup_eventbridge")
			case "new-id":
				c.row["RuleARN"] = "invalid"
			default:
				c.fail = mode
			}
			_, err := c.exec(t, "delete", opts)
			if err == nil || strings.Contains(err.Error(), "redact-me") || strings.Contains(strings.Join(c.calls, " "), "Delete") {
				t.Fatalf("unsafe %s %v %v", mode, err, c.calls)
			}
		})
	}
}

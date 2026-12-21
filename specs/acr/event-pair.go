package acr

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"regexp"
	"time"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/i18n"
	spechooks "github.com/aliyun/elastic-compute-control-cli/specs"
)

func init() {
	spechooks.RegisterWorkflowOperation("acr", "event-rule", "snapshot_event_pair", snapshotEventPair)
	spechooks.RegisterWorkflowOperation("acr", "event-rule", "check_event_pair", checkEventPair)
	spechooks.RegisterWorkflowOperation("acr", "event-rule", "cleanup_event_pair", cleanupEventPair)
}

var pairName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]{0,126}$`)
var pairDigest = regexp.MustCompile(`^[0-9a-f]{64}$`)

type eventPair struct {
	eb                                          spechooks.ProductOperationCaller
	account, region, instance, id, name, digest string
}

func pairError(code string) error {
	msg := i18n.NewLocalizer("en").Message(code)
	if code == "EventPairFlags" {
		return ecerrors.Client(code, msg)
	}
	// Never surface provider payloads, target URLs or failed webhook validation details.
	return ecerrors.Service(code, msg, false)
}

func newEventPair(caller spechooks.OperationCaller, state map[string]any) (eventPair, error) {
	in, _ := state["input"].(map[string]any)
	env, _ := state["context"].(map[string]any)
	p := eventPair{
		region: stringValue(env["region"]), instance: stringValue(in["instance"]), id: stringValue(in["id"]),
		name: stringValue(in["eventbridge_rule_name"]), digest: stringValue(in["eventbridge_fingerprint"]),
	}
	p.eb, _ = caller.(spechooks.ProductOperationCaller)
	if pin, ok := caller.(spechooks.PinnedAccountProvider); ok {
		p.account = pin.PinnedAccountID()
	}
	if p.eb == nil || p.account == "" || p.region == "" || p.instance == "" || p.id == "" {
		return p, pairError("EventPairMismatch")
	}
	return p, nil
}

// Reject ambiguous ownership, including reuse of the original name after a rename.
func (p eventPair) acrName(ctx context.Context, c spechooks.OperationCaller) (string, error) {
	res, err := c.CallRaw(ctx, "ListEventCenterRuleName", map[string]any{"InstanceId": p.instance})
	rows, parseErr := acrRuleItems(res, "RuleNames")
	if err != nil || parseErr != nil || acrRuleQueryError(res) != nil || res["IsSuccess"] != true || stringValue(res["RequestId"]) == "" {
		return "", pairError("EventPairPending")
	}
	names := map[string]bool{}
	name := ""
	for _, r := range rows {
		id, n := stringValue(r["RuleId"]), stringValue(r["RuleName"])
		if id == "" || n == "" || names[n] || (p.name == n && p.id != id) || (id == p.id && name != "") {
			return "", pairError("EventPairMismatch")
		}
		names[n] = true
		if id == p.id {
			name = n
		}
	}
	return name, nil
}

func (p eventPair) call(ctx context.Context, api string) (map[string]any, error) {
	req := map[string]any{"EventBusName": "default"}
	if api == "ListRules" {
		req["RuleNamePrefix"] = p.name
	} else {
		req["RuleName"] = p.name
	}
	r, err := p.eb.CallProduct(ctx, "eventbridge", api, req)
	if err != nil || r["Success"] != true || r["Code"] != "Success" || stringValue(r["RequestId"]) == "" {
		return nil, pairError("EventPairPending")
	}
	data, _ := r["Data"].(map[string]any)
	if api != "DeleteRule" && data == nil {
		return nil, pairError("EventPairPending")
	}
	return data, nil
}

// Only an exhaustive, well-formed list can establish absence. A partial list,
// a permission error, or an unknown GetRule error must keep the journal pending.
func (p eventPair) present(ctx context.Context) (bool, error) {
	data, err := p.call(ctx, "ListRules")
	if err != nil {
		return false, err
	}
	rows, err := acrRuleItems(data, "Rules")
	total, ok := parseRepositoryTagCount(data["Total"])
	if err != nil || !ok || total != int64(len(rows)) || (data["NextToken"] != nil && data["NextToken"] != "") {
		return false, pairError("EventPairPending")
	}
	found := false
	for _, r := range rows {
		name := stringValue(r["RuleName"])
		if name == "" || r["EventBusName"] != "default" {
			return false, pairError("EventPairPending")
		}
		if name == p.name {
			if found {
				return false, pairError("EventPairMismatch")
			}
			found = true
		}
	}
	return found, nil
}

func pairSingle(v any) string {
	xs, ok := v.([]any)
	if !ok || len(xs) != 1 {
		return ""
	}
	return stringValue(xs[0])
}

// Bind both identities and the complete, canonical target definition. Only
// the digest and non-secret metadata leave this function.
func (p eventPair) snapshot(ctx context.Context) (map[string]any, error) {
	r, err := p.call(ctx, "GetRule")
	if err != nil {
		return nil, err
	}
	arn := "acs:eventbridge:" + p.region + ":" + p.account + ":eventbus/default/rule/" + p.name
	created, ok := parseRepositoryTagCount(r["CreatedTimestamp"])
	if r["RuleARN"] != arn || r["EventBusName"] != "default" || r["RuleName"] != p.name || !ok || created <= 0 {
		return nil, pairError("EventPairMismatch")
	}
	var filter map[string]any
	if json.Unmarshal([]byte(stringValue(r["FilterPattern"])), &filter) != nil {
		return nil, pairError("EventPairMismatch")
	}
	data, _ := filter["data"].(map[string]any)
	event := pairSingle(filter["type"])
	if pairSingle(filter["source"]) != "acs.cr" || pairSingle(data["InstanceId"]) != p.instance {
		return nil, pairError("EventPairMismatch")
	}
	switch event {
	case "cr:Artifact:BuildCompleted", "cr:Artifact:DeliveryChainCompleted", "cr:Artifact:SynchronizationCompleted", "cr:Artifact:ScanCompleted", "cr:Artifact:SigningCompleted":
	default:
		return nil, pairError("EventPairMismatch")
	}
	targets, err := acrRuleItems(r, "Targets")
	if err != nil || len(targets) != 1 || stringValue(targets[0]["Id"]) == "" || stringValue(targets[0]["Type"]) == "" || stringValue(targets[0]["Endpoint"]) == "" {
		return nil, pairError("EventPairMismatch")
	}
	raw, err := json.Marshal([]any{"acr-event-pair-v1", p.instance, p.id, arn, created, filter, targets, r["Status"], r["Description"]})
	if err != nil {
		return nil, pairError("EventPairMismatch")
	}
	digest := fmt.Sprintf("%x", sha256.Sum256(raw))
	if p.digest != "" && p.digest != digest {
		return nil, pairError("EventPairMismatch")
	}
	return map[string]any{"eventbridge_fingerprint": digest, "eventbridge_rule_name": p.name, "eventbridge_created_ms": created, "eventbridge_event_type": event, "eventbridge_target_type": targets[0]["Type"]}, nil
}

func snapshotEventPair(ctx context.Context, c spechooks.OperationCaller, state map[string]any) (map[string]any, error) {
	p, err := newEventPair(c, state)
	if err != nil {
		return nil, err
	}
	p.name, err = p.acrName(ctx, c)
	if err != nil {
		return nil, err
	}
	if !pairName.MatchString(p.name) {
		return nil, pairError("EventPairMismatch")
	}
	return p.snapshot(ctx)
}

func checkEventPair(ctx context.Context, c spechooks.OperationCaller, state map[string]any) (map[string]any, error) {
	in, _ := state["input"].(map[string]any)
	if in["cleanup_eventbridge"] != true || in["force"] == true || in["no_wait"] == true || in["dry_run"] == true ||
		!pairName.MatchString(stringValue(in["eventbridge_rule_name"])) || !pairDigest.MatchString(stringValue(in["eventbridge_fingerprint"])) {
		return nil, pairError("EventPairFlags")
	}
	p, err := newEventPair(c, state)
	if err != nil {
		return nil, err
	}
	name, err := p.acrName(ctx, c)
	if err != nil {
		return nil, err
	}
	present, err := p.present(ctx)
	if err != nil {
		return nil, err
	}
	if present {
		if _, err = p.snapshot(ctx); err != nil {
			return nil, err
		}
	} else if name != "" {
		return nil, pairError("EventPairMismatch")
	}
	return map[string]any{"acr_already_absent": name == ""}, nil
}

// ACR's waiter establishes absence first. A resumed delete can skip the
// already completed ACR mutation. Never issue a second DeleteRule on a lost
// response. Reconcile using bounded read-only probes instead.
func cleanupEventPair(ctx context.Context, c spechooks.OperationCaller, state map[string]any) (map[string]any, error) {
	p, err := newEventPair(c, state)
	if err != nil {
		return nil, err
	}
	if !pairDigest.MatchString(p.digest) || !pairName.MatchString(p.name) {
		return nil, pairError("EventPairFlags")
	}
	name, err := p.acrName(ctx, c)
	if err != nil {
		return nil, err
	}
	if name != "" {
		return nil, pairError("EventPairPending")
	}
	present, err := p.present(ctx)
	if err != nil {
		return nil, err
	}
	outcome := "already_absent"
	if present {
		if _, err = p.snapshot(ctx); err != nil {
			return nil, err
		}
		outcome = "deleted"
		if _, err = p.call(ctx, "DeleteRule"); err != nil {
			// The service may already have committed the deletion.
			outcome = "absence_reconciled"
		}
	}
	for i := 0; i < 4; i++ {
		if i > 0 {
			select {
			case <-ctx.Done():
				return nil, pairError("EventPairPending")
			case <-time.After(time.Duration(1<<(i-1)) * time.Second):
			}
		}
		present, err = p.present(ctx)
		if err == nil && !present {
			name, err = p.acrName(ctx, c)
			if err != nil || name != "" {
				return nil, pairError("EventPairPending")
			}
			return map[string]any{"acr_absent": true, "eventbridge_absent": true, "eventbridge_result": outcome}, nil
		}
	}
	return nil, pairError("EventPairPending")
}

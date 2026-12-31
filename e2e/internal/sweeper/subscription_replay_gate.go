package sweeper

import (
	"fmt"
	"strings"

	"github.com/google/shlex"

	"github.com/aliyun/elastic-compute-control-cli/e2e/internal/journalcmd"
	"github.com/aliyun/elastic-compute-control-cli/e2e/internal/report"
	"github.com/aliyun/elastic-compute-control-cli/e2e/internal/scenario"
)

const (
	subscriptionReplayNodeID     = "acr_instance_subscription_task"
	defaultOSSBucketReplayOption = "default-oss-bucket"
)

// subscriptionReplayGate decides entry by entry whether a legacy teardown that
// still carries --delete-option default-oss-bucket may be dispatched. New
// journals never carry the option (the runner strips it before the first
// durable write); this gate fences old or mixed journals without rejecting the
// whole journal. Attribution follows the real run, the instance target and the
// same-run persistent bindings, never the command shape alone; conflicts are
// intercepted first. Entries proven independent keep their original behavior.
type subscriptionReplayGate struct {
	journal  report.CleanupJournal
	casesDir string
	loaded   bool
	runNames map[string]bool
	loadErr  error
}

// allow returns true when the entry may be dispatched. A false result carries
// the retain/isolation reason; the caller skips only this entry.
func (g *subscriptionReplayGate) allow(entry report.Resource) (bool, string) {
	carriesOptionText := strings.Contains(entry.Teardown, "--delete-option") && strings.Contains(entry.Teardown, defaultOSSBucketReplayOption)
	target, options, ok, err := journalcmd.ParseInstanceDeleteOption(entry.Teardown)
	if err != nil {
		if carriesOptionText {
			return false, fmt.Sprintf("default-oss-bucket delete option entry cannot be parsed: %v", err)
		}
		return true, ""
	}
	if !ok {
		if carriesOptionText {
			return false, "default-oss-bucket delete option on a non-instance-delete command is not a trusted registration"
		}
		return true, ""
	}
	hasOption := false
	for _, option := range options {
		if option == defaultOSSBucketReplayOption {
			hasOption = true
			continue
		}
		return false, fmt.Sprintf("delete-option entry carries an unknown option value %q", option)
	}
	if !hasOption {
		return true, ""
	}
	if g.journal.RunID == "" {
		return false, "journal run metadata is missing; the delete-option entry cannot be attributed"
	}
	if g.journal.ExecutionID == "" || entry.ExecutionID != g.journal.ExecutionID {
		return false, "delete-option entry execution binding is missing or differs from the journal"
	}
	if g.journal.Region == "" || entry.Region == "" || entry.Region != g.journal.Region {
		return false, "delete-option entry region binding is missing or differs from the journal"
	}
	if g.journal.RegionRole == "" || entry.RegionRole == "" || entry.RegionRole != g.journal.RegionRole {
		return false, "delete-option entry region role binding is missing or differs from the journal"
	}
	if !subscriptionCanonicalTarget(entry.Teardown, target) {
		return false, "delete-option target is not a unique canonical cri- instance id"
	}
	g.load()
	if g.loadErr != nil {
		return false, fmt.Sprintf("case registry is unavailable; the delete-option entry is fail-closed: %v", g.loadErr)
	}
	anchorID, anchorState := g.resolveAnchor()
	switch anchorState {
	case "conflict":
		return false, "subscription anchor conflicts with the persistent sibling or stack bindings"
	case "incomplete":
		return false, "subscription anchor is incomplete; disjointness cannot be proven"
	}
	if anchorID != "" && target == anchorID {
		if entry.Scope != "stack" && entry.Scope != "" {
			return false, fmt.Sprintf("delete-option target equals the subscription anchor while scope %q claims another case (label/target conflict)", entry.Scope)
		}
		return false, "delete-option target equals the subscription anchor; automatic bucket deletion is disabled for this fixture"
	}
	if entry.Scope == "stack" {
		return false, "stack delete-option entry reaching the replay gate is non-canonical; canonical ACR refund entries are reconciled before replay and this option registration source is untrusted"
	}
	if g.fixtureInstanceSet()[target] {
		return false, "delete-option target conflicts with another fixture instance binding"
	}
	if !g.runNames[entry.Scope] {
		return false, fmt.Sprintf("delete-option scope %q is not a run_name derivable from the registered cases", entry.Scope)
	}
	return true, ""
}

// subscriptionCanonicalTarget proves the entry deletes exactly one canonical
// cri- instance: the positional target carries the cri- prefix with safe id
// characters, and every later token is a flag or its value (no extra positional).
func subscriptionCanonicalTarget(teardown, target string) bool {
	const prefix = "cri-"
	if !strings.HasPrefix(target, prefix) || len(target) == len(prefix) {
		return false
	}
	for _, char := range target[len(prefix):] {
		if !(char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z' || char >= '0' && char <= '9' || char == '-' || char == '_') {
			return false
		}
	}
	tokens, err := shlex.Split(teardown)
	if err != nil || len(tokens) < 5 || tokens[4] != target {
		return false
	}
	expectValue := false
	for _, token := range tokens[5:] {
		if expectValue {
			if strings.HasPrefix(token, "-") {
				return false
			}
			expectValue = false
			continue
		}
		if !strings.HasPrefix(token, "-") {
			return false
		}
		if !strings.Contains(token, "=") {
			expectValue = true
		}
	}
	return !expectValue
}

// load derives the legal run_name set only from real case YAML whose teardown
// actually declares the default-oss-bucket delete option, through the same
// production CaseSlug used by the runner. A case that never declares the option
// (e.g. acr/namespace) cannot legitimize an option-bearing entry. Hand-written
// scope constants are forbidden; a registry load failure fail-closes every
// delete-option entry.
func (g *subscriptionReplayGate) load() {
	if g.loaded {
		return
	}
	g.loaded = true
	dir := g.casesDir
	if dir == "" {
		dir = "cases"
	}
	suites, err := scenario.LoadDir(dir)
	if err != nil {
		g.loadErr = err
		return
	}
	g.runNames = make(map[string]bool, len(suites))
	for _, suite := range suites {
		if suiteDeclaresBucketOption(suite) {
			g.runNames["ecctl-e2e-"+g.journal.RunID+"-"+scenario.CaseSlug(suite.Resource)] = true
		}
	}
}

// suiteDeclaresBucketOption reports whether any step teardown of the real case
// declares the default-oss-bucket delete option, parsed through the production
// journalcmd helper (the unrendered template still exposes the option tokens).
func suiteDeclaresBucketOption(suite *scenario.Suite) bool {
	for _, step := range suite.Steps {
		if step.Teardown == "" {
			continue
		}
		_, options, ok, err := journalcmd.ParseInstanceDeleteOption(step.Teardown)
		if err != nil || !ok {
			continue
		}
		for _, option := range options {
			if option == defaultOSSBucketReplayOption {
				return true
			}
		}
	}
	return false
}

// resolveAnchor derives the subscription instance anchor from the additive
// journal anchor or, for old journals, from the persistent subscription-chain
// sibling teardowns. States: complete (additive anchor), sibling (derived),
// absent (actively proven: no anchor and no siblings), incomplete, conflict.
func (g *subscriptionReplayGate) resolveAnchor() (string, string) {
	additive := g.journal.SubscriptionBucketAnchor
	additiveComplete := additive != nil && additive.InstanceID != "" &&
		additive.RunID == g.journal.RunID && additive.ExecutionID == g.journal.ExecutionID &&
		additive.NodeID == subscriptionReplayNodeID && additive.Bucket == additive.InstanceID+"-registry"
	if additive != nil && !additiveComplete {
		return "", "incomplete"
	}
	siblingIDs := g.siblingInstances()
	if len(siblingIDs) > 1 {
		return "", "conflict"
	}
	if additiveComplete && len(siblingIDs) == 1 && siblingIDs[0] != additive.InstanceID {
		return "", "conflict"
	}
	nodes := g.journal.StackInstanceNodes
	if additiveComplete {
		if bound, exists := nodes[subscriptionReplayNodeID]; exists && bound != additive.InstanceID {
			return "", "conflict"
		}
		seen := map[string]string{}
		for node, instance := range nodes {
			if prior, exists := seen[instance]; exists && prior != node {
				return "", "conflict"
			}
			seen[instance] = node
			if node != subscriptionReplayNodeID && instance == additive.InstanceID {
				return "", "conflict"
			}
		}
		return additive.InstanceID, "complete"
	}
	if len(siblingIDs) == 1 {
		return siblingIDs[0], "sibling"
	}
	return "", "absent"
}

// siblingInstances collects the distinct --instance targets of the persistent
// subscription-chain sibling teardowns (namespace <prefix>-ast-ns, repository
// --force, rule --rule-type subscription). Their run-unique names prove the
// subscription chain belongs to this journal's run.
func (g *subscriptionReplayGate) siblingInstances() []string {
	prefix := scenario.ResourcePrefix("ecctl-e2e-" + g.journal.RunID)
	seen := map[string]bool{}
	var ids []string
	for _, entry := range g.journal.Entries {
		if entry.Scope != "stack" {
			continue
		}
		instance, ok := stackSubscriptionSiblingInstance(entry.Teardown, prefix)
		if !ok || seen[instance] {
			continue
		}
		seen[instance] = true
		ids = append(ids, instance)
	}
	return ids
}

func stackSubscriptionSiblingInstance(teardown, prefix string) (string, bool) {
	tokens, err := shlex.Split(teardown)
	if err != nil || len(tokens) < 5 || tokens[0] != "ecctl" || tokens[1] != "acr" || tokens[3] != "delete" {
		return "", false
	}
	switch tokens[2] {
	case "namespace":
		if tokens[4] != prefix+"-ast-ns" {
			return "", false
		}
	case "repository":
		if !subscriptionTokensHaveFlag(tokens, "--force") {
			return "", false
		}
	case "rule":
		if subscriptionTokensFlagValue(tokens, "--rule-type") != "subscription" {
			return "", false
		}
	default:
		return "", false
	}
	instance := subscriptionTokensFlagValue(tokens, "--instance")
	if instance == "" {
		return "", false
	}
	return instance, true
}

func subscriptionTokensFlagValue(tokens []string, flag string) string {
	for index := 0; index < len(tokens); index++ {
		name, value, hasValue := strings.Cut(tokens[index], "=")
		if name != flag {
			continue
		}
		if hasValue {
			return value
		}
		if index+1 < len(tokens) {
			return tokens[index+1]
		}
	}
	return ""
}

func subscriptionTokensHaveFlag(tokens []string, flag string) bool {
	for _, token := range tokens {
		name, _, _ := strings.Cut(token, "=")
		if name == flag {
			return true
		}
	}
	return false
}

// fixtureInstanceSet is the disjointness universe: the stack node map, every
// Scope=stack acr instance delete target, and every subscription-chain sibling
// --instance target. A delete-option target inside this set can never be
// proven independent of the fixture chain.
func (g *subscriptionReplayGate) fixtureInstanceSet() map[string]bool {
	set := map[string]bool{}
	for _, instance := range g.journal.StackInstanceNodes {
		set[instance] = true
	}
	prefix := scenario.ResourcePrefix("ecctl-e2e-" + g.journal.RunID)
	for _, entry := range g.journal.Entries {
		if entry.Scope != "stack" {
			continue
		}
		if target, _, ok, err := journalcmd.ParseInstanceDeleteOption(entry.Teardown); ok && err == nil && target != "" {
			set[target] = true
		}
		if instance, ok := stackSubscriptionSiblingInstance(entry.Teardown, prefix); ok {
			set[instance] = true
		}
	}
	if anchor := g.journal.SubscriptionBucketAnchor; anchor != nil && anchor.InstanceID != "" {
		set[anchor.InstanceID] = true
	}
	return set
}

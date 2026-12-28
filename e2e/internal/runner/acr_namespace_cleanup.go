package runner

import (
	"github.com/google/shlex"
	"github.com/spf13/pflag"

	execpkg "github.com/aliyun/elastic-compute-control-cli/e2e/internal/exec"
	"github.com/aliyun/elastic-compute-control-cli/e2e/internal/scenario"
)

type acrNamespaceCreateEvidence struct {
	scope     string
	namespace string
	instance  string
}

func acrNamespaceCommandFlags() *pflag.FlagSet {
	flags := pflag.NewFlagSet("acr namespace", pflag.ContinueOnError)
	for _, name := range []string{"instance", "name", "region", "profile", "output", "lang", "timeout", "default-repo-configuration"} {
		flags.String(name, "", "")
	}
	for _, name := range []string{"force", "no-wait", "auto-create-repo", "json", "agent-envelope", "no-color"} {
		flags.Bool(name, false, "")
	}
	return flags
}

func acrNamespaceCreateTarget(command string) (string, string, bool) {
	args, err := shlex.Split(command)
	if err != nil || len(args) == 0 || args[0] != "ecctl" {
		return "", "", false
	}
	flags := acrNamespaceCommandFlags()
	if err := flags.Parse(args[1:]); err != nil {
		return "", "", false
	}
	pos := flags.Args()
	if len(pos) != 3 || pos[0] != "acr" || (pos[1] != "namespace" && pos[1] != "ns") || (pos[2] != "create" && pos[2] != "new") {
		return "", "", false
	}
	name, _ := flags.GetString("name")
	instance, _ := flags.GetString("instance")
	if !flags.Lookup("name").Changed || !flags.Lookup("instance").Changed || name == "" || instance == "" {
		return "", "", false
	}
	return name, instance, true
}

func acrNamespaceDeleteTarget(command string) (string, string, bool) {
	args, err := shlex.Split(command)
	if err != nil || len(args) == 0 || args[0] != "ecctl" {
		return "", "", false
	}
	flags := acrNamespaceCommandFlags()
	if err := flags.Parse(args[1:]); err != nil {
		return "", "", false
	}
	pos := flags.Args()
	if len(pos) != 4 || pos[0] != "acr" || (pos[1] != "namespace" && pos[1] != "ns") || pos[2] != "delete" {
		return "", "", false
	}
	instance, _ := flags.GetString("instance")
	if !flags.Lookup("instance").Changed || instance == "" || pos[3] == "" {
		return "", "", false
	}
	return pos[3], instance, true
}

func (c *cleanup) recordACRNamespaceCreate(scope string, data map[string]any, command string, res execpkg.Result, st scenario.Step) {
	if res.Err != nil || res.Exit != 0 || command == "" {
		return
	}
	name, instance, ok := acrNamespaceCreateTarget(command)
	if !ok {
		return
	}
	captured, _ := mergeCaptures(data, res, st)["namespace_name"].(string)
	if captured == "" || captured != name {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, evidence := range c.acrNamespaceCreates {
		if evidence.scope == scope && evidence.namespace == name && evidence.instance == instance {
			return
		}
	}
	c.acrNamespaceCreates = append(c.acrNamespaceCreates, acrNamespaceCreateEvidence{scope: scope, namespace: name, instance: instance})
}

func acrNamespaceRepoOperationConflict(res execpkg.Result) bool {
	root, ok := res.JSON.(map[string]any)
	if !ok {
		return false
	}
	actions, ok := root["actions"].([]any)
	if !ok {
		return false
	}
	for _, item := range actions {
		action, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if action["action_name"] == "DeleteNamespace" && action["code"] == "REPO_OPERATION_IN_PROGRESS" {
			return true
		}
	}
	return false
}

func (c *cleanup) acrNamespaceDeleteRepoOperationConflict(it *cleanupItem, res execpkg.Result) bool {
	if it == nil || res.Err != nil || !res.Started || res.Exit == 0 || res.Exit == exitNotFound {
		return false
	}
	if c.journal == "" || it.templateBinding != nil || it.volumeFixtureKind != "" || it.teamCreateConfirmed || it.quotaBound || it.quotaReserved || it.quotaUpdatePending || it.cacheCreatePending || it.volumeTeamBound || it.teamCreateIntent != nil {
		return false
	}
	if !acrNamespaceRepoOperationConflict(res) {
		return false
	}
	path, err := commandAction(it.cmd)
	if err != nil || len(path) != 3 || path[0] != "acr" || (path[1] != "namespace" && path[1] != "ns") || path[2] != "delete" {
		return false
	}
	name, instance, ok := acrNamespaceDeleteTarget(it.cmd)
	if !ok {
		return false
	}
	c.mu.Lock()
	prefix := c.runResourcePrefix
	matched := false
	for _, evidence := range c.acrNamespaceCreates {
		if evidence.scope == it.scope && evidence.namespace == name && evidence.instance == instance {
			matched = true
			break
		}
	}
	c.mu.Unlock()
	if !matched || prefix == "" || name != prefix+"-ns" {
		return false
	}
	meta, entry, journalPath := c.journalValues(it)
	if meta.RunID == "" || meta.ExecutionID == "" {
		return false
	}
	journal, legacy, err := readRunnerJournal(journalPath)
	if err != nil || legacy {
		return false
	}
	if journal.RunID != meta.RunID || journal.ExecutionID != meta.ExecutionID || journal.RegionRole != meta.RegionRole || journal.Region != meta.Region || journal.Surface != meta.Surface || journal.EcctlBin != meta.EcctlBin {
		return false
	}
	for _, recorded := range journal.Entries {
		if recorded.Teardown == it.cmd && recorded.Scope == it.scope && recorded.ExecutionID == entry.ExecutionID && recorded.RegionRole == entry.RegionRole {
			return true
		}
	}
	return false
}

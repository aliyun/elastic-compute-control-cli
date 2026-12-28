package runner

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/google/shlex"

	execpkg "github.com/aliyun/elastic-compute-control-cli/e2e/internal/exec"
)

// sandboxE2B is private to one serial lifecycle. The key never enters template
// variables, argv, reports, the process environment or the replay journal.
type sandboxE2B struct {
	key string
}

func (c *cleanup) pushCaseTeardown(scope *[]*cleanupItem, name, cmd, role string, locks []string, e2b *sandboxE2B) error {
	item, err := c.pushItem(scope, name, cmd, role, locks, false, false, false)
	if item != nil {
		item.sandboxE2B = e2b
	}
	return err
}

// Apply the key at launch, after any deletion guard has rebound the config.
// Native commands (including provider Template cleanup) retain their STS auth.
func (e *sandboxE2B) run(ctx context.Context, c *cleanup, cfg execpkg.Config, cmd string, scope []*cleanupItem) execpkg.Result {
	if e == nil {
		return c.runCommand(ctx, cfg, cmd)
	}
	fail := func(message string) execpkg.Result {
		return execpkg.Result{Command: cmd, Exit: -1, Err: fmt.Errorf("sandbox_e2b: %s", message)}
	}
	path, err := commandAction(cmd)
	if err != nil || len(path) < 2 || path[0] != "sandbox" || cfg.Region != "cn-hangzhou" {
		return fail("expected a Hangzhou Sandbox command")
	}
	if slices.Equal(path, []string{"sandbox", "api-key", "create"}) {
		args, err := shlex.Split(cmd)
		if err != nil || e.key != "" || len(args) != 9 || args[4] != "--name" || args[6] != "--team-id" || args[8] != "--output=json" {
			return fail("expected one named API key for the owned Team")
		}
		for _, item := range scope {
			if item.teamCreateConfirmed && !item.done && item.teamProviderTemplateCleanup && item.ownedTeamID == args[7] {
				cfg.ExpectedBinSHA256 = c.journalMeta.EcctlBinSHA256
				return e.issue(ctx, c, cfg, cmd, item.ownedTeamID)
			}
		}
		return fail("API key requires a confirmed case-owned Team")
	}
	if len(path) == 3 && path[1] == "template" {
		native, err := templateNativeSelector(cmd)
		if err != nil {
			return fail("invalid Template transport")
		}
		if native {
			return c.runCommand(ctx, cfg, cmd)
		}
	} else if len(path) != 2 {
		return c.runCommand(ctx, cfg, cmd)
	}
	if e.key == "" {
		return fail("missing case-owned API key")
	}
	cfg.ExpectedBinSHA256 = c.journalMeta.EcctlBinSHA256
	cfg.Env = append(slices.Clone(cfg.Env), "E2B_API_URL=", "E2B_DOMAIN=", "ECCTL_SANDBOX_CA_FILE=",
		"ECCTL_SANDBOX_BACKEND=fc", "E2B_API_KEY="+e.key)
	return c.runCommand(ctx, cfg, cmd)
}

// Even a failed or malformed key response may contain plaintext. Construct
// fresh output from public fields only. Keep a confirmed ID for teardown if
// the provider omitted the one-time value.
func (e *sandboxE2B) issue(ctx context.Context, c *cleanup, cfg execpkg.Config, cmd, teamID string) execpkg.Result {
	res := c.runCommand(ctx, cfg, strings.TrimSpace(cmd)+" --show-value")
	doc, _ := res.JSON.(map[string]any)
	key, _ := doc["api_key"].(map[string]any)
	id, _ := key["id"].(string)
	value, _ := key["api_key_value"].(string)
	res.Stdout, res.Stderr, res.JSON = "", "", nil
	if res.Err != nil || res.Exit != 0 || !safeTeamIdentity(id) || key["team_id"] != teamID {
		res.Err = fmt.Errorf("API key creation did not confirm the owned Team and key ID (exit %d)", res.Exit)
		return res
	}
	status, _ := key["status"].(string)
	if status != "active" && status != "inactive" {
		status = ""
	}
	res.JSON = map[string]any{"api_key": map[string]any{"id": id, "team_id": teamID, "status": status}}
	public, _ := json.Marshal(res.JSON)
	res.Stdout = string(public)
	if status != "active" || strings.TrimSpace(value) == "" || strings.ContainsAny(value, "\r\n\x00") {
		res.Err = fmt.Errorf("no usable active API key returned for the owned Team")
		return res
	}
	e.key = value
	return res
}

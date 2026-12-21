package journalfile

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	execpkg "github.com/aliyun/elastic-compute-control-cli/e2e/internal/exec"
)

// These are the two canonical stack finalizers. They do not authorize
// any new journal operation. The service lifecycle's separate --force
// teardown is deliberately outside this paid fixture.
var acrRefund = regexp.MustCompile(`^ecctl acr instance delete (cri-[a-zA-Z0-9-]+) --site cn --region cn-beijing --timeout 10m --delete-option default-oss-bucket$`)
var acrService = regexp.MustCompile(`^ecctl acr instance privatelink-endpoint-service delete (creps-[a-zA-Z0-9-]+) --instance (cri-[a-zA-Z0-9-]+) --region cn-beijing --timeout 5m$`)

func IsACRRefund(command string) bool {
	command = strings.Join(strings.Fields(command), " ")
	return strings.HasPrefix(command, "ecctl acr instance delete ") && strings.Contains(command, "--region ") && strings.Contains(command, "default-oss-bucket")
}

func IsACRServiceCleanup(command string) bool {
	command = strings.Join(strings.Fields(command), " ")
	return strings.HasPrefix(command, "ecctl acr instance privatelink-endpoint-service delete ") && strings.Contains(command, "--region ") && strings.Contains(command, "--timeout")
}

func ValidateACRCleanup(command, region string) error {
	command = strings.Join(strings.Fields(command), " ")
	if (IsACRRefund(command) || IsACRServiceCleanup(command)) && (region != "cn-beijing" || !(acrRefund.MatchString(command) || acrService.MatchString(command))) {
		return fmt.Errorf("invalid ACR PrivateLink cleanup target or region")
	}
	return nil
}

// The instance being gone (including exit 4) says nothing about its bucket.
// A failed or retained option leaves the original receipt for reconciliation.
func ConfirmACRRefund(command string, res execpkg.Result) error {
	m := acrRefund.FindStringSubmatch(strings.Join(strings.Fields(command), " "))
	out, _ := res.JSON.(map[string]any)
	options, _ := out["delete_option_results"].([]any)
	if len(m) == 2 && res.Err == nil && res.Exit == 0 && out["deleted"] == true && out["id"] == m[1] && out["order_id"] != nil && out["order_id"] != "" && len(options) == 1 {
		option, _ := options[0].(map[string]any)
		if option["option"] == "default-oss-bucket" && option["bucket"] == m[1]+"-registry" && option["status"] == "cleaned" {
			return nil
		}
	}
	return fmt.Errorf("ACR refund or default bucket cleanup unconfirmed; reconcile before any further action")
}

// A NotFound from the delete precheck need not refer to the service.
// Require the exact scoped get to prove absence, even on journal replay.
func ConfirmACRServiceAbsent(ctx context.Context, cfg execpkg.Config, command string, res execpkg.Result, run func(context.Context, execpkg.Config, string) execpkg.Result) error {
	m := acrService.FindStringSubmatch(strings.Join(strings.Fields(command), " "))
	out, _ := res.JSON.(map[string]any)
	if len(m) != 3 || res.Err != nil || !(res.Exit == 4 || res.Exit == 0 && out["deleted"] == true) {
		return fmt.Errorf("ACR endpoint service delete failed")
	}
	get := fmt.Sprintf("ecctl acr instance privatelink-endpoint-service get %s --instance %s --region cn-beijing", m[1], m[2])
	probe := run(ctx, cfg, get)
	body, _ := probe.JSON.(map[string]any)
	detail, _ := body["error"].(map[string]any)
	if probe.Err != nil || probe.Exit != 4 || detail["kind"] != "not_found" {
		return fmt.Errorf("ACR endpoint service absence unconfirmed (get exit %d)", probe.Exit)
	}
	return nil
}

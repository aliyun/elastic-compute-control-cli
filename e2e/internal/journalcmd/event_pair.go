package journalcmd

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/google/shlex"
)

// One exact first-class command carries both cleanup obligations through
// interruption. Raw EventBridge calls cannot substitute for the original pin.
var eventPairCommand = regexp.MustCompile(`^ecctl acr event-rule delete (crecr-[A-Za-z0-9-]+) --instance cri-[A-Za-z0-9-]+ --cleanup-eventbridge --eventbridge-rule-name [a-zA-Z0-9][a-zA-Z0-9_-]{0,126} --eventbridge-fingerprint [a-f0-9]{64}$`)

func IsEventPair(cmd string) bool {
	return strings.Contains(cmd, "--cleanup-eventbridge") || strings.Contains(cmd, "--eventbridge-fingerprint") || strings.Contains(cmd, "--eventbridge-rule-name")
}

func eventPairTokens(tokens []string) (string, error) {
	if len(tokens) != 12 {
		return "", fmt.Errorf("incomplete ACR event pair teardown")
	}
	match := eventPairCommand.FindStringSubmatch(strings.Join(tokens, " "))
	if match == nil {
		return "", fmt.Errorf("invalid ACR event pair teardown")
	}
	return match[1], nil
}

// Exit 4 only proves one lookup missed. Require the paired command's exact
// ID and two explicit absence receipts before retiring either obligation.
func ConfirmEventPair(command string, exit int, doc any) error {
	if !IsEventPair(command) {
		return nil
	}
	tokens, err := shlex.Split(command)
	if err != nil {
		return err
	}
	id, err := eventPairTokens(tokens)
	if err != nil {
		return err
	}
	root, _ := doc.(map[string]any)
	item, _ := root["event_rule"].(map[string]any)
	if exit != 0 || root["error"] != nil || root["deleted"] != true || item["id"] != id || item["acr_absent"] != true || item["eventbridge_absent"] != true {
		return fmt.Errorf("ACR and EventBridge absence not confirmed for the original event rule")
	}
	return nil
}

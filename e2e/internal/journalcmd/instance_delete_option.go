package journalcmd

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/google/shlex"
)

// ParseInstanceDeleteOption identifies a first-class `ecctl acr instance
// delete` command and reports its positional target plus every --delete-option
// value (both `--delete-option value` and `--delete-option=value` spellings).
// ok is false for commands that are not acr instance delete. err reports an
// instance delete candidate whose target or option value cannot be resolved;
// replay attribution treats such candidates as suspicious and isolates them.
func ParseInstanceDeleteOption(command string) (target string, options []string, ok bool, err error) {
	tokens, err := shlex.Split(command)
	if err != nil {
		return "", nil, false, err
	}
	if len(tokens) < 4 || tokens[0] != "ecctl" || tokens[1] != "acr" || tokens[2] != "instance" || tokens[3] != "delete" {
		return "", nil, false, nil
	}
	if len(tokens) < 5 || strings.HasPrefix(tokens[4], "-") {
		return "", nil, true, fmt.Errorf("acr instance delete requires a positional instance id")
	}
	target = tokens[4]
	for index := 5; index < len(tokens); index++ {
		name, value, hasValue := strings.Cut(tokens[index], "=")
		if name != "--delete-option" {
			continue
		}
		if !hasValue {
			if index+1 >= len(tokens) {
				return "", nil, true, fmt.Errorf("--delete-option requires a value")
			}
			index++
			value = tokens[index]
		}
		options = append(options, value)
	}
	return target, options, true, nil
}

// StripInstanceDeleteOption removes every occurrence of the named
// --delete-option value from a command, preserving all other tokens. It
// returns the rewritten command and whether anything was stripped; an
// unparseable command is an error so callers never persist a command that
// still carries the option.
func StripInstanceDeleteOption(command, option string) (string, bool, error) {
	tokens, err := shlex.Split(command)
	if err != nil {
		return "", false, err
	}
	kept := make([]string, 0, len(tokens))
	stripped := false
	for index := 0; index < len(tokens); index++ {
		token := tokens[index]
		name, value, hasValue := strings.Cut(token, "=")
		if name == "--delete-option" {
			if !hasValue {
				if index+1 >= len(tokens) {
					return "", false, fmt.Errorf("--delete-option requires a value")
				}
				value = tokens[index+1]
			}
			if value == option {
				stripped = true
				if !hasValue {
					index++
				}
				continue
			}
			if !hasValue {
				kept = append(kept, token, tokens[index+1])
				index++
				continue
			}
		}
		kept = append(kept, token)
	}
	if !stripped {
		return command, false, nil
	}
	return joinCommandTokens(kept), true, nil
}

// joinCommandTokens rebuilds a command line without re-quoting ordinary
// tokens, so a stripped teardown keeps its original spelling everywhere
// except the removed option.
func joinCommandTokens(tokens []string) string {
	parts := make([]string, len(tokens))
	for index, token := range tokens {
		if token != "" && strings.IndexFunc(token, func(r rune) bool {
			return unicode.IsSpace(r) || strings.ContainsRune("'\"\\$`;&|<>()*?[]{}~#!", r)
		}) < 0 {
			parts[index] = token
		} else {
			parts[index] = "'" + strings.ReplaceAll(token, "'", "'\\''") + "'"
		}
	}
	return strings.Join(parts, " ")
}

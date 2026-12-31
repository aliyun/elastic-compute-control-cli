package scenario

import (
	"crypto/sha256"
	"fmt"
	"strings"
)

// CaseSlug is the single production derivation of a case's scope segment.
// The runner builds run_name as RunName + "-" + CaseSlug(resource); replay
// attribution gates must derive the same spelling from the real case YAML
// instead of hand-written scope constants.
func CaseSlug(resource string) string {
	return strings.ReplaceAll(resource, "/", "-")
}

// ResourcePrefix is the single production derivation of the run-unique
// resource name prefix shared by stack fixtures and cases.
func ResourcePrefix(runName string) string {
	const maxRunes = 40
	runes := []rune(strings.TrimSpace(runName))
	if len(runes) <= maxRunes {
		return string(runes)
	}
	digest := sha256.Sum256([]byte(runName))
	suffix := fmt.Sprintf("-%x", digest[:4])
	prefixRunes := runes[:maxRunes-len([]rune(suffix))]
	prefix := strings.TrimRight(string(prefixRunes), "-")
	return prefix + suffix
}

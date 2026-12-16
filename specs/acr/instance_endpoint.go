package acr

import (
	"context"
	"encoding/json"
	"sort"
	"strconv"
	"strings"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/i18n"
	spechooks "github.com/aliyun/elastic-compute-control-cli/specs"
)

func init() {
	spechooks.RegisterBeforeOperation("acr", "endpoint", "normalize_acl_entries", normalizeAclEntries)
}

type aclEntryPayload struct {
	Entry   string `json:"Entry"`
	Comment string `json:"Comment,omitempty"`
}

func normalizeAclEntries(_ context.Context, _ spechooks.OperationCaller, request map[string]any) (map[string]any, error) {
	normalized := make(map[string]any, len(request))
	entriesByIndex := map[int]map[string]string{}
	for key, value := range request {
		normalized[key] = value
		index, field, ok := parseAclEntryDotKey(key)
		if !ok {
			continue
		}
		entry := entriesByIndex[index]
		if entry == nil {
			entry = map[string]string{}
			entriesByIndex[index] = entry
		}
		entry[field] = stringValue(value)
		delete(normalized, key)
	}
	if len(entriesByIndex) == 0 {
		return normalized, nil
	}
	indices := make([]int, 0, len(entriesByIndex))
	for index := range entriesByIndex {
		indices = append(indices, index)
	}
	sort.Ints(indices)
	payload := make([]aclEntryPayload, 0, len(indices))
	for _, index := range indices {
		entry := entriesByIndex[index]
		if entry["Entry"] == "" {
			return nil, ecerrors.Client("MissingParameter",
				i18n.NewLocalizer("en").Message("MissingParameter"),
				ecerrors.WithField("acl-entry"))
		}
		payload = append(payload, aclEntryPayload{Entry: entry["Entry"], Comment: entry["Comment"]})
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	normalized["Entries"] = string(encoded)
	return normalized, nil
}

func parseAclEntryDotKey(key string) (int, string, bool) {
	parts := strings.Split(key, ".")
	if len(parts) != 3 || parts[0] != "Entries" {
		return 0, "", false
	}
	if parts[2] != "Entry" && parts[2] != "Comment" {
		return 0, "", false
	}
	index, err := strconv.Atoi(parts[1])
	if err != nil || index < 1 {
		return 0, "", false
	}
	return index, parts[2], true
}

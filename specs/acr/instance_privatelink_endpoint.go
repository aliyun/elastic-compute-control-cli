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
	spechooks.RegisterBeforeOperation("acr", "privatelink-endpoint", "normalize_privatelink_zones", normalizePrivatelinkZones)
}

type privatelinkZonePayload struct {
	ZoneId    string `json:"ZoneId"`
	VswitchId string `json:"VswitchId"`
}

func normalizePrivatelinkZones(_ context.Context, _ spechooks.OperationCaller, request map[string]any) (map[string]any, error) {
	normalized := make(map[string]any, len(request))
	zonesByIndex := map[int]map[string]string{}
	for key, value := range request {
		normalized[key] = value
		index, field, ok := parsePrivatelinkZoneDotKey(key)
		if !ok {
			continue
		}
		zone := zonesByIndex[index]
		if zone == nil {
			zone = map[string]string{}
			zonesByIndex[index] = zone
		}
		zone[field] = stringValue(value)
		delete(normalized, key)
	}
	if len(zonesByIndex) == 0 {
		return normalized, nil
	}
	indices := make([]int, 0, len(zonesByIndex))
	for index := range zonesByIndex {
		indices = append(indices, index)
	}
	sort.Ints(indices)
	payload := make([]privatelinkZonePayload, 0, len(indices))
	for _, index := range indices {
		zone := zonesByIndex[index]
		if zone["ZoneId"] == "" || zone["VswitchId"] == "" {
			return nil, ecerrors.Client("MissingParameter",
				i18n.NewLocalizer("en").Message("MissingParameter"),
				ecerrors.WithField("zone"))
		}
		payload = append(payload, privatelinkZonePayload{ZoneId: zone["ZoneId"], VswitchId: zone["VswitchId"]})
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	normalized["Zones"] = string(encoded)
	return normalized, nil
}

func parsePrivatelinkZoneDotKey(key string) (int, string, bool) {
	parts := strings.Split(key, ".")
	if len(parts) != 3 || parts[0] != "Zones" {
		return 0, "", false
	}
	if parts[2] != "ZoneId" && parts[2] != "VswitchId" {
		return 0, "", false
	}
	index, err := strconv.Atoi(parts[1])
	if err != nil || index < 1 {
		return 0, "", false
	}
	return index, parts[2], true
}

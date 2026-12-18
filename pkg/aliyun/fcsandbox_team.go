package aliyun

import (
	"errors"
	"math"
	"strconv"
	"strings"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/i18n"
)

func isSandboxProduct(code string) bool {
	return strings.EqualFold(code, "Sandbox") || strings.EqualFold(code, "FCSandbox")
}

// LegacySandboxRegion keeps existing teams in regions published only by
// FCSandbox on their original endpoints. Decide before sending any request.
func LegacySandboxRegion(region string) bool {
	current, ok := OpenAPIProductByCode("Sandbox", "en")
	if !ok || current.Endpoints[region].Public != "" {
		return false
	}
	legacy, ok := OpenAPIProductByCode("FCSandbox", "en")
	return ok && legacy.Endpoints[region].Public != ""
}

func (c *OpenAPICaller) isFCSandboxTeam() bool {
	return c.Resource == "team" && isSandboxProduct(c.Product)
}

func teamAbsenceCode(code string) bool {
	return code == "TeamNotFound" || code == "404"
}

func teamCreateRejectionStatus(code string) int {
	switch code {
	case "Forbidden", "NoPermission":
		return 403
	case "InvalidParameter":
		return 400
	default:
		return 0
	}
}

func validTeamIdentity(id string) bool {
	if id == "" || id[0] == '-' || id[0] == '_' {
		return false
	}
	return strings.IndexFunc(id, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_')
	}) < 0
}

func (c *OpenAPICaller) resourceResponseError(req *openAPIRequest, response map[string]any) error {
	if c.isFCTemplate() {
		return c.fcTemplateResponseError(req, response)
	}
	if c.isFCSandboxTemplateCache() {
		return c.fcTemplateCacheResponseError(req, response)
	}
	if c.isFCSandboxQuota() {
		return c.fcQuotaResponseError(req, response)
	}
	if c.isFCSandboxVolume() {
		return c.fcVolumeResponseError(req, response)
	}
	if c.isFCSandboxAPIKey() {
		return c.fcApiKeyResponseError(req, response)
	}
	if c.isACRNamespace() {
		return c.acrNamespaceResponseError(req, response)
	}
	if c.isACRRepository() {
		return c.acrRepositoryResponseError(req, response)
	}
	if c.isACRChart() {
		return c.acrChartResponseError(req, response)
	}
	if c.isACRCustomDomain() {
		return c.acrCustomDomainResponseError(req, response)
	}
	if c.isACRArtifactBuildRule() {
		return c.acrArtifactBuildRuleResponseError(req, response)
	}
	if c.isACRRule() {
		return c.acrRuleResponseError(req, response)
	}
	if c.isACRBuildRecord() {
		return c.acrBuildRecordResponseError(req, response)
	}
	if c.isACRArtifactBuildTask() {
		return c.acrArtifactBuildTaskResponseError(response)
	}
	if c.isACRArtifactSubscriptionTask() {
		return c.acrArtifactSubscriptionTaskResponseError(response)
	}
	if c.isACRSyncTask() {
		return c.acrSyncTaskResponseError(req, response)
	}
	if c.isACREventRule() {
		return c.acrEventRuleResponseError(req, response)
	}
	if c.isACRPrivatelinkEndpoint() {
		return c.acrPrivatelinkEndpointResponseError(req, response)
	}
	if !c.isFCSandboxTeam() {
		return openAPIBusinessError(response)
	}
	requestID, _ := response["requestId"].(string)
	requestID = callerSanitizeCloudError(errors.New(requestID))
	invalid := func() error {
		return ecerrors.Service("InvalidTeamResponse", i18n.NewLocalizer("en").Message("InvalidTeamResponse"), false, ecerrors.WithRequestID(requestID))
	}
	if value, present := response["requestId"]; present {
		if _, ok := value.(string); !ok {
			return invalid()
		}
	}
	code, ok := response["code"].(string)
	if !ok || code == "" {
		return invalid()
	}
	if code != "200" {
		code = callerSanitizeCloudError(errors.New(code))
		message, _ := response["message"].(string)
		if message == "" {
			message = i18n.NewLocalizer("en").Message("CloudAPIError")
		}
		message = callerSanitizeCloudError(errors.New(message))
		options := []ecerrors.Option{ecerrors.WithRequestID(requestID), ecerrors.WithRawCause(code, message)}
		if req.ApiName == "GetTeam" && teamAbsenceCode(code) {
			if code == "TeamNotFound" && volumeErrorEnvelopeProof(response, code, requestID) {
				options = append(options, ecerrors.WithVerifiedProviderResponse())
			}
			return ecerrors.NotFound("NotFound", i18n.NewLocalizer("en").Message("TeamNotFound"), options...)
		}
		if req.ApiName == "CreateTeam" && teamCreateRejectionStatus(code) != 0 && volumeErrorEnvelopeProof(response, code, requestID) {
			options = append(options, ecerrors.WithVerifiedProviderResponse())
		}
		return ecerrors.Service("CloudAPIError", message, false, options...)
	}
	validTeam := func(value any, expectedID string) bool {
		team, ok := value.(map[string]any)
		if !ok {
			return false
		}
		id, _ := team["teamID"].(string)
		status, _ := team["status"].(string)
		if !validTeamIdentity(id) || strings.TrimSpace(status) == "" || expectedID != "" && id != expectedID {
			return false
		}
		for _, field := range []string{"readOnly", "allowUpdateTeamName"} {
			if value, exists := team[field]; exists {
				if _, ok := value.(bool); !ok {
					return false
				}
			}
		}
		return true
	}
	switch req.ApiName {
	case "CreateTeam", "GetTeam", "UpdateTeam":
		if !validTeam(response["team"], req.PathParams["teamID"]) {
			return invalid()
		}
	case "ListTeams":
		teams, ok := response["teams"].([]any)
		total, totalOK := teamPageInteger(response["total"])
		page, pageOK := teamPageInteger(response["pageNumber"])
		size, sizeOK := teamPageInteger(response["pageSize"])
		if !ok || !totalOK || !pageOK || !sizeOK || page < 1 || size < 1 || size > 50 || total < len(teams) || len(teams) > size {
			return invalid()
		}
		for field, value := range map[string]int{"pageNumber": page, "pageSize": size} {
			if requested := req.QueryParams[field]; requested != "" && requested != strconv.Itoa(value) {
				return invalid()
			}
		}
		seen := map[string]bool{}
		for _, team := range teams {
			if !validTeam(team, "") {
				return invalid()
			}
			id := team.(map[string]any)["teamID"].(string)
			if seen[id] {
				return invalid()
			}
			seen[id] = true
		}
	}
	return nil
}

func teamPageInteger(value any) (int, bool) {
	number, ok := value.(float64)
	if !ok || number < 0 || number > math.MaxInt32 || math.Trunc(number) != number {
		return 0, false
	}
	return int(number), true
}

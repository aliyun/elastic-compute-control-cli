package aliyun

import (
	"strings"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
)

func (c *OpenAPICaller) isACRRepository() bool {
	return c.Resource == "repository" && strings.EqualFold(c.Product, "cr")
}

func (c *OpenAPICaller) acrRepositoryResponseError(req *openAPIRequest, response map[string]any) error {
	code, message, requestID, failed := openAPIBusinessFields(response)
	if failed && code == "REPO_NOT_EXIST" {
		switch req.ApiName {
		case "GetRepository", "UpdateRepository", "DeleteRepository", "ListRepoTag":
			return ecerrors.NotFound("NotFound", cloudNotFoundMessage(nil, code),
				ecerrors.WithRequestID(requestID),
				ecerrors.WithRawCause(code, message),
			)
		}
	}
	return openAPIBusinessError(response)
}

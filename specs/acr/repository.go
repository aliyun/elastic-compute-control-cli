package acr

import (
	"context"
	"fmt"
	"strings"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/i18n"
	spechooks "github.com/aliyun/elastic-compute-control-cli/specs"
)

func init() {
	spechooks.RegisterBeforeOperation("acr", "repository", "resolve_repo_id", resolveRepoID)
	spechooks.RegisterBeforeOperation("acr", "repository", "ensure_repository_empty", ensureRepositoryEmpty)
}

func resolveRepoID(ctx context.Context, caller spechooks.OperationCaller, request map[string]any) (map[string]any, error) {
	if stringValue(request["RepoId"]) != "" {
		return request, nil
	}
	namespace := stringValue(request["RepoNamespaceName"])
	name := stringValue(request["RepoName"])
	if namespace == "" || name == "" {
		return request, nil
	}
	response, err := caller.CallRaw(ctx, "GetRepository", map[string]any{
		"InstanceId":        request["InstanceId"],
		"RepoNamespaceName": namespace,
		"RepoName":          name,
	})
	if err != nil {
		return nil, ecerrors.WithActions(err, []ecerrors.Action{ecerrors.ActionFromError("GetRepository", err)})
	}
	requestID := stringValue(response["RequestId"])
	repoID := stringValue(response["RepoId"])
	if repoID == "" {
		return nil, ecerrors.Service("InvalidRepositoryResponse", i18n.NewLocalizer("en").Message("InvalidRepositoryResponse"), false, ecerrors.WithRequestID(requestID))
	}
	resolved := make(map[string]any, len(request))
	for key, value := range request {
		resolved[key] = value
	}
	resolved["RepoId"] = repoID
	delete(resolved, "RepoNamespaceName")
	delete(resolved, "RepoName")
	return resolved, nil
}

const maxRepositoryTagPages = 100

func ensureRepositoryEmpty(ctx context.Context, caller spechooks.OperationCaller, request map[string]any) (map[string]any, error) {
	force, _ := request["Force"].(bool)
	resolved := make(map[string]any, len(request))
	for key, value := range request {
		if key != "Force" {
			resolved[key] = value
		}
	}
	if force {
		return resolved, nil
	}
	repoID := stringValue(resolved["RepoId"])
	if repoID == "" {
		return nil, ecerrors.Client("MissingParameter", "missing required request input")
	}
	seenTokens := map[string]bool{}
	nextToken := ""
	for page := 0; page < maxRepositoryTagPages; page++ {
		query := map[string]any{
			"InstanceId": resolved["InstanceId"],
			"RepoId":     repoID,
			"MaxResults": 100,
		}
		if nextToken != "" {
			query["NextToken"] = nextToken
		}
		response, err := caller.CallRaw(ctx, "ListRepoTag", query)
		if err != nil {
			return nil, ecerrors.WithActions(err, []ecerrors.Action{ecerrors.ActionFromError("ListRepoTag", err)})
		}
		if err := repositoryTagQueryError(response); err != nil {
			return nil, err
		}
		if images, ok := response["Images"].([]any); ok && len(images) > 0 {
			return nil, ecerrors.Client("RepositoryNotEmpty",
				i18n.NewLocalizer("en").MessageData("RepositoryNotEmpty", map[string]any{"RepoId": repoID}),
				ecerrors.WithField(repoID))
		}
		nextToken = stringValue(response["NextToken"])
		if nextToken == "" {
			return resolved, nil
		}
		if seenTokens[nextToken] || page+1 == maxRepositoryTagPages {
			return nil, ecerrors.Service("IncompletePagination", i18n.NewLocalizer("en").Message("IncompletePagination"), false)
		}
		seenTokens[nextToken] = true
	}
	return nil, ecerrors.Service("IncompletePagination", i18n.NewLocalizer("en").Message("IncompletePagination"), false)
}

func repositoryTagQueryError(response map[string]any) error {
	requestID := stringValue(response["RequestId"])
	if rawCode, ok := response["Code"]; ok {
		code := strings.TrimSpace(fmt.Sprint(rawCode))
		switch strings.ToLower(code) {
		case "", "0", "200", "ok", "success", "successful":
		default:
			message := strings.TrimSpace(fmt.Sprint(response["Message"]))
			if message == "" || message == "<nil>" {
				message = "Alibaba Cloud API returned an unsuccessful business response"
			}
			return ecerrors.Service("CloudAPIError", message, false,
				ecerrors.WithRequestID(requestID), ecerrors.WithRawCause(code, message))
		}
	}
	if isSuccess, ok := response["IsSuccess"].(bool); ok && !isSuccess {
		return ecerrors.Service("CloudAPIError", "Alibaba Cloud API returned an unsuccessful business response", false,
			ecerrors.WithRequestID(requestID))
	}
	return nil
}

func stringValue(value any) string {
	text, _ := value.(string)
	return text
}

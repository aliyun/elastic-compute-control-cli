package acr

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/spec"
	spechooks "github.com/aliyun/elastic-compute-control-cli/specs"
)

func TestACRRepositorySpecIsValid(t *testing.T) {
	if _, err := spec.LoadResource("..", "acr", "repository"); err != nil {
		t.Fatalf("repository spec must be valid for catalog inclusion: %v", err)
	}
}

type repositoryCaller struct {
	response map[string]any
	err      error
	calls    int
	lastAPI  string
	request  map[string]any
}

func (c *repositoryCaller) CallRaw(_ context.Context, api string, request map[string]any) (map[string]any, error) {
	c.calls++
	c.lastAPI = api
	c.request = request
	return c.response, c.err
}

func TestResolveRepoID(t *testing.T) {
	hook, ok := spechooks.BeforeOperationHook("acr", "repository", "resolve_repo_id")
	if !ok {
		t.Fatal("resolve_repo_id hook is missing")
	}

	t.Run("repo id passes through without a query", func(t *testing.T) {
		caller := &repositoryCaller{}
		request := map[string]any{"InstanceId": "cri-1", "RepoId": "crr-1"}
		result, err := hook(context.Background(), caller, request)
		if err != nil || result["RepoId"] != "crr-1" || caller.calls != 0 {
			t.Fatalf("result = %#v err = %v calls = %d", result, err, caller.calls)
		}
	})

	t.Run("name pair resolves to repo id", func(t *testing.T) {
		caller := &repositoryCaller{response: map[string]any{"RepoId": "crr-9", "RequestId": "req-1"}}
		request := map[string]any{"InstanceId": "cri-1", "RepoNamespaceName": "ns", "RepoName": "repo", "Summary": "s"}
		result, err := hook(context.Background(), caller, request)
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		if result["RepoId"] != "crr-9" || result["Summary"] != "s" {
			t.Fatalf("result = %#v", result)
		}
		if _, ok := result["RepoNamespaceName"]; ok {
			t.Fatalf("namespace must be removed: %#v", result)
		}
		if _, ok := result["RepoName"]; ok {
			t.Fatalf("name must be removed: %#v", result)
		}
		if caller.calls != 1 || caller.lastAPI != "GetRepository" {
			t.Fatalf("calls = %d api = %s", caller.calls, caller.lastAPI)
		}
		if caller.request["RepoNamespaceName"] != "ns" || caller.request["RepoName"] != "repo" || caller.request["InstanceId"] != "cri-1" {
			t.Fatalf("lookup request = %#v", caller.request)
		}
	})

	t.Run("lookup error is propagated with actions", func(t *testing.T) {
		caller := &repositoryCaller{err: ecerrors.NotFound("NotFound", "repository not found")}
		request := map[string]any{"InstanceId": "cri-1", "RepoNamespaceName": "ns", "RepoName": "repo"}
		_, err := hook(context.Background(), caller, request)
		var appErr *ecerrors.AppError
		if !errors.As(err, &appErr) || appErr.Payload().Code != "NotFound" {
			t.Fatalf("err = %v, want NotFound", err)
		}
	})

	t.Run("empty repo id is an invalid response", func(t *testing.T) {
		caller := &repositoryCaller{response: map[string]any{"RequestId": "req-2"}}
		request := map[string]any{"InstanceId": "cri-1", "RepoNamespaceName": "ns", "RepoName": "repo"}
		_, err := hook(context.Background(), caller, request)
		var appErr *ecerrors.AppError
		if !errors.As(err, &appErr) || appErr.Payload().Code != "InvalidRepositoryResponse" {
			t.Fatalf("err = %v, want InvalidRepositoryResponse", err)
		}
	})
}

type pagedCaller struct {
	pages    []map[string]any
	errs     []error
	calls    int
	requests []map[string]any
}

func (c *pagedCaller) CallRaw(_ context.Context, _ string, request map[string]any) (map[string]any, error) {
	index := c.calls
	c.calls++
	c.requests = append(c.requests, request)
	if index < len(c.errs) && c.errs[index] != nil {
		return nil, c.errs[index]
	}
	if index < len(c.pages) {
		return c.pages[index], nil
	}
	return map[string]any{}, nil
}

func emptyPage(nextToken string) map[string]any {
	page := map[string]any{"RequestId": "req-list", "Images": []any{}, "Code": "success", "IsSuccess": true}
	if nextToken != "" {
		page["NextToken"] = nextToken
	}
	return page
}

func TestEnsureRepositoryEmpty(t *testing.T) {
	hook, ok := spechooks.BeforeOperationHook("acr", "repository", "ensure_repository_empty")
	if !ok {
		t.Fatal("ensure_repository_empty hook is missing")
	}
	baseRequest := func() map[string]any {
		return map[string]any{"InstanceId": "cri-1", "RepoId": "crr-1"}
	}

	t.Run("force skips the check and is removed", func(t *testing.T) {
		caller := &pagedCaller{pages: []map[string]any{{"Images": []any{map[string]any{"Tag": "v1"}}}}}
		request := baseRequest()
		request["Force"] = true
		result, err := hook(context.Background(), caller, request)
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		if _, ok := result["Force"]; ok {
			t.Fatalf("Force must be removed: %#v", result)
		}
		if result["RepoId"] != "crr-1" || caller.calls != 0 {
			t.Fatalf("result = %#v calls = %d", result, caller.calls)
		}
	})

	t.Run("single empty page allows the delete", func(t *testing.T) {
		caller := &pagedCaller{pages: []map[string]any{emptyPage("")}}
		result, err := hook(context.Background(), caller, baseRequest())
		if err != nil || result["RepoId"] != "crr-1" || caller.calls != 1 {
			t.Fatalf("result = %#v err = %v calls = %d", result, err, caller.calls)
		}
		if caller.requests[0]["MaxResults"] != 100 || caller.requests[0]["RepoId"] != "crr-1" {
			t.Fatalf("query = %#v", caller.requests[0])
		}
	})

	t.Run("all pages empty allows the delete", func(t *testing.T) {
		caller := &pagedCaller{pages: []map[string]any{emptyPage("t1"), emptyPage("t2"), emptyPage("")}}
		result, err := hook(context.Background(), caller, baseRequest())
		if err != nil || result["RepoId"] != "crr-1" || caller.calls != 3 {
			t.Fatalf("result = %#v err = %v calls = %d", result, err, caller.calls)
		}
		if caller.requests[1]["NextToken"] != "t1" || caller.requests[2]["NextToken"] != "t2" {
			t.Fatalf("token traversal = %#v", caller.requests)
		}
	})

	t.Run("repeated next token fails closed", func(t *testing.T) {
		caller := &pagedCaller{pages: []map[string]any{emptyPage("t1"), emptyPage("t1")}}
		_, err := hook(context.Background(), caller, baseRequest())
		var appErr *ecerrors.AppError
		if !errors.As(err, &appErr) || appErr.Payload().Code != "IncompletePagination" || appErr.Payload().Kind != "service" {
			t.Fatalf("err = %v, want service IncompletePagination", err)
		}
		if caller.calls != 2 {
			t.Fatalf("calls = %d, want 2", caller.calls)
		}
	})

	t.Run("distinct tokens beyond the page cap fail closed", func(t *testing.T) {
		pages := make([]map[string]any, 0, 101)
		for index := 1; index <= 101; index++ {
			pages = append(pages, emptyPage(fmt.Sprintf("t%d", index)))
		}
		caller := &pagedCaller{pages: pages}
		_, err := hook(context.Background(), caller, baseRequest())
		var appErr *ecerrors.AppError
		if !errors.As(err, &appErr) || appErr.Payload().Code != "IncompletePagination" {
			t.Fatalf("err = %v, want IncompletePagination", err)
		}
		if caller.calls != 100 {
			t.Fatalf("calls = %d, want 100", caller.calls)
		}
	})

	t.Run("image on a later page blocks the delete", func(t *testing.T) {
		caller := &pagedCaller{pages: []map[string]any{
			emptyPage("t1"),
			{"RequestId": "req-2", "Images": []any{map[string]any{"Tag": "v1"}}, "Code": "success", "IsSuccess": true},
		}}
		_, err := hook(context.Background(), caller, baseRequest())
		var appErr *ecerrors.AppError
		if !errors.As(err, &appErr) || appErr.Payload().Code != "RepositoryNotEmpty" || appErr.Payload().Kind != "client" {
			t.Fatalf("err = %v, want client RepositoryNotEmpty", err)
		}
		if caller.calls != 2 {
			t.Fatalf("calls = %d", caller.calls)
		}
	})

	t.Run("mid-page query failure blocks the delete", func(t *testing.T) {
		caller := &pagedCaller{
			pages: []map[string]any{emptyPage("t1")},
			errs:  []error{nil, ecerrors.Service("CloudAPIError", "boom", false)},
		}
		_, err := hook(context.Background(), caller, baseRequest())
		var appErr *ecerrors.AppError
		if !errors.As(err, &appErr) || appErr.Payload().Code != "CloudAPIError" {
			t.Fatalf("err = %v, want CloudAPIError", err)
		}
		if caller.calls != 2 {
			t.Fatalf("calls = %d", caller.calls)
		}
	})

	t.Run("HTTP200 business code failure blocks the delete", func(t *testing.T) {
		caller := &pagedCaller{pages: []map[string]any{
			{"RequestId": "req-1", "Code": "InternalError", "Message": "unknown error", "Images": []any{}},
		}}
		_, err := hook(context.Background(), caller, baseRequest())
		var appErr *ecerrors.AppError
		if !errors.As(err, &appErr) || appErr.Payload().Code != "CloudAPIError" {
			t.Fatalf("err = %v, want CloudAPIError", err)
		}
	})

	t.Run("IsSuccess=false blocks the delete", func(t *testing.T) {
		caller := &pagedCaller{pages: []map[string]any{
			{"RequestId": "req-1", "Code": "success", "IsSuccess": false, "Images": []any{}},
		}}
		_, err := hook(context.Background(), caller, baseRequest())
		var appErr *ecerrors.AppError
		if !errors.As(err, &appErr) || appErr.Payload().Code != "CloudAPIError" {
			t.Fatalf("err = %v, want CloudAPIError", err)
		}
	})

	t.Run("terminal TotalCount with no images fails closed", func(t *testing.T) {
		for _, totalCount := range []any{2, int64(2), float64(2), json.Number("2"), "2"} {
			page := emptyPage("")
			page["TotalCount"] = totalCount
			caller := &pagedCaller{pages: []map[string]any{page}}
			_, err := hook(context.Background(), caller, baseRequest())
			var appErr *ecerrors.AppError
			if !errors.As(err, &appErr) || appErr.Payload().Code != "InvalidRepositoryResponse" || appErr.Payload().Kind != "service" {
				t.Fatalf("TotalCount %#v: err = %v, want service InvalidRepositoryResponse", totalCount, err)
			}
			if action := ecerrors.ActionFromError("ListRepoTag", err); action.RequestID != "req-list" || caller.calls != 1 {
				t.Fatalf("TotalCount %#v: action = %#v calls = %d", totalCount, action, caller.calls)
			}
		}
	})

	t.Run("multi-page terminal TotalCount mismatch fails closed", func(t *testing.T) {
		terminal := emptyPage("")
		terminal["TotalCount"] = "3"
		caller := &pagedCaller{pages: []map[string]any{emptyPage("t1"), terminal}}
		_, err := hook(context.Background(), caller, baseRequest())
		var appErr *ecerrors.AppError
		if !errors.As(err, &appErr) || appErr.Payload().Code != "InvalidRepositoryResponse" || appErr.Payload().Kind != "service" {
			t.Fatalf("err = %v, want service InvalidRepositoryResponse", err)
		}
		if caller.calls != 2 {
			t.Fatalf("calls = %d, want 2", caller.calls)
		}
	})

	t.Run("non-array Images fails closed on terminal and mid pages", func(t *testing.T) {
		terminal := emptyPage("")
		terminal["Images"] = map[string]any{"Tag": "v1"}
		midPage := emptyPage("t1")
		midPage["Images"] = map[string]any{"Tag": "v1"}
		stringImages := emptyPage("")
		stringImages["Images"] = "not-an-array"
		numberImages := emptyPage("")
		numberImages["Images"] = float64(3)
		jsonNumberImages := emptyPage("")
		jsonNumberImages["Images"] = json.Number("3")
		booleanImages := emptyPage("")
		booleanImages["Images"] = true
		for _, page := range []map[string]any{terminal, midPage, stringImages, numberImages, jsonNumberImages, booleanImages} {
			caller := &pagedCaller{pages: []map[string]any{page}}
			_, err := hook(context.Background(), caller, baseRequest())
			var appErr *ecerrors.AppError
			if !errors.As(err, &appErr) || appErr.Payload().Code != "InvalidRepositoryResponse" || appErr.Payload().Kind != "service" {
				t.Fatalf("page %#v: err = %v, want service InvalidRepositoryResponse", page, err)
			}
			if action := ecerrors.ActionFromError("ListRepoTag", err); action.RequestID != "req-list" || caller.calls != 1 {
				t.Fatalf("page %#v: action = %#v calls = %d", page, action, caller.calls)
			}
		}
	})

	t.Run("malformed or negative TotalCount fails closed", func(t *testing.T) {
		for _, totalCount := range []any{"many", "", float64(-1), float64(2.5), true} {
			page := emptyPage("")
			page["TotalCount"] = totalCount
			caller := &pagedCaller{pages: []map[string]any{page}}
			_, err := hook(context.Background(), caller, baseRequest())
			var appErr *ecerrors.AppError
			if !errors.As(err, &appErr) || appErr.Payload().Code != "InvalidRepositoryResponse" || appErr.Payload().Kind != "service" {
				t.Fatalf("TotalCount %#v: err = %v, want service InvalidRepositoryResponse", totalCount, err)
			}
			if caller.calls != 1 {
				t.Fatalf("TotalCount %#v: calls = %d", totalCount, caller.calls)
			}
		}
	})

	t.Run("null Images with positive TotalCount fails closed", func(t *testing.T) {
		page := emptyPage("")
		page["Images"] = nil
		page["TotalCount"] = float64(2)
		caller := &pagedCaller{pages: []map[string]any{page}}
		_, err := hook(context.Background(), caller, baseRequest())
		var appErr *ecerrors.AppError
		if !errors.As(err, &appErr) || appErr.Payload().Code != "InvalidRepositoryResponse" || caller.calls != 1 {
			t.Fatalf("err = %v calls = %d, want InvalidRepositoryResponse after one call", err, caller.calls)
		}
	})

	t.Run("null Images with zero TotalCount stays empty", func(t *testing.T) {
		for _, totalCount := range []any{float64(0), "0", nil} {
			page := emptyPage("")
			page["Images"] = nil
			page["TotalCount"] = totalCount
			caller := &pagedCaller{pages: []map[string]any{page}}
			result, err := hook(context.Background(), caller, baseRequest())
			if err != nil || result["RepoId"] != "crr-1" || caller.calls != 1 {
				t.Fatalf("TotalCount %#v: result = %#v err = %v calls = %d", totalCount, result, err, caller.calls)
			}
		}
	})

	t.Run("successful page without Images and TotalCount stays empty", func(t *testing.T) {
		caller := &pagedCaller{pages: []map[string]any{
			{"RequestId": "req-list", "Code": "success", "IsSuccess": true},
		}}
		result, err := hook(context.Background(), caller, baseRequest())
		if err != nil || result["RepoId"] != "crr-1" || caller.calls != 1 {
			t.Fatalf("result = %#v err = %v calls = %d", result, err, caller.calls)
		}
	})

	t.Run("missing repo id fails closed", func(t *testing.T) {
		caller := &pagedCaller{}
		_, err := hook(context.Background(), caller, map[string]any{"InstanceId": "cri-1"})
		var appErr *ecerrors.AppError
		if !errors.As(err, &appErr) || appErr.Payload().Code != "MissingParameter" || caller.calls != 0 {
			t.Fatalf("err = %v calls = %d", err, caller.calls)
		}
	})
}

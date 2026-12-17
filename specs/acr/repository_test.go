package acr

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"testing"

	"github.com/aliyun/elastic-compute-control-cli/pkg/engine"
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

func tagPage(nextToken string, tags ...string) map[string]any {
	images := make([]any, 0, len(tags))
	for _, tag := range tags {
		images = append(images, map[string]any{"Tag": tag, "Digest": "sha256:" + tag, "ImageId": "img-" + tag, "ImageSize": float64(1024), "Status": "NORMAL", "ImageCreate": "1571283840000", "ImageUpdate": "1571283840000"})
	}
	page := map[string]any{"RequestId": "req-tags", "Images": images, "TotalCount": fmt.Sprintf("%d", len(tags)), "Code": "success", "IsSuccess": true}
	if nextToken != "" {
		page["NextToken"] = nextToken
	}
	return page
}

func TestFilterRepositoriesByTag(t *testing.T) {
	hook, ok := spechooks.AfterProbeHook("acr", "repository", "filter_repositories_by_tag")
	if !ok {
		t.Fatal("filter_repositories_by_tag hook is missing")
	}
	items := []map[string]any{{"id": "crr-a"}, {"id": "crr-b"}}
	input := map[string]any{"instance": "cri-1", "tag": "v1"}

	t.Run("empty tag keeps items without queries", func(t *testing.T) {
		caller := &pagedCaller{}
		result, err := hook(context.Background(), caller, map[string]any{"instance": "cri-1"}, items)
		if err != nil || result.Filtered || len(result.Items) != 2 || caller.calls != 0 {
			t.Fatalf("result = %#v err = %v calls = %d", result, err, caller.calls)
		}
	})

	t.Run("exact match stops at the first hit per repository", func(t *testing.T) {
		caller := &pagedCaller{pages: []map[string]any{tagPage("t1", "v1"), tagPage("", "v2")}}
		result, err := hook(context.Background(), caller, input, items)
		if err != nil || !result.Filtered || len(result.Items) != 1 || result.Items[0]["id"] != "crr-a" {
			t.Fatalf("result = %#v err = %v", result, err)
		}
		if caller.calls != 2 || caller.requests[0]["RepoId"] != "crr-a" || caller.requests[1]["RepoId"] != "crr-b" {
			t.Fatalf("calls = %d requests = %#v", caller.calls, caller.requests)
		}
		if caller.requests[0]["MaxResults"] != 100 || caller.requests[0]["InstanceId"] != "cri-1" {
			t.Fatalf("query = %#v", caller.requests[0])
		}
		if _, hasNext := caller.requests[0]["NextToken"]; hasNext {
			t.Fatalf("first page must not carry a token: %#v", caller.requests[0])
		}
	})

	t.Run("match is case sensitive and exact", func(t *testing.T) {
		caller := &pagedCaller{pages: []map[string]any{tagPage("", "V1"), tagPage("", "v1-extra")}}
		result, err := hook(context.Background(), caller, input, items)
		if err != nil || !result.Filtered || len(result.Items) != 0 {
			t.Fatalf("result = %#v err = %v", result, err)
		}
	})

	t.Run("match on a later page follows NextToken", func(t *testing.T) {
		caller := &pagedCaller{pages: []map[string]any{tagPage("t1", "v0"), tagPage("", "v1")}}
		result, err := hook(context.Background(), caller, input, items[:1])
		if err != nil || !result.Filtered || len(result.Items) != 1 || caller.calls != 2 {
			t.Fatalf("result = %#v err = %v calls = %d", result, err, caller.calls)
		}
		if caller.requests[1]["NextToken"] != "t1" {
			t.Fatalf("token traversal = %#v", caller.requests)
		}
	})

	t.Run("exhausted pages drop the repository", func(t *testing.T) {
		caller := &pagedCaller{pages: []map[string]any{tagPage("t1", "v0"), tagPage("", "v2")}}
		result, err := hook(context.Background(), caller, input, items[:1])
		if err != nil || !result.Filtered || len(result.Items) != 0 || caller.calls != 2 {
			t.Fatalf("result = %#v err = %v calls = %d", result, err, caller.calls)
		}
	})

	t.Run("business failure fails the whole filter", func(t *testing.T) {
		page := tagPage("")
		page["Code"] = "REPO_NOT_EXIST"
		page["Message"] = "repository not exist"
		caller := &pagedCaller{pages: []map[string]any{page}}
		_, err := hook(context.Background(), caller, input, items[:1])
		var appErr *ecerrors.AppError
		if !errors.As(err, &appErr) || appErr.Payload().Code != "CloudAPIError" || caller.calls != 1 {
			t.Fatalf("err = %v calls = %d", err, caller.calls)
		}
	})

	t.Run("query error carries the ListRepoTag action", func(t *testing.T) {
		caller := &pagedCaller{errs: []error{ecerrors.NotFound("NotFound", "repository not found")}}
		_, err := hook(context.Background(), caller, input, items[:1])
		var appErr *ecerrors.AppError
		if !errors.As(err, &appErr) || appErr.Payload().Code != "NotFound" {
			t.Fatalf("err = %v, want NotFound", err)
		}
		if action := ecerrors.ActionFromError("ListRepoTag", err); action.ActionName != "ListRepoTag" {
			t.Fatalf("action = %#v", action)
		}
	})

	t.Run("repeated next token fails closed", func(t *testing.T) {
		caller := &pagedCaller{pages: []map[string]any{tagPage("t1", "v0"), tagPage("t1", "v0")}}
		_, err := hook(context.Background(), caller, input, items[:1])
		var appErr *ecerrors.AppError
		if !errors.As(err, &appErr) || appErr.Payload().Code != "IncompletePagination" || caller.calls != 2 {
			t.Fatalf("err = %v calls = %d", err, caller.calls)
		}
	})

	t.Run("distinct tokens beyond the page cap fail closed", func(t *testing.T) {
		pages := make([]map[string]any, 0, 101)
		for index := 1; index <= 101; index++ {
			pages = append(pages, tagPage(fmt.Sprintf("t%d", index), "v0"))
		}
		caller := &pagedCaller{pages: pages}
		_, err := hook(context.Background(), caller, input, items[:1])
		var appErr *ecerrors.AppError
		if !errors.As(err, &appErr) || appErr.Payload().Code != "IncompletePagination" || caller.calls != 100 {
			t.Fatalf("err = %v calls = %d", err, caller.calls)
		}
	})

	t.Run("missing item id fails closed without queries", func(t *testing.T) {
		caller := &pagedCaller{}
		_, err := hook(context.Background(), caller, input, []map[string]any{{"name": "repo"}})
		var appErr *ecerrors.AppError
		if !errors.As(err, &appErr) || appErr.Payload().Code != "InvalidRepositoryResponse" || caller.calls != 0 {
			t.Fatalf("err = %v calls = %d", err, caller.calls)
		}
	})

	t.Run("malformed images fail closed", func(t *testing.T) {
		notArray := tagPage("")
		notArray["Images"] = "not-an-array"
		notMap := tagPage("")
		notMap["Images"] = []any{"not-a-map"}
		for _, page := range []map[string]any{notArray, notMap} {
			caller := &pagedCaller{pages: []map[string]any{page}}
			_, err := hook(context.Background(), caller, input, items[:1])
			var appErr *ecerrors.AppError
			if !errors.As(err, &appErr) || appErr.Payload().Code != "InvalidRepositoryResponse" || caller.calls != 1 {
				t.Fatalf("page %#v: err = %v calls = %d", page, err, caller.calls)
			}
		}
	})
}

func TestRepositoryTagFieldMappers(t *testing.T) {
	images := []map[string]any{{"tag": "v1", "digest": "sha256:v1"}}
	mapped, ok := spechooks.MapField("acr", "repository", "tags", images)
	if !ok || !reflect.DeepEqual(mapped, images) {
		t.Fatalf("tags mapper must preserve image versions: %#v ok=%v", mapped, ok)
	}
	for _, test := range []struct {
		value any
		want  any
	}{
		{json.Number("1797473934000"), "1797473934000"},
		{float64(1797473935000), "1797473935000"},
		{int64(1797473936000), "1797473936000"},
		{int(1797473937000), "1797473937000"},
		{"1797473938000", "1797473938000"},
		{float64(1.5), float64(1.5)},
	} {
		stamped := []map[string]any{{"tag": "v1", "image_create": test.value, "image_update": test.value}}
		mapped, ok := spechooks.MapField("acr", "repository", "tags", stamped)
		normalized, isImages := mapped.([]map[string]any)
		if !ok || !isImages || len(normalized) != 1 || normalized[0]["image_create"] != test.want || normalized[0]["image_update"] != test.want {
			t.Fatalf("timestamp %#v = %#v ok=%v, want %#v", test.value, mapped, ok, test.want)
		}
	}
	for _, value := range []any{0, "0", float64(0), json.Number("0"), -1, "many", nil, true} {
		if mapped, ok := spechooks.MapField("acr", "repository", "tag_count", value); !ok || mapped != nil {
			t.Fatalf("tag_count %#v must be omitted: %#v ok=%v", value, mapped, ok)
		}
	}
	for _, test := range []struct {
		value any
		want  int64
	}{{2, 2}, {int64(3), 3}, {float64(4), 4}, {json.Number("5"), 5}, {"6", 6}} {
		mapped, ok := spechooks.MapField("acr", "repository", "tag_count", test.value)
		if !ok || mapped != test.want {
			t.Fatalf("tag_count %#v = %#v ok=%v, want %d", test.value, mapped, ok, test.want)
		}
	}
}

func TestNormalizeRepositoryTagsPage(t *testing.T) {
	hook, ok := spechooks.AfterProbeHook("acr", "repository", "normalize_repository_tags_page")
	if !ok {
		t.Fatal("normalize_repository_tags_page hook is missing")
	}
	for _, test := range []struct {
		name      string
		item      map[string]any
		wantToken bool
	}{
		{
			name:      "covered page drops the trailing token",
			item:      map[string]any{"tags": []map[string]any{{"tag": "v1"}, {"tag": "v2"}}, "tag_count": int64(2), "tags_next_token": "t-trailing"},
			wantToken: false,
		},
		{
			name:      "truncated page keeps the token",
			item:      map[string]any{"tags": []map[string]any{{"tag": "v1"}}, "tag_count": int64(2), "tags_next_token": "t-next"},
			wantToken: true,
		},
		{
			name:      "missing count keeps the token",
			item:      map[string]any{"tags": []map[string]any{}, "tags_next_token": "t-unknown"},
			wantToken: true,
		},
		{
			name:      "absent token stays absent",
			item:      map[string]any{"tags": []map[string]any{{"tag": "v1"}}, "tag_count": int64(1)},
			wantToken: false,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			caller := &pagedCaller{}
			result, err := hook(context.Background(), caller, map[string]any{"with_tags": true}, []map[string]any{test.item})
			if err != nil || result.Filtered || len(result.Items) != 1 || caller.calls != 0 {
				t.Fatalf("result = %#v err = %v calls = %d", result, err, caller.calls)
			}
			token, present := test.item["tags_next_token"]
			if present != test.wantToken || (present && token == "") {
				t.Fatalf("tags_next_token present=%v token=%#v, want present=%v", present, token, test.wantToken)
			}
		})
	}
}

type repositoryWorkflowCaller struct {
	responses map[string][]map[string]any
	errs      map[string][]error
	calls     []string
	requests  []map[string]any
}

func (c *repositoryWorkflowCaller) Call(_ context.Context, api string, request map[string]any) (map[string]any, error) {
	return c.call(api, request)
}

func (c *repositoryWorkflowCaller) CallRaw(_ context.Context, api string, request map[string]any) (map[string]any, error) {
	return c.call(api, request)
}

func (c *repositoryWorkflowCaller) call(api string, request map[string]any) (map[string]any, error) {
	c.calls = append(c.calls, api)
	c.requests = append(c.requests, request)
	if errs := c.errs[api]; len(errs) > 0 {
		err := errs[0]
		c.errs[api] = errs[1:]
		if err != nil {
			return nil, err
		}
	}
	if responses := c.responses[api]; len(responses) > 0 {
		response := responses[0]
		c.responses[api] = responses[1:]
		return response, nil
	}
	return map[string]any{}, nil
}

func repositoryDetailView() map[string]any {
	return map[string]any{
		"RequestId":         "req-get",
		"RepoId":            "crr-1",
		"RepoName":          "repo-a",
		"RepoNamespaceName": "ns",
		"InstanceId":        "cri-1",
		"RepoType":          "PRIVATE",
		"RepoStatus":        "NORMAL",
		"Summary":           "summary",
		"TagImmutability":   true,
		"RepoBuildType":     "MANUAL",
		"ResourceGroupId":   "rg-1",
		"CreateTime":        float64(1571283840000),
		"ModifiedTime":      float64(1571283840000),
	}
}

func loadRepositorySpec(t *testing.T) spec.ResourceSpec {
	t.Helper()
	resource, err := spec.LoadResource("..", "acr", "repository")
	if err != nil {
		t.Fatalf("LoadResource: %v", err)
	}
	return resource
}

func TestRepositoryGetWithTagsWorkflow(t *testing.T) {
	resource := loadRepositorySpec(t)

	t.Run("default get does not query tags", func(t *testing.T) {
		caller := &repositoryWorkflowCaller{responses: map[string][]map[string]any{"GetRepository": {repositoryDetailView()}}}
		result, err := engine.NewExecutor(resource, caller).Execute(context.Background(), engine.Request{
			Action:  "get",
			Input:   map[string]any{"id": "crr-1", "instance": "cri-1"},
			Context: map[string]any{"region": "cn-beijing"},
		})
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		if len(caller.calls) != 1 || caller.calls[0] != "GetRepository" {
			t.Fatalf("calls = %#v", caller.calls)
		}
		if _, ok := result.Item["tags"]; ok {
			t.Fatalf("default get must not include tags: %#v", result.Item)
		}
		if len(result.Actions) != 1 || result.Actions[0].ActionName != "GetRepository" {
			t.Fatalf("actions = %#v", result.Actions)
		}
	})

	t.Run("with-tags merges the first tag page into the repository view", func(t *testing.T) {
		caller := &repositoryWorkflowCaller{responses: map[string][]map[string]any{
			"GetRepository": {repositoryDetailView()},
			"ListRepoTag":   {tagPage("", "v1", "v2")},
		}}
		result, err := engine.NewExecutor(resource, caller).Execute(context.Background(), engine.Request{
			Action:  "get",
			Input:   map[string]any{"id": "crr-1", "instance": "cri-1", "with_tags": true},
			Context: map[string]any{"region": "cn-beijing"},
		})
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		if len(caller.calls) != 2 || caller.calls[0] != "GetRepository" || caller.calls[1] != "ListRepoTag" {
			t.Fatalf("calls = %#v", caller.calls)
		}
		query := caller.requests[1]
		if query["InstanceId"] != "cri-1" || query["RepoId"] != "crr-1" || query["MaxResults"] != uint64(100) {
			t.Fatalf("ListRepoTag request = %#v", query)
		}
		tags, ok := result.Item["tags"].([]map[string]any)
		if !ok || len(tags) != 2 || tags[0]["tag"] != "v1" || tags[1]["tag"] != "v2" {
			t.Fatalf("tags = %#v", result.Item["tags"])
		}
		if tags[0]["digest"] != "sha256:v1" || tags[0]["image_id"] != "img-v1" || tags[0]["image_size"] != float64(1024) || tags[0]["status"] != "NORMAL" || tags[0]["image_create"] != "1571283840000" || tags[0]["image_update"] != "1571283840000" {
			t.Fatalf("tag fields = %#v", tags[0])
		}
		if result.Item["tag_count"] != int64(2) {
			t.Fatalf("tag_count = %#v", result.Item["tag_count"])
		}
		if _, ok := result.Item["tags_next_token"]; ok {
			t.Fatalf("tags_next_token must be omitted without a next page: %#v", result.Item)
		}
		if result.Item["id"] != "crr-1" || result.Item["repo_type"] != "PRIVATE" {
			t.Fatalf("repository view lost detail fields: %#v", result.Item)
		}
		if len(result.Actions) != 2 || result.Actions[0].ActionName != "GetRepository" || result.Actions[1].ActionName != "ListRepoTag" {
			t.Fatalf("actions = %#v", result.Actions)
		}
		if result.NextToken != "" {
			t.Fatalf("get must not produce pagination: %q", result.NextToken)
		}
	})

	t.Run("name pair resolves RepoId from the detail capture without an extra GetRepository", func(t *testing.T) {
		caller := &repositoryWorkflowCaller{responses: map[string][]map[string]any{
			"GetRepository": {repositoryDetailView()},
			"ListRepoTag":   {tagPage("", "v1")},
		}}
		result, err := engine.NewExecutor(resource, caller).Execute(context.Background(), engine.Request{
			Action:  "get",
			Input:   map[string]any{"instance": "cri-1", "namespace": "ns", "name": "repo-a", "with_tags": true},
			Context: map[string]any{"region": "cn-beijing"},
		})
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		if len(caller.calls) != 2 || caller.calls[0] != "GetRepository" || caller.calls[1] != "ListRepoTag" {
			t.Fatalf("calls = %#v", caller.calls)
		}
		if caller.requests[0]["RepoNamespaceName"] != "ns" || caller.requests[0]["RepoName"] != "repo-a" {
			t.Fatalf("detail request = %#v", caller.requests[0])
		}
		if caller.requests[1]["RepoId"] != "crr-1" {
			t.Fatalf("tags request = %#v", caller.requests[1])
		}
		if result.Item["id"] != "crr-1" || result.Item["tag_count"] != int64(1) {
			t.Fatalf("item = %#v", result.Item)
		}
	})

	t.Run("empty repository still emits an explicit tags array", func(t *testing.T) {
		for _, response := range []map[string]any{tagPage(""), {"RequestId": "req-tags", "TotalCount": "0", "Code": "success", "IsSuccess": true}} {
			caller := &repositoryWorkflowCaller{responses: map[string][]map[string]any{
				"GetRepository": {repositoryDetailView()},
				"ListRepoTag":   {response},
			}}
			result, err := engine.NewExecutor(resource, caller).Execute(context.Background(), engine.Request{
				Action:  "get",
				Input:   map[string]any{"id": "crr-1", "instance": "cri-1", "with_tags": true},
				Context: map[string]any{"region": "cn-beijing"},
			})
			if err != nil {
				t.Fatalf("response %#v: err = %v", response, err)
			}
			tags, ok := result.Item["tags"].([]map[string]any)
			if !ok || len(tags) != 0 {
				t.Fatalf("response %#v: tags = %#v", response, result.Item["tags"])
			}
			if _, ok := result.Item["tag_count"]; ok {
				t.Fatalf("response %#v: zero tag_count must be omitted: %#v", response, result.Item)
			}
		}
	})

	t.Run("truncated tag page surfaces tags_next_token", func(t *testing.T) {
		page := tagPage("t-next", "v1")
		page["TotalCount"] = "2"
		caller := &repositoryWorkflowCaller{responses: map[string][]map[string]any{
			"GetRepository": {repositoryDetailView()},
			"ListRepoTag":   {page},
		}}
		result, err := engine.NewExecutor(resource, caller).Execute(context.Background(), engine.Request{
			Action:  "get",
			Input:   map[string]any{"id": "crr-1", "instance": "cri-1", "with_tags": true},
			Context: map[string]any{"region": "cn-beijing"},
		})
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		if result.Item["tags_next_token"] != "t-next" || result.NextToken != "" {
			t.Fatalf("item = %#v nextToken = %q", result.Item, result.NextToken)
		}
	})

	t.Run("full page with a trailing token omits tags_next_token", func(t *testing.T) {
		caller := &repositoryWorkflowCaller{responses: map[string][]map[string]any{
			"GetRepository": {repositoryDetailView()},
			"ListRepoTag":   {tagPage("t-trailing", "v1", "v2")},
		}}
		result, err := engine.NewExecutor(resource, caller).Execute(context.Background(), engine.Request{
			Action:  "get",
			Input:   map[string]any{"id": "crr-1", "instance": "cri-1", "with_tags": true},
			Context: map[string]any{"region": "cn-beijing"},
		})
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		if _, ok := result.Item["tags_next_token"]; ok {
			t.Fatalf("trailing token on a covered page must be omitted: %#v", result.Item)
		}
		if result.Item["tag_count"] != int64(2) {
			t.Fatalf("tag_count = %#v", result.Item["tag_count"])
		}
		if len(caller.calls) != 2 || caller.calls[0] != "GetRepository" || caller.calls[1] != "ListRepoTag" {
			t.Fatalf("calls = %#v", caller.calls)
		}
	})

	t.Run("numeric image timestamps are normalized to millisecond strings", func(t *testing.T) {
		page := tagPage("", "v1")
		page["Images"] = []any{map[string]any{
			"Tag": "v1", "Digest": "sha256:v1", "ImageId": "img-v1", "ImageSize": float64(143), "Status": "NORMAL",
			"ImageCreate": json.Number("1797473934000"), "ImageUpdate": float64(1797473935000),
		}}
		caller := &repositoryWorkflowCaller{responses: map[string][]map[string]any{
			"GetRepository": {repositoryDetailView()},
			"ListRepoTag":   {page},
		}}
		result, err := engine.NewExecutor(resource, caller).Execute(context.Background(), engine.Request{
			Action:  "get",
			Input:   map[string]any{"id": "crr-1", "instance": "cri-1", "with_tags": true},
			Context: map[string]any{"region": "cn-beijing"},
		})
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		tags, ok := result.Item["tags"].([]map[string]any)
		if !ok || len(tags) != 1 {
			t.Fatalf("tags = %#v", result.Item["tags"])
		}
		if tags[0]["image_create"] != "1797473934000" || tags[0]["image_update"] != "1797473935000" {
			t.Fatalf("tag fields = %#v", tags[0])
		}
		if tags[0]["image_size"] != float64(143) {
			t.Fatalf("image_size must stay numeric: %#v", tags[0])
		}
	})

	t.Run("tag query failure fails the whole get with both actions", func(t *testing.T) {
		caller := &repositoryWorkflowCaller{
			responses: map[string][]map[string]any{"GetRepository": {repositoryDetailView()}},
			errs:      map[string][]error{"ListRepoTag": {ecerrors.Service("CloudAPIError", "boom", false)}},
		}
		_, err := engine.NewExecutor(resource, caller).Execute(context.Background(), engine.Request{
			Action:  "get",
			Input:   map[string]any{"id": "crr-1", "instance": "cri-1", "with_tags": true},
			Context: map[string]any{"region": "cn-beijing"},
		})
		var appErr *ecerrors.AppError
		if !errors.As(err, &appErr) || appErr.Payload().Code != "CloudAPIError" {
			t.Fatalf("err = %v", err)
		}
		actions := appErr.Actions()
		if len(actions) != 2 || actions[0].ActionName != "GetRepository" || actions[1].ActionName != "ListRepoTag" {
			t.Fatalf("actions = %#v", actions)
		}
	})
}

func TestRepositoryListTagFilterWorkflow(t *testing.T) {
	resource := loadRepositorySpec(t)
	listView := func() map[string]any {
		return map[string]any{
			"RequestId": "req-list",
			"Repositories": []any{
				map[string]any{"RepoId": "crr-a", "RepoName": "repo-a", "RepoNamespaceName": "ns", "InstanceId": "cri-1", "RepoType": "PRIVATE", "RepoStatus": "NORMAL"},
				map[string]any{"RepoId": "crr-b", "RepoName": "repo-b", "RepoNamespaceName": "ns", "InstanceId": "cri-1", "RepoType": "PRIVATE", "RepoStatus": "NORMAL"},
			},
			"TotalCount": float64(2),
			"NextToken":  "page-2",
		}
	}
	execute := func(caller *repositoryWorkflowCaller, input map[string]any) (engine.Result, error) {
		input["instance"] = "cri-1"
		return engine.NewExecutor(resource, caller).Execute(context.Background(), engine.Request{
			Action:  "list",
			Input:   input,
			Context: map[string]any{"region": "cn-beijing"},
		})
	}

	t.Run("without tag filter the list path is unchanged", func(t *testing.T) {
		caller := &repositoryWorkflowCaller{responses: map[string][]map[string]any{"ListRepository": {listView()}}}
		result, err := execute(caller, map[string]any{})
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		if len(caller.calls) != 1 || caller.calls[0] != "ListRepository" {
			t.Fatalf("calls = %#v", caller.calls)
		}
		if len(result.Items) != 2 || !result.HasTotal || result.Total != 2 || result.NextToken != "page-2" {
			t.Fatalf("result = %#v", result)
		}
		if len(result.Actions) != 1 || result.Actions[0].ActionName != "ListRepository" {
			t.Fatalf("actions = %#v", result.Actions)
		}
	})

	t.Run("tag filter keeps matching repositories and drops the provider total", func(t *testing.T) {
		caller := &repositoryWorkflowCaller{responses: map[string][]map[string]any{
			"ListRepository": {listView()},
			"ListRepoTag":    {tagPage("", "v1"), tagPage("", "v2")},
		}}
		result, err := execute(caller, map[string]any{"tag": "v1"})
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		if len(caller.calls) != 3 || caller.calls[0] != "ListRepository" || caller.calls[1] != "ListRepoTag" || caller.calls[2] != "ListRepoTag" {
			t.Fatalf("calls = %#v", caller.calls)
		}
		if caller.requests[1]["RepoId"] != "crr-a" || caller.requests[2]["RepoId"] != "crr-b" {
			t.Fatalf("queries = %#v", caller.requests)
		}
		if _, ok := caller.requests[0]["Tag"]; ok {
			t.Fatalf("ListRepository must not carry the tag parameter: %#v", caller.requests[0])
		}
		if len(result.Items) != 1 || result.Items[0]["id"] != "crr-a" {
			t.Fatalf("items = %#v", result.Items)
		}
		if result.HasTotal || result.Total != 1 {
			t.Fatalf("filtered total must be dropped: %#v", result)
		}
		if result.NextToken != "page-2" {
			t.Fatalf("pagination token must stay the ListRepository token: %q", result.NextToken)
		}
		if len(result.Actions) != 3 || result.Actions[0].ActionName != "ListRepository" || result.Actions[1].ActionName != "ListRepoTag" || result.Actions[2].ActionName != "ListRepoTag" {
			t.Fatalf("actions = %#v", result.Actions)
		}
	})

	t.Run("absent tag matches nothing", func(t *testing.T) {
		caller := &repositoryWorkflowCaller{responses: map[string][]map[string]any{
			"ListRepository": {listView()},
			"ListRepoTag":    {tagPage("", "v1"), tagPage("", "v2")},
		}}
		result, err := execute(caller, map[string]any{"tag": "ecctl-absent"})
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		if len(result.Items) != 0 || result.HasTotal || result.Total != 0 {
			t.Fatalf("result = %#v", result)
		}
	})

	t.Run("empty tag value behaves like no filter", func(t *testing.T) {
		caller := &repositoryWorkflowCaller{responses: map[string][]map[string]any{"ListRepository": {listView()}}}
		result, err := execute(caller, map[string]any{"tag": ""})
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		if len(caller.calls) != 1 || len(result.Items) != 2 || !result.HasTotal {
			t.Fatalf("calls = %#v result = %#v", caller.calls, result)
		}
	})

	t.Run("tag query failure fails the whole list with recorded actions", func(t *testing.T) {
		caller := &repositoryWorkflowCaller{
			responses: map[string][]map[string]any{"ListRepository": {listView()}, "ListRepoTag": {tagPage("", "v1")}},
			errs:      map[string][]error{"ListRepoTag": {nil, ecerrors.Service("CloudAPIError", "boom", false)}},
		}
		_, err := execute(caller, map[string]any{"tag": "v1"})
		var appErr *ecerrors.AppError
		if !errors.As(err, &appErr) || appErr.Payload().Code != "CloudAPIError" {
			t.Fatalf("err = %v", err)
		}
		actions := appErr.Actions()
		if len(actions) != 3 || actions[0].ActionName != "ListRepository" || actions[1].ActionName != "ListRepoTag" || actions[2].ActionName != "ListRepoTag" {
			t.Fatalf("actions = %#v", actions)
		}
	})
}

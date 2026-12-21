package spec_resource

import (
	"encoding/json"
	"strings"
	"testing"
)

func fakeRepositoryView(id, namespace, name, repoType, summary string, tagImmutability bool) map[string]any {
	return map[string]any{
		"RequestId":         "req-get",
		"RepoId":            id,
		"RepoName":          name,
		"RepoNamespaceName": namespace,
		"InstanceId":        "cri-1",
		"RepoType":          repoType,
		"RepoStatus":        "NORMAL",
		"Summary":           summary,
		"TagImmutability":   tagImmutability,
	}
}

func TestACRRepositorySchemaRegistration(t *testing.T) {
	t.Parallel()

	stdout, stderr, code := runCLI("schema", "acr.repository.create")
	if code != 0 {
		t.Fatalf("schema acr.repository.create exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	for _, field := range []string{`"instance"`, `"namespace"`, `"name"`, `"repo-type"`, `"summary"`, `"tag-immutability"`} {
		if !strings.Contains(stdout, field) {
			t.Fatalf("create schema missing %s: %s", field, stdout)
		}
	}

	stdout, stderr, code = runCLI("acr", "repo", "list", "--help")
	if code != 0 {
		t.Fatalf("acr repo list --help exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if !strings.Contains(stdout, "--next-token") || !strings.Contains(stdout, "--limit") {
		t.Fatalf("list help missing token pagination: %s", stdout)
	}
	if strings.Contains(stdout, "--page") {
		t.Fatalf("list help must not expose --page: %s", stdout)
	}

	stdout, stderr, code = runCLI("acr", "repository", "delete", "--help")
	if code != 0 {
		t.Fatalf("delete --help exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if !strings.Contains(stdout, "--force") {
		t.Fatalf("delete help missing --force: %s", stdout)
	}
}

func TestACRRepositoryCreateReadsBack(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		{"RequestId": "req-create", "RepoId": "crr-1"},
		fakeRepositoryView("crr-1", "ns", "repo", "PRIVATE", "s", true),
	}}
	runCLI := catalogCaller(t, "acr", "repository", fake)

	stdout, stderr, code := runCLI(
		"acr", "repository", "create",
		"--region", "cn-beijing",
		"--instance", "cri-1", "--namespace", "ns", "--name", "repo",
		"--repo-type", "PRIVATE", "--summary", "s", "--tag-immutability=true",
	)
	if code != 0 {
		t.Fatalf("create exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 2 || fake.calls[0].operation != "CreateRepository" || fake.calls[1].operation != "GetRepository" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	req := fake.calls[0].request
	if req["InstanceId"] != "cri-1" || req["RepoName"] != "repo" || req["RepoNamespaceName"] != "ns" || req["RepoType"] != "PRIVATE" || req["Summary"] != "s" || req["TagImmutability"] != true {
		t.Fatalf("CreateRepository request = %#v", req)
	}
	repository, _ := decodeObject(t, stdout)["repository"].(map[string]any)
	if repository == nil || repository["id"] != "crr-1" || repository["repo_type"] != "PRIVATE" || repository["tag_immutability"] != true {
		t.Fatalf("repository output = %#v; stdout=%s", repository, stdout)
	}
}

func TestACRRepositoryUpdateByNamePairResolvesRepoID(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		fakeRepositoryView("crr-7", "ns", "repo", "PRIVATE", "s", true),
		{"RequestId": "req-update"},
		fakeRepositoryView("crr-7", "ns", "repo", "PUBLIC", "new", false),
	}}
	runCLI := catalogCaller(t, "acr", "repository", fake)

	stdout, stderr, code := runCLI(
		"acr", "repository", "update",
		"--region", "cn-beijing",
		"--instance", "cri-1", "--namespace", "ns", "--name", "repo",
		"--repo-type", "PUBLIC", "--summary", "new", "--tag-immutability=false",
	)
	if code != 0 {
		t.Fatalf("update exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 3 ||
		fake.calls[0].operation != "GetRepository" ||
		fake.calls[1].operation != "UpdateRepository" ||
		fake.calls[2].operation != "GetRepository" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	update := fake.calls[1].request
	if update["RepoId"] != "crr-7" || update["RepoType"] != "PUBLIC" || update["Summary"] != "new" || update["TagImmutability"] != false {
		t.Fatalf("UpdateRepository request = %#v", update)
	}
	if _, ok := update["RepoName"]; ok {
		t.Fatalf("UpdateRepository must use RepoId, not name pair: %#v", update)
	}
	if _, ok := update["RepoNamespaceName"]; ok {
		t.Fatalf("UpdateRepository must use RepoId, not name pair: %#v", update)
	}
	repository, _ := decodeObject(t, stdout)["repository"].(map[string]any)
	if repository == nil || repository["repo_type"] != "PUBLIC" || repository["summary"] != "new" || repository["tag_immutability"] != false {
		t.Fatalf("repository output = %#v; stdout=%s", repository, stdout)
	}
}

func TestACRRepositoryDeleteForceGate(t *testing.T) {
	t.Parallel()

	emptyTags := map[string]any{"RequestId": "req-list", "Code": "success", "IsSuccess": true, "Images": []any{}}

	t.Run("without force deletes an empty repository after ListRepoTag", func(t *testing.T) {
		fake := &fakeSpecCaller{responses: []map[string]any{emptyTags, {"RequestId": "req-delete"}}}
		runCLI := catalogCaller(t, "acr", "repository", fake)
		stdout, stderr, code := runCLI("acr", "repository", "delete", "crr-1", "--region", "cn-beijing", "--instance", "cri-1")
		if code != 0 {
			t.Fatalf("delete exit %d stderr=%s stdout=%s", code, stderr, stdout)
		}
		if len(fake.calls) != 2 || fake.calls[0].operation != "ListRepoTag" || fake.calls[1].operation != "DeleteRepository" {
			t.Fatalf("calls = %#v", fake.calls)
		}
		if fake.calls[0].request["RepoId"] != "crr-1" || fake.calls[0].request["MaxResults"] != 100 {
			t.Fatalf("ListRepoTag request = %#v", fake.calls[0].request)
		}
		if _, ok := fake.calls[1].request["Force"]; ok {
			t.Fatalf("Force must not be sent to the API: %#v", fake.calls[1].request)
		}
		if !hasAction(stdout, "ListRepoTag") || !hasAction(stdout, "DeleteRepository") {
			t.Fatalf("actions must record the empty check and delete: %s", stdout)
		}
	})

	t.Run("without force is rejected when images remain", func(t *testing.T) {
		fake := &fakeSpecCaller{responses: []map[string]any{
			{"RequestId": "req-list", "Code": "success", "IsSuccess": true, "Images": []any{map[string]any{"Tag": "v1"}}},
		}}
		runCLI := catalogCaller(t, "acr", "repository", fake)
		stdout, _, code := runCLI("acr", "repository", "delete", "crr-1", "--region", "cn-beijing", "--instance", "cri-1")
		if code == 0 || errorCode(t, stdout) != "RepositoryNotEmpty" {
			t.Fatalf("code=%d stdout=%s", code, stdout)
		}
		if len(fake.calls) != 1 || fake.calls[0].operation != "ListRepoTag" {
			t.Fatalf("DeleteRepository must not be called: %#v", fake.calls)
		}
		if !strings.Contains(errorMessage(t, stdout), "crr-1") || !strings.Contains(errorMessage(t, stdout), "--force") {
			t.Fatalf("message must name the repository and --force: %s", stdout)
		}
		if hasAction(stdout, "DeleteRepository") {
			t.Fatalf("blocked delete must not record a DeleteRepository action: %s", stdout)
		}
	})

	t.Run("without force fails closed when ListRepoTag repeats a next token", func(t *testing.T) {
		repeatedPage := map[string]any{"RequestId": "req-list", "Code": "success", "IsSuccess": true, "Images": []any{}, "NextToken": "t1"}
		fake := &fakeSpecCaller{responses: []map[string]any{repeatedPage, repeatedPage}}
		runCLI := catalogCaller(t, "acr", "repository", fake)
		stdout, _, code := runCLI("acr", "repository", "delete", "crr-1", "--region", "cn-beijing", "--instance", "cri-1")
		if code == 0 || errorCode(t, stdout) != "IncompletePagination" {
			t.Fatalf("code=%d stdout=%s", code, stdout)
		}
		if len(fake.calls) != 2 || fake.calls[0].operation != "ListRepoTag" || fake.calls[1].operation != "ListRepoTag" {
			t.Fatalf("DeleteRepository must not be called: %#v", fake.calls)
		}
		if fake.calls[1].request["NextToken"] != "t1" {
			t.Fatalf("second ListRepoTag must carry the returned token: %#v", fake.calls[1].request)
		}
		if hasAction(stdout, "DeleteRepository") {
			t.Fatalf("blocked delete must not record a DeleteRepository action: %s", stdout)
		}
	})

	t.Run("without force fails closed when the terminal page reports TotalCount without images", func(t *testing.T) {
		for _, totalCount := range []any{float64(2), "2"} {
			fake := &fakeSpecCaller{responses: []map[string]any{
				{"RequestId": "req-list", "Code": "success", "IsSuccess": true, "Images": []any{}, "TotalCount": totalCount, "NextToken": ""},
			}}
			runCLI := catalogCaller(t, "acr", "repository", fake)
			stdout, _, code := runCLI("acr", "repository", "delete", "crr-1", "--region", "cn-beijing", "--instance", "cri-1")
			if code == 0 || errorCode(t, stdout) != "InvalidRepositoryResponse" {
				t.Fatalf("TotalCount %#v: code=%d stdout=%s", totalCount, code, stdout)
			}
			if len(fake.calls) != 1 || fake.calls[0].operation != "ListRepoTag" {
				t.Fatalf("DeleteRepository must not be called: %#v", fake.calls)
			}
			if hasAction(stdout, "DeleteRepository") {
				t.Fatalf("blocked delete must not record a DeleteRepository action: %s", stdout)
			}
		}
	})

	t.Run("without force fails closed when Images is not an array", func(t *testing.T) {
		fake := &fakeSpecCaller{responses: []map[string]any{
			{"RequestId": "req-list", "Code": "success", "IsSuccess": true, "Images": map[string]any{"Tag": "v1"}},
		}}
		runCLI := catalogCaller(t, "acr", "repository", fake)
		stdout, _, code := runCLI("acr", "repository", "delete", "crr-1", "--region", "cn-beijing", "--instance", "cri-1")
		if code == 0 || errorCode(t, stdout) != "InvalidRepositoryResponse" {
			t.Fatalf("code=%d stdout=%s", code, stdout)
		}
		if len(fake.calls) != 1 || fake.calls[0].operation != "ListRepoTag" {
			t.Fatalf("DeleteRepository must not be called: %#v", fake.calls)
		}
		if hasAction(stdout, "DeleteRepository") {
			t.Fatalf("blocked delete must not record a DeleteRepository action: %s", stdout)
		}
	})

	t.Run("with force deletes by repo id without ListRepoTag", func(t *testing.T) {
		fake := &fakeSpecCaller{responses: []map[string]any{{"RequestId": "req-delete"}}}
		runCLI := catalogCaller(t, "acr", "repository", fake)
		stdout, stderr, code := runCLI("acr", "repository", "delete", "crr-1", "--region", "cn-beijing", "--instance", "cri-1", "--force")
		if code != 0 {
			t.Fatalf("delete exit %d stderr=%s stdout=%s", code, stderr, stdout)
		}
		if len(fake.calls) != 1 || fake.calls[0].operation != "DeleteRepository" {
			t.Fatalf("calls = %#v", fake.calls)
		}
		req := fake.calls[0].request
		if req["RepoId"] != "crr-1" || req["InstanceId"] != "cri-1" {
			t.Fatalf("DeleteRepository request = %#v", req)
		}
		if _, ok := req["Force"]; ok {
			t.Fatalf("Force must not be sent to the API: %#v", req)
		}
		if hasAction(stdout, "ListRepoTag") {
			t.Fatalf("--force must skip the empty check: %s", stdout)
		}
	})

	t.Run("without force by name pair resolves then checks", func(t *testing.T) {
		fake := &fakeSpecCaller{responses: []map[string]any{
			fakeRepositoryView("crr-5", "ns", "repo", "PRIVATE", "s", true),
			emptyTags,
			{"RequestId": "req-delete"},
		}}
		runCLI := catalogCaller(t, "acr", "repository", fake)
		stdout, stderr, code := runCLI("acr", "repository", "delete", "--region", "cn-beijing", "--instance", "cri-1", "--namespace", "ns", "--name", "repo")
		if code != 0 {
			t.Fatalf("delete exit %d stderr=%s stdout=%s", code, stderr, stdout)
		}
		if len(fake.calls) != 3 || fake.calls[0].operation != "GetRepository" || fake.calls[1].operation != "ListRepoTag" || fake.calls[2].operation != "DeleteRepository" {
			t.Fatalf("calls = %#v", fake.calls)
		}
		if fake.calls[1].request["RepoId"] != "crr-5" || fake.calls[2].request["RepoId"] != "crr-5" {
			t.Fatalf("resolved RepoId must drive check and delete: %#v", fake.calls)
		}
		if !hasAction(stdout, "GetRepository") || !hasAction(stdout, "ListRepoTag") {
			t.Fatalf("actions must record resolve and empty check: %s", stdout)
		}
	})

	t.Run("with force by name pair resolves but skips ListRepoTag", func(t *testing.T) {
		fake := &fakeSpecCaller{responses: []map[string]any{
			fakeRepositoryView("crr-6", "ns", "repo", "PRIVATE", "s", true),
			{"RequestId": "req-delete"},
		}}
		runCLI := catalogCaller(t, "acr", "repository", fake)
		stdout, stderr, code := runCLI("acr", "repository", "delete", "--region", "cn-beijing", "--instance", "cri-1", "--namespace", "ns", "--name", "repo", "--force")
		if code != 0 {
			t.Fatalf("delete exit %d stderr=%s stdout=%s", code, stderr, stdout)
		}
		if len(fake.calls) != 2 || fake.calls[0].operation != "GetRepository" || fake.calls[1].operation != "DeleteRepository" {
			t.Fatalf("calls = %#v", fake.calls)
		}
		if !hasAction(stdout, "GetRepository") || hasAction(stdout, "ListRepoTag") {
			t.Fatalf("actions must record resolve but not the skipped check: %s", stdout)
		}
	})
}

func hasAction(stdout, name string) bool {
	var decoded map[string]any
	if err := json.Unmarshal([]byte(stdout), &decoded); err != nil {
		return false
	}
	actions, _ := decoded["actions"].([]any)
	for _, raw := range actions {
		action, _ := raw.(map[string]any)
		if action["action_name"] == name {
			return true
		}
	}
	return false
}

func actionCount(stdout, name string) int {
	var decoded map[string]any
	if err := json.Unmarshal([]byte(stdout), &decoded); err != nil {
		return 0
	}
	actions, _ := decoded["actions"].([]any)
	count := 0
	for _, raw := range actions {
		action, _ := raw.(map[string]any)
		if action["action_name"] == name {
			count++
		}
	}
	return count
}

func TestACRRepositoryGetByNamePair(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{responses: []map[string]any{
		fakeRepositoryView("crr-3", "ns", "repo", "PRIVATE", "s", false),
	}}
	runCLI := catalogCaller(t, "acr", "repository", fake)
	stdout, stderr, code := runCLI("acr", "repository", "get", "--region", "cn-beijing", "--instance", "cri-1", "--namespace", "ns", "--name", "repo")
	if code != 0 {
		t.Fatalf("get exit %d stderr=%s stdout=%s", code, stderr, stdout)
	}
	if len(fake.calls) != 1 || fake.calls[0].operation != "GetRepository" {
		t.Fatalf("calls = %#v", fake.calls)
	}
	req := fake.calls[0].request
	if req["RepoNamespaceName"] != "ns" || req["RepoName"] != "repo" {
		t.Fatalf("GetRepository request = %#v", req)
	}
	if _, ok := req["RepoId"]; ok {
		t.Fatalf("get by name pair must not send RepoId: %#v", req)
	}
}

func TestACRRepositoryLocatorValidation(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		args []string
		code string
	}{
		{"missing locator", []string{"acr", "repository", "get", "--instance", "cri-1"}, "MissingParameter"},
		{"namespace without name", []string{"acr", "repository", "get", "--instance", "cri-1", "--namespace", "ns"}, "MissingParameter"},
		{"id conflicts with name pair", []string{"acr", "repository", "get", "crr-1", "--instance", "cri-1", "--namespace", "ns", "--name", "repo"}, "ConflictingParameters"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := append([]string{"--region", "cn-beijing"}, tc.args...)
			stdout, _, code := runCLI(args...)
			if code == 0 || errorCode(t, stdout) != tc.code {
				t.Fatalf("code=%d want %s stdout=%s", code, tc.code, stdout)
			}
		})
	}
}

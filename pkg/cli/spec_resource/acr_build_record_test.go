package spec_resource

import (
	"strings"
	"testing"

	"github.com/aliyun/elastic-compute-control-cli/pkg/engine"
	"github.com/aliyun/elastic-compute-control-cli/pkg/spec"
)

func acrBuildRecordCaller(t *testing.T, fake *fakeSpecCaller) func(args ...string) (string, string, int) {
	t.Helper()
	return withCaller(func(_ string, _ string, resource spec.ResourceSpec, _ string, _ func(string) string) (engine.Caller, error) {
		if resource.Product != "acr" || resource.Resource != "build-record" || resource.Parent != "repository" || resource.APIProduct != "cr" {
			t.Fatalf("resource = %#v, want acr/repository/build-record with cr API product", resource)
		}
		return fake, nil
	})
}

func TestACRBuildRecordCreateRejectsConflictingRuleAndFromRecord(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{}
	runCLI := acrBuildRecordCaller(t, fake)

	stdout, _, code := runCLI("acr", "repository", "build-record", "create",
		"--instance", "cri-123", "--repository", "crr-123",
		"--rule", "crbr-123", "--from-record", "uuid-1", "--region", "cn-beijing")
	if code != 1 {
		t.Fatalf("conflicting create exit %d, want 1; stdout=%s", code, stdout)
	}
	if got := errorCode(t, stdout); got != "ConflictingParameters" {
		t.Fatalf("error.code = %q, want ConflictingParameters; stdout=%s", got, stdout)
	}
	if message := errorMessage(t, stdout); !strings.Contains(message, "--rule") || !strings.Contains(message, "--from-record") {
		t.Fatalf("error.message = %q, want conflicting flags", message)
	}
	if len(fake.calls) != 0 {
		t.Fatalf("conflicting input must not call cloud: %#v", fake.calls)
	}
}

func TestACRBuildRecordCreateRequiresRuleOrFromRecord(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{}
	runCLI := acrBuildRecordCaller(t, fake)

	stdout, _, code := runCLI("acr", "repository", "build-record", "create",
		"--instance", "cri-123", "--repository", "crr-123", "--region", "cn-beijing")
	if code != 1 {
		t.Fatalf("create without trigger exit %d, want 1; stdout=%s", code, stdout)
	}
	if got := errorCode(t, stdout); got != "MissingParameter" {
		t.Fatalf("error.code = %q, want MissingParameter; stdout=%s", got, stdout)
	}
	if message := errorMessage(t, stdout); !strings.Contains(message, "--rule") || !strings.Contains(message, "--from-record") {
		t.Fatalf("error.message = %q, want missing trigger flags", message)
	}
	if len(fake.calls) != 0 {
		t.Fatalf("incomplete input must not call cloud: %#v", fake.calls)
	}
}

func TestACRBuildRecordGetWithStatusRequiresRepository(t *testing.T) {
	t.Parallel()
	fake := &fakeSpecCaller{}
	runCLI := acrBuildRecordCaller(t, fake)

	stdout, _, code := runCLI("acr", "repository", "build-record", "get", "uuid-1",
		"--instance", "cri-123", "--with-status", "--region", "cn-beijing")
	if code != 1 {
		t.Fatalf("get --with-status without repository exit %d, want 1; stdout=%s", code, stdout)
	}
	if got := errorCode(t, stdout); got != "MissingParameter" {
		t.Fatalf("error.code = %q, want MissingParameter; stdout=%s", got, stdout)
	}
	if message := errorMessage(t, stdout); !strings.Contains(message, "--repository") {
		t.Fatalf("error.message = %q, want missing --repository", message)
	}
	if len(fake.calls) != 0 {
		t.Fatalf("invalid input must not call cloud: %#v", fake.calls)
	}
}

func TestACRBuildRecordLogsRejectsNegativeOffset(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		args []string
	}{
		{name: "inline", args: []string{"--offset=-1"}},
		{name: "separate", args: []string{"--offset", "-1"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fake := &fakeSpecCaller{}
			runCLI := acrBuildRecordCaller(t, fake)
			args := append([]string{"acr", "repository", "build-record", "logs", "uuid-1",
				"--instance", "cri-123", "--region", "cn-beijing"}, tc.args...)
			stdout, _, code := runCLI(args...)
			if code != 1 {
				t.Fatalf("negative offset exit %d, want 1; stdout=%s", code, stdout)
			}
			if got := errorCode(t, stdout); got != "InvalidParameter" {
				t.Fatalf("error.code = %q, want InvalidParameter; stdout=%s", got, stdout)
			}
			if message := errorMessage(t, stdout); !strings.Contains(message, "--offset") {
				t.Fatalf("error.message = %q, want --offset", message)
			}
			if len(fake.calls) != 0 {
				t.Fatalf("negative offset must not call cloud: %#v", fake.calls)
			}
		})
	}
}

func TestACRBuildRecordLogsNonNegativeOffsetPassesPrecheck(t *testing.T) {
	t.Parallel()
	for _, offset := range []string{"0", "3"} {
		t.Run("offset-"+offset, func(t *testing.T) {
			fake := &fakeSpecCaller{responses: []map[string]any{{
				"BuildRecordLogs": []any{map[string]any{"LineNumber": 1, "Message": "line"}},
				"PageNo":          1,
				"PageSize":        1,
				"TotalCount":      1,
				"Code":            "success",
				"IsSuccess":       true,
				"RequestId":       "req-logs",
			}}}
			runCLI := acrBuildRecordCaller(t, fake)
			stdout, _, code := runCLI("acr", "repository", "build-record", "logs", "uuid-1",
				"--instance", "cri-123", "--offset", offset, "--region", "cn-beijing")
			if code != 0 {
				t.Fatalf("offset %s exit %d, want 0; stdout=%s", offset, code, stdout)
			}
			if len(fake.calls) != 1 || fake.calls[0].operation != "ListRepoBuildRecordLog" {
				t.Fatalf("calls = %#v, want one ListRepoBuildRecordLog", fake.calls)
			}
			if offset == "3" && fake.calls[0].request["Offset"] != 3 {
				t.Fatalf("Offset = %#v, want 3", fake.calls[0].request["Offset"])
			}
		})
	}
}

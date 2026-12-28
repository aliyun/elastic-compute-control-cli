package aliyun

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/aliyun/elastic-compute-control-cli/pkg/engine"
	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/i18n"
	"github.com/aliyun/elastic-compute-control-cli/pkg/output"
	"github.com/aliyun/elastic-compute-control-cli/pkg/spec"
	"github.com/aliyun/elastic-compute-control-cli/pkg/telemetry"
	_ "github.com/aliyun/elastic-compute-control-cli/specs/sandbox"
)

type teamSuccessHTTPSequence struct {
	bodies []string
	calls  int
}

func TestSandboxRegionalTeamRoute(t *testing.T) {
	for _, tc := range []struct {
		region, product, version string
	}{
		{"cn-hangzhou", "Sandbox", "2026-08-20"},
		{"cn-chengdu", "Sandbox", "2026-08-20"},
		{"us-west-1", "FCSandbox", "2026-05-09"},
	} {
		c := &OpenAPICaller{Product: "Sandbox", Resource: "team", Region: tc.region}
		req, err := c.commonRequest("ListTeams", nil)
		if err != nil {
			t.Fatal(err)
		}
		if req.Product != tc.product || req.Version != tc.version || req.Domain != strings.ToLower(tc.product)+"."+tc.region+".aliyuncs.com" || req.BuildPath() != "/pop/"+tc.version+"/teams" {
			t.Errorf("%s: unexpected route %+v", tc.region, req)
		}
	}
}

func TestFCSandboxTeamRejectsUnsafeSuccessfulIdentity(t *testing.T) {
	for _, id := range []string{"foreign-team --region cn-beijing", "foreign-team --profile victim", "foreign-team extra", "foreign-team\n--region cn-beijing", "--region", "team/a", `team"quote`, "团队"} {
		t.Run(id, func(t *testing.T) {
			body, err := json.Marshal(map[string]any{"code": "200", "requestId": "securityToken=private-id", "team": map[string]any{"teamID": id, "status": "active"}})
			if err != nil {
				t.Fatal(err)
			}
			profile := testResolvedOpenAPIProfile(t, "cn-hangzhou")
			executor, err := newDarabonbaExecutor(profile, testCredentialSnapshot(t, profile.Acquirer))
			if err != nil {
				t.Fatal(err)
			}
			executor.client.HttpClient = sdkErrorHTTPClient{status: 200, body: string(body)}
			caller := &OpenAPICaller{Product: "Sandbox", Resource: "team", Region: "cn-hangzhou", executor: executor}
			response, err := caller.CallRaw(context.Background(), "CreateTeam", map[string]any{"body.teamName": "dev"})
			var appErr *ecerrors.AppError
			if !errors.As(err, &appErr) || appErr.Payload().Code != "InvalidTeamResponse" || response != nil {
				t.Fatalf("unsafe created identity crossed provider boundary: %q response=%+v err=%v", id, response, err)
			}
			if action := ecerrors.ActionFromError("CreateTeam", err); action.RequestID != "Alibaba Cloud API request failed" {
				t.Fatalf("invalid response metadata was not sanitized: %+v", action)
			}
		})
	}
}

func TestFCSandboxTeamSuccessfulIdentityAndAbsenceCompatibility(t *testing.T) {
	for _, id := range []string{"created-Team_1", "1-team", "ed3c4a86-425d-40c4-a9db-d5ef407b2d97"} {
		t.Run(id, func(t *testing.T) {
			encoded, err := json.Marshal(map[string]any{"code": "200", "requestId": "req-create", "team": map[string]any{"teamID": id, "status": "active"}})
			if err != nil {
				t.Fatal(err)
			}
			caller := &OpenAPICaller{Product: "Sandbox", Resource: "team", Region: "cn-hangzhou", executor: &fakeOpenAPIExecutor{response: string(encoded)}}
			response, err := caller.CallRaw(context.Background(), "CreateTeam", map[string]any{"body.teamName": "dev"})
			if err != nil || response["team"].(map[string]any)["teamID"] != id {
				t.Fatalf("ordinary successful identity rejected: %+v %v", response, err)
			}
		})
	}
	for _, code := range []string{"TeamNotFound", "404"} {
		t.Run(code, func(t *testing.T) {
			encoded, err := json.Marshal(map[string]any{"code": code, "message": "https://example.com/?Signature=private-signature", "requestId": "securityToken=private-token"})
			if err != nil {
				t.Fatal(err)
			}
			profile := testResolvedOpenAPIProfile(t, "cn-hangzhou")
			executor, err := newDarabonbaExecutor(profile, testCredentialSnapshot(t, profile.Acquirer))
			if err != nil {
				t.Fatal(err)
			}
			executor.client.HttpClient = sdkErrorHTTPClient{status: 200, body: string(encoded)}
			caller := &OpenAPICaller{Product: "Sandbox", Resource: "team", Region: "cn-hangzhou", executor: executor}
			_, err = caller.CallRaw(context.Background(), "GetTeam", map[string]any{"teamID": "team-1"})
			var appErr *ecerrors.AppError
			if !errors.As(err, &appErr) || appErr.Payload().Kind != "not_found" || appErr.Payload().Code != "NotFound" || appErr.Payload().Message != i18n.NewLocalizer("en").Message("TeamNotFound") {
				t.Fatalf("canonical Team absence changed: %v", err)
			}
			action := ecerrors.ActionFromError("GetTeam", err)
			if action.Code != code || action.Message != "https://example.com/?[REDACTED]" || action.RequestID != "Alibaba Cloud API request failed" || action.ProviderVerified {
				t.Fatalf("absence provider evidence changed: %+v", action)
			}
		})
	}
}

func TestFCSandboxTeamAbsenceProofRejectsContradictoryEnvelope(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		status     int
		verified   bool
	}{
		{"business exact", `{"code":"TeamNotFound","requestId":"req-team"}`, 200, true},
		{"business enriched mismatch", `{"code":"TeamNotFound","httpStatusCode":404,"message":"gone","requestId":"req-team","success":false}`, 200, false},
		{"business Team", `{"code":"TeamNotFound","requestId":"req-team","team":{"teamID":"team-1"}}`, 200, false},
		{"business success", `{"code":"TeamNotFound","requestId":"req-team","success":true}`, 200, false},
		{"business missing ID", `{"code":"TeamNotFound"}`, 200, false},
		{"typed exact", `{"code":"TeamNotFound","requestId":"req-team"}`, 404, true},
		{"typed enriched 404", `{"code":"TeamNotFound","httpStatusCode":404,"message":"gone","requestId":"req-team","success":false}`, 404, true},
		{"typed enriched wrong transport status", `{"code":"TeamNotFound","httpStatusCode":404,"message":"gone","requestId":"req-team","success":false}`, 400, false},
		{"typed enriched wrong status", `{"code":"TeamNotFound","httpStatusCode":400,"message":"gone","requestId":"req-team","success":false}`, 404, false},
		{"typed enriched status string", `{"code":"TeamNotFound","httpStatusCode":"404","message":"gone","requestId":"req-team","success":false}`, 404, false},
		{"typed enriched success", `{"code":"TeamNotFound","httpStatusCode":404,"message":"gone","requestId":"req-team","success":true}`, 404, false},
		{"typed enriched Team", `{"code":"TeamNotFound","httpStatusCode":404,"message":"gone","requestId":"req-team","success":false,"team":{"teamID":"team-1"}}`, 404, false},
		{"typed enriched duplicate code", `{"code":"TeamNotFound","httpStatusCode":404,"message":"gone","requestId":"req-team","success":false,"code":"TeamNotFound"}`, 404, false},
		{"typed Team", `{"code":"TeamNotFound","requestId":"req-team","team":{"teamID":"team-1"}}`, 404, false},
		{"typed success", `{"code":"TeamNotFound","requestId":"req-team","success":true}`, 404, false},
		{"typed missing ID", `{"code":"TeamNotFound"}`, 404, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var caller *OpenAPICaller
			if tc.status == 200 {
				caller = &OpenAPICaller{Product: "Sandbox", Resource: "team", Region: "cn-hangzhou", executor: &fakeOpenAPIExecutor{response: tc.body}}
			} else {
				profile := testResolvedOpenAPIProfile(t, "cn-hangzhou")
				executor, err := newDarabonbaExecutor(profile, testCredentialSnapshot(t, profile.Acquirer))
				if err != nil {
					t.Fatal(err)
				}
				executor.client.HttpClient = sdkErrorHTTPClient{status: tc.status, body: tc.body}
				caller = &OpenAPICaller{Product: "Sandbox", Resource: "team", Region: "cn-hangzhou", Profile: profile, executor: executor}
			}
			_, err := caller.CallRaw(context.Background(), "GetTeam", map[string]any{"teamID": "team-1"})
			var app *ecerrors.AppError
			if !errors.As(err, &app) || app.Payload().Kind != "not_found" || ecerrors.ActionFromError("GetTeam", err).ProviderVerified != tc.verified {
				t.Fatalf("GetTeam absence proof=%v, want %v: %v", ecerrors.ActionFromError("GetTeam", err).ProviderVerified, tc.verified, err)
			}
		})
	}
}

// TeamSDKErrorCallerForTest drives the public CLI through the real SDK error
// parser while replacing only the remote HTTP exchange.
func TeamSDKErrorCallerForTest(t *testing.T, status int, body string) *OpenAPICaller {
	t.Helper()
	profile := testResolvedOpenAPIProfile(t, "cn-hangzhou")
	executor, err := newDarabonbaExecutor(profile, testCredentialSnapshot(t, profile.Acquirer))
	if err != nil {
		t.Fatal(err)
	}
	executor.client.HttpClient = sdkErrorHTTPClient{status: status, body: body}
	return &OpenAPICaller{Product: "Sandbox", Resource: "team", Region: "cn-hangzhou", Profile: profile, executor: executor}
}

func (s *teamSuccessHTTPSequence) Call(_ *http.Request, _ *http.Transport) (*http.Response, error) {
	body := s.bodies[s.calls]
	s.calls++
	return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(body))}, nil
}

func TestFCSandboxTeamCreateRejectionProvenance(t *testing.T) {
	for _, tc := range []struct {
		name, body, code string
		status           int
		verified         bool
	}{
		{"typed forbidden", `{"code":"Forbidden","message":"denied","requestId":"req-rejected"}`, "Forbidden", 403, true},
		{"typed no permission", `{"code":"NoPermission","message":"denied","requestId":"req-rejected"}`, "NoPermission", 403, true},
		{"typed invalid parameter", `{"code":"InvalidParameter","message":"denied","requestId":"req-rejected"}`, "InvalidParameter", 400, true},
		{"business forbidden", `{"code":"Forbidden","message":"denied","requestId":"req-rejected"}`, "Forbidden", 200, true},
		{"business no permission", `{"code":"NoPermission","message":"denied","requestId":"req-rejected"}`, "NoPermission", 200, true},
		{"business invalid parameter", `{"code":"InvalidParameter","message":"denied","requestId":"req-rejected"}`, "InvalidParameter", 200, true},
		{"missing request ID", `{"code":"NoPermission","message":"denied"}`, "NoPermission", 403, false},
		{"wrong HTTP status", `{"code":"NoPermission","message":"denied","requestId":"req-rejected"}`, "NoPermission", 500, false},
		{"contradictory Team", `{"code":"NoPermission","message":"denied","requestId":"req-rejected","team":{"teamID":"team-1"}}`, "NoPermission", 403, false},
		{"contradictory success", `{"code":"NoPermission","message":"denied","requestId":"req-rejected","success":true}`, "NoPermission", 200, false},
		{"unrelated code", `{"code":"DependencyViolation","message":"denied","requestId":"req-rejected"}`, "DependencyViolation", 403, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			profile := testResolvedOpenAPIProfile(t, "cn-hangzhou")
			executor, err := newDarabonbaExecutor(profile, testCredentialSnapshot(t, profile.Acquirer))
			if err != nil {
				t.Fatal(err)
			}
			executor.client.HttpClient = sdkErrorHTTPClient{status: tc.status, body: tc.body}
			caller := &OpenAPICaller{Product: "Sandbox", Resource: "team", Region: "cn-hangzhou", Profile: profile, executor: executor}
			_, err = caller.CallRaw(context.Background(), "CreateTeam", map[string]any{"body.teamName": "dev"})
			var app *ecerrors.AppError
			if !errors.As(err, &app) {
				t.Fatalf("CreateTeam rejection did not produce a typed error: %v", err)
			}
			action := ecerrors.ActionFromError("CreateTeam", err)
			if action.Code != tc.code || action.ProviderVerified != tc.verified || app.Payload().Retryable {
				t.Fatalf("CreateTeam rejection provenance = %+v, error = %+v", action, app.Payload())
			}
		})
	}
	caller := &OpenAPICaller{Product: "Sandbox", Resource: "team", Region: "cn-hangzhou", executor: &fakeOpenAPIExecutor{callError: errors.New("ErrorCode: NoPermission\nRequestId: req-rejected")}}
	_, err := caller.CallRaw(context.Background(), "CreateTeam", map[string]any{"body.teamName": "dev"})
	if ecerrors.ActionFromError("CreateTeam", err).ProviderVerified {
		t.Fatal("diagnostic text proved a CreateTeam rejection")
	}
	caller = &OpenAPICaller{Product: "Sandbox", Resource: "team", Region: "cn-hangzhou", executor: &fakeOpenAPIExecutor{callError: context.DeadlineExceeded}}
	_, err = caller.CallRaw(context.Background(), "CreateTeam", map[string]any{"body.teamName": "dev"})
	if err == nil || ecerrors.ActionFromError("CreateTeam", err).ProviderVerified {
		t.Fatalf("timeout proved a CreateTeam rejection: %v", err)
	}
	profile := testResolvedOpenAPIProfile(t, "cn-hangzhou")
	executor, err := newDarabonbaExecutor(profile, testCredentialSnapshot(t, profile.Acquirer))
	if err != nil {
		t.Fatal(err)
	}
	executor.client.HttpClient = sdkErrorHTTPClient{status: 403, body: `{"code":`}
	caller = &OpenAPICaller{Product: "Sandbox", Resource: "team", Region: "cn-hangzhou", Profile: profile, executor: executor}
	_, err = caller.CallRaw(context.Background(), "CreateTeam", map[string]any{"body.teamName": "dev"})
	if err == nil || ecerrors.ActionFromError("CreateTeam", err).ProviderVerified {
		t.Fatalf("malformed provider body proved a CreateTeam rejection: %v", err)
	}
}

func TestFCSandboxTeamCreateRejectionOutputContract(t *testing.T) {
	resource, err := spec.LoadResource("../../specs", "sandbox", "team")
	if err != nil {
		t.Fatal(err)
	}
	fixtures, err := os.ReadFile(filepath.Join("testdata", "team-create-rejections.json"))
	if err != nil {
		t.Fatal(err)
	}
	var expected map[string]json.RawMessage
	if err := json.Unmarshal(fixtures, &expected); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, body string
		status     int
		verified   bool
	}{
		{"proven", `{"code":"NoPermission","message":"denied","requestId":"req-rejected"}`, 403, true},
		{"unproven", `{"code":"NoPermission","message":"denied"}`, 200, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			profile := testResolvedOpenAPIProfile(t, "cn-hangzhou")
			executor, err := newDarabonbaExecutor(profile, testCredentialSnapshot(t, profile.Acquirer))
			if err != nil {
				t.Fatal(err)
			}
			executor.client.HttpClient = sdkErrorHTTPClient{status: tc.status, body: tc.body}
			caller := &OpenAPICaller{Product: "Sandbox", Resource: "team", Region: "cn-hangzhou", Profile: resolvedOpenAPIProfile{Language: "en"}, executor: executor}
			_, err = engine.NewExecutor(resource, caller).Execute(context.Background(), engine.Request{Action: "create", Input: map[string]any{"name": "dev"}})
			var app *ecerrors.AppError
			if !errors.As(err, &app) || app.Payload().Kind != "service" || app.Payload().Code != "CloudAPIError" || len(app.Actions()) != 1 || app.Actions()[0].ProviderVerified != tc.verified {
				t.Fatalf("product CreateTeam error lost its exact action: %v", err)
			}
			var rendered bytes.Buffer
			if err := output.Write(&rendered, output.ModeJSON, map[string]any{"error": i18n.NewLocalizer("en").ErrorPayload(app.Payload(), true), "actions": app.Actions()}, output.TextOptions{}); err != nil {
				t.Fatal(err)
			}
			var got, want any
			if err := json.Unmarshal(rendered.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(expected[tc.name], &want); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("product output differs from authored-runner fixture: got=%s want=%s", rendered.Bytes(), expected[tc.name])
			}
		})
	}
}

func TestFCSandboxTeamRequestIDTypesCannotReachPublicActions(t *testing.T) {
	resource, err := spec.LoadResource("../../specs", "sandbox", "team")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []struct {
		name  string
		value any
	}{
		{"array", []any{"securityToken=private-token"}},
		{"empty array", []any{}},
		{"object", map[string]any{"token": "private-token"}},
		{"number", 123},
		{"boolean", true},
		{"null", nil},
	} {
		for _, path := range []string{"create", "get", "delete preflight", "update preflight", "business error", "later success page", "later business page"} {
			t.Run(id.name+"/"+path, func(t *testing.T) {
				team := map[string]any{"teamID": "team-1", "teamName": "dev", "status": "active", "readOnly": true, "allowUpdateTeamName": false}
				body := map[string]any{"code": "200", "requestId": id.value, "team": team}
				action, input := "create", map[string]any{"name": "dev"}
				wantAPI, wantCalls, wantActions := "CreateTeam", 1, 1
				var prefix []string
				switch path {
				case "get":
					action, input, wantAPI = "get", map[string]any{"id": "team-1"}, "GetTeam"
				case "delete preflight":
					action, input, wantAPI = "delete", map[string]any{"id": "team-1", "no_wait": true}, "GetTeam"
				case "update preflight":
					action, input, wantAPI = "update", map[string]any{"id": "team-1", "name": "new-name"}, "GetTeam"
				case "business error":
					body["code"], body["message"] = "409", "securityToken=private-cause"
				case "later success page", "later business page":
					action, input, wantAPI = "list", map[string]any{"limit": 1, "page": 1, "all": true}, "ListTeams"
					wantCalls, wantActions = 2, 2
					prefix = []string{`{"code":"200","requestId":"req-page-1","teams":[{"teamID":"team-first","status":"active"}],"total":2,"pageNumber":1,"pageSize":1}`}
					body = map[string]any{"code": "200", "requestId": id.value, "teams": []any{team}, "total": 2, "pageNumber": 2, "pageSize": 1}
					if path == "later business page" {
						body["code"], body["message"] = "409", "securityToken=private-cause"
					}
				}
				encoded, err := json.Marshal(body)
				if err != nil {
					t.Fatal(err)
				}
				sequence := &teamSuccessHTTPSequence{bodies: append(prefix, string(encoded))}
				profile := testResolvedOpenAPIProfile(t, "cn-hangzhou")
				executor, err := newDarabonbaExecutor(profile, testCredentialSnapshot(t, profile.Acquirer))
				if err != nil {
					t.Fatal(err)
				}
				executor.client.HttpClient = sequence
				caller := &OpenAPICaller{Product: "Sandbox", Resource: "team", Region: "cn-hangzhou", Profile: resolvedOpenAPIProfile{Language: "en"}, executor: executor}
				result, err := engine.NewExecutor(resource, caller).Execute(context.Background(), engine.Request{Action: action, Input: input})
				var appErr *ecerrors.AppError
				public := map[string]any{"team": result.Item, "actions": result.Actions}
				if errors.As(err, &appErr) {
					public = map[string]any{"error": i18n.NewLocalizer("en").ErrorPayload(appErr.Payload(), true), "actions": appErr.Actions()}
				}
				for _, mode := range []string{output.ModeJSON, output.ModeText} {
					var rendered bytes.Buffer
					if err := output.Write(&rendered, mode, public, output.TextOptions{}); err != nil {
						t.Fatal(err)
					}
					if strings.Contains(rendered.String(), "private-") {
						t.Errorf("%s public output leaked malformed request ID: %s", mode, rendered.String())
					}
				}
				if appErr == nil || appErr.Payload().Kind != "service" || appErr.Payload().Code != "InvalidTeamResponse" || sequence.calls != wantCalls {
					t.Fatalf("non-string request ID escaped provider validation: result=%+v err=%v calls=%d", result, err, sequence.calls)
				}
				actions := appErr.Actions()
				if len(actions) != wantActions || actions[len(actions)-1].ActionName != wantAPI || actions[len(actions)-1].RequestID != "" || actions[len(actions)-1].Code != "InvalidTeamResponse" {
					t.Fatalf("invalid metadata entered public action: %+v", actions)
				}
				if wantActions == 2 && actions[0].RequestID != "req-page-1" {
					t.Fatalf("ordinary earlier action was lost: %+v", actions)
				}
			})
		}
	}
}

func TestFCSandboxTeamCreateStringRequestIDCompatibility(t *testing.T) {
	resource, err := spec.LoadResource("../../specs", "sandbox", "team")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, raw, want string
		present         bool
	}{
		{"ordinary", "req-create", "req-create", true},
		{"sensitive", "securityToken=private-token", "Alibaba Cloud API request failed", true},
		{"signed URL", "https://example.com/?Signature=private-signature", "https://example.com/?[REDACTED]", true},
		{"empty", "", "", true},
		{"absent", "", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := map[string]any{"code": "200", "team": map[string]any{"teamID": "team-1", "status": "active"}}
			if tc.present {
				body["requestId"] = tc.raw
			}
			encoded, err := json.Marshal(body)
			if err != nil {
				t.Fatal(err)
			}
			profile := testResolvedOpenAPIProfile(t, "cn-hangzhou")
			executor, err := newDarabonbaExecutor(profile, testCredentialSnapshot(t, profile.Acquirer))
			if err != nil {
				t.Fatal(err)
			}
			sequence := &teamSuccessHTTPSequence{bodies: []string{string(encoded)}}
			executor.client.HttpClient = sequence
			caller := &OpenAPICaller{Product: "Sandbox", Resource: "team", Region: "cn-hangzhou", Profile: resolvedOpenAPIProfile{Language: "en"}, executor: executor}
			result, err := engine.NewExecutor(resource, caller).Execute(context.Background(), engine.Request{Action: "create", Input: map[string]any{"name": "dev"}})
			if err != nil || result.ID != "team-1" || len(result.Actions) != 1 || result.Actions[0].RequestID != tc.want || sequence.calls != 1 {
				t.Fatalf("valid metadata compatibility changed: %+v %v", result, err)
			}
			for _, mode := range []string{output.ModeJSON, output.ModeText} {
				var rendered bytes.Buffer
				if err := output.Write(&rendered, mode, map[string]any{"team": result.Item, "actions": result.Actions}, output.TextOptions{}); err != nil {
					t.Fatal(err)
				}
				if strings.Contains(rendered.String(), "private-") {
					t.Fatalf("%s public success leaked string request ID: %s", mode, rendered.String())
				}
			}
		})
	}
}

func TestFCSandboxTeamSuccessRequestIDPublicErrors(t *testing.T) {
	resource, err := spec.LoadResource("../../specs", "sandbox", "team")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []struct{ raw, want string }{
		{"req-ordinary", "req-ordinary"},
		{"securityToken=private-token", "Alibaba Cloud API request failed"},
		{"https://example.com/?Signature=private-signature", "https://example.com/?[REDACTED]"},
		{"Deny: private-principal|source ip: 127.0.0.1", "Deny: [REDACTED]|source ip: 127.0.0.1"},
	} {
		for _, tc := range []struct {
			name, action, code string
			input              map[string]any
			readonly           bool
			pages              bool
		}{
			{"readonly", "delete", "TeamReadOnly", map[string]any{"id": "team-1", "no_wait": true}, true, false},
			{"rename", "update", "TeamRenameNotAllowed", map[string]any{"id": "team-1", "name": "new-name"}, false, false},
			{"later page", "list", "CloudAPIError", map[string]any{"limit": 1, "page": 1, "all": true}, false, true},
		} {
			t.Run(tc.name+"/"+id.want, func(t *testing.T) {
				team := map[string]any{"teamID": "team-1", "teamName": "old-name", "status": "active", "readOnly": tc.readonly, "allowUpdateTeamName": false}
				body := map[string]any{"code": "200", "requestId": id.raw, "team": team}
				if tc.pages {
					body = map[string]any{"code": "200", "requestId": id.raw, "teams": []any{team}, "total": 2, "pageNumber": 1, "pageSize": 1}
				}
				encoded, err := json.Marshal(body)
				if err != nil {
					t.Fatal(err)
				}
				sequence := &teamSuccessHTTPSequence{bodies: []string{string(encoded), `{"code":"Forbidden","message":"page rejected","requestId":"req-page-2"}`}}
				profile := testResolvedOpenAPIProfile(t, "cn-hangzhou")
				executor, err := newDarabonbaExecutor(profile, testCredentialSnapshot(t, profile.Acquirer))
				if err != nil {
					t.Fatal(err)
				}
				executor.client.HttpClient = sequence
				caller := &OpenAPICaller{Product: "Sandbox", Resource: "team", Region: "cn-hangzhou", Profile: resolvedOpenAPIProfile{Language: "en"}, executor: executor}
				_, err = engine.NewExecutor(resource, caller).Execute(context.Background(), engine.Request{Action: tc.action, Input: tc.input})
				var appErr *ecerrors.AppError
				if !errors.As(err, &appErr) || appErr.Payload().Code != tc.code {
					t.Fatalf("actual hook/page error = %v", err)
				}
				actions := appErr.Actions()
				if len(actions) == 0 || actions[0].RequestID != id.want {
					t.Fatalf("success action request ID = %+v, want %q", actions, id.want)
				}
				if tc.pages && (len(actions) != 2 || actions[1].RequestID != "req-page-2" || sequence.calls != 2) {
					t.Fatalf("page actions lost: %+v", actions)
				}
				for _, mode := range []string{output.ModeJSON, output.ModeText} {
					var rendered bytes.Buffer
					public := map[string]any{"error": i18n.NewLocalizer("en").ErrorPayload(appErr.Payload(), true), "actions": actions}
					if err := output.Write(&rendered, mode, public, output.TextOptions{}); err != nil {
						t.Fatal(err)
					}
					if strings.Contains(rendered.String(), "private-") {
						t.Fatalf("%s public output leaked request ID: %s", mode, rendered.String())
					}
				}
			})
		}
	}
}

func TestFCSandboxTeamBusinessErrorFieldsAreSanitized(t *testing.T) {
	resource, err := spec.LoadResource("../../specs", "sandbox", "team")
	if err != nil {
		t.Fatal(err)
	}
	localizer := i18n.NewLocalizer("en")
	invalidMessage := localizer.Message("InvalidTeamResponse")
	for _, tc := range []struct {
		name, code, message, requestID                    string
		wantCode, wantMessage, wantRequestID, payloadCode string
	}{
		{"ordinary fields", "409", "team has API keys", "req-business", "409", "team has API keys", "req-business", "CloudAPIError"},
		{"credential assignment message", "409", "securityToken=private-token", "req-business", "409", "Alibaba Cloud API request failed", "req-business", "CloudAPIError"},
		{"signed URL message", "409", "request https://example.com/?AccessKeyId=private-ak&Signature=private-signature failed", "req-business", "409", "request https://example.com/?[REDACTED] failed", "req-business", "CloudAPIError"},
		{"Deny principal message", "409", "Deny: private-principal|source ip: 127.0.0.1", "req-business", "409", "Deny: [REDACTED]|source ip: 127.0.0.1", "req-business", "CloudAPIError"},
		{"credential assignment code", "securityToken=private-code", "provider rejected request", "req-business", "Alibaba Cloud API request failed", "provider rejected request", "req-business", "CloudAPIError"},
		{"credential assignment request ID", "409", "provider rejected request", "securityToken=private-request", "409", "provider rejected request", "Alibaba Cloud API request failed", "CloudAPIError"},
		{"invalid missing code request ID", "", "unused provider message", "securityToken=private-request", "InvalidTeamResponse", invalidMessage, "Alibaba Cloud API request failed", "InvalidTeamResponse"},
		{"invalid success signed URL request ID", "200", "success", "https://example.com/?AccessKeyId=private-ak&Signature=private-signature", "InvalidTeamResponse", invalidMessage, "https://example.com/?[REDACTED]", "InvalidTeamResponse"},
		{"invalid success Deny request ID", "200", "success", "Deny: private-principal|source ip: 127.0.0.1", "InvalidTeamResponse", invalidMessage, "Deny: [REDACTED]|source ip: 127.0.0.1", "InvalidTeamResponse"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			body := map[string]any{"message": tc.message, "requestId": tc.requestID}
			if tc.code != "" {
				body["code"] = tc.code
			}
			encoded, err := json.Marshal(body)
			if err != nil {
				t.Fatal(err)
			}
			profile := testResolvedOpenAPIProfile(t, "cn-hangzhou")
			executor, err := newDarabonbaExecutor(profile, testCredentialSnapshot(t, profile.Acquirer))
			if err != nil {
				t.Fatal(err)
			}
			executor.client.HttpClient = sdkErrorHTTPClient{status: 200, body: string(encoded)}
			caller := &OpenAPICaller{Product: "Sandbox", Resource: "team", Region: "cn-hangzhou", Profile: resolvedOpenAPIProfile{Language: "en"}, executor: executor}
			_, err = engine.NewExecutor(resource, caller).Execute(context.Background(), engine.Request{Action: "list", Input: map[string]any{"limit": 1, "page": 1}})
			var appErr *ecerrors.AppError
			if !errors.As(err, &appErr) {
				t.Fatalf("business failure did not produce AppError: %v", err)
			}
			payload := appErr.Payload()
			actions := appErr.Actions()
			if payload.Kind != "service" || payload.Code != tc.payloadCode || payload.Message != tc.wantMessage || payload.Retryable {
				t.Errorf("business payload = %+v", payload)
			}
			if len(actions) != 1 || actions[0].ActionName != "ListTeams" || actions[0].Code != tc.wantCode || actions[0].Message != tc.wantMessage || actions[0].RequestID != tc.wantRequestID {
				t.Errorf("business actions = %+v", actions)
			}
			rawPayload, err := json.Marshal(payload)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(rawPayload), "private-") {
				t.Errorf("business payload leaked fixture secret: %s", rawPayload)
			}
			for _, mode := range []string{output.ModeJSON, output.ModeText} {
				var rendered bytes.Buffer
				public := map[string]any{"error": localizer.ErrorPayload(payload, len(actions) > 0), "actions": actions}
				if err := output.Write(&rendered, mode, public, output.TextOptions{}); err != nil {
					t.Fatal(err)
				}
				if strings.Contains(rendered.String(), "private-") {
					t.Errorf("%s public output leaked fixture secret: %s", mode, rendered.String())
				}
				if mode == output.ModeJSON {
					var decoded struct {
						Error   ecerrors.ErrorPayload `json:"error"`
						Actions []ecerrors.Action     `json:"actions"`
					}
					if err := json.Unmarshal(rendered.Bytes(), &decoded); err != nil {
						t.Fatal(err)
					}
					if decoded.Error.Code != tc.payloadCode || len(decoded.Actions) != 1 || decoded.Actions[0].Code != tc.wantCode || decoded.Actions[0].Message != tc.wantMessage || decoded.Actions[0].RequestID != tc.wantRequestID {
						t.Errorf("public provider metadata changed: %s", rendered.String())
					}
				}
			}
		})
	}
}

func TestFCSandboxTeamBusinessErrorsAndInvalidSuccess(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, api, response, kind string }{
		{"business error", "DeleteTeam", `{"code":"409","message":"team has API keys","requestId":"req-business"}`, "service"},
		{"missing code", "DeleteTeam", `{"message":"success","requestId":"req-business"}`, "service"},
		{"missing team", "GetTeam", `{"code":"200","message":"success","requestId":"req-business"}`, "service"},
		{"wrong team", "GetTeam", `{"code":"200","team":{"teamID":"other","status":"active"},"requestId":"req-business"}`, "service"},
		{"missing status", "GetTeam", `{"code":"200","team":{"teamID":"team-1"},"requestId":"req-business"}`, "service"},
		{"missing teams", "ListTeams", `{"code":"200","total":0,"pageNumber":1,"pageSize":50,"requestId":"req-business"}`, "service"},
		{"missing total", "ListTeams", `{"code":"200","teams":[],"pageNumber":1,"pageSize":50,"requestId":"req-business"}`, "service"},
		{"invalid permission", "GetTeam", `{"code":"200","team":{"teamID":"team-1","status":"active","readOnly":"false"},"requestId":"req-business"}`, "service"},
		{"fractional total", "ListTeams", `{"code":"200","teams":[],"total":1.5,"pageNumber":1,"pageSize":50,"requestId":"req-business"}`, "service"},
		{"oversize page", "ListTeams", `{"code":"200","teams":[],"total":0,"pageNumber":1,"pageSize":51,"requestId":"req-business"}`, "service"},
		{"duplicate team", "ListTeams", `{"code":"200","teams":[{"teamID":"team-1","status":"active"},{"teamID":"team-1","status":"active"}],"total":2,"pageNumber":1,"pageSize":50,"requestId":"req-business"}`, "service"},
		{"not found", "GetTeam", `{"code":"TeamNotFound","message":"team missing","requestId":"req-business"}`, "not_found"},
		{"other missing dependency", "GetTeam", `{"code":"ResourceGroupNotFound","message":"resource group missing","requestId":"req-business"}`, "service"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			caller := &OpenAPICaller{Product: "Sandbox", Resource: "team", Region: "cn-hangzhou", executor: &fakeOpenAPIExecutor{response: tc.response}}
			request := map[string]any{}
			if tc.api != "ListTeams" {
				request["teamID"] = "team-1"
			}
			_, err := caller.Call(context.Background(), tc.api, request)
			var appErr *ecerrors.AppError
			if !errors.As(err, &appErr) || appErr.Payload().Kind != tc.kind {
				t.Fatalf("error = %v, want %s", err, tc.kind)
			}
			if ecerrors.ActionFromError(tc.api, err).RequestID != "req-business" {
				t.Fatalf("request ID lost: %#v", appErr.Payload())
			}
			if tc.name == "business error" {
				action := ecerrors.ActionFromError(tc.api, err)
				if action.Code != "409" || action.Message != "team has API keys" || action.RequestID != "req-business" {
					t.Fatalf("provider error lost: %#v", action)
				}
			}
		})
	}
}

func TestFCSandboxTeamSuccessAndGenericCompatibility(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ api, response string }{
		{"GetTeam", `{"code":"200","team":{"teamID":"team-1","status":"active"}}`},
		{"ListTeams", `{"code":"200","teams":[],"total":0,"pageNumber":1,"pageSize":50}`},
		{"DeleteTeam", `{"code":"200","message":"success"}`},
	} {
		caller := &OpenAPICaller{Product: "Sandbox", Resource: "team", Region: "cn-hangzhou", executor: &fakeOpenAPIExecutor{response: tc.response}}
		if _, err := caller.Call(context.Background(), tc.api, map[string]any{"teamID": "team-1"}); err != nil {
			t.Fatalf("valid %s response rejected: %v", tc.api, err)
		}
	}
	caller := &OpenAPICaller{Product: "Sandbox", Region: "cn-hangzhou", executor: &fakeOpenAPIExecutor{response: `{"code":"409","message":"provider failure"}`}}
	if response, err := caller.Call(context.Background(), "DeleteTeam", map[string]any{"teamID": "team-1"}); err != nil || response["code"] != "409" {
		t.Fatalf("generic raw response changed: %#v %v", response, err)
	}
}

func TestFCSandboxTeamHTTPAbsenceIsScopedToTeam(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ code, kind string }{{"TeamNotFound", "not_found"}, {"404", "not_found"}, {"ResourceGroupNotFound", "service"}} {
		caller := &OpenAPICaller{Product: "Sandbox", Resource: "team", Region: "cn-hangzhou", executor: &fakeOpenAPIExecutor{callError: errors.New("SDK.ServerError\nErrorCode: " + tc.code + "\nMessage: missing\nRequestId: req-missing")}}
		_, err := caller.Call(context.Background(), "GetTeam", map[string]any{"teamID": "team-1"})
		var appErr *ecerrors.AppError
		if !errors.As(err, &appErr) || appErr.Payload().Kind != tc.kind || ecerrors.ActionFromError("GetTeam", err).RequestID != "req-missing" {
			t.Fatalf("%s error = %v, want %s with request ID", tc.code, err, tc.kind)
		}
	}
}

func TestFCSandboxTeamBusinessFailureTelemetry(t *testing.T) {
	caller := &OpenAPICaller{Product: "Sandbox", Resource: "team", Region: "cn-hangzhou", executor: &fakeOpenAPIExecutor{response: `{"code":"409","message":"team has API keys","requestId":"req-business"}`}}
	exporter := tracetest.NewInMemoryExporter()
	ctx, session := telemetry.Start(telemetry.WithExporterForTest(context.Background(), exporter), telemetry.Options{
		Enabled: true, Surface: "public", Version: "test", ConfigPath: filepath.Join(t.TempDir(), "config.json"),
	})
	if _, err := caller.Call(ctx, "DeleteTeam", map[string]any{"teamID": "team-1"}); err == nil {
		t.Fatal("business failure succeeded")
	}
	session.Finish("ecctl sandbox team delete", 1)
	for _, span := range exporter.GetSpans() {
		if span.Name == "ecctl.cloud.api.request" {
			if outcome := testSpanAttributes(span.Attributes)["ecctl.cloud.outcome"]; outcome != "error" {
				t.Fatalf("business failure telemetry outcome = %#v", outcome)
			}
			return
		}
	}
	t.Fatal("missing cloud API span")
}

func TestFCSandboxTeamROARequests(t *testing.T) {
	t.Parallel()
	caller := &OpenAPICaller{Product: "Sandbox", Resource: "team", Region: "cn-hangzhou", Profile: resolvedOpenAPIProfile{Language: "en"}}
	for _, tc := range []struct {
		api, method, path string
		input             map[string]any
	}{
		{"CreateTeam", "POST", "/pop/2026-08-20/teams", map[string]any{"body.teamName": "dev", "body.description": "description", "body.resourceGroupID": "rg-test", "body.plan": "eco"}},
		{"GetTeam", "GET", "/pop/2026-08-20/teams/team-1", map[string]any{"teamID": "team-1"}},
		{"UpdateTeam", "PUT", "/pop/2026-08-20/teams/team-1", map[string]any{"teamID": "team-1", "body.description": "updated", "body.teamName": "new", "body.resourceGroupID": "rg-other", "body.plan": "std"}},
		{"DeleteTeam", "DELETE", "/pop/2026-08-20/teams/team-1", map[string]any{"teamID": "team-1"}},
		{"ListTeams", "GET", "/pop/2026-08-20/teams", map[string]any{"pageNumber": 2, "pageSize": 50, "teamName": "dev", "resourceGroupID": "rg-test", "plan": "eco"}},
	} {
		req, err := caller.commonRequest(tc.api, tc.input)
		if err != nil {
			t.Fatal(err)
		}
		if req.Version != "2026-08-20" || req.Method != tc.method || req.BuildPath() != tc.path || req.Domain != "sandbox.cn-hangzhou.aliyuncs.com" {
			t.Fatalf("%s request = %#v", tc.api, req)
		}
		if tc.api == "ListTeams" && (req.QueryParams["pageNumber"] != "2" || req.QueryParams["pageSize"] != "50" || req.QueryParams["teamName"] != "dev" || req.QueryParams["resourceGroupID"] != "rg-test" || req.QueryParams["plan"] != "eco") {
			t.Fatalf("list queries = %#v", req.QueryParams)
		}
		if tc.api == "CreateTeam" || tc.api == "UpdateTeam" {
			body := req.BodyValue().(map[string]any)
			for key, value := range tc.input {
				if len(key) > 5 && key[:5] == "body." && body[key[5:]] != value {
					t.Fatalf("%s body = %#v", tc.api, body)
				}
			}
		}
	}
}

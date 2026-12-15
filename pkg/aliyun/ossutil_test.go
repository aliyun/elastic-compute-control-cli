package aliyun

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	ecconfig "github.com/aliyun/elastic-compute-control-cli/pkg/config"
	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/telemetry"
)

type ossUtilRunnerResult struct {
	stdout []byte
	stderr []byte
	err    error
}

func TestOSSUtilCallerRejectsCrossProcessIdentityBeforeTargetTransport(t *testing.T) {
	pin, err := json.Marshal(expectedCredentialIdentity{Version: 1, AccountID: "1234567890123456", Type: "RAMUser", UserID: "user-a"})
	if err != nil {
		t.Fatal(err)
	}
	baseEnv := ossUtilTestGetenv(t)
	getenv := func(name string) string {
		if name == expectedCredentialIdentityEnv {
			return string(pin)
		}
		return baseEnv(name)
	}
	runner := &fakeOSSUtilRunner{results: []ossUtilRunnerResult{
		{stdout: []byte("2.3.0")},
		{stdout: []byte("ListObjects help")},
	}}
	caller, err := newOSSUtilCaller("prod", writeOSSUtilTestConfig(t), ecconfig.ResolvedRegion{Value: "cn-hangzhou", Source: ecconfig.RegionSourceExplicit}, getenv, runner)
	if err != nil {
		t.Fatal(err)
	}
	caller.resolveRuntime = func(func(string) string) (string, error) { return "/test/ossutil", nil }
	old := resolveCredentialSnapshotIdentity
	defer func() { resolveCredentialSnapshotIdentity = old }()
	resolveCredentialSnapshotIdentity = func(context.Context, resolvedOpenAPIProfile, *credentialSnapshot, string) (telemetry.Identity, error) {
		return canonicalIdentity(map[string]any{"AccountId": "1234567890123456", "IdentityType": "RAMUser", "UserId": "user-b"})
	}
	_, err = caller.Call(context.Background(), "ListObjects", map[string]any{"Bucket": "owned-bucket", "MaxKeys": 1})
	if appErrorCode(err) != "CredentialIdentityChanged" || len(runner.calls) != 2 {
		t.Fatalf("mismatched OSS principal reached target transport: error=%v calls=%+v", err, runner.calls)
	}
}

func TestOSSUtilCallerRejectsMalformedCrossProcessIdentity(t *testing.T) {
	config := writeOSSUtilTestConfig(t)
	baseEnv := ossUtilTestGetenv(t)
	for _, raw := range []string{`{`, `{"version":1,"AccountId":"1234567890123456","IdentityType":"Account","SecurityToken":"secret"}`} {
		getenv := func(name string) string {
			if name == expectedCredentialIdentityEnv {
				return raw
			}
			return baseEnv(name)
		}
		caller, err := newOSSUtilCaller("prod", config, ecconfig.ResolvedRegion{Value: "cn-hangzhou", Source: ecconfig.RegionSourceExplicit}, getenv, &fakeOSSUtilRunner{})
		if caller != nil || appErrorCode(err) != "CredentialIdentityChanged" || strings.Contains(fmt.Sprint(err), "secret") {
			t.Fatalf("invalid OSS expectation was accepted or echoed: caller=%v error=%v", caller, err)
		}
	}
}

func TestOSSUtilCommandEnvRefreshesDynamicCredential(t *testing.T) {
	provider := &rotatingCredentialsProvider{}
	caller := &OSSUtilCaller{
		Region: "cn-hangzhou",
		Profile: resolvedOpenAPIProfile{
			Acquirer: &credentialsProviderAcquirer{provider: provider, mode: credentialModeAK},
		},
	}
	firstSnapshot, err := caller.Profile.Acquirer.Acquire(context.Background())
	if err != nil {
		t.Fatalf("first Acquire: %v", err)
	}
	first, err := caller.commandEnv(firstSnapshot)
	if err != nil {
		t.Fatalf("first commandEnv: %v", err)
	}
	secondSnapshot, err := caller.Profile.Acquirer.Acquire(context.Background())
	if err != nil {
		t.Fatalf("second Acquire: %v", err)
	}
	second, err := caller.commandEnv(secondSnapshot)
	if err != nil {
		t.Fatalf("second commandEnv: %v", err)
	}
	if environmentValue(first, "ALIBABA_CLOUD_ACCESS_KEY_ID") != "id-1" || environmentValue(second, "ALIBABA_CLOUD_ACCESS_KEY_ID") != "id-2" {
		t.Fatalf("dynamic credentials did not rotate: first=%q second=%q", environmentValue(first, "ALIBABA_CLOUD_ACCESS_KEY_ID"), environmentValue(second, "ALIBABA_CLOUD_ACCESS_KEY_ID"))
	}
}

type ossUtilRunnerCall struct {
	name string
	args []string
	env  []string
}

type fakeOSSUtilRunner struct {
	results []ossUtilRunnerResult
	calls   []ossUtilRunnerCall
}

type brokerAwareOSSUtilRunner struct {
	calls     int
	brokerURL string
	config    string
	seenIDs   []string
}

type brokerLeakingPreflightRunner struct {
	calls         int
	brokerURL     string
	failOperation bool
	requestID     string
	brokerID      bool
}

func (r *brokerLeakingPreflightRunner) Run(_ context.Context, _ string, args []string, _ []string) ([]byte, []byte, error) {
	r.calls++
	if r.calls == 1 {
		return []byte("2.3.0\n"), nil, nil
	}
	if r.calls == 2 {
		return []byte("cp help\n"), nil, nil
	}
	configPath := ""
	for index := 0; index+1 < len(args); index++ {
		if args[index] == "--config-path" {
			configPath = args[index+1]
			break
		}
	}
	config, _, err := loadConfigObject(configPath)
	if err != nil {
		return nil, nil, err
	}
	profile, _ := configProfile(config, credentialBrokerProfileName)
	r.brokerURL = stringMapField(profile, "credentials_uri")
	if r.calls == 3 && r.failOperation {
		return []byte("2.3.0\n"), nil, nil
	}
	message := "launcher rejected " + r.brokerURL
	requestID := r.requestID
	if r.brokerID {
		requestID = r.brokerURL
	}
	if r.failOperation {
		output, err := json.Marshal(map[string]string{"Message": message, "RequestId": requestID})
		if err != nil {
			return nil, nil, err
		}
		return nil, output, errors.New("launcher failed")
	}
	if requestID != "" {
		message += "\nRequest ID: " + requestID
	}
	return nil, []byte(message), errors.New("launcher failed")
}

func (r *brokerAwareOSSUtilRunner) Run(_ context.Context, _ string, args []string, env []string) ([]byte, []byte, error) {
	r.calls++
	switch r.calls {
	case 1:
		return []byte("2.3.0\n"), nil, nil
	case 2:
		return []byte("cp help\n"), nil, nil
	case 3:
		for i := 0; i+1 < len(args); i++ {
			if args[i] == "--config-path" {
				r.config = args[i+1]
			}
		}
		if r.config == "" || !slices.Contains(args, "--profile") || !slices.Contains(args, credentialBrokerProfileName) {
			return nil, nil, errors.New("credential broker profile arguments are missing")
		}
		config, _, err := loadConfigObject(r.config)
		if err != nil {
			return nil, nil, err
		}
		profile, ok := configProfile(config, credentialBrokerProfileName)
		if !ok || stringMapField(profile, "mode") != credentialModeCredentialsURI {
			return nil, nil, errors.New("credential broker profile is invalid")
		}
		r.brokerURL = stringMapField(profile, "credentials_uri")
		if r.brokerURL == "" {
			return nil, nil, errors.New("credential broker URI is missing")
		}
		return []byte("2.3.0\n"), nil, nil
	case 4:
		deadline := time.Now().Add(time.Second)
		for len(r.seenIDs) < 2 && time.Now().Before(deadline) {
			response, err := http.Get(r.brokerURL)
			if err != nil {
				return nil, nil, err
			}
			var payload map[string]string
			decodeErr := json.NewDecoder(response.Body).Decode(&payload)
			_ = response.Body.Close()
			if decodeErr != nil || response.StatusCode != http.StatusOK {
				return nil, nil, fmt.Errorf("broker response status=%d decode=%v", response.StatusCode, decodeErr)
			}
			id := payload["AccessKeyId"]
			if len(r.seenIDs) == 0 || id != r.seenIDs[0] {
				r.seenIDs = append(r.seenIDs, id)
			}
			if len(r.seenIDs) < 2 {
				time.Sleep(time.Millisecond)
			}
		}
		if len(r.seenIDs) != 2 {
			return nil, nil, errors.New("credential broker did not publish refreshed credentials")
		}
		if environmentHasKey(env, "ALIBABA_CLOUD_ACCESS_KEY_ID") || environmentHasKey(env, "OSS_ACCESS_KEY_ID") || environmentHasKey(env, "ALIBABA_CLOUD_CREDENTIALS_URI") || environmentHasKey(env, "ALIBABA_CLOUD_IGNORE_PROFILE") {
			return nil, nil, errors.New("static credentials leaked beside broker URI")
		}
		return []byte("upload succeeded\n"), nil, nil
	default:
		return nil, nil, errors.New("unexpected runner call")
	}
}

func (r *fakeOSSUtilRunner) Run(_ context.Context, name string, args []string, env []string) ([]byte, []byte, error) {
	r.calls = append(r.calls, ossUtilRunnerCall{
		name: name,
		args: append([]string(nil), args...),
		env:  append([]string(nil), env...),
	})
	if len(r.results) == 0 {
		return nil, nil, errors.New("unexpected runner call")
	}
	result := r.results[0]
	r.results = r.results[1:]
	return result.stdout, result.stderr, result.err
}

func TestOSSUtilMetadataDefinesCallSurface(t *testing.T) {
	product, ok := OpenAPIProductByCode("OSS", "en")
	if !ok {
		t.Fatal("OSS product metadata is missing")
	}
	wantOperations := []string{"DeleteBucket", "DeleteObject", "GetBucketAcl", "GetBucketInfo", "GetObject", "ListBuckets", "ListMultipartUploads", "ListObjectVersions", "ListObjects", "PutBucket", "PutObject"}
	if !reflect.DeepEqual(product.APINames, wantOperations) {
		t.Fatalf("OSS operations = %#v, want %#v", product.APINames, wantOperations)
	}
	operation, ok := OpenAPIOperationName(product, "putbucket")
	if !ok || operation != "PutBucket" {
		t.Fatalf("case-insensitive operation = %q, %v", operation, ok)
	}
	detail, ok := OpenAPIOperationDetailFor("en", product, "PutBucket")
	if !ok {
		t.Fatal("PutBucket detail is missing")
	}
	if bucket := detail.FindParameter("Bucket"); bucket == nil || !bucket.Required || bucket.Type != "String" {
		t.Fatalf("Bucket parameter = %#v", bucket)
	}
	if config := detail.FindParameter("CreateBucketConfiguration"); config == nil || config.Type != "Object" {
		t.Fatalf("CreateBucketConfiguration parameter = %#v", config)
	}
	listDetail, ok := OpenAPIOperationDetailFor("en", product, "ListObjects")
	if !ok {
		t.Fatal("ListObjects detail is missing")
	}
	if fetchOwner := listDetail.FindParameter("FetchOwner"); fetchOwner == nil || fetchOwner.Type != "Boolean" || fetchOwner.Required {
		t.Fatalf("FetchOwner parameter = %#v", fetchOwner)
	}
	versionsDetail, ok := OpenAPIOperationDetailFor("en", product, "ListObjectVersions")
	if !ok {
		t.Fatal("ListObjectVersions detail is missing")
	}
	if bucket := versionsDetail.FindParameter("Bucket"); bucket == nil || !bucket.Required || bucket.Position != "Path" {
		t.Fatalf("ListObjectVersions Bucket parameter = %#v", bucket)
	}
	if maxKeys := versionsDetail.FindParameter("MaxKeys"); maxKeys == nil || maxKeys.Type != "Integer" || maxKeys.Required {
		t.Fatalf("ListObjectVersions MaxKeys parameter = %#v", maxKeys)
	}
	if marker := versionsDetail.FindParameter("VersionIdMarker"); marker == nil || marker.Type != "String" {
		t.Fatalf("ListObjectVersions VersionIdMarker parameter = %#v", marker)
	}
	uploadsDetail, ok := OpenAPIOperationDetailFor("en", product, "ListMultipartUploads")
	if !ok {
		t.Fatal("ListMultipartUploads detail is missing")
	}
	if maxUploads := uploadsDetail.FindParameter("MaxUploads"); maxUploads == nil || maxUploads.Type != "Integer" || maxUploads.Required {
		t.Fatalf("ListMultipartUploads MaxUploads parameter = %#v", maxUploads)
	}
	if marker := uploadsDetail.FindParameter("UploadIdMarker"); marker == nil || marker.Type != "String" {
		t.Fatalf("ListMultipartUploads UploadIdMarker parameter = %#v", marker)
	}
	deleteDetail, ok := OpenAPIOperationDetailFor("en", product, "DeleteObject")
	if !ok {
		t.Fatal("DeleteObject detail is missing")
	}
	if key := deleteDetail.FindParameter("Key"); key == nil || !key.Required || key.Type != "String" {
		t.Fatalf("Key parameter = %#v", key)
	}
	if bypass := deleteDetail.FindParameter("BypassGovernanceRetention"); bypass == nil || bypass.Type != "Boolean" || bypass.Position != "Header" {
		t.Fatalf("BypassGovernanceRetention parameter = %#v", bypass)
	}
	getObject, ok := OpenAPIOperationDetailFor("en", product, "GetObject")
	if !ok {
		t.Fatal("GetObject detail is missing")
	}
	if file := getObject.FindParameter("File"); file == nil || !file.Required || file.Position != "Local" {
		t.Fatalf("GetObject File parameter = %#v", file)
	}
	if force := getObject.FindParameter("Force"); force == nil || force.Required || force.Type != "Boolean" || force.Position != "Local" {
		t.Fatalf("GetObject Force parameter = %#v", force)
	}
	putObject, ok := OpenAPIOperationDetailFor("en", product, "PutObject")
	if !ok {
		t.Fatal("PutObject detail is missing")
	}
	if force := putObject.FindParameter("Force"); force == nil || force.Required || force.Type != "Boolean" || force.Position != "Local" {
		t.Fatalf("PutObject Force parameter = %#v", force)
	}
	summary, ok := OpenAPIOperationSummaryFor("zh-CN", "oss", "GetBucketAcl")
	if !ok || !strings.Contains(summary.Summary, "判断") {
		t.Fatalf("GetBucketAcl Chinese summary = %#v, %v", summary, ok)
	}
}

func TestOSSUtilCallerMapsRequestAndUsesCredentialEnvironment(t *testing.T) {
	for key, value := range map[string]string{
		"ALIBABACLOUD_ACCESS_KEY_ID": "ambient-ak",
		"ALICLOUD_ACCESS_KEY_SECRET": "ambient-secret",
		"SECURITY_TOKEN":             "ambient-token",
		"ALIBABA_CLOUD_PROFILE":      "ambient-profile",
		"ALIBABA_CLOUD_CONFIG_PATH":  "/ambient/config.json",
		"OSSUTIL_CONFIG_VALUE":       "ambient-config",
		"OSS_ACCESS_KEY_ID":          "ambient-oss-ak",
		"OSS_ACCESS_KEY_SECRET":      "ambient-oss-secret",
		"ALIBABA_CLOUD_ROLE_ARN":     "ambient-role",
		"OSS_ROLE_ARN":               "ambient-oss-role",
	} {
		t.Setenv(key, value)
	}
	runner := &fakeOSSUtilRunner{results: []ossUtilRunnerResult{
		{stdout: []byte("2.3.0\n")},
		{stdout: []byte("PutBucket help\n")},
		{stdout: []byte("{\"RequestId\":\"req-1\"}\n0.001234(s) elapsed\n")},
	}}
	caller := newTestOSSUtilCaller(t, runner, "")
	exporter := tracetest.NewInMemoryExporter()
	ctx, session := telemetry.Start(telemetry.WithExporterForTest(context.Background(), exporter), telemetry.Options{
		Enabled: true, Surface: "public", Version: "test", ConfigPath: filepath.Join(t.TempDir(), "config.json"),
	})
	session.RegisterIdentity("test-ak", func(context.Context) (telemetry.Identity, error) {
		return telemetry.Identity{Hash: "test-hash", Type: "RAMUser"}, nil
	})
	response, err := caller.CallWithArgs(ctx, "PutBucket", map[string]any{
		"Bucket":          "ecctl-test-bucket",
		"ACL":             "private",
		"ResourceGroupId": "rg-1",
		"CreateBucketConfiguration": map[string]any{
			"StorageClass":       "Standard",
			"DataRedundancyType": "LRS",
		},
	}, []string{"--endpoint", "oss-cn-hangzhou.aliyuncs.com", "--retry-count", "3"})
	if err != nil {
		t.Fatalf("CallWithArgs: %v", err)
	}
	if response["RequestId"] != "req-1" {
		t.Fatalf("response = %#v", response)
	}
	if len(runner.calls) != 3 {
		t.Fatalf("runner calls = %d, want 3", len(runner.calls))
	}
	if runner.calls[0].name != "/test/ossutil" || !reflect.DeepEqual(runner.calls[0].args, []string{"version"}) {
		t.Fatalf("direct version call = %#v", runner.calls[0])
	}
	if runner.calls[1].name != "/test/ossutil" || !reflect.DeepEqual(runner.calls[1].args, []string{"api", "put-bucket", "--help"}) {
		t.Fatalf("direct API help call = %#v", runner.calls[1])
	}
	for _, probe := range runner.calls[:2] {
		for _, key := range []string{"ALIBABA_CLOUD_ACCESS_KEY_ID", "ALIBABA_CLOUD_ACCESS_KEY_SECRET", "ALIBABA_CLOUD_SECURITY_TOKEN", "OSS_ACCESS_KEY_ID", "OSS_ACCESS_KEY_SECRET", "OSS_SESSION_TOKEN"} {
			if environmentHasKey(probe.env, key) {
				t.Fatalf("probe environment contains credential key %s", key)
			}
		}
	}
	wantArgs := []string{
		"--auto-plugin-install", "false", "ossutil", "api", "put-bucket",
		"--bucket", "ecctl-test-bucket",
		"--acl", "private",
		"--resource-group-id", "rg-1",
		"--create-bucket-configuration", `{"DataRedundancyType":"LRS","StorageClass":"Standard"}`,
		"--endpoint", "oss-cn-hangzhou.aliyuncs.com",
		"--retry-times", "3",
		"--region", "cn-hangzhou",
		"--output-format", "json",
	}
	if runner.calls[2].name != "aliyun" {
		t.Fatalf("launcher = %q, want aliyun", runner.calls[2].name)
	}
	if got := runner.calls[2].args; !reflect.DeepEqual(got, wantArgs) {
		t.Fatalf("api args = %#v, want %#v", got, wantArgs)
	}
	joinedArgs := strings.Join(runner.calls[2].args, " ")
	for _, secret := range []string{"test-ak", "test-secret", "test-token"} {
		if strings.Contains(joinedArgs, secret) {
			t.Fatalf("credential %q leaked into argv: %#v", secret, runner.calls[2].args)
		}
	}
	wantEnv := map[string]string{
		"ALIBABA_CLOUD_IGNORE_PROFILE":    "TRUE",
		"ALIBABA_CLOUD_ACCESS_KEY_ID":     "test-ak",
		"ALIBABA_CLOUD_ACCESS_KEY_SECRET": "test-secret",
		"ALIBABA_CLOUD_SECURITY_TOKEN":    "test-token",
		"ALIBABA_CLOUD_REGION_ID":         "cn-hangzhou",
		"OSS_ACCESS_KEY_ID":               "test-ak",
		"OSS_ACCESS_KEY_SECRET":           "test-secret",
		"OSS_SESSION_TOKEN":               "test-token",
		"OSS_REGION":                      "cn-hangzhou",
	}
	for key, want := range wantEnv {
		if got := environmentValue(runner.calls[2].env, key); got != want {
			t.Fatalf("%s = %q, want %q", key, got, want)
		}
	}
	for _, key := range []string{"ALIBABACLOUD_ACCESS_KEY_ID", "ALICLOUD_ACCESS_KEY_SECRET", "SECURITY_TOKEN", "ALIBABA_CLOUD_PROFILE", "ALIBABA_CLOUD_CONFIG_PATH", "ALIBABA_CLOUD_ROLE_ARN", "OSS_ROLE_ARN", "OSSUTIL_CONFIG_VALUE"} {
		if environmentHasKey(runner.calls[2].env, key) {
			t.Fatalf("ambient identity key %s leaked into child environment", key)
		}
	}
	session.Finish("ecctl call oss PutBucket", 0)
	apiSpans := 0
	for _, span := range exporter.GetSpans() {
		if span.Name != "ecctl.cloud.api.request" {
			continue
		}
		apiSpans++
		attrs := testSpanAttributes(span.Attributes)
		if attrs["ecctl.cloud.transport"] != "ossutil" || attrs["ecctl.cloud.retry_observable"] != false || attrs["ecctl.cloud.request_id"] != "req-1" {
			t.Fatalf("OSS API attributes = %#v", attrs)
		}
	}
	if apiSpans != 1 {
		t.Fatalf("OSS API spans = %d, want only final api subprocess", apiSpans)
	}
}

func TestOSSUtilTelemetryRecordsOnlyStructuredRequestID(t *testing.T) {
	tests := []struct {
		name          string
		operation     string
		file          string
		stdout        string
		stderr        string
		runErr        error
		wantError     bool
		wantRequestID string
	}{
		{
			name: "labeled stderr is not metadata", operation: "GetBucketAcl",
			stdout: "sensitive-output test-secret test-token",
			stderr: "Error Code: AccessDenied\nError Message: sensitive-error-message\nRequest ID: req-stderr",
			runErr: errors.New("sensitive-run-error"), wantError: true,
		},
		{
			name: "labeled stdout is not metadata", operation: "GetBucketAcl",
			stdout: "Error Code: AccessDenied\nError Message: sensitive-error-message\nRequest ID: req-stdout",
			runErr: errors.New("sensitive-run-error"), wantError: true,
		},
		{
			// Real ossutil v2 output for an upload whose missing local filename
			// contains newlines. The apparent label belongs to the filename.
			name: "local filename is not metadata", operation: "PutObject",
			file:   "/private/tmp/ecctl-security-missing\nRequest ID: injected-path-value\nsuffix",
			stdout: "\n0.000555(s) elapsed\n",
			stderr: "Error: /private/tmp/ecctl-security-missing\nRequest ID: injected-path-value\nsuffix is not a file\n",
			runErr: errors.New("exit status 1"), wantError: true,
		},
		{
			name: "JSON stderr", operation: "GetBucketAcl",
			stderr: `{"Code":"AccessDenied","Message":"sensitive-error-message","RequestId":"req-json-stderr"}`,
			runErr: errors.New("sensitive-run-error"), wantError: true, wantRequestID: "req-json-stderr",
		},
		{
			name: "JSON stdout", operation: "GetBucketAcl",
			stdout: `{"Code":"AccessDenied","Message":"sensitive-error-message","request_id":"req-json-stdout"}`,
			runErr: errors.New("sensitive-run-error"), wantError: true, wantRequestID: "req-json-stdout",
		},
		{
			name: "missing error ID", operation: "GetBucketAcl",
			stderr: `{"Code":"AccessDenied","Message":"sensitive-error-message\nRequest ID: sensitive-object-body","Body":{"RequestId":"sensitive-object-body"}}`,
			runErr: errors.New("sensitive-run-error"), wantError: true,
		},
		{
			name: "JSON in Message is not metadata", operation: "GetBucketAcl",
			stderr: `{"Code":"AccessDenied","Message":"{\"RequestId\":\"sensitive-object-body\"}"}`,
			runErr: errors.New("sensitive-run-error"), wantError: true,
		},
		{
			name: "URL is not a RequestId", operation: "GetBucketAcl",
			stderr: "Error Code: AccessDenied\nRequest ID: http://127.0.0.1:12345/v1/credentials/sensitive-capability",
			runErr: errors.New("sensitive-run-error"), wantError: true,
		},
		{
			name: "missing success ID", operation: "GetBucketAcl",
			stdout: `{"ACL":"private","Body":"sensitive-object-body","AccessKeySecret":"test-secret"}`,
		},
		{
			name: "invalid success JSON", operation: "GetBucketAcl", stdout: "sensitive-output", wantError: true,
		},
		{
			name: "transfer error labeled stderr is not metadata", operation: "GetObject",
			stdout: "Request ID: sensitive-object-body", stderr: "Error Code: AccessDenied\nRequest ID: req-transfer",
			runErr: errors.New("sensitive-run-error"), wantError: true,
		},
		{
			name: "transfer error JSON stderr ID", operation: "GetObject",
			stdout: `{"RequestId":"sensitive-object-body"}`,
			stderr: `{"Code":"AccessDenied","Message":"sensitive-error-message","RequestId":"req-transfer"}`,
			runErr: errors.New("sensitive-run-error"), wantError: true, wantRequestID: "req-transfer",
		},
		{
			name: "transfer stdout is not inspected", operation: "GetObject",
			stdout: `{"RequestId":"sensitive-object-body"}`, stderr: "Error Code: AccessDenied\nError Message: sensitive-error-message",
			runErr: errors.New("sensitive-run-error"), wantError: true,
		},
		{
			name: "transfer success has no fabricated ID", operation: "GetObject", stdout: `{"RequestId":"sensitive-object-body"}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runner := &fakeOSSUtilRunner{results: []ossUtilRunnerResult{
				{stdout: []byte("2.3.0")},
				{stdout: []byte("operation help")},
				{stdout: []byte(tt.stdout), stderr: []byte(tt.stderr), err: tt.runErr},
			}}
			caller := newTestOSSUtilCaller(t, runner, "cn-hangzhou")
			exporter := tracetest.NewInMemoryExporter()
			ctx, session := telemetry.Start(telemetry.WithExporterForTest(context.Background(), exporter), telemetry.Options{
				Enabled: true, Surface: "public", ConfigPath: filepath.Join(t.TempDir(), "config.json"),
			})
			session.RegisterIdentity("test-ak", func(context.Context) (telemetry.Identity, error) {
				return telemetry.Identity{Hash: "test-hash", Type: "RAMUser"}, nil
			})
			request := map[string]any{"Bucket": "private-bucket"}
			if tt.operation == "GetObject" || tt.operation == "PutObject" {
				request["Key"] = "private-object"
				request["File"] = filepath.Join(t.TempDir(), "object")
				if tt.file != "" {
					request["File"] = tt.file
				}
			}
			_, err := caller.Call(ctx, tt.operation, request)
			if (err != nil) != tt.wantError {
				t.Fatalf("Call error = %v, wantError=%v", err, tt.wantError)
			}
			exitCode := 0
			if tt.wantError {
				exitCode = 1
			}
			session.Finish("ecctl call oss "+tt.operation, exitCode)
			spans := exporter.GetSpans()
			apiSpans := 0
			for _, span := range spans {
				if span.Name != "ecctl.cloud.api.request" {
					continue
				}
				apiSpans++
				attrs := testSpanAttributes(span.Attributes)
				requestID, present := attrs["ecctl.cloud.request_id"]
				if tt.wantRequestID == "" {
					if present {
						t.Fatalf("unexpected RequestId attribute = %#v", requestID)
					}
				} else if requestID != tt.wantRequestID {
					t.Fatalf("RequestId attribute = %#v, want %q", requestID, tt.wantRequestID)
				}
				wantOutcome := "success"
				if tt.wantError {
					wantOutcome = "error"
				}
				if attrs["ecctl.cloud.outcome"] != wantOutcome || attrs["ecctl.cloud.retry_observable"] != false {
					t.Fatalf("OSS API attributes = %#v", attrs)
				}
				if len(span.Events) != 0 {
					t.Fatalf("OSS API span recorded raw error events: %#v", span.Events)
				}
			}
			if apiSpans != 1 {
				t.Fatalf("OSS API span count = %d, want 1", apiSpans)
			}
			encoded := fmt.Sprintf("%#v", spans)
			for _, sensitive := range []string{"test-ak", "test-secret", "test-token", "private-bucket", "private-object", "sensitive-output", "sensitive-error-message", "sensitive-run-error", "sensitive-object-body", "sensitive-capability", "ecctl-security-missing", "injected-path-value"} {
				if strings.Contains(encoded, sensitive) {
					t.Fatalf("telemetry contains %q", sensitive)
				}
			}
		})
	}
}

func TestOSSUtilDynamicCredentialBrokerRefreshesDuringTransferAndCloses(t *testing.T) {
	acquirer := &renewableCountingCredentialAcquirer{&countingCredentialAcquirer{snapshots: []credentialSnapshot{
		{AccessKeyID: "id-initial", AccessKeySecret: "secret", SecurityToken: "sts-initial", Type: "sts"},
		{AccessKeyID: "id-transfer-one", AccessKeySecret: "secret", SecurityToken: "sts-one", Type: "sts"},
		{AccessKeyID: "id-transfer-two", AccessKeySecret: "secret", SecurityToken: "sts-two", Type: "sts"},
	}}}
	factory := &operationFactoryCredentialAcquirer{child: acquirer}
	runner := &brokerAwareOSSUtilRunner{}
	caller := newTestOSSUtilCaller(t, runner, "cn-hangzhou")
	caller.Profile.Acquirer = factory
	caller.Profile.Mode = credentialModeExternal
	caller.Profile.CredentialPrincipal = "helper"
	response, err := caller.Call(context.Background(), "PutObject", map[string]any{
		"Bucket": "bucket", "Key": "large.raw", "File": "/tmp/large.raw",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(runner.seenIDs, []string{"id-initial", "id-transfer-one"}) {
		t.Fatalf("broker credentials = %#v", runner.seenIDs)
	}
	if response["Bucket"] != "bucket" || factory.operations != 1 || factory.acquisitions != 0 {
		t.Fatalf("response=%#v factory operations=%d base acquisitions=%d", response, factory.operations, factory.acquisitions)
	}
	client := &http.Client{Timeout: 200 * time.Millisecond}
	if result, getErr := client.Get(runner.brokerURL); getErr == nil {
		_ = result.Body.Close()
		t.Fatal("credential broker remained reachable after transfer")
	}
	if _, statErr := os.Stat(runner.config); !os.IsNotExist(statErr) {
		t.Fatalf("credential broker configuration remained after transfer: %v", statErr)
	}
}

type operationRegionCredentialAcquirer struct {
	region string
}

func (a *operationRegionCredentialAcquirer) Acquire(ctx context.Context) (*credentialSnapshot, error) {
	a.region = credentialOperationRegion(ctx)
	return &credentialSnapshot{AccessKeyID: "id", AccessKeySecret: "secret", Type: "access_key"}, nil
}

func TestOSSUtilPassesOperationRegionToCredentialSource(t *testing.T) {
	runner := &fakeOSSUtilRunner{results: []ossUtilRunnerResult{
		{stdout: []byte("2.3.0\n")},
		{stdout: []byte("cp help\n")},
		{stdout: []byte("upload succeeded\n")},
	}}
	caller := newTestOSSUtilCaller(t, runner, "cn-hangzhou")
	acquirer := &operationRegionCredentialAcquirer{}
	caller.Profile.Acquirer = acquirer
	if _, err := caller.Call(context.Background(), "PutObject", map[string]any{
		"Bucket": "bucket", "Key": "object", "File": "/tmp/object",
	}); err != nil {
		t.Fatal(err)
	}
	if acquirer.region != "cn-hangzhou" {
		t.Fatalf("credential operation region = %q", acquirer.region)
	}
}

func TestOSSUtilDynamicCredentialRequiresLauncherProfileSupport(t *testing.T) {
	acquirer := &renewableCountingCredentialAcquirer{&countingCredentialAcquirer{snapshot: credentialSnapshot{
		AccessKeyID: "id", AccessKeySecret: "secret", SecurityToken: "sts", Type: "sts",
	}}}
	runner := &fakeOSSUtilRunner{results: []ossUtilRunnerResult{
		{stdout: []byte("2.3.0\n")},
		{stdout: []byte("cp help\n")},
		{stderr: []byte("unsupported profile"), err: &exec.Error{Name: "aliyun", Err: exec.ErrNotFound}},
	}}
	caller := newTestOSSUtilCaller(t, runner, "cn-hangzhou")
	caller.Profile.Acquirer = acquirer
	caller.Profile.Mode = credentialModeExternal
	_, err := caller.Call(context.Background(), "PutObject", map[string]any{
		"Bucket": "bucket", "Key": "large.raw", "File": "/tmp/large.raw",
	})
	if appErrorCode(err) != "OSSUtilUnavailable" || len(runner.calls) != 3 {
		t.Fatalf("launcher preflight error=%v calls=%#v", err, runner.calls)
	}
	configPath := ""
	for i := 0; i+1 < len(runner.calls[2].args); i++ {
		if runner.calls[2].args[i] == "--config-path" {
			configPath = runner.calls[2].args[i+1]
		}
	}
	if configPath == "" {
		t.Fatal("launcher preflight did not receive broker config")
	}
	if _, statErr := os.Stat(configPath); !os.IsNotExist(statErr) {
		t.Fatalf("broker config remained after preflight failure: %v", statErr)
	}
}

func TestOSSUtilLauncherPreflightRedactsBrokerCapabilityURL(t *testing.T) {
	acquirer := &renewableCountingCredentialAcquirer{&countingCredentialAcquirer{snapshot: credentialSnapshot{
		AccessKeyID: "id", AccessKeySecret: "secret", SecurityToken: "sts", Type: "sts",
	}}}
	runner := &brokerLeakingPreflightRunner{}
	caller := newTestOSSUtilCaller(t, runner, "cn-hangzhou")
	caller.Profile.Acquirer = acquirer
	caller.Profile.Mode = credentialModeExternal
	_, err := caller.Call(context.Background(), "PutObject", map[string]any{
		"Bucket": "bucket", "Key": "large.raw", "File": "/tmp/large.raw",
	})
	if err == nil || runner.brokerURL == "" {
		t.Fatalf("preflight error=%v broker=%q", err, runner.brokerURL)
	}
	var appErr *ecerrors.AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("preflight error type = %T", err)
	}
	payload := appErr.Payload()
	if strings.Contains(payload.Detail, runner.brokerURL) || !strings.Contains(payload.Detail, "<credential-source>") {
		t.Fatalf("preflight payload did not redact broker capability: %#v", payload)
	}
}

func TestOSSUtilOperationTelemetryRedactsBrokerCapabilityURL(t *testing.T) {
	for _, brokerID := range []bool{false, true} {
		t.Run(fmt.Sprintf("broker URL as ID=%t", brokerID), func(t *testing.T) {
			acquirer := &renewableCountingCredentialAcquirer{&countingCredentialAcquirer{snapshot: credentialSnapshot{
				AccessKeyID: "id", AccessKeySecret: "secret", SecurityToken: "sts", Type: "sts",
			}}}
			runner := &brokerLeakingPreflightRunner{failOperation: true, requestID: "req-broker", brokerID: brokerID}
			caller := newTestOSSUtilCaller(t, runner, "cn-hangzhou")
			caller.Profile.Acquirer = acquirer
			caller.Profile.Mode = credentialModeExternal
			exporter := tracetest.NewInMemoryExporter()
			ctx, session := telemetry.Start(telemetry.WithExporterForTest(context.Background(), exporter), telemetry.Options{
				Enabled: true, Surface: "public", ConfigPath: filepath.Join(t.TempDir(), "config.json"),
			})
			session.RegisterIdentity("test-broker", func(context.Context) (telemetry.Identity, error) {
				return telemetry.Identity{Hash: "test-hash", Type: "AssumedRoleUser"}, nil
			})
			_, err := caller.Call(ctx, "PutObject", map[string]any{
				"Bucket": "bucket", "Key": "object", "File": "/tmp/object",
			})
			if appErrorCode(err) != "CloudAPIError" || runner.brokerURL == "" || runner.calls != 4 {
				t.Fatalf("operation error=%v broker=%q calls=%d", err, runner.brokerURL, runner.calls)
			}
			session.Finish("ecctl call oss PutObject", 1)
			spans := exporter.GetSpans()
			apiSpans := 0
			for _, span := range spans {
				if span.Name != "ecctl.cloud.api.request" {
					continue
				}
				apiSpans++
				attrs := testSpanAttributes(span.Attributes)
				if attrs["ecctl.cloud.outcome"] != "error" {
					t.Fatalf("OSS API attributes = %#v", attrs)
				}
				if requestID, present := attrs["ecctl.cloud.request_id"]; (!brokerID && requestID != "req-broker") || (brokerID && present) {
					t.Fatalf("OSS RequestId = %#v, brokerID=%v", requestID, brokerID)
				}
			}
			if apiSpans != 1 {
				t.Fatalf("OSS API span count = %d, want 1", apiSpans)
			}
			if strings.Contains(fmt.Sprintf("%#v", spans), runner.brokerURL) {
				t.Fatal("telemetry contains broker capability URL")
			}
		})
	}
}

func TestWithoutEnvironmentKeysIsCaseInsensitiveOnWindows(t *testing.T) {
	env := []string{
		"Path=C:\\Windows", "Alibaba_Cloud_Access_Key_Id=ambient", "oss_access_key_secret=ambient",
		"aLiBaBa_CLoUd_Ignore_Profile=TRUE", "KEEP=value",
	}
	cleaned := withoutEnvironmentKeysForOS(env, "windows", ossUtilIdentityEnvironmentKeys...)
	if len(cleaned) != 2 || cleaned[0] != "Path=C:\\Windows" || cleaned[1] != "KEEP=value" {
		t.Fatalf("Windows environment scrub = %#v", cleaned)
	}
}

func TestOSSUtilRejectsExpiredStaticSTSBeforeTransfer(t *testing.T) {
	runner := &fakeOSSUtilRunner{results: []ossUtilRunnerResult{
		{stdout: []byte("2.3.0\n")},
		{stdout: []byte("cp help\n")},
		{stdout: []byte("upload succeeded\n")},
	}}
	caller := newTestOSSUtilCaller(t, runner, "cn-hangzhou")
	caller.Profile.Mode = credentialModeStsToken
	caller.Profile.Acquirer = &staticCredentialAcquirer{snapshot: credentialSnapshot{
		AccessKeyID: "id", AccessKeySecret: "secret", SecurityToken: "sts", Type: "sts",
		ExpiresAt: time.Now().Add(-time.Minute),
	}}
	_, err := caller.Call(context.Background(), "PutObject", map[string]any{
		"Bucket": "bucket", "Key": "large.raw", "File": "/tmp/large.raw",
	})
	if appErrorCode(err) != "CredentialLeaseExpired" {
		t.Fatalf("expired static STS error = %v", err)
	}
	if len(runner.calls) != 2 {
		t.Fatalf("final OSS transfer ran with expired STS: %#v", runner.calls)
	}
}

func TestOSSUtilCallerRejectsUnsupportedRequestAndPassthrough(t *testing.T) {
	caller := newTestOSSUtilCaller(t, &fakeOSSUtilRunner{}, "cn-hangzhou")
	if _, _, err := caller.commandArgs("PutBucket", map[string]any{"Bucket": "bucket", "DryRun": true}, nil); appErrorCode(err) != "UnsupportedOSSParameter" {
		t.Fatalf("DryRun error = %v", err)
	}
	for _, passthrough := range [][]string{
		{"--dryrun"},
		{"--access-key-id", "other-ak"},
		{"--config-path", "/tmp/config"},
		{"--output", "yaml"},
		{"--waiter", "expr"},
		{"--skip-secure-verify"},
	} {
		if _, _, err := caller.commandArgs("ListBuckets", nil, passthrough); appErrorCode(err) != "UnsupportedOSSParameter" {
			t.Fatalf("passthrough %#v error = %v", passthrough, err)
		}
	}
}

func TestOSSUtilCallerRequiresObjectIdentifiers(t *testing.T) {
	caller := newTestOSSUtilCaller(t, &fakeOSSUtilRunner{}, "cn-hangzhou")
	if _, _, err := caller.commandArgs("GetBucketInfo", nil, nil); appErrorCode(err) != "MissingParameter" {
		t.Fatalf("missing Bucket error = %v", err)
	}
	if _, _, err := caller.commandArgs("DeleteObject", map[string]any{"Bucket": "bucket"}, nil); appErrorCode(err) != "MissingParameter" {
		t.Fatalf("missing Key error = %v", err)
	}
	if _, _, err := caller.commandArgs("GetObject", map[string]any{"Bucket": "bucket", "Key": "object"}, nil); appErrorCode(err) != "MissingParameter" {
		t.Fatalf("missing download File error = %v", err)
	}
}

func TestOSSUtilCallerMapsEveryOperation(t *testing.T) {
	caller := newTestOSSUtilCaller(t, &fakeOSSUtilRunner{}, "cn-hangzhou")
	tests := []struct {
		operation string
		request   map[string]any
		want      []string
	}{
		{operation: "PutBucket", request: map[string]any{"Bucket": "bucket"}, want: []string{"--auto-plugin-install", "false", "ossutil", "api", "put-bucket", "--bucket", "bucket"}},
		{operation: "GetBucketInfo", request: map[string]any{"Bucket": "bucket"}, want: []string{"--auto-plugin-install", "false", "ossutil", "api", "get-bucket-info", "--bucket", "bucket"}},
		{operation: "GetBucketAcl", request: map[string]any{"Bucket": "bucket"}, want: []string{"--auto-plugin-install", "false", "ossutil", "api", "get-bucket-acl", "--bucket", "bucket"}},
		{operation: "ListBuckets", request: map[string]any{
			"Prefix": "pre", "Marker": "mark", "MaxKeys": 10, "ResourceGroupId": "rg-1",
			"TagKey": "key", "TagValue": "value", "Tagging": `"key":"value"`,
		}, want: []string{
			"--auto-plugin-install", "false", "ossutil", "api", "list-buckets", "--prefix", "pre", "--marker", "mark", "--max-keys", "10",
			"--resource-group-id", "rg-1", "--tag-key", "key", "--tag-value", "value", "--tagging", `"key":"value"`,
		}},
		{operation: "DeleteBucket", request: map[string]any{"Bucket": "bucket"}, want: []string{"--auto-plugin-install", "false", "ossutil", "api", "delete-bucket", "--bucket", "bucket"}},
		{operation: "ListObjects", request: map[string]any{
			"Bucket": "bucket", "ContinuationToken": "token", "Delimiter": "/", "EncodingType": "url",
			"FetchOwner": true, "MaxKeys": 10, "Prefix": "pre", "StartAfter": "start",
		}, want: []string{
			"--auto-plugin-install", "false", "ossutil", "api", "list-objects-v2", "--bucket", "bucket",
			"--continuation-token", "token", "--delimiter", "/", "--encoding-type", "url", "--fetch-owner",
			"--max-keys", "10", "--prefix", "pre", "--start-after", "start",
		}},
		{operation: "ListObjectVersions", request: map[string]any{
			"Bucket": "bucket", "Delimiter": "/", "EncodingType": "url", "KeyMarker": "mark",
			"MaxKeys": 1, "Prefix": "pre", "VersionIdMarker": "version-mark",
		}, want: []string{
			"--auto-plugin-install", "false", "ossutil", "api", "list-object-versions", "--bucket", "bucket",
			"--delimiter", "/", "--encoding-type", "url", "--key-marker", "mark", "--max-keys", "1",
			"--prefix", "pre", "--version-id-marker", "version-mark",
		}},
		{operation: "ListMultipartUploads", request: map[string]any{
			"Bucket": "bucket", "Delimiter": "/", "EncodingType": "url", "KeyMarker": "mark",
			"MaxUploads": 1, "Prefix": "pre", "UploadIdMarker": "upload-mark",
		}, want: []string{
			"--auto-plugin-install", "false", "ossutil", "api", "list-multipart-uploads", "--bucket", "bucket",
			"--delimiter", "/", "--encoding-type", "url", "--key-marker", "mark", "--max-uploads", "1",
			"--prefix", "pre", "--upload-id-marker", "upload-mark",
		}},
		{operation: "DeleteObject", request: map[string]any{
			"Bucket": "bucket", "Key": "dir/object.txt", "VersionId": "version-1", "BypassGovernanceRetention": true,
		}, want: []string{
			"--auto-plugin-install", "false", "ossutil", "api", "delete-object", "--bucket", "bucket",
			"--key", "dir/object.txt", "--version-id", "version-1", "--bypass-governance-retention",
		}},
		{operation: "GetObject", request: map[string]any{
			"Bucket": "bucket", "Key": "dir/export.raw.tar.gz", "File": "/tmp/export.raw.tar.gz",
		}, want: []string{
			"--auto-plugin-install", "false", "ossutil", "cp", "oss://bucket/dir/export.raw.tar.gz", "/tmp/export.raw.tar.gz", "--no-progress",
		}},
		{operation: "PutObject", request: map[string]any{
			"Bucket": "bucket", "Key": "dir/import.raw", "File": "/tmp/import.raw",
		}, want: []string{
			"--auto-plugin-install", "false", "ossutil", "cp", "/tmp/import.raw", "oss://bucket/dir/import.raw", "--no-progress",
		}},
	}
	for _, tt := range tests {
		t.Run(tt.operation, func(t *testing.T) {
			args, _, err := caller.commandArgs(tt.operation, tt.request, nil)
			if err != nil {
				t.Fatalf("commandArgs: %v", err)
			}
			want := append(append([]string(nil), tt.want...), "--region", "cn-hangzhou")
			if tt.operation != "GetObject" && tt.operation != "PutObject" {
				want = append(want, "--output-format", "json")
			}
			if !reflect.DeepEqual(args, want) {
				t.Fatalf("args = %#v, want %#v", args, want)
			}
		})
	}
}

func TestOSSUtilCallerReturnsStructuredTransferResult(t *testing.T) {
	runner := &fakeOSSUtilRunner{results: []ossUtilRunnerResult{
		{stdout: []byte("2.3.0\n")},
		{stdout: []byte("cp help\n")},
		{stdout: []byte("download succeeded\n")},
	}}
	caller := newTestOSSUtilCaller(t, runner, "cn-hangzhou")
	response, err := caller.Call(context.Background(), "GetObject", map[string]any{
		"Bucket": "bucket", "Key": "export.raw.tar.gz", "File": "/tmp/export.raw.tar.gz",
	})
	if err != nil {
		t.Fatalf("GetObject: %v", err)
	}
	want := map[string]any{"Bucket": "bucket", "Key": "export.raw.tar.gz", "File": "/tmp/export.raw.tar.gz"}
	if !reflect.DeepEqual(response, want) {
		t.Fatalf("GetObject response = %#v, want %#v", response, want)
	}
	if got := runner.calls[1].args; !reflect.DeepEqual(got, []string{"cp", "--help"}) {
		t.Fatalf("transfer help args = %#v", got)
	}
}

func TestOSSUtilCallerForwardsTransferParallelism(t *testing.T) {
	caller := newTestOSSUtilCaller(t, &fakeOSSUtilRunner{}, "cn-hangzhou")
	args, _, err := caller.commandArgs("PutObject", map[string]any{
		"Bucket": "bucket", "Key": "import.qcow2", "File": "/tmp/import.qcow2",
	}, []string{"--parallel", "16", "--part-size", "64Mi"})
	if err != nil {
		t.Fatalf("commandArgs: %v", err)
	}
	wantSuffix := []string{"--parallel", "16", "--part-size", "64Mi", "--region", "cn-hangzhou"}
	if !reflect.DeepEqual(args[len(args)-len(wantSuffix):], wantSuffix) {
		t.Fatalf("args suffix = %#v, want %#v", args, wantSuffix)
	}
	if _, _, err := caller.commandArgs("ListObjects", map[string]any{"Bucket": "bucket"}, []string{"--parallel", "16"}); appErrorCode(err) != "UnsupportedOSSParameter" {
		t.Fatalf("non-transfer parallel error = %v", err)
	}
}

func TestOSSUtilCallerRequiresExplicitForceForTransfers(t *testing.T) {
	caller := newTestOSSUtilCaller(t, &fakeOSSUtilRunner{}, "cn-hangzhou")
	for _, operation := range []string{"GetObject", "PutObject"} {
		t.Run(operation, func(t *testing.T) {
			base := map[string]any{"Bucket": "bucket", "Key": "object", "File": "/tmp/object"}
			args, _, err := caller.commandArgs(operation, base, nil)
			if err != nil {
				t.Fatalf("default commandArgs: %v", err)
			}
			if slices.Contains(args, "--force") {
				t.Fatalf("default args contain --force: %#v", args)
			}

			forced := map[string]any{"Bucket": "bucket", "Key": "object", "File": "/tmp/object", "Force": true}
			args, _, err = caller.commandArgs(operation, forced, nil)
			if err != nil {
				t.Fatalf("forced commandArgs: %v", err)
			}
			if !slices.Contains(args, "--force") {
				t.Fatalf("forced args missing --force: %#v", args)
			}

			unforced := map[string]any{"Bucket": "bucket", "Key": "object", "File": "/tmp/object", "Force": false}
			args, _, err = caller.commandArgs(operation, unforced, nil)
			if err != nil {
				t.Fatalf("false Force commandArgs: %v", err)
			}
			if slices.Contains(args, "--force") {
				t.Fatalf("false Force args contain --force: %#v", args)
			}

			invalid := map[string]any{"Bucket": "bucket", "Key": "object", "File": "/tmp/object", "Force": "true"}
			if _, _, err := caller.commandArgs(operation, invalid, nil); appErrorCode(err) != "InvalidParameter" {
				t.Fatalf("string Force error = %v", err)
			}
		})
	}
}

func TestOSSUtilCallerMapsBooleanParametersAsSwitches(t *testing.T) {
	caller := newTestOSSUtilCaller(t, &fakeOSSUtilRunner{}, "cn-hangzhou")
	tests := []struct {
		operation string
		request   map[string]any
		flag      string
	}{
		{operation: "ListObjects", request: map[string]any{"Bucket": "bucket", "FetchOwner": false}, flag: "--fetch-owner"},
		{operation: "DeleteObject", request: map[string]any{"Bucket": "bucket", "Key": "object", "BypassGovernanceRetention": false}, flag: "--bypass-governance-retention"},
	}
	for _, tt := range tests {
		t.Run(tt.operation, func(t *testing.T) {
			args, _, err := caller.commandArgs(tt.operation, tt.request, nil)
			if err != nil {
				t.Fatalf("commandArgs: %v", err)
			}
			if strings.Contains(strings.Join(args, " "), tt.flag) {
				t.Fatalf("false boolean emitted %s: %#v", tt.flag, args)
			}
		})
	}
	if _, _, err := caller.commandArgs("ListObjects", map[string]any{"Bucket": "bucket", "FetchOwner": "true"}, nil); appErrorCode(err) != "InvalidParameter" {
		t.Fatalf("string FetchOwner error = %v", err)
	}
}

func TestOSSUtilCallerAcceptsEmptyDeleteObjectResponse(t *testing.T) {
	runner := &fakeOSSUtilRunner{results: []ossUtilRunnerResult{
		{stdout: []byte("2.3.0\n")},
		{stdout: []byte("DeleteObject help\n")},
		{},
	}}
	caller := newTestOSSUtilCaller(t, runner, "cn-hangzhou")
	response, err := caller.Call(context.Background(), "DeleteObject", map[string]any{
		"Bucket": "bucket",
		"Key":    "object",
	})
	if err != nil {
		t.Fatalf("DeleteObject: %v", err)
	}
	if len(response) != 0 {
		t.Fatalf("DeleteObject response = %#v, want empty object", response)
	}
}

func TestOSSUtilCallerRequiresVersion2(t *testing.T) {
	tests := []struct {
		name   string
		result ossUtilRunnerResult
		code   string
	}{
		{name: "version 1", result: ossUtilRunnerResult{stdout: []byte("1.7.19")}, code: "OSSUtilVersionUnsupported"},
		{name: "version 3", result: ossUtilRunnerResult{stdout: []byte("3.0.0")}, code: "OSSUtilVersionUnsupported"},
		{name: "unparseable", result: ossUtilRunnerResult{stdout: []byte("unknown")}, code: "OSSUtilVersionUnsupported"},
		{name: "missing executable", result: ossUtilRunnerResult{err: &exec.Error{Name: "aliyun", Err: exec.ErrNotFound}}, code: "OSSUtilUnavailable"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runner := &fakeOSSUtilRunner{results: []ossUtilRunnerResult{tt.result}}
			caller := newTestOSSUtilCaller(t, runner, "cn-hangzhou")
			var err error
			_, err = caller.Call(context.Background(), "ListBuckets", nil)
			if got := appErrorCode(err); got != tt.code {
				t.Fatalf("error code = %q, want %q; err=%v", got, tt.code, err)
			}
		})
	}
}

func TestDecodeOSSUtilResponseIsStrict(t *testing.T) {
	tests := []struct {
		name       string
		stdout     string
		allowEmpty bool
		wantCode   string
	}{
		{name: "object with elapsed", stdout: "{\"ok\":true}\n0.001(s) elapsed\n"},
		{name: "empty mutation", allowEmpty: true},
		{name: "empty query", wantCode: "InvalidOSSUtilOutput"},
		{name: "plain text", stdout: "success", wantCode: "InvalidOSSUtilOutput"},
		{name: "multiple json", stdout: "{}\n{}", wantCode: "InvalidOSSUtilOutput"},
		{name: "json plus unknown trailer", stdout: "{}\ndone", wantCode: "InvalidOSSUtilOutput"},
		{name: "array", stdout: "[]", wantCode: "InvalidOSSUtilOutput"},
		{name: "scalar", stdout: "true", wantCode: "InvalidOSSUtilOutput"},
		{name: "null", stdout: "null", wantCode: "InvalidOSSUtilOutput"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response, err := decodeOSSUtilResponse([]byte(tt.stdout), tt.allowEmpty)
			if got := appErrorCode(err); got != tt.wantCode {
				t.Fatalf("error code = %q, want %q; response=%#v err=%v", got, tt.wantCode, response, err)
			}
		})
	}
}

func TestOSSUtilCallerClassifiesBucketErrors(t *testing.T) {
	tests := []struct {
		name     string
		stderr   string
		wantCode string
		wantExit int
	}{
		{name: "missing", stderr: "Error Code: NoSuchBucket\nError Message: The specified bucket does not exist.\nRequest ID: req-missing", wantCode: "NotFound", wantExit: 4},
		{name: "not empty", stderr: "Error Code: BucketNotEmpty\nError Message: The bucket has objects.\nRequest ID: req-dependency", wantCode: "DependencyViolation", wantExit: 2},
		{name: "access denied", stderr: "Error Code: AccessDenied\nError Message: Access denied.\nRequest ID: req-denied", wantCode: "CloudAPIError", wantExit: 2},
		{name: "missing ossutil 2.4.1 trailing period", stderr: "Error Code: NoSuchBucket.\nError Message: The specified bucket does not exist.\nRequest Id: req-missing-241", wantCode: "NotFound", wantExit: 4},
		{name: "not empty ossutil 2.4.1 trailing period", stderr: "Error Code: BucketNotEmpty.\nError Message: The bucket has objects.\nRequest Id: req-dependency-241", wantCode: "DependencyViolation", wantExit: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			runner := &fakeOSSUtilRunner{results: []ossUtilRunnerResult{
				{stdout: []byte("2.3.0")},
				{stdout: []byte("GetBucketAcl help")},
				{stderr: []byte(tt.stderr), err: errors.New("exit status 1")},
			}}
			caller := newTestOSSUtilCaller(t, runner, "cn-hangzhou")
			var err error
			_, err = caller.Call(context.Background(), "GetBucketAcl", map[string]any{"Bucket": "missing-bucket"})
			var appErr *ecerrors.AppError
			if !errors.As(err, &appErr) {
				t.Fatalf("error = %T %v", err, err)
			}
			if appErr.Payload().Code != tt.wantCode || appErr.ExitCode() != tt.wantExit {
				t.Fatalf("error payload = %#v exit=%d, want code=%s exit=%d", appErr.Payload(), appErr.ExitCode(), tt.wantCode, tt.wantExit)
			}
			if tt.wantCode == "NotFound" && appErr.Payload().Message != "missing-bucket not found" {
				t.Fatalf("not-found message = %q", appErr.Payload().Message)
			}
		})
	}
}

func TestOSSUtilListObjectsPreservesProviderBucketAbsence(t *testing.T) {
	stderrVariants := []struct {
		name   string
		stderr string
	}{
		{name: "legacy format", stderr: "Error Code: NoSuchBucket\nError Message: The specified bucket does not exist.\nRequest ID: req-absent"},
		{name: "ossutil 2.4.1 trailing period", stderr: "Error Code: NoSuchBucket.\nError Message: The specified bucket does not exist.\nRequest Id: req-absent-241"},
	}
	for _, variant := range stderrVariants {
		t.Run(variant.name, func(t *testing.T) {
			runner := &fakeOSSUtilRunner{results: []ossUtilRunnerResult{
				{stdout: []byte("2.3.0")},
				{stdout: []byte("ListObjects help")},
				{stderr: []byte(variant.stderr), err: errors.New("exit status 1")},
			}}
			caller := newTestOSSUtilCaller(t, runner, "cn-hangzhou")
			_, err := caller.Call(context.Background(), "ListObjects", map[string]any{"Bucket": "absent-bucket", "MaxKeys": 1})
			var appErr *ecerrors.AppError
			if !errors.As(err, &appErr) || appErr.ExitCode() != 4 {
				t.Fatalf("ListObjects absence error = %v", err)
			}
			actions := appErr.Actions()
			if len(actions) != 1 || actions[0].ActionName != "ListObjects" || actions[0].Code != "NoSuchBucket" || actions[0].ProviderVerified {
				t.Fatalf("ossutil diagnostic action must remain unverified: %+v", actions)
			}
		})
	}
}

func TestOSSUtilCallerValidatesLocallyBeforeRunner(t *testing.T) {
	runner := &fakeOSSUtilRunner{}
	caller := newTestOSSUtilCaller(t, runner, "cn-hangzhou")
	resolved := false
	caller.resolveRuntime = func(func(string) string) (string, error) {
		resolved = true
		return "/test/ossutil", nil
	}
	_, err := caller.Call(context.Background(), "PutBucket", map[string]any{"DryRun": true})
	if appErrorCode(err) != "UnsupportedOSSParameter" {
		t.Fatalf("local validation error = %v", err)
	}
	if resolved || len(runner.calls) != 0 {
		t.Fatalf("runtime work occurred before local validation: resolved=%v calls=%#v", resolved, runner.calls)
	}
}

func TestOSSUtilCallerRequiresValidRegionAtConstruction(t *testing.T) {
	configPath := filepath.Join(t.TempDir(), "config.json")
	raw := `{"current":"prod","profiles":[{"name":"prod","access_key_id":"test-ak","access_key_secret":"test-secret"}]}`
	if err := os.WriteFile(configPath, []byte(raw), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	if _, err := newOSSUtilCaller("prod", configPath, ecconfig.ResolvedRegion{}, ossUtilTestGetenv(t), &fakeOSSUtilRunner{}); appErrorCode(err) != "MissingRegion" {
		t.Fatalf("missing region error = %v", err)
	}
	if _, err := newOSSUtilCaller("prod", configPath, ecconfig.ResolvedRegion{Value: "not-a-real-region", Source: ecconfig.RegionSourceExplicit}, ossUtilTestGetenv(t), &fakeOSSUtilRunner{}); appErrorCode(err) != "InvalidRegion" {
		t.Fatalf("invalid region error = %v", err)
	}
}

func TestOSSUtilCallerReportsUnavailableOperationAsClientError(t *testing.T) {
	runner := &fakeOSSUtilRunner{results: []ossUtilRunnerResult{
		{stdout: []byte("2.3.0")},
		{stderr: []byte("unknown command get-bucket-info"), err: errors.New("exit status 1")},
	}}
	caller := newTestOSSUtilCaller(t, runner, "cn-hangzhou")
	_, err := caller.Call(context.Background(), "GetBucketInfo", map[string]any{"Bucket": "bucket"})
	var appErr *ecerrors.AppError
	if !errors.As(err, &appErr) || appErr.Payload().Code != "OSSUtilAPIUnavailable" || appErr.ExitCode() != 1 {
		t.Fatalf("API unavailable error = %T %v", err, err)
	}
	if len(runner.calls) != 2 {
		t.Fatalf("launcher should not run after unavailable API: %#v", runner.calls)
	}
}

func TestResolveInstalledOSSUtilRuntime(t *testing.T) {
	home := t.TempDir()
	path := filepath.Join(home, ".aliyun", "ossutil")
	if runtime.GOOS == "windows" {
		path += ".exe"
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir runtime dir: %v", err)
	}
	if err := os.WriteFile(path, []byte("runtime"), 0o755); err != nil {
		t.Fatalf("write runtime: %v", err)
	}
	resolved, err := resolveInstalledOSSUtilRuntime(func(name string) string {
		if name == "HOME" {
			return home
		}
		return ""
	})
	if err != nil || resolved != path {
		t.Fatalf("resolved runtime = %q, %v; want %q", resolved, err, path)
	}
	if _, err := resolveInstalledOSSUtilRuntime(func(string) string { return t.TempDir() }); appErrorCode(err) != "OSSUtilUnavailable" {
		t.Fatalf("missing runtime error = %v", err)
	}
}

func writeOSSUtilTestConfig(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.json")
	raw := `{"current":"prod","profiles":[{"name":"prod","region_id":"cn-hangzhou","access_key_id":"test-ak","access_key_secret":"test-secret","sts_token":"test-token"}]}`
	if err := os.WriteFile(path, []byte(raw), 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}
	return path
}

func newTestOSSUtilCaller(t *testing.T, runner CLICommandRunner, region string) *OSSUtilCaller {
	t.Helper()
	resolvedRegion := ecconfig.ResolvedRegion{}
	if region != "" {
		resolvedRegion = ecconfig.ResolvedRegion{Value: region, Source: ecconfig.RegionSourceExplicit}
	}
	caller, err := newOSSUtilCaller("prod", writeOSSUtilTestConfig(t), resolvedRegion, ossUtilTestGetenv(t), runner)
	if err != nil {
		t.Fatalf("newOSSUtilCaller: %v", err)
	}
	caller.resolveRuntime = func(func(string) string) (string, error) {
		return "/test/ossutil", nil
	}
	return caller
}

func ossUtilTestGetenv(t *testing.T) func(string) string {
	t.Helper()
	missingAliyunConfig := filepath.Join(t.TempDir(), "missing-aliyun-config.json")
	return func(name string) string {
		if name == "ECCTL_ALIYUN_CONFIG_PATH" {
			return missingAliyunConfig
		}
		return ""
	}
}

func environmentValue(env []string, name string) string {
	prefix := name + "="
	for _, item := range env {
		if strings.HasPrefix(item, prefix) {
			return strings.TrimPrefix(item, prefix)
		}
	}
	return ""
}

func environmentHasKey(env []string, name string) bool {
	prefix := name + "="
	for _, item := range env {
		if strings.HasPrefix(item, prefix) {
			return true
		}
	}
	return false
}

func appErrorCode(err error) string {
	if err == nil {
		return ""
	}
	var appErr *ecerrors.AppError
	if !errors.As(err, &appErr) {
		return ""
	}
	return appErr.Payload().Code
}

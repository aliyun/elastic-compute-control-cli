package acr

import (
	"context"
	stderrors "errors"
	"strings"
	"testing"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
)

type acrInstanceCleanupCaller struct {
	responses map[string]map[string]any
	errors    map[string]error
	calls     []string
	requests  []map[string]any
	accountID string
}

func (c *acrInstanceCleanupCaller) CallRaw(_ context.Context, operation string, request map[string]any) (map[string]any, error) {
	return c.CallProduct(context.Background(), "", operation, request)
}

func (c *acrInstanceCleanupCaller) CallProduct(_ context.Context, apiProduct, operation string, request map[string]any) (map[string]any, error) {
	c.calls = append(c.calls, apiProduct+":"+operation)
	c.requests = append(c.requests, request)
	if err := c.errors[operation]; err != nil {
		return nil, err
	}
	return c.responses[operation], nil
}

func (c *acrInstanceCleanupCaller) PinnedAccountID() string { return c.accountID }

func acrCleanupState(options []string) map[string]any {
	return map[string]any{
		"input": map[string]any{
			"id":            "cri-123",
			"delete_option": options,
		},
		"context": map[string]any{
			"region":   "cn-beijing",
			"lang":     "en",
			"order_id": "order-1",
		},
	}
}

func acrOwnedBucketInfo() map[string]any {
	return map[string]any{"Bucket": map[string]any{
		"Owner":    map[string]any{"ID": "1234567890"},
		"Location": "oss-cn-beijing",
	}}
}

func acrEmptyCleanupCaller() *acrInstanceCleanupCaller {
	return &acrInstanceCleanupCaller{
		accountID: "1234567890",
		errors:    map[string]error{},
		responses: map[string]map[string]any{
			"GetBucketInfo":        acrOwnedBucketInfo(),
			"ListObjects":          {},
			"ListObjectVersions":   {},
			"ListMultipartUploads": {},
			"DeleteBucket":         {},
		},
	}
}

func acrCleanupResult(t *testing.T, out map[string]any) map[string]any {
	t.Helper()
	results, ok := out["delete_option_results"].([]map[string]any)
	if !ok || len(results) != 1 {
		t.Fatalf("delete_option_results = %#v", out["delete_option_results"])
	}
	return results[0]
}

func TestACRInstanceCleanupDefaultOSSBucketCleaned(t *testing.T) {
	caller := acrEmptyCleanupCaller()
	out, err := cleanupACRInstanceDeleteOptions(context.Background(), caller, acrCleanupState([]string{"default-oss-bucket"}))
	if err != nil {
		t.Fatalf("cleanup error: %v", err)
	}
	result := acrCleanupResult(t, out)
	if result["option"] != "default-oss-bucket" || result["status"] != "cleaned" || result["bucket"] != "cri-123-registry" {
		t.Fatalf("result = %#v", result)
	}
	if _, ok := result["reason"]; ok {
		t.Fatalf("cleaned result must omit reason: %#v", result)
	}
	want := []string{"oss:GetBucketInfo", "oss:ListObjects", "oss:ListObjectVersions", "oss:ListMultipartUploads", "oss:DeleteBucket"}
	if len(caller.calls) != len(want) {
		t.Fatalf("calls = %#v", caller.calls)
	}
	for index, operation := range want {
		if caller.calls[index] != operation {
			t.Fatalf("calls = %#v, want %#v", caller.calls, want)
		}
	}
	if caller.requests[1]["MaxKeys"] != 1 || caller.requests[2]["MaxKeys"] != 1 || caller.requests[3]["MaxUploads"] != 1 {
		t.Fatalf("emptiness probes must request a single entry: %#v", caller.requests)
	}
}

func TestACRInstanceCleanupOwnershipEvidenceChain(t *testing.T) {
	cases := []struct {
		name      string
		mutate    func(*acrInstanceCleanupCaller)
		reason    string
		wantCalls int
	}{
		{
			name:      "no pinned account",
			mutate:    func(caller *acrInstanceCleanupCaller) { caller.accountID = "" },
			reason:    "bucket ownership cannot be verified from the pinned account and bucket info",
			wantCalls: 1,
		},
		{
			name: "foreign account",
			mutate: func(caller *acrInstanceCleanupCaller) {
				caller.responses["GetBucketInfo"] = map[string]any{"Bucket": map[string]any{
					"Owner": map[string]any{"ID": "9999"}, "Location": "oss-cn-beijing",
				}}
			},
			reason:    "bucket owner or region does not match the refunded instance's account and configured region",
			wantCalls: 1,
		},
		{
			name: "foreign region",
			mutate: func(caller *acrInstanceCleanupCaller) {
				caller.responses["GetBucketInfo"] = map[string]any{"Bucket": map[string]any{
					"Owner": map[string]any{"ID": "1234567890"}, "Location": "oss-cn-hangzhou",
				}}
			},
			reason:    "bucket owner or region does not match the refunded instance's account and configured region",
			wantCalls: 1,
		},
		{
			name: "missing owner evidence",
			mutate: func(caller *acrInstanceCleanupCaller) {
				caller.responses["GetBucketInfo"] = map[string]any{"Bucket": map[string]any{"Location": "oss-cn-beijing"}}
			},
			reason:    "bucket ownership cannot be verified from the pinned account and bucket info",
			wantCalls: 1,
		},
		{
			name: "bucket info access denied",
			mutate: func(caller *acrInstanceCleanupCaller) {
				caller.errors["GetBucketInfo"] = ecerrors.Service("CloudAPIError", "access denied", false,
					ecerrors.WithRawCause("AccessDenied", "access denied"), ecerrors.WithRequestID("req-info"))
			},
			reason:    "bucket ownership cannot be verified from the pinned account and bucket info",
			wantCalls: 1,
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			caller := acrEmptyCleanupCaller()
			testCase.mutate(caller)
			out, err := cleanupACRInstanceDeleteOptions(context.Background(), caller, acrCleanupState([]string{"default-oss-bucket"}))
			if err != nil {
				t.Fatalf("retained cleanup must not fail the command: %v", err)
			}
			result := acrCleanupResult(t, out)
			if result["status"] != "retained" || result["reason"] != testCase.reason {
				t.Fatalf("result = %#v, want retained with reason %q", result, testCase.reason)
			}
			if len(caller.calls) != testCase.wantCalls {
				t.Fatalf("calls = %#v, want %d calls", caller.calls, testCase.wantCalls)
			}
		})
	}
}

func TestACRInstanceCleanupBucketInfoWrapperShape(t *testing.T) {
	caller := acrEmptyCleanupCaller()
	caller.responses["GetBucketInfo"] = map[string]any{"BucketInfo": acrOwnedBucketInfo()}
	out, err := cleanupACRInstanceDeleteOptions(context.Background(), caller, acrCleanupState([]string{"default-oss-bucket"}))
	if err != nil {
		t.Fatalf("cleanup error: %v", err)
	}
	if result := acrCleanupResult(t, out); result["status"] != "cleaned" {
		t.Fatalf("result = %#v", result)
	}
}

func TestACRInstanceCleanupEmptinessRetains(t *testing.T) {
	cases := []struct {
		operation string
		response  map[string]any
		reason    string
	}{
		{"ListObjects", map[string]any{"Contents": map[string]any{"Key": "object"}, "KeyCount": "1"}, "bucket still contains objects"},
		{"ListObjects", map[string]any{"Contents": []any{map[string]any{"Key": "object"}}}, "bucket still contains objects"},
		{"ListObjects", map[string]any{"KeyCount": "1"}, "bucket still contains objects"},
		{"ListObjectVersions", map[string]any{"Version": map[string]any{"Key": "object"}}, "bucket still contains object versions"},
		{"ListObjectVersions", map[string]any{"DeleteMarker": []any{map[string]any{"Key": "object"}}}, "bucket still contains delete markers"},
		{"ListMultipartUploads", map[string]any{"Upload": map[string]any{"Key": "object"}}, "bucket still has pending multipart uploads"},
	}
	for _, testCase := range cases {
		t.Run(testCase.operation+"/"+testCase.reason, func(t *testing.T) {
			caller := acrEmptyCleanupCaller()
			caller.responses[testCase.operation] = testCase.response
			out, err := cleanupACRInstanceDeleteOptions(context.Background(), caller, acrCleanupState([]string{"default-oss-bucket"}))
			if err != nil {
				t.Fatalf("retained cleanup must not fail the command: %v", err)
			}
			result := acrCleanupResult(t, out)
			if result["status"] != "retained" || result["reason"] != testCase.reason {
				t.Fatalf("result = %#v", result)
			}
			for _, call := range caller.calls {
				if call == "oss:DeleteBucket" {
					t.Fatalf("non-empty bucket must not be deleted: %#v", caller.calls)
				}
			}
		})
	}
}

func TestACRInstanceCleanupNoSuchBucketIsCleaned(t *testing.T) {
	for _, operation := range []string{"GetBucketInfo", "ListObjects", "DeleteBucket"} {
		t.Run(operation, func(t *testing.T) {
			caller := acrEmptyCleanupCaller()
			caller.errors[operation] = ecerrors.NotFound("NotFound", "bucket not found",
				ecerrors.WithRawCause("NoSuchBucket", "The specified bucket does not exist."), ecerrors.WithRequestID("req-missing"))
			out, err := cleanupACRInstanceDeleteOptions(context.Background(), caller, acrCleanupState([]string{"default-oss-bucket"}))
			if err != nil {
				t.Fatalf("NoSuchBucket must be cleaned: %v", err)
			}
			if result := acrCleanupResult(t, out); result["status"] != "cleaned" {
				t.Fatalf("result = %#v", result)
			}
		})
	}
}

func TestACRInstanceCleanupServerBucketNotEmptyRetained(t *testing.T) {
	caller := acrEmptyCleanupCaller()
	caller.errors["DeleteBucket"] = ecerrors.Service("DependencyViolation", "bucket not empty", false,
		ecerrors.WithRawCause("BucketNotEmpty", "The bucket is not empty."), ecerrors.WithRequestID("req-notempty"))
	out, err := cleanupACRInstanceDeleteOptions(context.Background(), caller, acrCleanupState([]string{"default-oss-bucket"}))
	if err != nil {
		t.Fatalf("BucketNotEmpty must be retained: %v", err)
	}
	result := acrCleanupResult(t, out)
	if result["status"] != "retained" || result["reason"] != "OSS server reported the bucket is not empty" {
		t.Fatalf("result = %#v", result)
	}
}

func TestACRInstanceCleanupFailurePreservesRefund(t *testing.T) {
	caller := acrEmptyCleanupCaller()
	caller.errors["DeleteBucket"] = ecerrors.Service("CloudAPIError", "access denied", false,
		ecerrors.WithRawCause("AccessDenied", "You have no right to access this object."), ecerrors.WithRequestID("req-denied"))
	out, err := cleanupACRInstanceDeleteOptions(context.Background(), caller, acrCleanupState([]string{"default-oss-bucket"}))
	if err == nil {
		t.Fatalf("cleanup failure must fail the command")
	}
	var appErr *ecerrors.AppError
	if !stderrors.As(err, &appErr) || appErr.ExitCode() != 2 || appErr.Payload().Code != "DeleteOptionCleanupFailed" {
		t.Fatalf("error = %v, want DeleteOptionCleanupFailed exit 2", err)
	}
	detail := appErr.Payload().Detail
	for _, want := range []string{"id=cri-123", "order_id=order-1", "bucket=cri-123-registry", "AccessDenied"} {
		if !strings.Contains(detail, want) {
			t.Fatalf("detail %q missing %q", detail, want)
		}
	}
	result := acrCleanupResult(t, out)
	if result["status"] != "failed" || !strings.Contains(result["reason"].(string), "AccessDenied") {
		t.Fatalf("result = %#v", result)
	}
	actions := appErr.Actions()
	if len(actions) != 1 || actions[0].ActionName != "DeleteBucket" || actions[0].Code != "AccessDenied" || actions[0].RequestID != "req-denied" {
		t.Fatalf("actions = %#v", actions)
	}
}

func TestACRInstanceCleanupRuntimeUnavailableFailed(t *testing.T) {
	caller := acrEmptyCleanupCaller()
	caller.errors["GetBucketInfo"] = ecerrors.Client("OSSUtilUnavailable", "OSS call runtime is unavailable")
	out, err := cleanupACRInstanceDeleteOptions(context.Background(), caller, acrCleanupState([]string{"default-oss-bucket"}))
	if err == nil {
		t.Fatalf("missing runtime must fail cleanup")
	}
	result := acrCleanupResult(t, out)
	if result["status"] != "failed" {
		t.Fatalf("result = %#v", result)
	}
}

func TestACRInstanceCleanupUnknownOptionRejected(t *testing.T) {
	caller := acrEmptyCleanupCaller()
	_, err := cleanupACRInstanceDeleteOptions(context.Background(), caller, acrCleanupState([]string{"custom-bucket"}))
	if err == nil {
		t.Fatalf("unknown option must be rejected")
	}
	if len(caller.calls) != 0 {
		t.Fatalf("unknown option must not call cloud APIs: %#v", caller.calls)
	}
}

func TestACRInstanceCleanupNoOptionsNoop(t *testing.T) {
	caller := acrEmptyCleanupCaller()
	out, err := cleanupACRInstanceDeleteOptions(context.Background(), caller, acrCleanupState(nil))
	if err != nil || out != nil {
		t.Fatalf("out = %#v, err = %v", out, err)
	}
	if len(caller.calls) != 0 {
		t.Fatalf("calls = %#v", caller.calls)
	}
}

func TestACRInstanceCleanupLocalizedReason(t *testing.T) {
	caller := acrEmptyCleanupCaller()
	caller.responses["ListObjects"] = map[string]any{"KeyCount": "1"}
	state := acrCleanupState([]string{"default-oss-bucket"})
	state["context"].(map[string]any)["lang"] = "zh-CN"
	out, err := cleanupACRInstanceDeleteOptions(context.Background(), caller, state)
	if err != nil {
		t.Fatalf("cleanup error: %v", err)
	}
	result := acrCleanupResult(t, out)
	if result["reason"] != "桶内仍有对象" {
		t.Fatalf("reason = %#v", result["reason"])
	}
}

package acr

import (
	"context"
	stderrors "errors"
	"fmt"
	"strconv"
	"strings"

	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/i18n"
	spechooks "github.com/aliyun/elastic-compute-control-cli/specs"
)

func init() {
	spechooks.RegisterWorkflowOperation("acr", "instance", "delete_option_cleanup", cleanupACRInstanceDeleteOptions)
}

// cleanupACRInstanceDeleteOptions dispatches the repeatable --delete-option
// values after the refund waiter confirmed the instance is released. Refund
// and cleanup are reported separately: every requested option gets one
// delete_option_results entry, and a cloud-API cleanup failure fails the
// command (exit 2) while preserving the refund order and bucket in the error.
func cleanupACRInstanceDeleteOptions(ctx context.Context, caller spechooks.OperationCaller, state map[string]any) (map[string]any, error) {
	input, _ := state["input"].(map[string]any)
	execContext, _ := state["context"].(map[string]any)
	options := deleteOptionValues(input["delete_option"])
	if len(options) == 0 {
		return nil, nil
	}
	lang, _ := execContext["lang"].(string)
	if lang == "" {
		lang = "en"
	}
	localizer := i18n.NewLocalizer(lang)
	productCaller, ok := caller.(spechooks.ProductOperationCaller)
	if !ok {
		return nil, ecerrors.Client("UnsupportedProductRouting", "caller does not support per-product hook routing")
	}
	accountID := ""
	if provider, ok := caller.(spechooks.PinnedAccountProvider); ok {
		accountID = provider.PinnedAccountID()
	}
	region, _ := execContext["region"].(string)
	instanceID, _ := input["id"].(string)

	results := make([]map[string]any, 0, len(options))
	var failedActions []ecerrors.Action
	for _, option := range options {
		switch option {
		case "default-oss-bucket":
			result, actions := cleanupACRDefaultOSSBucket(ctx, productCaller, accountID, region, instanceID, localizer)
			results = append(results, result)
			failedActions = append(failedActions, actions...)
		default:
			return nil, ecerrors.Client("InvalidParameter", "--delete-option must be one of default-oss-bucket")
		}
	}
	out := map[string]any{"delete_option_results": results}
	if len(failedActions) == 0 {
		return out, nil
	}
	err := ecerrors.Service("DeleteOptionCleanupFailed", i18n.NewLocalizer("en").Message("DeleteOptionCleanupFailed"), false,
		ecerrors.WithDetail(deleteOptionFailureDetail(input, execContext, results)))
	return out, ecerrors.WithActions(err, failedActions)
}

// cleanupACRDefaultOSSBucket deletes the instance's default OSS bucket only
// when the conservative ownership evidence chain holds (name clue + pinned
// account + configured region) and the bucket is empty. Anything unverifiable
// or non-empty is retained with a reason; cloud-API failures are failed.
func cleanupACRDefaultOSSBucket(ctx context.Context, caller spechooks.ProductOperationCaller, accountID, region, instanceID string, localizer *i18n.Localizer) (map[string]any, []ecerrors.Action) {
	bucket := instanceID + "-registry"
	result := map[string]any{"option": "default-oss-bucket", "bucket": bucket}

	info, err := caller.CallProduct(ctx, "oss", "GetBucketInfo", map[string]any{"Bucket": bucket})
	if err != nil {
		switch {
		case deleteOptionOSSCode(err) == "NoSuchBucket":
			result["status"] = "cleaned"
		case deleteOptionClientError(err):
			result["status"] = "failed"
			result["reason"] = deleteOptionFailureReason(err)
			return result, []ecerrors.Action{ecerrors.ActionFromError("GetBucketInfo", err)}
		default:
			result["status"] = "retained"
			result["reason"] = localizer.Message("ACRDeleteOptionOwnershipUnverified")
		}
		return result, nil
	}
	ownerID, location := deleteOptionBucketOwnership(info)
	if accountID == "" || ownerID == "" || location == "" {
		result["status"] = "retained"
		result["reason"] = localizer.Message("ACRDeleteOptionOwnershipUnverified")
		return result, nil
	}
	if ownerID != accountID || location != "oss-"+region {
		result["status"] = "retained"
		result["reason"] = localizer.Message("ACRDeleteOptionOwnershipMismatch")
		return result, nil
	}

	emptinessProbes := []struct {
		operation string
		request   map[string]any
		nonEmpty  func(map[string]any) string
	}{
		{"ListObjects", map[string]any{"Bucket": bucket, "MaxKeys": 1}, func(response map[string]any) string {
			if deleteOptionHasEntries(response["Contents"]) || deleteOptionKeyCount(response["KeyCount"]) > 0 {
				return "ACRDeleteOptionObjectsPresent"
			}
			return ""
		}},
		{"ListObjectVersions", map[string]any{"Bucket": bucket, "MaxKeys": 1}, func(response map[string]any) string {
			if deleteOptionHasEntries(response["Version"]) {
				return "ACRDeleteOptionVersionsPresent"
			}
			if deleteOptionHasEntries(response["DeleteMarker"]) {
				return "ACRDeleteOptionDeleteMarkersPresent"
			}
			return ""
		}},
		{"ListMultipartUploads", map[string]any{"Bucket": bucket, "MaxUploads": 1}, func(response map[string]any) string {
			if deleteOptionHasEntries(response["Upload"]) {
				return "ACRDeleteOptionMultipartUploadsPresent"
			}
			return ""
		}},
	}
	for _, probe := range emptinessProbes {
		response, err := caller.CallProduct(ctx, "oss", probe.operation, probe.request)
		if err != nil {
			if deleteOptionOSSCode(err) == "NoSuchBucket" {
				result["status"] = "cleaned"
				return result, nil
			}
			result["status"] = "failed"
			result["reason"] = deleteOptionFailureReason(err)
			return result, []ecerrors.Action{ecerrors.ActionFromError(probe.operation, err)}
		}
		if reasonID := probe.nonEmpty(response); reasonID != "" {
			result["status"] = "retained"
			result["reason"] = localizer.Message(reasonID)
			return result, nil
		}
	}

	if _, err := caller.CallProduct(ctx, "oss", "DeleteBucket", map[string]any{"Bucket": bucket}); err != nil {
		switch deleteOptionOSSCode(err) {
		case "NoSuchBucket":
			result["status"] = "cleaned"
		case "BucketNotEmpty":
			result["status"] = "retained"
			result["reason"] = localizer.Message("ACRDeleteOptionBucketNotEmpty")
		default:
			result["status"] = "failed"
			result["reason"] = deleteOptionFailureReason(err)
			return result, []ecerrors.Action{ecerrors.ActionFromError("DeleteBucket", err)}
		}
		return result, nil
	}
	result["status"] = "cleaned"
	return result, nil
}

func deleteOptionValues(value any) []string {
	switch typed := value.(type) {
	case []string:
		return typed
	case []any:
		values := make([]string, 0, len(typed))
		for _, item := range typed {
			if str, ok := item.(string); ok {
				values = append(values, str)
			}
		}
		return values
	default:
		return nil
	}
}

// deleteOptionBucketOwnership reads Owner.ID and Location from GetBucketInfo,
// accepting both the flat Bucket shape and a BucketInfo wrapper.
func deleteOptionBucketOwnership(info map[string]any) (string, string) {
	bucket, _ := info["Bucket"].(map[string]any)
	if bucket == nil {
		if wrapper, ok := info["BucketInfo"].(map[string]any); ok {
			bucket, _ = wrapper["Bucket"].(map[string]any)
		}
	}
	if bucket == nil {
		return "", ""
	}
	owner, _ := bucket["Owner"].(map[string]any)
	ownerID, _ := owner["ID"].(string)
	location, _ := bucket["Location"].(string)
	return ownerID, location
}

func deleteOptionHasEntries(value any) bool {
	switch typed := value.(type) {
	case map[string]any:
		return len(typed) > 0
	case []any:
		return len(typed) > 0
	case []map[string]any:
		return len(typed) > 0
	default:
		return false
	}
}

func deleteOptionKeyCount(value any) int {
	switch typed := value.(type) {
	case int:
		return typed
	case int64:
		return int(typed)
	case float64:
		return int(typed)
	case string:
		count, _ := strconv.Atoi(typed)
		return count
	default:
		if stringer, ok := value.(fmt.Stringer); ok {
			count, _ := strconv.Atoi(stringer.String())
			return count
		}
		return 0
	}
}

// deleteOptionOSSCode extracts the raw OSS error code preserved by the caller
// (NoSuchBucket/BucketNotEmpty/AccessDenied/...) from a returned error.
func deleteOptionOSSCode(err error) string {
	if err == nil {
		return ""
	}
	return ecerrors.ActionFromError("", err).Code
}

// deleteOptionClientError reports client-side failures (missing ossutil
// runtime, unsupported routing, credential resolution) that must be failed
// rather than treated as unverifiable ownership.
func deleteOptionClientError(err error) bool {
	var appErr *ecerrors.AppError
	if !stderrors.As(err, &appErr) {
		return false
	}
	return appErr.Payload().Kind == string(ecerrors.CategoryClient)
}

func deleteOptionFailureReason(err error) string {
	action := ecerrors.ActionFromError("", err)
	if action.Code != "" && action.Message != "" {
		return action.Code + ": " + action.Message
	}
	if action.Message != "" {
		return action.Message
	}
	return err.Error()
}

// deleteOptionFailureDetail preserves the refund identity and every failed
// option's bucket and reason so the bucket can be cleaned up separately.
func deleteOptionFailureDetail(input, execContext map[string]any, results []map[string]any) string {
	instanceID := fmt.Sprint(input["id"])
	orderID := fmt.Sprint(execContext["order_id"])
	parts := make([]string, 0, len(results))
	for _, result := range results {
		if result["status"] != "failed" {
			continue
		}
		parts = append(parts, fmt.Sprintf("bucket=%v; reason=%v", result["bucket"], result["reason"]))
	}
	detail := "id=" + instanceID + "; order_id=" + orderID
	if len(parts) > 0 {
		detail += "; " + strings.Join(parts, " | ")
	}
	return detail
}

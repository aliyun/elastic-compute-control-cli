package runner

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/aliyun/elastic-compute-control-cli/e2e/internal/report"
)

// The residual cleanup-plan is executed by the live Agent, not by repo code.
// This simulation models its delete-time decision against the production
// evidence structs and fake OSS readbacks, proving that any missing, expired,
// conflicting or unreadable evidence yields zero deletes (design items 6 and
// 13-16, counter-examples 2-6 and 9-12). It is a test-local procedure: it never
// reuses a pre-wait conclusion and re-verifies the current target each dispatch.
type residualReadback struct {
	err          error
	name         string
	ownerID      string
	location     string
	creationDate string
}

type residualConfirmation struct {
	runID, instanceID, bucket, region, pinnedCreationDate, dispatchID string
}

type residualObjectProof struct {
	listErr      error
	repoKeys     []string
	runNSRepo    string
	blobDigests  []string
	runDigests   map[string]bool
	versionTimes []time.Time
	uploadKeys   []string
	windowStart  time.Time
	readAt       time.Time
}

func residualDeleteAllowed(anchor *report.SubscriptionBucketAnchor, baseline *report.SubscriptionBucketBaseline, info residualReadback, confirm residualConfirmation, dispatchID string, proof residualObjectProof) (bool, string) {
	if anchor == nil || anchor.PinnedCreationDate == "" {
		return false, "anchor creation pin is missing"
	}
	if baseline == nil || !baseline.Complete {
		return false, "pre-create baseline is incomplete"
	}
	if confirm.runID != anchor.RunID || confirm.instanceID != anchor.InstanceID || confirm.bucket != anchor.Bucket ||
		confirm.region != anchor.Region || confirm.pinnedCreationDate != anchor.PinnedCreationDate || confirm.dispatchID != dispatchID {
		return false, "per-dispatch confirmation is missing, expired or conflicting"
	}
	if info.err != nil {
		return false, "current GetBucketInfo readback failed"
	}
	if info.name != anchor.Bucket {
		return false, "current bucket name changed"
	}
	if info.ownerID != anchor.PinnedAccountID {
		return false, "current owner differs from the trusted pin"
	}
	if info.location != "oss-"+anchor.Region {
		return false, "current location differs from the configured region"
	}
	if info.creationDate != anchor.PinnedCreationDate {
		return false, "current CreationDate differs from the pin (same-name rebuild)"
	}
	for _, name := range baseline.Buckets {
		if name == anchor.Bucket {
			return false, "bucket is present in the pre-create baseline"
		}
	}
	if proof.listErr != nil {
		return false, "object inventory read failed"
	}
	for _, key := range proof.repoKeys {
		if !strings.Contains(key, proof.runNSRepo) {
			return false, "foreign repository key mixed into the shared prefix"
		}
	}
	for _, digest := range proof.blobDigests {
		if !proof.runDigests[digest] {
			return false, "foreign blob digest mixed into the shared prefix"
		}
	}
	for _, modified := range proof.versionTimes {
		if modified.Before(proof.windowStart) || modified.After(proof.readAt) {
			return false, "object version outside the run window"
		}
	}
	for _, key := range proof.uploadKeys {
		if !strings.Contains(key, proof.runNSRepo+"/_uploads/") && !strings.Contains(key, proof.runNSRepo+"/") {
			return false, "foreign multipart upload"
		}
	}
	return true, ""
}

func TestSubscriptionResidualDeleteSimulation(t *testing.T) {
	windowStart := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)
	readAt := windowStart.Add(20 * time.Minute)
	pinned := windowStart.Add(2 * time.Minute).Format(time.RFC3339)
	anchor := &report.SubscriptionBucketAnchor{
		RunID: "run-1", ExecutionID: "execution-1", NodeID: subscriptionInstanceNodeID,
		InstanceID: "cri-sub123", Bucket: "cri-sub123-registry", Region: "cn-hangzhou",
		PinnedAccountID: "1234567890123456", PinnedCreationDate: pinned, RunWindowStart: windowStart,
	}
	baseline := &report.SubscriptionBucketBaseline{Complete: true, Buckets: []string{"existing-bucket"}, PinnedAccountID: "1234567890123456"}
	goodInfo := residualReadback{name: anchor.Bucket, ownerID: "1234567890123456", location: "oss-cn-hangzhou", creationDate: pinned}
	goodConfirm := residualConfirmation{runID: "run-1", instanceID: "cri-sub123", bucket: anchor.Bucket, region: "cn-hangzhou", pinnedCreationDate: pinned, dispatchID: "dispatch-1"}
	goodProof := residualObjectProof{
		repoKeys:     []string{"docker/registry/v2/repositories/ns/repo/_manifests/tags/latest/link", "recyclebin/docker/registry/v2/repositories/ns/repo/_layers/sha256/aa/link"},
		runNSRepo:    "ns/repo",
		blobDigests:  []string{"aa", "bb"},
		runDigests:   map[string]bool{"aa": true, "bb": true},
		versionTimes: []time.Time{windowStart.Add(3 * time.Minute)},
		uploadKeys:   []string{"docker/registry/v2/repositories/ns/repo/_uploads/uuid"},
		windowStart:  windowStart, readAt: readAt,
	}
	for _, tc := range []struct {
		name     string
		anchor   *report.SubscriptionBucketAnchor
		baseline *report.SubscriptionBucketBaseline
		info     residualReadback
		confirm  residualConfirmation
		dispatch string
		proof    residualObjectProof
		allowed  bool
	}{
		{name: "positive", anchor: anchor, baseline: baseline, info: goodInfo, confirm: goodConfirm, dispatch: "dispatch-1", proof: goodProof, allowed: true},
		{name: "confirmation missing", anchor: anchor, baseline: baseline, info: goodInfo, confirm: residualConfirmation{}, dispatch: "dispatch-1", proof: goodProof},
		{name: "confirmation expired dispatch", anchor: anchor, baseline: baseline, info: goodInfo, confirm: goodConfirm, dispatch: "dispatch-2", proof: goodProof},
		{name: "confirmation conflicting bucket", anchor: anchor, baseline: baseline, info: goodInfo, confirm: residualConfirmation{runID: "run-1", instanceID: "cri-sub123", bucket: "other-bucket", region: "cn-hangzhou", pinnedCreationDate: pinned, dispatchID: "dispatch-1"}, dispatch: "dispatch-1", proof: goodProof},
		{name: "readback failed", anchor: anchor, baseline: baseline, info: residualReadback{err: errors.New("AccessDenied")}, confirm: goodConfirm, dispatch: "dispatch-1", proof: goodProof},
		{name: "same-name rebuild", anchor: anchor, baseline: baseline, info: residualReadback{name: anchor.Bucket, ownerID: "1234567890123456", location: "oss-cn-hangzhou", creationDate: windowStart.Add(30 * time.Minute).Format(time.RFC3339)}, confirm: goodConfirm, dispatch: "dispatch-1", proof: goodProof},
		{name: "owner mismatch", anchor: anchor, baseline: baseline, info: residualReadback{name: anchor.Bucket, ownerID: "9999999999999999", location: "oss-cn-hangzhou", creationDate: pinned}, confirm: goodConfirm, dispatch: "dispatch-1", proof: goodProof},
		{name: "bucket in baseline", anchor: anchor, baseline: &report.SubscriptionBucketBaseline{Complete: true, Buckets: []string{anchor.Bucket}}, info: goodInfo, confirm: goodConfirm, dispatch: "dispatch-1", proof: goodProof},
		{name: "baseline incomplete", anchor: anchor, baseline: &report.SubscriptionBucketBaseline{Complete: false}, info: goodInfo, confirm: goodConfirm, dispatch: "dispatch-1", proof: goodProof},
		{name: "anchor pin missing", anchor: &report.SubscriptionBucketAnchor{InstanceID: "cri-sub123", Bucket: anchor.Bucket}, baseline: baseline, info: goodInfo, confirm: goodConfirm, dispatch: "dispatch-1", proof: goodProof},
		{name: "inventory read failed", anchor: anchor, baseline: baseline, info: goodInfo, confirm: goodConfirm, dispatch: "dispatch-1", proof: residualObjectProof{listErr: errors.New("truncated"), runNSRepo: "ns/repo", windowStart: windowStart, readAt: readAt}},
		{name: "foreign repository key", anchor: anchor, baseline: baseline, info: goodInfo, confirm: goodConfirm, dispatch: "dispatch-1", proof: residualObjectProof{repoKeys: []string{"docker/registry/v2/repositories/other-ns/other-repo/_manifests/x"}, runNSRepo: "ns/repo", runDigests: goodProof.runDigests, windowStart: windowStart, readAt: readAt}},
		{name: "foreign blob digest", anchor: anchor, baseline: baseline, info: goodInfo, confirm: goodConfirm, dispatch: "dispatch-1", proof: residualObjectProof{runNSRepo: "ns/repo", blobDigests: []string{"foreign"}, runDigests: goodProof.runDigests, windowStart: windowStart, readAt: readAt}},
		{name: "out-of-window version", anchor: anchor, baseline: baseline, info: goodInfo, confirm: goodConfirm, dispatch: "dispatch-1", proof: residualObjectProof{runNSRepo: "ns/repo", runDigests: goodProof.runDigests, versionTimes: []time.Time{windowStart.Add(-time.Hour)}, windowStart: windowStart, readAt: readAt}},
		{name: "foreign upload", anchor: anchor, baseline: baseline, info: goodInfo, confirm: goodConfirm, dispatch: "dispatch-1", proof: residualObjectProof{runNSRepo: "ns/repo", runDigests: goodProof.runDigests, uploadKeys: []string{"docker/registry/v2/repositories/other-ns/other-repo/_uploads/x"}, windowStart: windowStart, readAt: readAt}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			deletes := 0
			allowed, reason := residualDeleteAllowed(tc.anchor, tc.baseline, tc.info, tc.confirm, tc.dispatch, tc.proof)
			if allowed {
				deletes++ // the simulated executor would delete only after every proof passes
			}
			if allowed != tc.allowed {
				t.Fatalf("allowed=%v reason=%q want allowed=%v", allowed, reason, tc.allowed)
			}
			if !tc.allowed && deletes != 0 {
				t.Fatalf("unsafe residual path performed %d deletes", deletes)
			}
			if !tc.allowed && reason == "" {
				t.Fatal("retained bucket without a reported reason")
			}
		})
	}
}

// TestSubscriptionResidualUnifiedLastPage proves the residual inventory
// assertions share the baseline's last-page evidence contract (design item 1,
// ninth round: "统一适用 ListBuckets 与残留处置 ListObjects/ListObjectVersions/
// ListMultipartUploads"). The live cleanup-plan executor reads these through the
// same ossutil output layer that drops zero-value fields, so each row feeds the
// shared subscriptionFinalPage decision the evidence tuple its real form yields:
// count is Contents / Version+DeleteMarker / Upload, max is MaxKeys / MaxUploads,
// and hasMarker reflects the API's continuation field(s) (paired markers must
// both be present). Real empty lists complete; full pages without IsTruncated
// and truncated pages without a marker stay fail-closed.
func TestSubscriptionResidualUnifiedLastPage(t *testing.T) {
	for _, tc := range []struct {
		name      string
		api       string
		truncated bool
		missing   bool
		hasMarker bool
		count     int
		max       int
		wantFinal bool
		wantErr   bool
	}{
		{name: "ListObjects real empty page", api: "ListObjects", missing: true, count: 0, max: 1000, wantFinal: true},
		{name: "ListObjects explicit false final", api: "ListObjects", count: 3, max: 1000, wantFinal: true},
		{name: "ListObjects truncated continues", api: "ListObjects", truncated: true, hasMarker: true, count: 1000, max: 1000},
		{name: "ListObjects full page without IsTruncated is fail-closed", api: "ListObjects", missing: true, count: 1000, max: 1000, wantErr: true},
		{name: "ListObjects missing IsTruncated with marker is not final", api: "ListObjects", missing: true, hasMarker: true, count: 3, max: 1000, wantErr: true},
		{name: "ListObjectVersions real empty page", api: "ListObjectVersions", missing: true, count: 0, max: 1000, wantFinal: true},
		{name: "ListObjectVersions version plus delete marker count", api: "ListObjectVersions", missing: true, count: 5, max: 1000, wantFinal: true},
		{name: "ListObjectVersions truncated continues", api: "ListObjectVersions", truncated: true, hasMarker: true, count: 1000, max: 1000},
		{name: "ListObjectVersions full page without IsTruncated is fail-closed", api: "ListObjectVersions", missing: true, count: 1000, max: 1000, wantErr: true},
		{name: "ListMultipartUploads real empty page", api: "ListMultipartUploads", missing: true, count: 0, max: 1000, wantFinal: true},
		{name: "ListMultipartUploads truncated continues", api: "ListMultipartUploads", truncated: true, hasMarker: true, count: 1000, max: 1000},
		{name: "ListMultipartUploads full page without IsTruncated is fail-closed", api: "ListMultipartUploads", missing: true, count: 1000, max: 1000, wantErr: true},
		{name: "truncated page without a marker is fail-closed", api: "ListObjects", truncated: true, count: 1000, max: 1000, wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			final, err := subscriptionFinalPage(tc.truncated, tc.missing, tc.hasMarker, tc.count, tc.max)
			if (err != nil) != tc.wantErr {
				t.Fatalf("%s: err=%v wantErr=%v", tc.api, err, tc.wantErr)
			}
			if final != tc.wantFinal {
				t.Fatalf("%s: final=%v want %v", tc.api, final, tc.wantFinal)
			}
		})
	}
}

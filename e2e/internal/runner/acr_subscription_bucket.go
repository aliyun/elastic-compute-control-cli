package runner

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	execpkg "github.com/aliyun/elastic-compute-control-cli/e2e/internal/exec"
	"github.com/aliyun/elastic-compute-control-cli/e2e/internal/journalcmd"
	"github.com/aliyun/elastic-compute-control-cli/e2e/internal/journalfile"
	"github.com/aliyun/elastic-compute-control-cli/e2e/internal/report"
	"github.com/aliyun/elastic-compute-control-cli/e2e/internal/vars"
)

// The subscription-task fixture declares the default-OSS-bucket delete option
// in its teardown, but the option is stripped before the first durable journal
// write because no API can prove current exclusivity of the bucket at delete
// time (see docs/design/acr/artifact-subscription-task.md). The canonical
// PrivateLink refund finalizer keeps its own --region option and is reconciled
// by the journal ACR gate, not by this strip.
const (
	subscriptionInstanceNodeID       = "acr_instance_subscription_task"
	defaultOSSBucketDeleteOption     = "default-oss-bucket"
	subscriptionBucketRetainedReason = "exclusivity-unprovable"
	subscriptionBucketListMaxKeys    = 1000
	subscriptionBucketListMaxPages   = 1000
)

// subscriptionBucketAudit is non-executable metadata attached to the stripped
// teardown entry. Replay must never rebuild a command from it.
type subscriptionBucketAudit struct {
	nodeID         string
	declaredOption string
	retainedReason string
	stripped       bool
}

// stripSubscriptionTeardownOption unconditionally removes the default-OSS-bucket
// delete option from the rendered subscription-instance teardown. The stripped
// command keeps every other token (including --timeout 30m) and still passes
// journalcmd.ValidateDelete. A command that cannot be parsed or stripped is an
// error so an option-bearing teardown is never registered or persisted.
func stripSubscriptionTeardownOption(teardown string) (string, *subscriptionBucketAudit, error) {
	_, options, ok, err := journalcmd.ParseInstanceDeleteOption(teardown)
	if err != nil {
		return "", nil, err
	}
	if !ok {
		return "", nil, fmt.Errorf("subscription instance teardown must be an acr instance delete command")
	}
	declared := false
	for _, option := range options {
		if option == defaultOSSBucketDeleteOption {
			declared = true
			break
		}
	}
	if !declared {
		return teardown, nil, nil
	}
	stripped, changed, err := journalcmd.StripInstanceDeleteOption(teardown, defaultOSSBucketDeleteOption)
	if err != nil {
		return "", nil, err
	}
	if !changed {
		return "", nil, fmt.Errorf("declared default OSS bucket delete option was not stripped")
	}
	if err := journalcmd.ValidateDelete(stripped); err != nil {
		return "", nil, fmt.Errorf("stripped subscription teardown is not replayable: %w", err)
	}
	return stripped, &subscriptionBucketAudit{
		nodeID:         subscriptionInstanceNodeID,
		declaredOption: defaultOSSBucketDeleteOption,
		retainedReason: subscriptionBucketRetainedReason,
		stripped:       true,
	}, nil
}

// pushStackTeardown registers a stack finalizer with optional non-executable
// subscription bucket audit metadata included in the first journal write.
func (c *cleanup) pushStackTeardown(scope *[]*cleanupItem, name, cmd, role string, audit *subscriptionBucketAudit) error {
	_, err := c.pushItemWithFixture(scope, name, cmd, role, nil, false, false, false, nil, "", nil, audit)
	return err
}

// prepareSubscriptionBucketBaseline collects the complete account bucket
// inventory before the subscription-instance create dispatch and records the
// run window start. Collection or pagination failure records an incomplete
// baseline (fail-closed for residual cleanup) but never blocks the create.
func (c *cleanup) prepareSubscriptionBucketBaseline(ctx context.Context, cfg execpkg.Config, timeout time.Duration) time.Time {
	windowStart := time.Now().UTC()
	baseline := &report.SubscriptionBucketBaseline{InventoriedAt: windowStart}
	collectCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	pin, pinErr := execpkg.ReadIdentity(collectCtx, cfg, cfg.Profile)
	if pinErr == nil {
		baseline.PinnedAccountID = pin.AccountID
	}
	buckets, err := c.listSubscriptionBaselineBuckets(collectCtx, cfg)
	switch {
	case err != nil:
		baseline.FailureReason = "baseline bucket inventory failed: " + err.Error()
	case pinErr != nil:
		baseline.FailureReason = "trusted STS pin unavailable: " + pinErr.Error()
	default:
		baseline.Complete = true
	}
	if buckets != nil {
		sort.Strings(buckets)
		baseline.Buckets = buckets
		digest := sha256.Sum256([]byte(strings.Join(buckets, "\n")))
		baseline.InventorySHA256 = hex.EncodeToString(digest[:])
	}
	c.mu.Lock()
	c.subscriptionBaseline = baseline
	c.mu.Unlock()
	if err := c.persistSubscriptionBucketEvidence(); err != nil {
		c.logf("subscription bucket baseline journal: %v", err)
	}
	if !baseline.Complete {
		c.logf("subscription bucket baseline incomplete (delete option stays disabled): %s", baseline.FailureReason)
	}
	return windowStart
}

// listSubscriptionBaselineBuckets pages ListBuckets to the end. Every page must
// succeed and only a proven final page completes the inventory. The external
// ossutil output layer drops zero-value fields, so a complete single page may
// carry only Buckets/Owner with no IsTruncated; a genuinely absent IsTruncated
// completes only with positive count evidence (count < MaxKeys) and no
// continuation marker. Malformed or self-contradictory evidence, a truncated
// page without a marker, a full page without IsTruncated, or any page failure is
// an error so the baseline is recorded incomplete and residual cleanup stays
// fail-closed.
func (c *cleanup) listSubscriptionBaselineBuckets(ctx context.Context, cfg execpkg.Config) ([]string, error) {
	buckets := make([]string, 0)
	marker := ""
	for page := 0; page < subscriptionBucketListMaxPages; page++ {
		request := map[string]any{"MaxKeys": subscriptionBucketListMaxKeys}
		if marker != "" {
			request["Marker"] = marker
		}
		body, err := json.Marshal(request)
		if err != nil {
			return nil, err
		}
		command := "ecctl call oss ListBuckets --request " + vars.ShellQuote(string(body)) + " --output=json"
		result := execpkg.Run(ctx, cfg, command)
		if result.Err != nil || !result.Started || result.Exit != 0 {
			return nil, fmt.Errorf("ListBuckets page %d failed: exit=%d %v", page+1, result.Exit, result.Err)
		}
		root, _ := result.JSON.(map[string]any)
		response, _ := root["response"].(map[string]any)
		if response == nil {
			return nil, fmt.Errorf("ListBuckets page %d returned no response", page+1)
		}
		rawTruncated, truncatedPresent := response["IsTruncated"]
		truncated, missingTruncation, err := subscriptionBucketTruncation(rawTruncated, truncatedPresent)
		if err != nil {
			return nil, fmt.Errorf("ListBuckets page %d: %w", page+1, err)
		}
		pageNames, err := subscriptionBucketPageNames(response, truncated)
		if err != nil {
			return nil, fmt.Errorf("ListBuckets page %d: %w", page+1, err)
		}
		buckets = append(buckets, pageNames...)
		next, err := subscriptionBucketContinuationMarker(response)
		if err != nil {
			return nil, fmt.Errorf("ListBuckets page %d: %w", page+1, err)
		}
		final, err := subscriptionFinalPage(truncated, missingTruncation, next != "", len(pageNames), subscriptionBucketListMaxKeys)
		if err != nil {
			return nil, fmt.Errorf("ListBuckets page %d: %w", page+1, err)
		}
		if !final {
			marker = next
			continue
		}
		return buckets, nil
	}
	return nil, fmt.Errorf("ListBuckets exceeded %d pages", subscriptionBucketListMaxPages)
}

// subscriptionBucketPageNames extracts the bucket names from a ListBuckets page.
// A present Buckets container must be a map holding a Bucket array/object; an
// array, string, or a container with only unknown keys is malformed evidence and
// stays fail-closed. When the container is absent (ossutil drops the zero-value
// empty container), a legitimate empty inventory still carries the Owner block,
// so an unrecognized response (e.g. only unknown Items) is never accepted as an
// empty inventory. A legitimate empty page returns a non-nil empty slice so the
// baseline records a stable inventory digest.
func subscriptionBucketPageNames(response map[string]any, truncated bool) ([]string, error) {
	rawContainer, hasContainer := response["Buckets"]
	if !hasContainer {
		if truncated {
			return nil, fmt.Errorf("truncated page without a bucket container")
		}
		if _, ok := response["Owner"].(map[string]any); !ok {
			return nil, fmt.Errorf("bucket inventory response has neither a bucket container nor an owner block")
		}
		return []string{}, nil
	}
	container, ok := rawContainer.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("unexpected Buckets container shape")
	}
	raw, hasBucket := container["Bucket"]
	if !hasBucket || raw == nil {
		if len(container) != 0 {
			return nil, fmt.Errorf("bucket container without a Bucket entry array")
		}
		return []string{}, nil
	}
	var items []any
	switch typed := raw.(type) {
	case []any:
		items = typed
	case map[string]any:
		items = []any{typed}
	default:
		return nil, fmt.Errorf("unexpected bucket container shape")
	}
	names := make([]string, 0, len(items))
	for _, item := range items {
		bucket, ok := item.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("unexpected bucket entry shape")
		}
		name, _ := bucket["Name"].(string)
		if name == "" {
			return nil, fmt.Errorf("bucket entry without a name")
		}
		names = append(names, name)
	}
	return names, nil
}

// subscriptionBucketTruncation classifies IsTruncated pagination evidence. An
// explicit boolean or string true/false is recognized. A genuinely absent field
// is reported as missing (the ossutil output layer drops the zero value on a
// complete page) and only completes a page through positive count evidence in
// subscriptionFinalPage; a present but unrecognizable value stays an error so an
// unclear page never counts as a complete final page.
func subscriptionBucketTruncation(value any, present bool) (truncated bool, missing bool, err error) {
	if !present {
		return false, true, nil
	}
	switch typed := value.(type) {
	case bool:
		return typed, false, nil
	case string:
		if strings.EqualFold(typed, "true") {
			return true, false, nil
		}
		if strings.EqualFold(typed, "false") {
			return false, false, nil
		}
	}
	return false, false, fmt.Errorf("malformed IsTruncated pagination evidence")
}

// subscriptionFinalPage is the unified last-page evidence decision (design item
// 1, ninth round) shared by the ListBuckets baseline and the residual
// ListObjects/ListObjectVersions/ListMultipartUploads assertions. A truncated
// page needs a continuation marker and continues paging. A final page needs no
// continuation marker and either an explicit IsTruncated=false or, when the
// field is absent, positive count evidence (count < max). A full page without
// IsTruncated stays fail-closed because a dropped truncated page cannot be
// excluded. It returns final=true for a proven final page, final=false with a
// nil error to continue paging, or an error for incomplete evidence.
func subscriptionFinalPage(truncated, missingTruncation, hasMarker bool, count, max int) (bool, error) {
	if truncated {
		if !hasMarker {
			return false, fmt.Errorf("truncated page without a continuation marker")
		}
		return false, nil
	}
	if hasMarker {
		return false, fmt.Errorf("continuation marker without a complete final page")
	}
	if missingTruncation && count >= max {
		return false, fmt.Errorf("missing IsTruncated with a full page (count=%d, max=%d)", count, max)
	}
	return true, nil
}

// subscriptionBucketContinuationMarker returns the usable continuation marker
// and rejects malformed or contradictory marker evidence. An absent or empty
// marker means no continuation; two different non-empty markers conflict.
func subscriptionBucketContinuationMarker(response map[string]any) (string, error) {
	marker := ""
	for _, field := range []string{"NextMarker", "NextContinuationToken"} {
		raw, present := response[field]
		if !present || raw == nil {
			continue
		}
		text, ok := raw.(string)
		if !ok {
			return "", fmt.Errorf("malformed %s pagination evidence", field)
		}
		if text == "" {
			continue
		}
		if marker != "" && marker != text {
			return "", fmt.Errorf("contradictory continuation markers in pagination evidence")
		}
		marker = text
	}
	return marker, nil
}

// bindSubscriptionBucket pins the run-owned instance to its derived default
// bucket after a successful create capture. The anchor and the stack instance
// node map are persisted in one journal write. Evidence failures are recorded
// as binding failure reasons (blocking residual cleanup) and never fail the
// run; the anchor still identifies the instance for replay attribution.
func (c *cleanup) bindSubscriptionBucket(ctx context.Context, cfg execpkg.Config, instanceID string, windowStart time.Time, stackVars map[string]any) {
	if strings.TrimSpace(instanceID) == "" {
		return
	}
	bucket := instanceID + "-registry"
	nodes := map[string]string{subscriptionInstanceNodeID: instanceID}
	for _, node := range []string{"acr_custom_domain_instance", "acr_instance_privatelink", "acr_privatelink_instance"} {
		if value, ok := stackVars[node].(string); ok && value != "" {
			nodes[node] = value
		}
	}
	c.mu.Lock()
	baseline := c.subscriptionBaseline
	meta := c.journalMeta
	c.mu.Unlock()
	anchor := &report.SubscriptionBucketAnchor{
		RunID:          meta.RunID,
		ExecutionID:    meta.ExecutionID,
		NodeID:         subscriptionInstanceNodeID,
		InstanceID:     instanceID,
		Bucket:         bucket,
		Region:         cfg.Region,
		RunWindowStart: windowStart,
		BoundAt:        time.Now().UTC(),
	}
	var reasons []string
	if baseline != nil {
		anchor.PinnedAccountID = baseline.PinnedAccountID
	}
	if baseline == nil || !baseline.Complete {
		reason := "pre-create bucket baseline is incomplete"
		if baseline != nil && baseline.FailureReason != "" {
			reason += ": " + baseline.FailureReason
		}
		reasons = append(reasons, reason)
	} else {
		anchor.BaselineSHA256 = baseline.InventorySHA256
		for _, name := range baseline.Buckets {
			if name == bucket {
				reasons = append(reasons, "bucket name is present in the pre-create baseline")
				break
			}
		}
	}
	creationDate, readErr := c.readSubscriptionBucketCreationDate(ctx, cfg, bucket, windowStart)
	if readErr != nil {
		reasons = append(reasons, readErr.Error())
	}
	if anchor.PinnedAccountID == "" {
		reasons = append(reasons, "trusted STS pin unavailable")
	}
	if len(reasons) == 0 {
		anchor.PinnedCreationDate = creationDate
	} else {
		anchor.BindingFailureReason = strings.Join(reasons, "; ")
	}
	c.mu.Lock()
	c.subscriptionAnchor = anchor
	if c.stackInstanceNodes == nil {
		c.stackInstanceNodes = make(map[string]string, len(nodes))
	}
	for node, instance := range nodes {
		c.stackInstanceNodes[node] = instance
	}
	c.mu.Unlock()
	if err := c.persistSubscriptionBucketEvidence(); err != nil {
		c.logf("subscription bucket anchor journal: %v", err)
	}
	if anchor.BindingFailureReason != "" {
		c.logf("subscription bucket binding evidence incomplete (residual cleanup blocked): %s", anchor.BindingFailureReason)
	}
}

// readSubscriptionBucketCreationDate reads GetBucketInfo and returns the
// creation timestamp only when the readback second is strictly later than the
// creation second (one same-second reread), the owner and region match the
// trusted pin, and the creation falls inside the run window.
func (c *cleanup) readSubscriptionBucketCreationDate(ctx context.Context, cfg execpkg.Config, bucket string, windowStart time.Time) (string, error) {
	body, err := json.Marshal(map[string]any{"Bucket": bucket})
	if err != nil {
		return "", err
	}
	command := "ecctl call oss GetBucketInfo --request " + vars.ShellQuote(string(body)) + " --output=json"
	for attempt := 0; attempt < 2; attempt++ {
		result := execpkg.Run(ctx, cfg, command)
		readAt := time.Now().UTC()
		if result.Err != nil || !result.Started || result.Exit != 0 {
			return "", fmt.Errorf("GetBucketInfo readback failed: exit=%d %v", result.Exit, result.Err)
		}
		root, _ := result.JSON.(map[string]any)
		response, _ := root["response"].(map[string]any)
		info, _ := response["Bucket"].(map[string]any)
		if info == nil {
			return "", fmt.Errorf("GetBucketInfo returned no bucket info")
		}
		if name, _ := info["Name"].(string); name != bucket {
			return "", fmt.Errorf("GetBucketInfo bucket name changed")
		}
		if location, _ := info["Location"].(string); location != "oss-"+cfg.Region {
			return "", fmt.Errorf("bucket location %q does not match the configured region", location)
		}
		owner, _ := info["Owner"].(map[string]any)
		ownerID, _ := owner["ID"].(string)
		c.mu.Lock()
		pinned := ""
		if c.subscriptionBaseline != nil {
			pinned = c.subscriptionBaseline.PinnedAccountID
		}
		c.mu.Unlock()
		if pinned != "" && ownerID != pinned {
			return "", fmt.Errorf("bucket owner does not match the trusted account")
		}
		creationRaw, _ := info["CreationDate"].(string)
		creation, err := time.Parse(time.RFC3339, creationRaw)
		if err != nil {
			return "", fmt.Errorf("bucket CreationDate is unparseable: %q", creationRaw)
		}
		if creation.Truncate(time.Second).Before(windowStart.Truncate(time.Second)) {
			return "", fmt.Errorf("bucket CreationDate precedes the run window")
		}
		if creation.After(readAt) {
			return "", fmt.Errorf("bucket CreationDate is later than the readback time")
		}
		if !readAt.Truncate(time.Second).After(creation.Truncate(time.Second)) {
			if attempt == 0 {
				continue
			}
			return "", fmt.Errorf("bucket CreationDate second is not strictly before the readback second")
		}
		return creationRaw, nil
	}
	return "", fmt.Errorf("bucket CreationDate could not be pinned")
}

// persistSubscriptionBucketEvidence merges the current subscription evidence
// into the durable primary journal without touching teardown entries.
func (c *cleanup) persistSubscriptionBucketEvidence() error {
	if c.journal == "" {
		return nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	path, err := c.checkedJournalPath("primary")
	if err != nil {
		return err
	}
	template, _, _ := c.journalValues(&cleanupItem{role: "primary"})
	lock := journalfile.WithLock
	if c.journalParents[path] != nil {
		lock = journalfile.WithExistingParentLock
	}
	var parent os.FileInfo
	err = lock(context.Background(), path, func() error {
		var parentErr error
		parent, parentErr = c.checkedJournalParentLocked(path)
		if parentErr != nil {
			return parentErr
		}
		journal, _, _, err := readRunnerJournalSnapshot(path)
		if os.IsNotExist(err) {
			journal = template
		} else if err != nil {
			return err
		}
		if err := mergeJournalMetadata(&journal, template); err != nil {
			return err
		}
		return writeRunnerJournal(path, journal)
	})
	if err == nil {
		c.rememberJournalParentLocked(path, parent)
		c.rememberEstablishedJournalLocked(path)
	}
	return err
}

package aliyun

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	openapiClient "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	"github.com/alibabacloud-go/tea/dara"
	"github.com/alibabacloud-go/tea/tea"

	ecconfig "github.com/aliyun/elastic-compute-control-cli/pkg/config"
	"github.com/aliyun/elastic-compute-control-cli/pkg/engine"
	ecerrors "github.com/aliyun/elastic-compute-control-cli/pkg/errors"
	"github.com/aliyun/elastic-compute-control-cli/pkg/i18n"
	"github.com/aliyun/elastic-compute-control-cli/pkg/telemetry"
)

// Throttle-retry defaults: Alibaba Cloud throttles per-API per-account, so any
// call can transiently fail with a Throttling* code. These bound an
// exponential backoff with full jitter applied to every API call.
const (
	defaultThrottleMaxAttempts  = 6
	defaultThrottleBaseInterval = 500 * time.Millisecond
	defaultThrottleMaxInterval  = 10 * time.Second
)

type openAPIExecutor interface {
	ExecuteOpenAPI(context.Context, *openAPIRequest) (map[string]any, error)
}

type resolvedOpenAPIProfile struct {
	Name                  string
	ProfileBound          bool // Name identifies an actual configured profile.
	Mode                  string
	RegionID              string
	RegionSource          ecconfig.RegionSource
	Language              string
	Acquirer              credentialAcquirer
	AuthType              string
	BearerTokenHeaderKey  string
	CredentialPrincipal   string
	ExpectedAccountID     string
	ExpectedIdentityType  string
	ExpectedIdentityHash  string
	IdentityPolicy        credentialIdentityPolicy
	PinCredentialIdentity bool
}

const topLevelArrayResponseMarker = "__ecctl_top_level_array_response"

type OpenAPICaller struct {
	Product  string
	Resource string
	Region   string
	// endpointRegion pins the region used only for endpoint resolution. It does
	// not change the RegionId request parameter or the configured region.
	endpointRegion        string
	Profile               resolvedOpenAPIProfile
	getenv                func(string) string
	executor              openAPIExecutor
	endpointResolver      func(OpenAPIProduct, string, string) (string, error)
	templateMu            sync.Mutex
	templateSecrets       *templateSecretPool
	templateWait          bool
	templateCreatedID     string
	templateCreatedTeam   string
	templateCreatedRegion string
	templateScrub         bool

	// Throttle-retry knobs; zero values fall back to the defaults above. Exposed
	// (unexported, same-package) so tests can shrink intervals and inject sleep.
	retryMaxAttempts  int
	retryBaseInterval time.Duration
	retryMaxInterval  time.Duration
	sleepFn           func(context.Context, time.Duration) error
}

var ErrCredentialLeaseExpired = errors.New("credential lease expired")

type credentialLeaseContextKey struct{}

type credentialLease struct {
	owner            *OpenAPICaller
	snapshot         *credentialSnapshot
	executor         openAPIExecutor
	identity         telemetry.IdentityResolver
	identityExecutor openAPIExecutor
	credentialKey    string
}

func NewOpenAPICaller(profileName, configPath, product, region string, getenv func(string) string) (*OpenAPICaller, error) {
	resolved := ecconfig.ResolvedRegion{}
	if region != "" {
		resolved = ecconfig.ResolvedRegion{Value: region, Source: ecconfig.RegionSourceExplicit}
	}
	return NewOpenAPICallerWithRegionSource(profileName, configPath, product, resolved, getenv)
}

func NewOpenAPICallerWithRegionSource(profileName, configPath, product string, region ecconfig.ResolvedRegion, getenv func(string) string) (*OpenAPICaller, error) {
	if getenv == nil {
		getenv = func(string) string { return "" }
	}
	pin, identityHash, err := parseExpectedCredentialIdentity(getenv(expectedCredentialIdentityEnv))
	if err != nil {
		return nil, credentialResolutionError(err)
	}
	openAPIProfile, err := resolveOpenAPIProfile(profileName, configPath, region, getenv)
	if err != nil {
		return nil, err
	}
	if pin != nil {
		if openAPIProfile.ExpectedAccountID != "" && openAPIProfile.ExpectedAccountID != pin.AccountID || openAPIProfile.ExpectedIdentityType != "" && openAPIProfile.ExpectedIdentityType != pin.Type {
			return nil, credentialResolutionError(ErrCredentialIdentityChanged)
		}
		openAPIProfile.ExpectedAccountID, openAPIProfile.ExpectedIdentityType, openAPIProfile.ExpectedIdentityHash = pin.AccountID, pin.Type, identityHash
		openAPIProfile.PinCredentialIdentity = true
	}
	return &OpenAPICaller{
		Product: product,
		Region:  openAPIProfile.RegionID,
		Profile: openAPIProfile,
		getenv:  getenv,
	}, nil
}

// PrepareOperationContext pins one logical credential source and executor for
// the complete engine operation. Temporary material may renew before later
// requests, while profile identity and endpoint policy remain fixed.
func (c *OpenAPICaller) PrepareOperationContext(ctx context.Context) (context.Context, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if existing, _ := ctx.Value(credentialLeaseContextKey{}).(*credentialLease); existing != nil && existing.owner == c {
		return ctx, nil
	}
	lease, err := c.acquireCredentialLease(withCredentialOperationRegion(ctx, c.Region))
	if err != nil {
		return ctx, credentialResolutionError(err)
	}
	return context.WithValue(ctx, credentialLeaseContextKey{}, lease), nil
}

// CallerForProduct builds a caller for a different API product and an optional
// endpoint-only region while preserving the same resolved profile, credential
// pin, executor, and endpoint resolver. An empty apiProduct keeps the current
// product; an empty endpointRegion keeps region-based endpoint resolution. It
// satisfies engine.ProductCallerResolver so specs can route individual probes
// or bindings to another product without a resource-specific Go hook.
func (c *OpenAPICaller) CallerForProduct(apiProduct, endpointRegion string) (engine.Caller, error) {
	product := apiProduct
	if product == "" {
		product = c.Product
	}
	if strings.EqualFold(strings.TrimSpace(product), ossUtilProductCode) {
		return c.ossUtilCallerForProduct(endpointRegion), nil
	}
	routed := &OpenAPICaller{
		Product:           product,
		Resource:          c.Resource,
		Region:            c.Region,
		endpointRegion:    endpointRegion,
		Profile:           c.Profile,
		getenv:            c.getenv,
		executor:          c.executor,
		endpointResolver:  c.endpointResolver,
		retryMaxAttempts:  c.retryMaxAttempts,
		retryBaseInterval: c.retryBaseInterval,
		retryMaxInterval:  c.retryMaxInterval,
		sleepFn:           c.sleepFn,
	}
	if c.scrubsTemplate() {
		routed.templateSecrets = c.ensureTemplateSecretPool()
		c.templateMu.Lock()
		routed.templateWait = c.templateWait
		routed.templateCreatedID = c.templateCreatedID
		routed.templateCreatedTeam = c.templateCreatedTeam
		routed.templateCreatedRegion = c.templateCreatedRegion
		c.templateMu.Unlock()
		routed.templateScrub = true
	}
	return routed, nil
}

// ossUtilCallerForProduct reuses the existing oss→OSSUtilCaller carriage (the
// same path as `ecctl call oss`) with the already-resolved profile, credential
// pin, and region. requestedProfile stays empty so pinned fixture shortcuts
// never apply to routed cross-product calls.
func (c *OpenAPICaller) ossUtilCallerForProduct(endpointRegion string) *OSSUtilCaller {
	region := c.Region
	if endpointRegion != "" {
		region = endpointRegion
	}
	getenv := c.getenv
	if getenv == nil {
		getenv = os.Getenv
	}
	return &OSSUtilCaller{
		Region:         region,
		Profile:        c.Profile,
		runner:         execCLICommandRunner{},
		getenv:         getenv,
		resolveRuntime: resolveInstalledOSSUtilRuntime,
	}
}

// PinnedAccountID reports the account ID pinned for the current credential
// identity. An empty value means no account is pinned and ownership cannot be
// verified from the pin alone.
func (c *OpenAPICaller) PinnedAccountID() string {
	return c.Profile.ExpectedAccountID
}

func (c *OpenAPICaller) acquireCredentialLease(ctx context.Context) (*credentialLease, error) {
	executor := c.executor
	var snapshot *credentialSnapshot
	credentialKey := ""
	if c.Profile.Acquirer != nil {
		operationProfile := c.Profile
		operationAcquirer, err := credentialAcquirerForOperation(ctx, c.Profile.Acquirer)
		if err != nil {
			return nil, &credentialProviderError{mode: c.Profile.Mode, err: err}
		}
		operationProfile.Acquirer = operationAcquirer
		snapshot, err = operationAcquirer.Acquire(ctx)
		if err != nil {
			return nil, &credentialProviderError{mode: c.Profile.Mode, err: err}
		}
		if err := validateCredentialLifetime(ctx, operationAcquirer, snapshot); err != nil {
			return nil, err
		}
		if c.isFCSandboxVolume() {
			if snapshot == nil || snapshot.AccessKeyID == "" || snapshot.AccessKeySecret == "" || snapshot.BearerToken != "" || strings.EqualFold(snapshot.Type, credentialModeBearerToken) || operationProfile.AuthType != "" && !strings.EqualFold(operationProfile.AuthType, "AK") {
				return nil, ecerrors.Client("VolumeRequiresSignedCredential", i18n.NewLocalizer("en").Message("VolumeRequiresSignedCredential"))
			}
		}
		credentialKey = credentialIdentityCacheKey(operationProfile, snapshot)
		var identityGuard *operationIdentityGuard
		if operationProfile.ExpectedIdentityHash != "" || operationProfile.PinCredentialIdentity && credentialAcquirerIsRenewable(operationAcquirer) {
			identityGuard, err = newOperationIdentityGuard(ctx, operationProfile, snapshot)
			if err != nil {
				return nil, &credentialProviderError{mode: c.Profile.Mode, err: err}
			}
		}
		identityExecutor, identityErr := newStaticDarabonbaExecutor(operationProfile, snapshot)
		if identityErr != nil {
			return nil, &credentialProviderError{mode: c.Profile.Mode, err: identityErr}
		}
		if executor == nil {
			executor, err = newDarabonbaExecutor(operationProfile, snapshot, identityGuard)
			if err != nil {
				return nil, &credentialProviderError{mode: c.Profile.Mode, err: err}
			}
		}
		identity := identityResolver(identityExecutor)
		if identityGuard != nil {
			identity = identityGuard.Resolver()
		}
		return &credentialLease{owner: c, snapshot: snapshot, executor: executor, identity: identity, identityExecutor: identityExecutor, credentialKey: credentialKey}, nil
	}
	if executor == nil {
		return nil, ecerrors.Client("OpenAPINotInitialized", "OpenAPI caller is not initialised")
	}
	return &credentialLease{owner: c, snapshot: snapshot, executor: executor, identity: identityResolver(executor), identityExecutor: executor, credentialKey: credentialKey}, nil
}

func snapshotExpired(snapshot *credentialSnapshot, now time.Time) bool {
	return snapshot != nil && !snapshot.ExpiresAt.IsZero() && !now.Before(snapshot.ExpiresAt)
}

type darabonbaExecutor struct {
	client               *openapiClient.Client
	credential           *operationCredential
	authType             string
	bearerTokenHeaderKey string
	bearerToken          string
	mu                   sync.Mutex
}

func newDarabonbaExecutor(profile resolvedOpenAPIProfile, snapshot *credentialSnapshot, guards ...*operationIdentityGuard) (*darabonbaExecutor, error) {
	return newDarabonbaExecutorWithRenewal(profile, snapshot, true, guards...)
}

func newStaticDarabonbaExecutor(profile resolvedOpenAPIProfile, snapshot *credentialSnapshot) (*darabonbaExecutor, error) {
	return newDarabonbaExecutorWithRenewal(profile, snapshot, false)
}

func newDarabonbaExecutorWithRenewal(profile resolvedOpenAPIProfile, snapshot *credentialSnapshot, renew bool, guards ...*operationIdentityGuard) (*darabonbaExecutor, error) {
	if err := rejectUnsafeCredentialDebug(nil); err != nil {
		return nil, err
	}
	credential, err := staticCredentialForSnapshot(snapshot)
	if err != nil {
		return nil, err
	}
	var renewable *operationCredential
	if renew && profile.Acquirer != nil && snapshot.BearerToken == "" {
		var validator func(context.Context, *credentialSnapshot) error
		if len(guards) > 0 && guards[0] != nil {
			validator = guards[0].Validate
		}
		renewable, err = newOperationCredential(profile.Acquirer, profile.Mode, snapshot, validator)
		if err != nil {
			return nil, err
		}
		credential = renewable
	}
	config := &openapiClient.Config{
		Credential: credential,
		RegionId:   tea.String(profile.RegionID),
		UserAgent:  tea.String("ecctl"),
	}
	client, err := openapiClient.NewClient(config)
	if err != nil {
		return nil, err
	}
	client.DisableSDKError = tea.Bool(true)
	return &darabonbaExecutor{
		client:               client,
		credential:           renewable,
		authType:             firstNonEmptyString(profile.AuthType, "AK"),
		bearerTokenHeaderKey: profile.BearerTokenHeaderKey,
		bearerToken:          snapshot.BearerToken,
	}, nil
}

// credentialFinalHTTPClient receives the fully materialized net/http request
// after Dara has emitted its DEBUG headers. Bearer material is injected only
// here, and redirects are never followed for any credential-bearing request.
type credentialFinalHTTPClient struct {
	bearerHeader     string
	bearerToken      string
	delegate         dara.HttpClient
	capture          *telemetryRequestIDCapture
	strictProofJSON  bool
	proofBodyInvalid bool
}

// Preserve the SDK's error while denying cleanup proof from a body whose raw
// representation was not unambiguous JSON.
type unverifiedProviderBodyError struct{ cause error }

func (e *unverifiedProviderBodyError) Error() string { return e.cause.Error() }
func (e *unverifiedProviderBodyError) Unwrap() error { return e.cause }

type prefixedResponseBody struct {
	io.Reader
	io.Closer
}

type failedProofBodyReader struct{ err error }

func (r failedProofBodyReader) Read([]byte) (int, error) { return 0, r.err }

func strictProviderProofOperation(req *openAPIRequest) bool {
	if req == nil {
		return false
	}
	switch {
	case strings.EqualFold(req.Product, "Sandbox") && req.Version == "2026-08-20",
		strings.EqualFold(req.Product, "FCSandbox") && req.Version == "2026-05-09":
		switch req.ApiName {
		case "GetVolume", "ListVolumes", "CreateVolume", "UpdateVolume", "DeleteVolume", "GetTeam", "CreateTeam", "DeleteTeam":
			return true
		}
	case strings.EqualFold(req.Product, "ram") && req.Version == "2015-05-01":
		switch req.ApiName {
		case "GetRole", "CreateRole", "DeleteRole", "GetPolicy", "DeletePolicy", "CreatePolicy", "AttachPolicyToRole", "DetachPolicyFromRole", "ListPoliciesForRole":
			return true
		}
	}
	return false
}

func protectedProofMutation(req *openAPIRequest) bool {
	if !strictProviderProofOperation(req) {
		return false
	}
	switch req.ApiName {
	case "CreateVolume", "UpdateVolume", "DeleteVolume", "CreateTeam", "DeleteTeam", "CreateRole", "DeleteRole", "CreatePolicy", "DeletePolicy", "AttachPolicyToRole", "DetachPolicyFromRole":
		return true
	}
	return false
}

// A structured provider throttle proves that the RAM request was rejected
// before mutation. Text-only throttling diagnostics cannot make that promise.
func verifiedRAMMutationThrottle(req *openAPIRequest, err error) bool {
	if !protectedProofMutation(req) || !strings.EqualFold(req.Product, "ram") {
		return false
	}
	code, _, requestID := callerCloudErrorFields(err)
	if code != "Throttling" && !strings.HasPrefix(code, "Throttling.") {
		return false
	}
	for _, status := range [...]int{400, 429, 503} {
		if volumeStructuredErrorProof(err, status, code, code, requestID) {
			return true
		}
	}
	return false
}

func (c *credentialFinalHTTPClient) Call(request *http.Request, transport *http.Transport) (*http.Response, error) {
	c.proofBodyInvalid = false
	if c.capture != nil {
		c.capture.responseObserved = false
		c.capture.headerRequestID = ""
	}
	if c.bearerHeader != "" {
		request.Header.Set(c.bearerHeader, c.bearerToken)
	}
	var response *http.Response
	var err error
	if c.delegate != nil {
		response, err = c.delegate.Call(request, transport)
	} else {
		client := &http.Client{
			Transport: transport,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		}
		response, err = client.Do(request)
	}
	if err == nil && c.strictProofJSON && response != nil && response.Body != nil {
		const maxProofBody = 8 << 20
		body, readErr := io.ReadAll(io.LimitReader(response.Body, maxProofBody+1))
		if len(body) > maxProofBody {
			c.proofBodyInvalid = true
			response.Body = &prefixedResponseBody{Reader: io.MultiReader(bytes.NewReader(body), response.Body), Closer: response.Body}
		} else {
			closeErr := response.Body.Close()
			c.proofBodyInvalid = readErr != nil || closeErr != nil || len(body) == 0
			if !c.proofBodyInvalid {
				_, parseErr := decodeStrictJSON(body)
				c.proofBodyInvalid = parseErr != nil
			}
			if readErr != nil || closeErr != nil {
				response.Body = io.NopCloser(io.MultiReader(bytes.NewReader(body), failedProofBodyReader{err: errors.Join(readErr, closeErr)}))
			} else {
				response.Body = io.NopCloser(bytes.NewReader(body))
			}
		}
	} else if c.strictProofJSON {
		c.proofBodyInvalid = true
	}
	if c.capture != nil {
		c.capture.responseObserved = response != nil
		if response != nil {
			c.capture.headerRequestID = firstNonEmptyString(
				validTelemetryRequestID(response.Header.Get("x-acs-request-id")),
				validTelemetryRequestID(response.Header.Get("x-oss-request-id")),
				validTelemetryRequestID(response.Header.Get("x-fc-request-id")),
			)
		}
	}
	return response, err
}

func (e *darabonbaExecutor) ExecuteOpenAPI(ctx context.Context, req *openAPIRequest) (map[string]any, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.credential != nil {
		e.credential.SetContext(ctx)
	}
	originalHTTPClient := e.client.HttpClient
	capture, _ := ctx.Value(telemetryRequestIDContextKey{}).(*telemetryRequestIDCapture)
	if capture != nil && capture.request != req {
		capture = nil
	}
	proofTransport := &credentialFinalHTTPClient{
		bearerHeader:    e.bearerTokenHeaderKey,
		bearerToken:     e.bearerToken,
		delegate:        originalHTTPClient,
		capture:         capture,
		strictProofJSON: strictProviderProofOperation(req),
	}
	e.client.HttpClient = proofTransport
	originalEndpoint := e.client.Endpoint
	originalRegionID := e.client.RegionId
	originalProductID := e.client.ProductId
	defer func() {
		e.client.HttpClient = originalHTTPClient
		e.client.Endpoint = originalEndpoint
		e.client.RegionId = originalRegionID
		e.client.ProductId = originalProductID
	}()
	body := req.BodyValue()
	reqBodyType := "json"
	if body == nil && len(req.FormParams) > 0 {
		body = stringMapAny(req.FormParams)
		reqBodyType = "formData"
	}
	headers := stringPointerMap(req.Headers)
	if e.bearerTokenHeaderKey != "" {
		if strings.EqualFold(req.Style, "RPC") {
			if req.QueryParams == nil {
				req.QueryParams = map[string]string{}
			}
			req.QueryParams["SignatureType"] = "BEARERTOKEN"
		} else {
			if headers == nil {
				headers = map[string]*string{}
			}
			headers["x-acs-signature-type"] = tea.String("BEARERTOKEN")
		}
	}
	openReq := &openapiClient.OpenApiRequest{
		Query:   stringPointerMap(req.QueryParams),
		Headers: headers,
		Body:    body,
	}
	if strings.TrimSpace(req.Domain) != "" {
		e.client.Endpoint = tea.String(req.Domain)
		openReq.EndpointOverride = tea.String(req.Domain)
	}
	if strings.TrimSpace(req.RegionId) != "" {
		e.client.RegionId = tea.String(req.RegionId)
	}
	if strings.TrimSpace(req.Product) != "" {
		e.client.ProductId = tea.String(req.Product)
	}
	params := &openapiClient.Params{
		Action:      tea.String(req.ApiName),
		Version:     tea.String(req.Version),
		Protocol:    tea.String(req.Scheme),
		Pathname:    tea.String(req.BuildPath()),
		Method:      tea.String(req.Method),
		AuthType:    tea.String(firstNonEmptyString(e.authType, "AK")),
		BodyType:    tea.String("string"),
		ReqBodyType: tea.String(reqBodyType),
		Style:       tea.String(openAPIStyle(req.Style)),
	}
	response, err := e.client.CallApiWithCtx(ctx, params, openReq, &dara.RuntimeOptions{})
	if err != nil {
		if proofTransport.proofBodyInvalid {
			return nil, &unverifiedProviderBodyError{cause: err}
		}
		return nil, err
	}
	if proofTransport.proofBodyInvalid {
		return nil, fmt.Errorf("cloud proof response has ambiguous JSON structure")
	}
	var statusCode int64
	if strictProviderProofOperation(req) {
		switch value := response["statusCode"].(type) {
		case int:
			statusCode = int64(value)
		case int64:
			statusCode = value
		case json.Number:
			switch value.String() {
			case "200":
				statusCode = http.StatusOK
			case "201":
				statusCode = http.StatusCreated
			case "202":
				statusCode = http.StatusAccepted
			}
		}
		volumeCreateStatus := isSandboxProduct(req.Product) && req.ApiName == "CreateVolume" &&
			(statusCode == http.StatusCreated || statusCode == http.StatusAccepted)
		if statusCode != http.StatusOK && !volumeCreateStatus {
			return nil, fmt.Errorf("cloud proof response has an unexpected HTTP status")
		}
	}
	normalized, err := normalizeDarabonbaResponseForOperation(response, isSandboxProduct(req.Product) &&
		(req.ApiName == "CreateVolume" || req.ApiName == "UpdateVolume" || req.ApiName == "GetVolume" || req.ApiName == "ListVolumes"), strictProviderProofOperation(req))
	if err != nil {
		return nil, err
	}
	if isSandboxProduct(req.Product) && req.ApiName == "CreateVolume" &&
		(statusCode == http.StatusCreated || statusCode == http.StatusAccepted) {
		accepted, ok := volumeCreateAcceptance(req, normalized)
		if !ok || !accepted.AllocationConfirmed {
			return nil, ecerrors.Service("InvalidVolumeResponse", i18n.NewLocalizer("en").Message("InvalidVolumeResponse"), false)
		}
	}
	return normalized, nil
}

func (c *OpenAPICaller) Call(ctx context.Context, operation string, request map[string]any) (map[string]any, error) {
	return c.CallRaw(ctx, operation, request)
}

func (c *OpenAPICaller) CallRaw(ctx context.Context, operation string, request map[string]any) (map[string]any, error) {
	if c.isFCTemplate() && operation == "CreateTemplate" {
		c.templateMu.Lock()
		c.templateCreatedID, c.templateCreatedTeam, c.templateCreatedRegion = "", "", ""
		c.templateMu.Unlock()
	}
	if c.scrubsTemplate() {
		c.rememberTemplateSecrets(request, false)
	}
	revealAPIKeyValue := false
	if c.isFCSandboxAPIKey() {
		request, revealAPIKeyValue = extractAPIKeyReveal(request)
	}
	req, err := c.commonRequest(operation, request)
	if err != nil {
		return nil, err
	}
	if c.scrubsTemplate() {
		c.rememberTemplateSecrets(req.BodyValue(), false)
	}
	if c.isFCTemplate() {
		if err := c.validateFCTemplateRequest(req); err != nil {
			return nil, err
		}
	}
	if c.isFCSandboxTemplateCache() {
		if err := c.validateTemplateCacheRequest(req); err != nil {
			return nil, err
		}
	}
	if c.isFCSandboxVolume() {
		if err := c.validateVolumeRequest(req); err != nil {
			return nil, err
		}
	}
	resp, err := c.executeOpenAPIRequest(ctx, operation, req)
	if err != nil {
		if errors.Is(err, ErrCredentialLeaseExpired) || errors.Is(err, ErrCredentialIdentityChanged) {
			return nil, credentialResolutionError(err)
		}
		var providerErr *credentialProviderError
		if errors.As(err, &providerErr) {
			return nil, credentialResolutionError(providerErr)
		}
		originalErr := err
		if c.scrubsTemplate() {
			err = c.scrubTemplateError(err)
		}
		if callerBoolMapValue(request, "DryRun") && isDryRunPassed(originalErr) {
			return map[string]any{"DryRun": true}, nil
		}
		if c.isFCSandboxTemplateCache() {
			code, message, requestID := callerCloudErrorFields(originalErr)
			code = sanitizeTemplateCacheDiagnostic(code)
			message = sanitizeTemplateCacheDiagnostic(message)
			requestID = sanitizeTemplateCacheRequestID(requestID)
			var options []ecerrors.Option
			if requestID != "" {
				options = append(options, ecerrors.WithRequestID(requestID))
			}
			if code != "" || message != "" {
				options = append(options, ecerrors.WithRawCause(code, message))
			}
			if req.ApiName == "DescribeTemplateCache" && templateCacheAbsenceCode(code) {
				if volumeStructuredErrorProof(originalErr, 404, code, "TemplateCacheNotFound", requestID) {
					options = append(options, ecerrors.WithVerifiedProviderResponse())
				}
				return nil, ecerrors.NotFound("NotFound", cloudNotFoundMessage(request, code), options...)
			}
			if isDependencyViolation(originalErr) {
				return nil, ecerrors.Service("DependencyViolation", message, false, options...)
			}
			retryable := isThrottling(originalErr) || (isReadOperation(operation) && isTransientNetworkError(originalErr))
			return nil, ecerrors.Service("CloudAPIError", message, retryable, options...)
		}
		code, message, requestID := callerCloudErrorFields(originalErr)
		notFound := isCloudNotFound(originalErr)
		guardedAbsence := false
		verifiedAbsence := false
		if c.isFCSandboxTeam() {
			notFound = req.ApiName == "GetTeam" && teamAbsenceCode(code)
			guardedAbsence = req.ApiName == "GetTeam"
			verifiedAbsence = req.ApiName == "GetTeam" && volumeStructuredErrorProofWithEnvelope(originalErr, 404, code, "TeamNotFound", requestID, volume404ErrorEnvelopeProof)
		}
		if c.isFCSandboxQuota() {
			notFound = req.ApiName == "DescribeQuota" && quotaAbsenceCode(code)
		}
		if c.isFCSandboxAPIKey() {
			notFound = req.ApiName == "DescribeApiKey" && apiKeyAbsenceCode(code)
		}
		if c.isFCSandboxVolume() {
			guardedAbsence = req.ApiName == "GetVolume"
			notFound = req.ApiName == "GetVolume" && volumeStructuredTransportAbsence(originalErr, code, requestID)
			verifiedAbsence = notFound
		}
		if strings.EqualFold(c.Product, "ram") {
			switch req.ApiName {
			case "GetRole", "DeleteRole", "GetPolicy", "DeletePolicy":
				guardedAbsence = true
				verifiedAbsence = ramFixtureStructuredAbsence(originalErr, req.ApiName, code, requestID)
				notFound = notFound || verifiedAbsence
			}
		}
		if c.isFCTemplate() {
			notFound = req.ApiName == "GetTemplate" && templateAbsenceCode(code)
		}
		options := cloudErrorOptions(err)
		if c.isFCSandboxVolume() {
			options = volumeDiagnosticOptions(code, message, requestID, false)
		}
		if protectedProofMutation(req) {
			// A mutation needs operation-specific rejection or absence proof.
			options = cloudErrorOptionsWithVerified(err, false)
			if c.isFCSandboxVolume() {
				options = volumeDiagnosticOptions(code, message, requestID, false)
			}
		}
		if guardedAbsence {
			options = cloudErrorOptionsWithVerified(err, verifiedAbsence)
			if c.isFCSandboxVolume() {
				options = volumeDiagnosticOptions(code, message, requestID, verifiedAbsence)
			}
		}
		if notFound {
			notFoundMessage := cloudNotFoundMessage(request, code)
			if c.scrubsTemplate() {
				notFoundMessage = c.scrubTemplateText(callerSanitizeCloudError(errors.New(notFoundMessage)))
			}
			return nil, ecerrors.NotFound("NotFound", notFoundMessage, options...)
		}
		structuredCreateConflict := c.isFCSandboxVolume() && req.ApiName == "CreateVolume" && volumeStructuredCreateConflict(originalErr, code, requestID)
		structuredDeleteRejection := c.isFCSandboxVolume() && req.ApiName == "DeleteVolume" && (volumeStructuredErrorProof(originalErr, 403, code, "Forbidden", requestID) || volumeStructuredErrorProof(originalErr, 403, code, "NoPermission", requestID))
		teamCreateStatus := 0
		if c.isFCSandboxTeam() && req.ApiName == "CreateTeam" {
			teamCreateStatus = teamCreateRejectionStatus(code)
		}
		structuredTeamCreateRejection := teamCreateStatus != 0 && volumeStructuredErrorProof(originalErr, teamCreateStatus, code, code, requestID)
		structuredRAMFixtureRejection := strings.EqualFold(c.Product, "ram") && (req.ApiName == "CreatePolicy" || req.ApiName == "CreateRole" || req.ApiName == "AttachPolicyToRole") && (volumeStructuredErrorProof(originalErr, 403, code, "Forbidden", requestID) || volumeStructuredErrorProof(originalErr, 403, code, "NoPermission", requestID) || volumeStructuredErrorProof(originalErr, 400, code, "InvalidParameter", requestID))
		if isDependencyViolation(originalErr) && !structuredCreateConflict && !structuredDeleteRejection && !structuredTeamCreateRejection && !structuredRAMFixtureRejection {
			if c.isFCSandboxVolume() {
				return nil, ecerrors.Service("DependencyViolation", sanitizeTemplateCacheDiagnostic(message), false, options...)
			}
			return nil, ecerrors.Service("DependencyViolation", callerCloudErrorMessage(err), false, options...)
		}
		retryable := isThrottling(originalErr) || (isReadOperation(operation) && isTransientNetworkError(originalErr))
		if protectedProofMutation(req) && !verifiedRAMMutationThrottle(req, originalErr) {
			retryable = false
		}
		if c.isFCSandboxVolume() && req.ApiName == "CreateVolume" {
			// A generic typed 404 is diagnostic. Only the exact CreateVolume
			// conflict response can prove that this invocation allocated nothing.
			options = cloudErrorOptionsWithVerified(err, structuredCreateConflict)
			options = volumeDiagnosticOptions(code, message, requestID, structuredCreateConflict)
			retryable = false
		} else if structuredDeleteRejection || structuredTeamCreateRejection || structuredRAMFixtureRejection {
			options = cloudErrorOptionsWithVerified(err, true)
			if c.isFCSandboxVolume() {
				options = volumeDiagnosticOptions(code, message, requestID, true)
			}
			retryable = false
		}
		if c.isFCSandboxVolume() {
			return nil, ecerrors.Service("CloudAPIError", sanitizeTemplateCacheDiagnostic(message), retryable, options...)
		}
		return nil, ecerrors.Service("CloudAPIError", callerCloudErrorMessage(err), retryable, options...)
	}
	if c.isFCSandboxTemplateCache() {
		resp = scrubTemplateCacheResponse(resp, req.ApiName)
	}
	if c.isFCSandboxVolume() {
		resp = scrubVolumeResponse(resp)
	}
	if c.isFCSandboxAPIKey() {
		resp = redactSandboxKeyResponse(resp, req.ApiName, revealAPIKeyValue)
	}
	if c.Resource != "" {
		if err := c.resourceResponseError(req, resp); err != nil {
			if c.isFCSandboxVolume() && req.ApiName == "CreateVolume" {
				var app *ecerrors.AppError
				if errors.As(err, &app) && app.Payload().Code == "InvalidVolumeResponse" {
					if accepted, ok := volumeCreateAcceptance(req, resp); ok {
						err = ecerrors.WithDetails(err, ecerrors.WithAcceptedVolume(accepted))
					}
				}
			}
			if c.scrubsTemplate() && !c.isFCTemplate() {
				err = c.scrubRoutedResponseError(err)
			}
			return nil, err
		}
	}
	if c.isFCTemplate() && req.ApiName == "CreateTemplate" {
		c.templateMu.Lock()
		c.templateCreatedID, _ = resp["templateID"].(string)
		c.templateCreatedRegion = req.RegionId
		if body, ok := req.BodyValue().(map[string]any); ok {
			c.templateCreatedTeam, _ = body["teamID"].(string)
		}
		c.templateMu.Unlock()
	}
	if c.isFCSandboxTeam() || c.isFCSandboxTemplateCache() || c.isFCSandboxQuota() || c.isFCSandboxVolume() || c.isFCSandboxAPIKey() {
		// Hooks and probes retain successful request IDs in later errors.
		// Normalize at the provider boundary before any consumer can retain it.
		if requestID, ok := resp["requestId"].(string); ok {
			normalized := make(map[string]any, len(resp))
			for key, value := range resp {
				normalized[key] = value
			}
			if c.isFCSandboxTemplateCache() || c.isFCSandboxVolume() {
				normalized["requestId"] = sanitizeTemplateCacheRequestID(requestID)
			} else {
				normalized["requestId"] = callerSanitizeCloudError(errors.New(requestID))
			}
			resp = normalized
		}
	}
	if c.scrubsTemplate() {
		resp = c.scrubTemplateResponse(req, resp)
	}
	return resp, nil
}

func openAPIBusinessError(response map[string]any) error {
	code, message, requestID, failed := openAPIBusinessFields(response)
	if !failed {
		return nil
	}
	return ecerrors.Service("CloudAPIError", message, false,
		ecerrors.WithRequestID(requestID),
		ecerrors.WithRawCause(code, message),
	)
}

func openAPIBusinessFields(response map[string]any) (code, message, requestID string, failed bool) {
	rawCode, ok := response["Code"]
	if !ok {
		return "", "", "", false
	}
	code = strings.TrimSpace(fmt.Sprint(rawCode))
	switch strings.ToLower(code) {
	case "", "0", "200", "ok", "success", "successful":
		return code, "", "", false
	}
	message = strings.TrimSpace(fmt.Sprint(response["Message"]))
	if message == "" || message == "<nil>" {
		message = "Alibaba Cloud API returned an unsuccessful business response"
	}
	requestID = strings.TrimSpace(fmt.Sprint(response["RequestId"]))
	return code, message, requestID, true
}

// executeOpenAPIRequest calls OpenAPI, retrying with exponential backoff and
// full jitter while the cloud reports throttling (safe for any operation, since
// throttled requests are rejected before processing) or a transient network
// error on a read-only operation (where a duplicate has no side effect). Other
// errors return immediately. Retrying stops at the attempt limit or when ctx is
// done, in which case the last error is surfaced (it is the actionable cause).
func (c *OpenAPICaller) executeOpenAPIRequest(ctx context.Context, operation string, req *openAPIRequest) (map[string]any, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	lease, _ := ctx.Value(credentialLeaseContextKey{}).(*credentialLease)
	if lease == nil || lease.owner != c {
		var err error
		lease, err = c.acquireCredentialLease(withCredentialOperationRegion(ctx, req.RegionId))
		if err != nil {
			return nil, err
		}
	}
	executor := lease.executor
	credentialKey := lease.credentialKey
	attempts := c.retryMaxAttempts
	if attempts <= 0 {
		attempts = defaultThrottleMaxAttempts
	}
	// A later reply cannot settle an uncertain earlier mutation attempt.
	// A paired EventBridge delete is keyed by name. Any retry must first
	// revalidate the original generation in the ACR workflow.
	pairedDelete := c.Resource == "event-rule" && strings.EqualFold(req.Product, "eventbridge") && operation == "DeleteRule"
	if pairedDelete || (protectedProofMutation(req) && !strings.EqualFold(req.Product, "ram")) {
		attempts = 1
	}
	base := c.retryBaseInterval
	if base <= 0 {
		base = defaultThrottleBaseInterval
	}
	maxInterval := c.retryMaxInterval
	if maxInterval < base {
		maxInterval = defaultThrottleMaxInterval
	}
	if maxInterval < base {
		maxInterval = base
	}
	sleep := c.sleepFn
	if sleep == nil {
		sleep = sleepWithContext
	}

	var lastErr error
	session := telemetry.FromContext(ctx)
	operationID := session.NextOperationID()
	for attempt := 0; attempt < attempts; attempt++ {
		if session != nil {
			session.RegisterIdentity(credentialKey, lease.identity)
		}
		endSpan := session.StartAPI(telemetry.APIRequest{
			Service:         req.Product,
			API:             req.ApiName,
			APIVersion:      req.Version,
			Transport:       "darabonba",
			OperationID:     operationID,
			Attempt:         attempt + 1,
			RetryObservable: true,
		})
		capture := &telemetryRequestIDCapture{request: req}
		attemptCtx := ctx
		if session != nil {
			attemptCtx = context.WithValue(ctx, telemetryRequestIDContextKey{}, capture)
		}
		resp, err := executor.ExecuteOpenAPI(attemptCtx, req)
		if err == nil && c.isFCSandboxTemplateCache() {
			// Validate the same normalized cache state returned to CallRaw.
			resp = scrubTemplateCacheResponse(resp, req.ApiName)
		}
		if err == nil && c.isFCSandboxVolume() {
			resp = scrubVolumeResponse(resp)
		}
		spanErr := err
		if c.scrubsTemplate() {
			c.rememberTemplateSecrets(resp, false)
			spanErr = c.scrubTemplateError(err)
		}
		if spanErr == nil && c.Resource != "" {
			spanErr = c.resourceResponseError(req, resp)
		}
		requestID := telemetryRequestIDForRequest(req, resp, spanErr, capture)
		if c.scrubsTemplate() {
			requestID = validTelemetryRequestID(c.scrubTemplateRequestID(requestID))
		}
		if c.isFCSandboxTemplateCache() || c.isFCSandboxVolume() {
			// CallRaw scrubs the provider response after this span ends.
			requestID = sanitizeTemplateCacheRequestID(requestID)
		}
		endSpan(telemetry.APIResult{
			Err:       spanErr,
			RequestID: requestID,
		})
		if err == nil {
			return resp, nil
		}
		retryable := isThrottling(err) || (isReadOperation(operation) && isTransientNetworkError(err))
		if protectedProofMutation(req) && !verifiedRAMMutationThrottle(req, err) {
			retryable = false
		}
		if !retryable {
			return nil, err
		}
		lastErr = err
		if attempt == attempts-1 {
			break
		}
		if serr := sleep(ctx, throttleBackoff(attempt, base, maxInterval)); serr != nil {
			break
		}
	}
	return nil, lastErr
}

// throttleBackoff returns base*2^attempt capped at max, with full jitter applied
// (a uniformly random duration in [d/2, d]) to spread out retries.
func throttleBackoff(attempt int, base, max time.Duration) time.Duration {
	d := base
	for i := 0; i < attempt; i++ {
		d *= 2
		if d >= max {
			d = max
			break
		}
	}
	if d > max {
		d = max
	}
	half := d / 2
	if half <= 0 {
		return d
	}
	return half + time.Duration(rand.Int63n(int64(half)+1))
}

func sleepWithContext(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func (c *OpenAPICaller) commonRequest(operation string, values map[string]any) (*openAPIRequest, error) {
	code := c.Product
	// Explicit raw calls always use the product selected by the caller.
	if c.Resource != "" && strings.EqualFold(code, "Sandbox") && LegacySandboxRegion(firstNonEmptyString(c.endpointRegion, callerStringMapValue(values, "RegionId"), c.Region)) {
		code = "FCSandbox"
	}
	product, ok := OpenAPIProductByCode(code, c.Profile.Language)
	if !ok {
		return nil, ecerrors.Client("UnsupportedProduct", "product "+c.Product+" is not supported")
	}
	operationName, ok := OpenAPIOperationName(product, operation)
	if !ok {
		return nil, ecerrors.Client("UnsupportedOperation", "operation "+operation+" is not supported")
	}
	api, ok := OpenAPIOperationDetailFor(c.Profile.Language, product, operationName)
	if !ok {
		return nil, ecerrors.Client("UnsupportedOperation", "operation "+operation+" is not supported")
	}
	req := newOpenAPIRequest()
	req.Product = product.Code
	req.Version = product.Version
	req.ApiName = operationName
	req.RegionId = firstNonEmptyString(callerStringMapValue(values, "RegionId"), c.Region)
	if req.RegionId != "" && !ecconfig.ValidRegion(req.RegionId) {
		return nil, ecerrors.Client("InvalidRegion", "region is not supported")
	}
	endpoint, err := c.productEndpoint(product, firstNonEmptyString(c.endpointRegion, req.RegionId))
	if err != nil {
		return nil, err
	}
	req.Domain = endpoint
	req.Scheme = openAPIProtocol(api.Protocol)
	req.Method = openAPIMethod(api.Method)
	req.PathPattern = api.PathPattern
	req.Style = api.Style
	req.responseRequestIDFields = api.responseRequestIDFields
	body, bodyKeys, err := openAPIRequestBody(&api, values)
	if err != nil {
		return nil, err
	}
	if req.RegionId != "" && api.FindParameter("RegionId") != nil {
		if err := setOpenAPIParam(req, &api, "RegionId", req.RegionId); err != nil {
			return nil, err
		}
	}
	for key, value := range values {
		if key == "RegionId" {
			continue
		}
		if bodyKeys[key] {
			continue
		}
		if err := setOpenAPIParam(req, &api, key, value); err != nil {
			return nil, err
		}
	}
	if body != nil {
		if err := setOpenAPIBody(req, body); err != nil {
			return nil, err
		}
	}
	return req, nil
}

func openAPIMethod(methodText string) string {
	method := strings.ToUpper(methodText)
	if strings.Contains(method, "POST") {
		return "POST"
	}
	if strings.Contains(method, "GET") {
		return "GET"
	}
	if strings.Contains(method, "PUT") {
		return "PUT"
	}
	if strings.Contains(method, "PATCH") {
		return "PATCH"
	}
	if strings.Contains(method, "DELETE") {
		return "DELETE"
	}
	return "GET"
}

func openAPIProtocol(protocol string) string {
	lowered := strings.ToLower(protocol)
	if strings.HasPrefix(lowered, "https") {
		return "https"
	}
	for _, part := range strings.Split(lowered, "|") {
		if strings.TrimSpace(part) == "https" {
			return "https"
		}
	}
	return "http"
}

func (c *OpenAPICaller) productEndpoint(product OpenAPIProduct, region string) (string, error) {
	productCode := firstNonEmptyString(product.Code, c.Product)
	if c.endpointResolver != nil {
		endpoint, err := c.endpointResolver(product, region, "")
		if err != nil {
			return "", ecerrors.Client("UnknownEndpoint", err.Error())
		}
		return normalizeProductEndpoint(productCode, region, "", endpoint), nil
	}
	endpoint := metadataEndpoint(product.Endpoints, region, "")
	endpoint = normalizeProductEndpoint(productCode, region, "", endpoint)
	if endpoint == "" {
		endpoint = inferRegionalEndpoint(productCode, region, "")
	}
	return endpoint, nil
}

func setOpenAPIParam(req *openAPIRequest, api *OpenAPIOperationDetail, key string, value any) error {
	out := req.QueryParams
	if param := api.FindParameter(key); param != nil {
		switch param.Position {
		case "", "Query":
			out = req.QueryParams
		case "Body", "FormData":
			if req.FormParams == nil {
				req.FormParams = map[string]string{}
			}
			out = req.FormParams
		case "Path":
			out = req.PathParams
		case "Header", "header":
			out = req.Headers
		case "Domain":
			return nil
		default:
			return fmt.Errorf("unknown parameter position; %s is %s", param.Name, param.Position)
		}
		return setOpenAPIParamValue(out, param, key, value)
	}
	return setQueryParam(out, key, value)
}

func setOpenAPIParamValue(out map[string]string, param *OpenAPIParameter, key string, value any) error {
	if param == nil {
		return setQueryParam(out, key, value)
	}
	if strings.EqualFold(param.Type, "Json") || param.ParamStyle == "json" {
		return setJSONParam(out, key, value)
	}
	v := reflect.ValueOf(value)
	if param.Type == "RepeatList" && param.ParamStyle == "simple" && v.IsValid() && (v.Kind() == reflect.Slice || v.Kind() == reflect.Array) {
		if v.Len() > 0 {
			items := make([]string, v.Len())
			for i := range items {
				items[i] = fmt.Sprint(v.Index(i).Interface())
			}
			out[key] = strings.Join(items, ",")
		}
		return nil
	}
	if param.ParamStyle == "flat" || param.ParamStyle == "repeatList" {
		if param.Type == "RepeatList" && v.IsValid() && (v.Kind() == reflect.Slice || v.Kind() == reflect.Array) {
			// Keep the existing tag-assignment shorthand at the CLI boundary.
			if tags, ok := value.([]string); ok && (key == "Tag" || key == "TemplateTag") {
				return setTagParams(out, key, tags)
			}
			item := param.Element
			if item == nil && len(param.SubParameters) > 0 {
				// Compatibility for metadata that predates explicit elements.
				item = &OpenAPIParameter{Type: "Struct", SubParameters: param.SubParameters}
			}
			if item != nil && item.ParamStyle == "" {
				inherited := *item
				inherited.ParamStyle = param.ParamStyle
				item = &inherited
			}
			for i := 0; i < v.Len(); i++ {
				if err := setOpenAPIParamValue(out, item, key+"."+strconv.Itoa(i+1), v.Index(i).Interface()); err != nil {
					return err
				}
			}
			return nil
		}
		if param.Type == "Struct" && v.IsValid() && v.Kind() == reflect.Map && v.Type().Key().Kind() == reflect.String {
			iter := v.MapRange()
			for iter.Next() {
				name := iter.Key().String()
				child := findOpenAPIParameter(param.SubParameters, name)
				if child == nil {
					child = param.Value
				}
				if child != nil && child.ParamStyle == "" {
					inherited := *child
					inherited.ParamStyle = param.ParamStyle
					child = &inherited
				}
				if err := setOpenAPIParamValue(out, child, key+"."+name, iter.Value().Interface()); err != nil {
					return err
				}
			}
			return nil
		}
	}
	return setQueryParam(out, key, value)
}

func setJSONParam(out map[string]string, key string, value any) error {
	switch typed := value.(type) {
	case nil:
		return nil
	case string:
		if strings.TrimSpace(typed) != "" {
			out[key] = typed
		}
		return nil
	default:
		raw, err := json.Marshal(typed)
		if err != nil {
			return err
		}
		out[key] = string(raw)
		return nil
	}
}

func openAPIRequestBody(api *OpenAPIOperationDetail, values map[string]any) (any, map[string]bool, error) {
	used := map[string]bool{}
	bodyParam := openAPIBodyParameter(api)
	if bodyParam == nil {
		return nil, used, nil
	}
	bodyName := bodyParam.Name
	if body, ok := values[bodyName]; ok {
		used[bodyName] = true
		if isEmptyOpenAPIBody(body) {
			return nil, used, nil
		}
		return body, used, nil
	}
	body, err := flatOpenAPIBody(values, used, bodyName, bodyParam)
	if err != nil || isEmptyOpenAPIBody(body) {
		return nil, used, err
	}
	return body, used, nil
}

func openAPIBodyParameter(api *OpenAPIOperationDetail) *OpenAPIParameter {
	if openAPIStyle(api.Style) != "ROA" {
		return nil
	}
	for i := range api.Parameters {
		param := &api.Parameters[i]
		if strings.EqualFold(param.Position, "Body") && strings.EqualFold(param.Name, "body") {
			return param
		}
	}
	for i := range api.Parameters {
		param := &api.Parameters[i]
		if strings.EqualFold(param.Position, "Body") {
			return param
		}
	}
	return nil
}

func flatOpenAPIBody(values map[string]any, used map[string]bool, bodyName string, bodyParam *OpenAPIParameter) (any, error) {
	var object map[string]any
	var items []any
	prefix := bodyName + "."
	for key, value := range values {
		if !strings.HasPrefix(key, prefix) || isEmptyOpenAPIBody(value) {
			continue
		}
		used[key] = true
		parts := strings.Split(strings.TrimPrefix(key, prefix), ".")
		if len(parts) == 0 || parts[0] == "" {
			return nil, fmt.Errorf("invalid body field %q", key)
		}
		value = coerceOpenAPIBodyValue(value, openAPIBodyParameterAtPath(bodyParam, parts))
		index, err := strconv.Atoi(parts[0])
		if err == nil {
			if index < 1 {
				return nil, fmt.Errorf("invalid body array index in %q", key)
			}
			if object != nil {
				return nil, fmt.Errorf("body cannot mix object and array fields")
			}
			for len(items) < index {
				items = append(items, nil)
			}
			if len(parts) == 1 {
				items[index-1] = value
				continue
			}
			item, ok := items[index-1].(map[string]any)
			if !ok {
				item = map[string]any{}
				items[index-1] = item
			}
			assignNestedOpenAPIField(item, parts[1:], value)
			continue
		}
		if items != nil {
			return nil, fmt.Errorf("body cannot mix object and array fields")
		}
		if object == nil {
			object = map[string]any{}
		}
		assignNestedOpenAPIField(object, parts, value)
	}
	if items != nil {
		return items, nil
	}
	return object, nil
}

func openAPIBodyParameterAtPath(body *OpenAPIParameter, parts []string) *OpenAPIParameter {
	current := body
	for _, part := range parts {
		if _, err := strconv.Atoi(part); err == nil {
			continue
		}
		if current == nil || len(current.SubParameters) == 0 {
			return current
		}
		var next *OpenAPIParameter
		for i := range current.SubParameters {
			if current.SubParameters[i].Name == part {
				next = &current.SubParameters[i]
				break
			}
		}
		if next == nil {
			return current
		}
		current = next
	}
	return current
}

func coerceOpenAPIBodyValue(value any, parameter *OpenAPIParameter) any {
	if parameter == nil {
		return value
	}
	switch strings.ToLower(parameter.Type) {
	case "struct", "repeatlist", "json", "object", "array":
	default:
		return value
	}
	text, ok := value.(string)
	if !ok {
		return value
	}
	trimmed := strings.TrimSpace(text)
	if trimmed == "" || (trimmed[0] != '{' && trimmed[0] != '[') {
		return value
	}
	var decoded any
	decoder := json.NewDecoder(strings.NewReader(trimmed))
	decoder.UseNumber()
	if err := decoder.Decode(&decoded); err != nil {
		return value
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return value
	}
	return decoded
}

func assignNestedOpenAPIField(object map[string]any, parts []string, value any) {
	current := object
	for i, part := range parts {
		if i == len(parts)-1 {
			current[part] = value
			return
		}
		next, ok := current[part].(map[string]any)
		if !ok {
			next = map[string]any{}
			current[part] = next
		}
		current = next
	}
}

func setOpenAPIBody(req *openAPIRequest, value any) error {
	if text, ok := value.(string); ok {
		if strings.TrimSpace(text) == "" {
			return nil
		}
		req.SetContent([]byte(text))
		req.SetContentType("application/json")
		return nil
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	req.SetContent(raw)
	req.SetContentType("application/json")
	return nil
}

func isEmptyOpenAPIBody(value any) bool {
	switch typed := value.(type) {
	case nil:
		return true
	case string:
		return strings.TrimSpace(typed) == ""
	case []any:
		return len(typed) == 0
	case []map[string]any:
		return len(typed) == 0
	case map[string]any:
		return len(typed) == 0
	default:
		return false
	}
}

func normalizeProductEndpoint(productCode string, region string, endpointType string, endpoint string) string {
	if !strings.EqualFold(productCode, "Tag") || region == "" {
		return endpoint
	}
	if strings.EqualFold(endpointType, "vpc") {
		return "tag-vpc." + region + ".aliyuncs.com"
	}
	if endpoint == "" || endpoint == "tag.aliyuncs.com" {
		return "tag." + region + ".aliyuncs.com"
	}
	return endpoint
}

func inferRegionalEndpoint(productCode string, region string, endpointType string) string {
	if endpoint := fallbackGlobalEndpoint(productCode); endpoint != "" {
		return endpoint
	}
	if region != "" {
		code := strings.ToLower(productCode)
		if strings.EqualFold(endpointType, "vpc") {
			return code + "-vpc." + region + ".aliyuncs.com"
		}
		return code + "." + region + ".aliyuncs.com"
	}
	return ""
}

func metadataEndpoint(endpoints map[string]OpenAPIEndpoint, region string, endpointType string) string {
	if len(endpoints) == 0 {
		return ""
	}
	endpoint := endpoints[region]
	global := endpoints[""]
	if strings.EqualFold(endpointType, "vpc") {
		return firstNonEmptyString(endpoint.VPC, endpoint.Public, global.VPC, global.Public)
	}
	return firstNonEmptyString(endpoint.Public, global.Public)
}

func fallbackGlobalEndpoint(productCode string) string {
	switch strings.ToLower(productCode) {
	case "resourcemanager":
		return "resourcemanager.aliyuncs.com"
	default:
		return ""
	}
}

func setQueryParam(out map[string]string, key string, value any) error {
	switch typed := value.(type) {
	case string:
		if typed != "" {
			out[key] = typed
		}
	case bool:
		out[key] = strconv.FormatBool(typed)
	case int:
		out[key] = strconv.Itoa(typed)
	case int64:
		out[key] = strconv.FormatInt(typed, 10)
	case float64:
		out[key] = strconv.FormatFloat(typed, 'f', -1, 64)
	case []string:
		if key == "Tag" || key == "TemplateTag" {
			return setTagParams(out, key, typed)
		}
		if key == "ResourceGroupIds" {
			setRepeatedStringParams(out, key, typed)
			return nil
		}
		if isJSONArrayStringListParam(key) {
			raw, err := json.Marshal(typed)
			if err != nil {
				return err
			}
			out[key] = string(raw)
			return nil
		}
		if len(typed) > 0 {
			out[key] = strings.Join(typed, ",")
		}
	case []any:
		if isJSONArrayStringListParam(key) {
			values := make([]string, len(typed))
			for i, item := range typed {
				stringValue, ok := item.(string)
				if !ok {
					out[key] = fmt.Sprint(typed)
					return nil
				}
				values[i] = stringValue
			}
			raw, err := json.Marshal(values)
			if err != nil {
				return err
			}
			out[key] = string(raw)
			return nil
		}
		out[key] = fmt.Sprint(value)
	default:
		if value != nil {
			out[key] = fmt.Sprint(value)
		}
	}
	return nil
}

func isJSONArrayStringListParam(key string) bool {
	return strings.HasSuffix(key, "Ids") || key == "NodeIdList" || key == "Nodes"
}

func setRepeatedStringParams(out map[string]string, key string, values []string) {
	for i, value := range values {
		if value == "" {
			continue
		}
		out[key+"."+strconv.Itoa(i+1)] = value
	}
}

func setTagParams(out map[string]string, key string, tags []string) error {
	assignments, err := parseTagAssignments(tags)
	if err != nil {
		return err
	}
	for i, tag := range assignments {
		index := strconv.Itoa(i + 1)
		out[key+"."+index+".Key"] = tag.Key
		out[key+"."+index+".Value"] = tag.Value
	}
	return nil
}

func decodeOpenAPIResponse(raw string) (map[string]any, error) {
	return decodeOpenAPIResponseWithNumbers(raw, false)
}

func decodeOpenAPIResponseWithNumbers(raw string, preserveNumbers bool) (map[string]any, error) {
	if raw == "" {
		return map[string]any{}, nil
	}
	decoded, err := decodeStrictJSONWithNumbers([]byte(raw), preserveNumbers)
	if err != nil {
		return nil, ecerrors.Service("CloudAPIError", "Alibaba Cloud API returned non-JSON response", false)
	}
	switch typed := decoded.(type) {
	case map[string]any:
		return typed, nil
	case []any:
		return map[string]any{
			"items":                     typed,
			topLevelArrayResponseMarker: true,
		}, nil
	default:
		return nil, ecerrors.Service("CloudAPIError", "Alibaba Cloud API returned unsupported JSON response", false)
	}
}

func normalizeDarabonbaResponse(response map[string]any) (map[string]any, error) {
	return normalizeDarabonbaResponseForRequest(response, false)
}

func normalizeDarabonbaResponseForRequest(response map[string]any, preserveNumbers bool) (map[string]any, error) {
	return normalizeDarabonbaResponseForOperation(response, preserveNumbers, true)
}

func normalizeDarabonbaResponseForOperation(response map[string]any, preserveNumbers, strictProof bool) (map[string]any, error) {
	if response == nil {
		return map[string]any{}, nil
	}
	if body, ok := response["body"]; ok {
		switch typed := body.(type) {
		case map[string]any:
			return typed, nil
		case []any:
			return map[string]any{
				"items":                     typed,
				topLevelArrayResponseMarker: true,
			}, nil
		case string:
			if strictProof {
				return decodeOpenAPIResponseWithNumbers(typed, preserveNumbers)
			}
			return decodeOrdinaryOpenAPIResponse(typed, preserveNumbers)
		case nil:
			return map[string]any{}, nil
		default:
			return nil, ecerrors.Service("CloudAPIError", "Alibaba Cloud API returned unsupported JSON response", false)
		}
	}
	return response, nil
}

func decodeOrdinaryOpenAPIResponse(raw string, preserveNumbers bool) (map[string]any, error) {
	if raw == "" {
		return map[string]any{}, nil
	}
	decoder := json.NewDecoder(strings.NewReader(raw))
	if preserveNumbers {
		decoder.UseNumber()
	}
	var decoded any
	if err := decoder.Decode(&decoded); err != nil {
		return nil, ecerrors.Service("CloudAPIError", "Alibaba Cloud API returned non-JSON response", false)
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return nil, ecerrors.Service("CloudAPIError", "Alibaba Cloud API returned non-JSON response", false)
	}
	switch typed := decoded.(type) {
	case map[string]any:
		return typed, nil
	case []any:
		return map[string]any{"items": typed, topLevelArrayResponseMarker: true}, nil
	default:
		return nil, ecerrors.Service("CloudAPIError", "Alibaba Cloud API returned unsupported JSON response", false)
	}
}

func stringPointerMap(values map[string]string) map[string]*string {
	if len(values) == 0 {
		return nil
	}
	out := make(map[string]*string, len(values))
	for key, value := range values {
		out[key] = tea.String(value)
	}
	return out
}

func stringMapAny(values map[string]string) map[string]any {
	if len(values) == 0 {
		return nil
	}
	out := make(map[string]any, len(values))
	for key, value := range values {
		out[key] = value
	}
	return out
}

func openAPIStyle(style string) string {
	switch strings.ToLower(style) {
	case "roa", "restful":
		return "ROA"
	default:
		return "RPC"
	}
}

func firstNonEmptyString(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func callerStringMapValue(values map[string]any, key string) string {
	value, ok := values[key]
	if !ok || value == nil {
		return ""
	}
	switch typed := value.(type) {
	case string:
		return typed
	case fmt.Stringer:
		return typed.String()
	default:
		return fmt.Sprint(typed)
	}
}

func callerBoolMapValue(values map[string]any, key string) bool {
	value, ok := values[key].(bool)
	return ok && value
}

func callerSanitizeCloudError(err error) string {
	if err == nil {
		return ""
	}
	message := err.Error()
	if sensitiveCredentialFieldPattern.MatchString(message) || sensitiveCredentialColonPattern.MatchString(message) {
		return "Alibaba Cloud API request failed"
	}
	message = redactCredentialBearingURLs(message)
	message = redactSensitiveAssignments(message)
	message = redactDenyPrincipal(message)
	return message
}

func callerCloudErrorMessage(err error) string {
	_, message, _ := callerCloudErrorFields(err)
	return message
}

// SDK messages include a formatted HTTP status and request ID. Read the
// structured fields and original body instead of parsing that display string.
// Only selected public fields leave this boundary; Data can contain credentials.
func callerCloudErrorFields(err error) (code, message, requestID string) {
	if err == nil {
		return "", "", ""
	}
	var nativeErr *nativeTemplateCloudError
	if errors.As(err, &nativeErr) {
		return nativeErr.code, nativeErr.message, nativeErr.requestID
	}
	var responseErr dara.ResponseError
	var teaErr *tea.SDKError
	var daraErr *dara.SDKError
	var data map[string]any
	var encodedData string
	switch {
	case errors.As(err, &responseErr):
		code, message = tea.StringValue(responseErr.GetCode()), responseErr.Error()
		data = responseErr.GetData()
		if withRequestID, ok := responseErr.(interface{ GetRequestId() *string }); ok {
			requestID = tea.StringValue(withRequestID.GetRequestId())
		}
	case errors.As(err, &teaErr):
		code, message = tea.StringValue(teaErr.Code), tea.StringValue(teaErr.Message)
		encodedData = tea.StringValue(teaErr.Data)
	case errors.As(err, &daraErr):
		code, message = tea.StringValue(daraErr.Code), tea.StringValue(daraErr.Message)
		encodedData = tea.StringValue(daraErr.Data)
	default:
		return ecerrors.ParseCloudError(callerSanitizeCloudError(err))
	}
	if encodedData != "" {
		// TeaSDKError can JSON-encode an already encoded Dara Data string.
		var wrapped string
		if json.Unmarshal([]byte(encodedData), &wrapped) == nil {
			encodedData = wrapped
		}
		_ = json.Unmarshal([]byte(encodedData), &data)
	}
	bodyField := func(keys ...string) string {
		for _, key := range keys {
			if value, ok := data[key].(string); ok && value != "" {
				return value
			}
		}
		return ""
	}
	code = firstNonEmptyString(code, bodyField("Code", "code"))
	message = firstNonEmptyString(bodyField("Message", "message"), message)
	requestID = firstNonEmptyString(requestID, bodyField("RequestId", "requestId", "requestid"))
	return callerSanitizeCloudError(errors.New(code)),
		callerSanitizeCloudError(errors.New(message)),
		callerSanitizeCloudError(errors.New(requestID))
}

func cloudErrorOptions(err error) []ecerrors.Option {
	var unverified *unverifiedProviderBodyError
	if errors.As(err, &unverified) {
		return cloudErrorOptionsWithVerified(err, false)
	}
	code, _, _ := callerCloudErrorFields(err)
	var responseErr dara.ResponseError
	var teaErr *tea.SDKError
	var daraErr *dara.SDKError
	verified := errors.As(err, &responseErr) && responseErr.GetStatusCode() != nil && *responseErr.GetStatusCode() == 404 ||
		errors.As(err, &teaErr) && teaErr.StatusCode != nil && *teaErr.StatusCode == 404 ||
		errors.As(err, &daraErr) && daraErr.StatusCode != nil && *daraErr.StatusCode == 404
	return cloudErrorOptionsWithVerified(err, verified && code != "")
}

func cloudErrorOptionsWithVerified(err error, verified bool) []ecerrors.Option {
	code, message, requestID := callerCloudErrorFields(err)
	options := make([]ecerrors.Option, 0, 3)
	if verified {
		options = append(options, ecerrors.WithVerifiedProviderResponse())
	}
	if requestID != "" {
		options = append(options, ecerrors.WithRequestID(requestID))
	}
	if code != "" || message != "" {
		options = append(options, ecerrors.WithRawCause(code, message))
	}
	return options
}

func volumeDiagnosticOptions(code, message, requestID string, verified bool) []ecerrors.Option {
	options := make([]ecerrors.Option, 0, 3)
	if verified {
		options = append(options, ecerrors.WithVerifiedProviderResponse())
	}
	if clean := sanitizeTemplateCacheRequestID(requestID); clean != "" {
		options = append(options, ecerrors.WithRequestID(clean))
	}
	code, message = sanitizeTemplateCacheDiagnostic(code), sanitizeTemplateCacheDiagnostic(message)
	if code != "" || message != "" {
		options = append(options, ecerrors.WithRawCause(code, message))
	}
	return options
}

var (
	credentialURLPattern            = regexp.MustCompile(`(?i)https?://[^\s"]+`)
	sensitiveCredentialFieldPattern = regexp.MustCompile(`(?i)(?:access[_-]?key[_-]?secret|security[_-]?token|sts[_-]?token|bearer[_-]?token|oauth[_-]?(?:access|refresh)[_-]?token|access[_-]?token|refresh[_-]?token)["']?\s*[:=]`)
	sensitiveCredentialColonPattern = regexp.MustCompile(`(?i)(?:^|[^a-z0-9_])(?:password|passwd|pwd|token|api[_-]?key|client[_-]?secret|authorization)["']?\s*:`)
	sensitiveAssignmentPattern      = regexp.MustCompile(`(?i)(^|[\s?&])(?:AccessKeyId|SignatureNonce|Signature|SecurityToken|BearerToken|RefreshToken|Password|Passwd|Pwd|Token|Api[_-]?Key|Client[_-]?Secret)=[^&\s"]+`)
	sensitiveCredentialURLKeys      = map[string]bool{
		"accesskeyid": true, "signature": true, "signaturenonce": true, "sig": true, "securitytoken": true,
		"password": true, "passwd": true, "pwd": true, "token": true,
		"accesstoken": true, "refreshtoken": true, "idtoken": true, "authtoken": true,
		"bearertoken": true, "sessiontoken": true, "apikey": true, "clientsecret": true,
	}
)

func redactCredentialBearingURLs(message string) string {
	return credentialURLPattern.ReplaceAllStringFunc(message, func(raw string) string {
		parsed, err := url.Parse(raw)
		if err != nil {
			// A malformed URL can still contain credentials in its authority.
			return "[REDACTED_URL]"
		}
		sensitiveQuery := urlHasSensitiveQuery(parsed.RawQuery)
		sensitiveFragment := urlHasSensitiveQuery(parsed.Fragment)
		if _, after, ok := strings.Cut(parsed.Fragment, "?"); ok {
			sensitiveFragment = sensitiveFragment || urlHasSensitiveQuery(after)
		}
		if parsed.User == nil && !sensitiveQuery && !sensitiveFragment {
			return raw
		}
		parsed.User = nil
		if sensitiveFragment {
			parsed.Fragment = ""
			parsed.RawFragment = ""
		}
		if !sensitiveQuery {
			return parsed.String()
		}
		parsed.RawQuery = ""
		parsed.ForceQuery = false
		return parsed.String() + "?[REDACTED]"
	})
}

func urlHasSensitiveQuery(raw string) bool {
	if raw == "" {
		return false
	}
	query, err := url.ParseQuery(raw)
	if err != nil {
		return true
	}
	for key := range query {
		normalized := strings.NewReplacer("_", "", "-", "").Replace(strings.ToLower(key))
		if sensitiveCredentialURLKeys[normalized] ||
			strings.HasPrefix(normalized, "xoss") ||
			strings.HasPrefix(normalized, "xamz") ||
			strings.HasPrefix(normalized, "xgoog") {
			return true
		}
	}
	return false
}

func redactSensitiveAssignments(message string) string {
	return sensitiveAssignmentPattern.ReplaceAllString(message, `${1}[REDACTED_CREDENTIAL]`)
}

func cloudNotFoundMessage(request map[string]any, code string) string {
	if id := cloudNotFoundResourceID(request, code); id != "" {
		return id + " not found"
	}
	return "resource not found"
}

func cloudNotFoundResourceID(request map[string]any, code string) string {
	prefix, _, _ := strings.Cut(code, ".")
	field := strings.TrimPrefix(prefix, "Invalid")
	if !strings.HasSuffix(field, "Id") {
		return ""
	}
	return callerStringMapValue(request, field)
}

func redactDenyPrincipal(message string) string {
	const prefix = "Deny: "
	start := strings.Index(message, prefix)
	if start < 0 {
		return message
	}
	valueStart := start + len(prefix)
	valueEnd := strings.Index(message[valueStart:], "|")
	if valueEnd < 0 {
		return message
	}
	valueEnd += valueStart
	return message[:valueStart] + "[REDACTED]" + message[valueEnd:]
}

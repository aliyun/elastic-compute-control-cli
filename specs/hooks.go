package specs

import (
	"context"
	"fmt"
	"sync"
)

type OperationCaller interface {
	CallRaw(ctx context.Context, operation string, request map[string]any) (map[string]any, error)
}

// ProductOperationCaller is an optional OperationCaller extension that routes
// a call to another API product while preserving the same credential surface
// and identity pin. Workflow hooks type-assert it when cross-product cleanup
// or derivation is required.
type ProductOperationCaller interface {
	CallProduct(ctx context.Context, apiProduct, operation string, request map[string]any) (map[string]any, error)
}

// PinnedAccountProvider is an optional OperationCaller extension exposing the
// account ID pinned for the current credential identity. An empty value means
// the account cannot be verified from the pin.
type PinnedAccountProvider interface {
	PinnedAccountID() string
}

type BeforeOperation func(ctx context.Context, caller OperationCaller, request map[string]any) (map[string]any, error)
type AfterOperationError func(ctx context.Context, caller OperationCaller, request map[string]any, err error) error

// WorkflowOperation runs as a workflow hook step. state carries the execution
// input and context; the returned map is merged into the execution context so
// later emit steps can report hook-derived fields.
type WorkflowOperation func(ctx context.Context, caller OperationCaller, state map[string]any) (map[string]any, error)

type FieldMapper func(value any) any
type BindingItemNormalizer func(value map[string]any, index int) (map[string]any, error)

// WorkflowHookResult carries the items a declarative workflow hook step
// derives. Items are already normalized to the resource view; the engine
// applies not_found semantics and records the hook's API calls in actions.
type WorkflowHookResult struct {
	Items     []map[string]any
	Total     int
	HasTotal  bool
	RequestID string
}

// WorkflowHook derives a read that the spec schema cannot express (for example
// a client-side cross-page exact match). It calls the provider through caller
// so every API invocation is recorded in actions.
type WorkflowHook func(ctx context.Context, caller OperationCaller, input map[string]any, ids []string) (WorkflowHookResult, error)

type AfterProbeResult struct {
	Items    []map[string]any
	Filtered bool
}

type AfterProbe func(ctx context.Context, caller OperationCaller, input map[string]any, items []map[string]any) (AfterProbeResult, error)

type hookKey struct {
	product  string
	resource string
	name     string
}

var (
	mu               sync.RWMutex
	beforeOperations = map[hookKey]BeforeOperation{}
	afterErrors      = map[hookKey]AfterOperationError{}
	workflowOps      = map[hookKey]WorkflowOperation{}
	afterProbes      = map[hookKey]AfterProbe{}
	fieldMappers     = map[hookKey]FieldMapper{}
	itemNormalizers  = map[hookKey]BindingItemNormalizer{}
	workflowHooks    = map[hookKey]WorkflowHook{}
)

func init() {
	RegisterFieldMapper("", "", "tags", normalizeTagMap)
}

func RegisterBeforeOperation(product, resource, name string, hook BeforeOperation) {
	mu.Lock()
	defer mu.Unlock()
	beforeOperations[hookKey{product: product, resource: resource, name: name}] = hook
}

func BeforeOperationHook(product, resource, name string) (BeforeOperation, bool) {
	mu.RLock()
	defer mu.RUnlock()
	hook, ok := beforeOperations[hookKey{product: product, resource: resource, name: name}]
	return hook, ok
}

func RegisterAfterOperationError(product, resource, name string, hook AfterOperationError) {
	mu.Lock()
	defer mu.Unlock()
	afterErrors[hookKey{product: product, resource: resource, name: name}] = hook
}

func AfterOperationErrorHook(product, resource, name string) (AfterOperationError, bool) {
	mu.RLock()
	defer mu.RUnlock()
	hook, ok := afterErrors[hookKey{product: product, resource: resource, name: name}]
	return hook, ok
}

func RegisterWorkflowOperation(product, resource, name string, hook WorkflowOperation) {
	mu.Lock()
	defer mu.Unlock()
	workflowOps[hookKey{product: product, resource: resource, name: name}] = hook
}

func WorkflowOperationHook(product, resource, name string) (WorkflowOperation, bool) {
	mu.RLock()
	defer mu.RUnlock()
	hook, ok := workflowOps[hookKey{product: product, resource: resource, name: name}]
	return hook, ok
}

func RegisterAfterProbe(product, resource, name string, hook AfterProbe) {
	mu.Lock()
	defer mu.Unlock()
	afterProbes[hookKey{product: product, resource: resource, name: name}] = hook
}

func AfterProbeHook(product, resource, name string) (AfterProbe, bool) {
	mu.RLock()
	defer mu.RUnlock()
	hook, ok := afterProbes[hookKey{product: product, resource: resource, name: name}]
	return hook, ok
}

func RegisterFieldMapper(product, resource, field string, mapper FieldMapper) {
	mu.Lock()
	defer mu.Unlock()
	fieldMappers[hookKey{product: product, resource: resource, name: field}] = mapper
}

func MapField(product, resource, field string, value any) (any, bool) {
	mu.RLock()
	defer mu.RUnlock()
	mapper, ok := fieldMappers[hookKey{product: product, resource: resource, name: field}]
	if ok {
		return mapper(value), true
	}
	mapper, ok = fieldMappers[hookKey{name: field}]
	if ok {
		return mapper(value), true
	}
	return nil, false
}

func RegisterBindingItemNormalizer(product, resource, name string, normalizer BindingItemNormalizer) {
	mu.Lock()
	defer mu.Unlock()
	itemNormalizers[hookKey{product: product, resource: resource, name: name}] = normalizer
}

func RegisterWorkflowHook(product, resource, name string, hook WorkflowHook) {
	mu.Lock()
	defer mu.Unlock()
	workflowHooks[hookKey{product: product, resource: resource, name: name}] = hook
}

func WorkflowHookByName(product, resource, name string) (WorkflowHook, bool) {
	mu.RLock()
	defer mu.RUnlock()
	hook, ok := workflowHooks[hookKey{product: product, resource: resource, name: name}]
	return hook, ok
}

func NormalizeBindingItem(product, resource, name string, value map[string]any, index int) (map[string]any, bool, error) {
	mu.RLock()
	defer mu.RUnlock()
	normalizer, ok := itemNormalizers[hookKey{product: product, resource: resource, name: name}]
	if !ok {
		normalizer, ok = itemNormalizers[hookKey{name: name}]
	}
	if !ok {
		return nil, false, nil
	}
	normalized, err := normalizer(value, index)
	return normalized, true, err
}

func normalizeTagMap(value any) any {
	tags := map[string]string{}
	for _, rawTag := range hookAnySlice(value) {
		source, ok := rawTag.(map[string]any)
		if !ok {
			continue
		}
		key := hookStringValue(source["Key"])
		if key == "" {
			key = hookStringValue(source["TagKey"])
		}
		if key == "" {
			continue
		}
		value := hookStringValue(source["Value"])
		if _, ok := source["Value"]; !ok {
			value = hookStringValue(source["TagValue"])
		}
		tags[key] = value
	}
	return tags
}

func hookAnySlice(value any) []any {
	switch typed := value.(type) {
	case []any:
		return typed
	case []map[string]any:
		result := make([]any, 0, len(typed))
		for _, item := range typed {
			result = append(result, item)
		}
		return result
	default:
		return nil
	}
}

func hookStringValue(value any) string {
	switch typed := value.(type) {
	case nil:
		return ""
	case string:
		return typed
	case fmt.Stringer:
		return typed.String()
	default:
		return fmt.Sprint(value)
	}
}

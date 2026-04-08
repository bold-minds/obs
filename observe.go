// Package obs provides a compatibility layer that maintains the exact API
// from the original observe package, ensuring minimal migration friction.
package obs

import (
	"context"
	"fmt"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	oteltrace "go.opentelemetry.io/otel/trace"

	"github.com/bold-minds/obs/business"
	"github.com/bold-minds/obs/config"
	"github.com/bold-minds/obs/providers"
	"github.com/bold-minds/obs/sampling"
	"github.com/bold-minds/obs/tracing"
)

// COMPATIBILITY LAYER - These functions maintain the exact API from the original observe package

// InitHoneycomb initializes OpenTelemetry with Honeycomb as the backend
// This maintains compatibility with the original API
func InitHoneycomb(ctx context.Context, cfg config.Config) (*providers.HoneycombProvider, func(), error) {
	// Initialize or replace sampling manager
	sampling.SetManager(cfg.Sampling)

	provider := providers.NewHoneycombProvider(cfg)
	if err := provider.Init(ctx); err != nil {
		return nil, nil, err
	}

	// Return cleanup function
	cleanup := func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := provider.Shutdown(shutdownCtx); err != nil {
			// Log error but don't panic during shutdown
			fmt.Printf("Error shutting down tracer provider: %v\n", err)
		}
	}

	return provider, cleanup, nil
}

// GetTracer returns a tracer for the given component name
// Maintains compatibility with original API
func GetTracer(name string) oteltrace.Tracer {
	return otel.Tracer(fmt.Sprintf("obs.%s", name))
}

// InitSampling initializes the global sampling manager
// Maintains compatibility with original API
func InitSampling(cfg config.SamplingConfig) {
	sampling.Init(cfg)
}

// GetSamplingManager returns the global sampling manager
// Maintains compatibility with original API
func GetSamplingManager() *sampling.Manager {
	return sampling.GetManager()
}

// TRACING FUNCTIONS - Direct compatibility with original API

// StartSpan creates a new span with the given name and component
func StartSpan(ctx context.Context, component, operation string) (context.Context, oteltrace.Span) {
	return tracing.StartSpan(ctx, component, operation)
}

// StartSpanWithSampling creates a span with intelligent sampling based on operation type
func StartSpanWithSampling(ctx context.Context, component, operation string, isError bool) (context.Context, oteltrace.Span) {
	return tracing.StartSpanWithSampling(ctx, component, operation, isError)
}

// TraceError records an error on the span with structured attributes
func TraceError(span oteltrace.Span, err error, operation string) {
	tracing.TraceError(span, err, operation)
}

// AddBusinessContext adds common business context attributes to a span
func AddBusinessContext(span oteltrace.Span, scopeKey string, modelCount int, operation string) {
	tracing.AddBusinessContext(span, scopeKey, modelCount, operation)
}

// AddDatabaseContext adds database operation context to a span.
// WARNING: statement may contain sensitive data — sanitise before passing.
func AddDatabaseContext(span oteltrace.Span, dbSystem, queryName, statement string, paramCount int) {
	tracing.AddDatabaseContext(span, dbSystem, queryName, statement, paramCount)
}

// AddPerformanceMetrics adds performance-related attributes to a span
func AddPerformanceMetrics(span oteltrace.Span, duration time.Duration, resultCount int) {
	tracing.AddPerformanceMetrics(span, duration, resultCount)
}

// AddMemoryMetrics adds current memory usage metrics to a span
func AddMemoryMetrics(span oteltrace.Span) {
	tracing.AddMemoryMetrics(span)
}

// TrackAPIOperation creates a span for API-level operations with rich context
func TrackAPIOperation(ctx context.Context, operation string, inputSize int) (context.Context, oteltrace.Span) {
	return tracing.TrackAPIOperation(ctx, operation, inputSize)
}

// TrackDatabaseOperation creates a span for database-level operations
func TrackDatabaseOperation(ctx context.Context, operation, queryName string, querySize int) (context.Context, oteltrace.Span) {
	return tracing.TrackDatabaseOperation(ctx, operation, queryName, querySize)
}

// TrackDataOperation creates a span for data service operations
func TrackDataOperation(ctx context.Context, operation, scopeKey string, modelCount int, dryRun bool) (context.Context, oteltrace.Span) {
	return tracing.TrackDataOperation(ctx, operation, scopeKey, modelCount, dryRun)
}

// TrackStoreOperation creates a span for store/database operations
func TrackStoreOperation(ctx context.Context, operation string) (context.Context, oteltrace.Span) {
	return tracing.TrackStoreOperation(ctx, operation)
}

// TrackQueryExecution creates a span for individual query execution
func TrackQueryExecution(ctx context.Context, queryName, cypher string, params map[string]any) (context.Context, oteltrace.Span) {
	return tracing.TrackQueryExecution(ctx, queryName, cypher, params)
}

// FinishSpanWithResult finishes a span with timing and result metrics
func FinishSpanWithResult(span oteltrace.Span, duration time.Duration, resultCount int, err error) {
	tracing.FinishSpanWithResult(span, duration, resultCount, err)
}

// TrackErrorAndFinish is a concise helper for error cases with optional attributes
func TrackErrorAndFinish(span oteltrace.Span, start time.Time, err error, errorType string, attrs ...attribute.KeyValue) {
	tracing.TrackErrorAndFinish(span, start, err, errorType, attrs...)
}

// TrackSuccessAndFinish is a concise helper for success cases with metrics
func TrackSuccessAndFinish(span oteltrace.Span, start time.Time, resultCount int, attrs ...attribute.KeyValue) {
	tracing.TrackSuccessAndFinish(span, start, resultCount, attrs...)
}

// TrackedOperation provides ultra-concise tracing for business operations
type TrackedOperation = tracing.TrackedOperation

// TrackOperation starts a tracked operation with intelligent sampling
func TrackOperation(ctx context.Context, operationType, name string, attrs ...attribute.KeyValue) (context.Context, *TrackedOperation) {
	return tracing.TrackOperation(ctx, operationType, name, attrs...)
}

// TrackOperationWithError starts a tracked operation, indicating it's for error handling
func TrackOperationWithError(ctx context.Context, operationType, name string, attrs ...attribute.KeyValue) (context.Context, *TrackedOperation) {
	return tracing.TrackOperationWithError(ctx, operationType, name, attrs...)
}

// GENERIC EVENT SYSTEM - New flexible business tracking

// Event represents a generic business event with flexible attributes
type Event = business.Event

// NewEvent creates a new business event
var NewEvent = business.NewEvent

// TrackEvent is a convenience function for creating and tracking an event in one call
var TrackEvent = business.TrackEvent

// Common event builders for typical business scenarios
var (
	DataOperationEvent    = business.DataOperationEvent
	UserActivityEvent     = business.UserActivityEvent
	QueryPerformanceEvent = business.QueryPerformanceEvent
	ErrorPatternEvent     = business.ErrorPatternEvent
	ResourceUsageEvent    = business.ResourceUsageEvent
)

// BUSINESS TRACKING FUNCTIONS - Direct compatibility with original API
// NOTE: These are tvzr-specific and deprecated for new projects. Use the Event system above.

// TrackScopeOperation tracks tenant scope management operations
func TrackScopeOperation(ctx context.Context, operation, scopeKey string, success bool, recordsAffected int) {
	business.TrackScopeOperation(ctx, operation, scopeKey, success, recordsAffected)
}

// TrackDataModelChanges tracks schema/model definition changes
func TrackDataModelChanges(ctx context.Context, modelName, changeType string, fieldCount, recordsAffected int, success bool) {
	business.TrackDataModelChanges(ctx, modelName, changeType, fieldCount, recordsAffected, success)
}

// TrackFieldOperation tracks field-level operations (type changes, deletions, etc.)
func TrackFieldOperation(ctx context.Context, modelName, fieldName, operation string, success bool, valuesAffected int) {
	business.TrackFieldOperation(ctx, modelName, fieldName, operation, success, valuesAffected)
}

// TrackDataOperationResult tracks high-level data operations (save, find, delete)
func TrackDataOperationResult(ctx context.Context, operation, scopeKey string, modelCount, recordsAffected int, success bool, dryRun bool) {
	business.TrackDataOperationResult(ctx, operation, scopeKey, modelCount, recordsAffected, success, dryRun)
}

// TrackQueryPerformance tracks database query performance metrics
func TrackQueryPerformance(ctx context.Context, queryName string, durationMs int64, resultCount int, success bool, cached bool) {
	business.TrackQueryPerformance(ctx, queryName, durationMs, resultCount, success, cached)
}

// TrackResourceUsage tracks system resource utilization
func TrackResourceUsage(ctx context.Context, operation string, memoryMB, cpuPercent float64, connectionCount int) {
	business.TrackResourceUsage(ctx, operation, memoryMB, cpuPercent, connectionCount)
}

// TrackUserActivity tracks customer/user activity patterns
func TrackUserActivity(ctx context.Context, operation, scopeKey string, inputSizeKB int, responseTimeMs int64, success bool) {
	business.TrackUserActivity(ctx, operation, scopeKey, inputSizeKB, responseTimeMs, success)
}

// TrackErrorPattern tracks error patterns for analysis
func TrackErrorPattern(ctx context.Context, errorType, errorCode, operation, component string, frequency int) {
	business.TrackErrorPattern(ctx, errorType, errorCode, operation, component, frequency)
}

// TYPE ALIASES for compatibility
type Config = config.Config
type SamplingConfig = config.SamplingConfig
type SamplingManager = sampling.Manager

// CONFIGURATION FUNCTIONS for compatibility
var DefaultConfig = config.DefaultConfig

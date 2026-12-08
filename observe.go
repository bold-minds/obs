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

// SETUP

// InitHoneycomb sets the global sampling manager, initializes a Honeycomb
// provider and returns it with a cleanup function that shuts it down with
// a 10-second timeout. It does not set the global client used by Shutdown;
// call the returned cleanup instead.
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

// GetTracer returns the global OpenTelemetry tracer named "obs.<name>".
func GetTracer(name string) oteltrace.Tracer {
	return otel.Tracer(fmt.Sprintf("obs.%s", name))
}

// InitSampling sets the global sampling manager if none is set yet.
// Later calls do nothing; Init, New and InitHoneycomb replace it.
func InitSampling(cfg config.SamplingConfig) {
	sampling.Init(cfg)
}

// GetSamplingManager returns the global sampling manager, or nil if none
// has been set.
func GetSamplingManager() *sampling.Manager {
	return sampling.GetManager()
}

// SPANS

// StartSpan starts a span named "<component>.<operation>" on the tracer
// "obs.<component>".
func StartSpan(ctx context.Context, component, operation string) (context.Context, oteltrace.Span) {
	return tracing.StartSpan(ctx, component, operation)
}

// StartSpanWithSampling is StartSpan behind the sampling manager: when the
// manager decides not to sample, it returns a non-recording span.
func StartSpanWithSampling(ctx context.Context, component, operation string, isError bool) (context.Context, oteltrace.Span) {
	return tracing.StartSpanWithSampling(ctx, component, operation, isError)
}

// TraceError records err on the span, sets its status to Error and adds
// error.* attributes. It does nothing when err is nil.
func TraceError(span oteltrace.Span, err error, operation string) {
	tracing.TraceError(span, err, operation)
}

// AddBusinessContext adds business.scope_key, business.model_count and
// business.operation attributes to a span.
func AddBusinessContext(span oteltrace.Span, scopeKey string, modelCount int, operation string) {
	tracing.AddBusinessContext(span, scopeKey, modelCount, operation)
}

// AddDatabaseContext adds db.system, db.operation, db.statement and
// db.param_count attributes to a span.
// WARNING: statement is recorded as-is; remove sensitive values first.
func AddDatabaseContext(span oteltrace.Span, dbSystem, queryName, statement string, paramCount int) {
	tracing.AddDatabaseContext(span, dbSystem, queryName, statement, paramCount)
}

// AddPerformanceMetrics adds performance.duration_ms and
// performance.result_count attributes to a span.
func AddPerformanceMetrics(span oteltrace.Span, duration time.Duration, resultCount int) {
	tracing.AddPerformanceMetrics(span, duration, resultCount)
}

// AddMemoryMetrics adds the current heap, system memory and GC count from
// runtime.ReadMemStats to a span.
func AddMemoryMetrics(span oteltrace.Span) {
	tracing.AddMemoryMetrics(span)
}

// TrackAPIOperation starts an "api.<operation>" span with the input size
// and memory metrics.
func TrackAPIOperation(ctx context.Context, operation string, inputSize int) (context.Context, oteltrace.Span) {
	return tracing.TrackAPIOperation(ctx, operation, inputSize)
}

// TrackDatabaseOperation starts a "db.<operation>" span with the query
// name and size.
func TrackDatabaseOperation(ctx context.Context, operation, queryName string, querySize int) (context.Context, oteltrace.Span) {
	return tracing.TrackDatabaseOperation(ctx, operation, queryName, querySize)
}

// TrackDataOperation starts a "data.<operation>" span with the scope key,
// model count and dry-run flag.
func TrackDataOperation(ctx context.Context, operation, scopeKey string, modelCount int, dryRun bool) (context.Context, oteltrace.Span) {
	return tracing.TrackDataOperation(ctx, operation, scopeKey, modelCount, dryRun)
}

// TrackStoreOperation starts a "store.<operation>" span.
func TrackStoreOperation(ctx context.Context, operation string) (context.Context, oteltrace.Span) {
	return tracing.TrackStoreOperation(ctx, operation)
}

// TrackQueryExecution starts a "query.exec" span with the query name, the
// statement text and the number of parameters.
// WARNING: statement is recorded as-is; remove sensitive values first.
func TrackQueryExecution(ctx context.Context, queryName, statement string, params map[string]any) (context.Context, oteltrace.Span) {
	return tracing.TrackQueryExecution(ctx, queryName, statement, params)
}

// FinishSpanWithResult sets the span's duration, success flag, result count
// and status from err, then ends it. Do not call span.End() afterwards.
func FinishSpanWithResult(span oteltrace.Span, duration time.Duration, resultCount int, err error) {
	tracing.FinishSpanWithResult(span, duration, resultCount, err)
}

// TrackErrorAndFinish records err with TraceError, adds attrs and ends the
// span with the time elapsed since start.
func TrackErrorAndFinish(span oteltrace.Span, start time.Time, err error, errorType string, attrs ...attribute.KeyValue) {
	tracing.TrackErrorAndFinish(span, start, err, errorType, attrs...)
}

// TrackSuccessAndFinish adds attrs and ends the span as successful with the
// time elapsed since start and the result count.
func TrackSuccessAndFinish(span oteltrace.Span, start time.Time, resultCount int, attrs ...attribute.KeyValue) {
	tracing.TrackSuccessAndFinish(span, start, resultCount, attrs...)
}

// TrackedOperation is a span plus its start time, ended with Success or Error.
type TrackedOperation = tracing.TrackedOperation

// TrackOperation starts a sampled span for an operation. operationType
// selects the sampling rate (see SamplingConfig).
func TrackOperation(ctx context.Context, operationType, name string, attrs ...attribute.KeyValue) (context.Context, *TrackedOperation) {
	return tracing.TrackOperation(ctx, operationType, name, attrs...)
}

// TrackOperationWithError is TrackOperation sampled at the error rate, for
// operations already known to be handling an error.
func TrackOperationWithError(ctx context.Context, operationType, name string, attrs ...attribute.KeyValue) (context.Context, *TrackedOperation) {
	return tracing.TrackOperationWithError(ctx, operationType, name, attrs...)
}

// BUSINESS EVENTS

// Event is a named business event with attributes, recorded as one span.
type Event = business.Event

// NewEvent creates an Event with an empty attribute map.
var NewEvent = business.NewEvent

// TrackEvent creates an Event with the given attributes and records it.
var TrackEvent = business.TrackEvent

// Event builders for common cases; add attributes with the With* methods
// and record with Track.
var (
	DataOperationEvent    = business.DataOperationEvent
	UserActivityEvent     = business.UserActivityEvent
	QueryPerformanceEvent = business.QueryPerformanceEvent
	ErrorPatternEvent     = business.ErrorPatternEvent
	ResourceUsageEvent    = business.ResourceUsageEvent
)

// FIXED-SHAPE EVENT HELPERS
// Each records one event with a fixed set of attributes. New code can use
// the Event builders above, which accept any extra attributes.

// TrackScopeOperation records a scope_operation event.
func TrackScopeOperation(ctx context.Context, operation, scopeKey string, success bool, recordsAffected int) {
	business.TrackScopeOperation(ctx, operation, scopeKey, success, recordsAffected)
}

// TrackDataModelChanges records a model_change event for a schema or model
// definition change.
func TrackDataModelChanges(ctx context.Context, modelName, changeType string, fieldCount, recordsAffected int, success bool) {
	business.TrackDataModelChanges(ctx, modelName, changeType, fieldCount, recordsAffected, success)
}

// TrackFieldOperation records a field_operation event (type change,
// deletion and so on).
func TrackFieldOperation(ctx context.Context, modelName, fieldName, operation string, success bool, valuesAffected int) {
	business.TrackFieldOperation(ctx, modelName, fieldName, operation, success, valuesAffected)
}

// TrackDataOperationResult records a data_operation event (save, find,
// delete) with its scope key, counts and dry-run flag.
func TrackDataOperationResult(ctx context.Context, operation, scopeKey string, modelCount, recordsAffected int, success bool, dryRun bool) {
	business.TrackDataOperationResult(ctx, operation, scopeKey, modelCount, recordsAffected, success, dryRun)
}

// TrackQueryPerformance records a query_performance event.
func TrackQueryPerformance(ctx context.Context, queryName string, durationMs int64, resultCount int, success bool, cached bool) {
	business.TrackQueryPerformance(ctx, queryName, durationMs, resultCount, success, cached)
}

// TrackResourceUsage records a resource_usage event.
func TrackResourceUsage(ctx context.Context, operation string, memoryMB, cpuPercent float64, connectionCount int) {
	business.TrackResourceUsage(ctx, operation, memoryMB, cpuPercent, connectionCount)
}

// TrackUserActivity records a user_activity event with the scope key,
// input size and response time.
func TrackUserActivity(ctx context.Context, operation, scopeKey string, inputSizeKB int, responseTimeMs int64, success bool) {
	business.TrackUserActivity(ctx, operation, scopeKey, inputSizeKB, responseTimeMs, success)
}

// TrackErrorPattern records an error_pattern event.
func TrackErrorPattern(ctx context.Context, errorType, errorCode, operation, component string, frequency int) {
	business.TrackErrorPattern(ctx, errorType, errorCode, operation, component, frequency)
}

// CONFIGURATION

// Config is the observability configuration; see the config package.
type Config = config.Config

// SamplingConfig holds the sampling rates; see the config package.
type SamplingConfig = config.SamplingConfig

// SamplingManager makes sampling decisions; see the sampling package.
type SamplingManager = sampling.Manager

// DefaultConfig returns the default configuration: disabled, all sampling
// rates 100, high-volume endpoints Find and Save at 25.
var DefaultConfig = config.DefaultConfig

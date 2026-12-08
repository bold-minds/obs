// Package tracing starts and finishes OpenTelemetry spans with the
// attributes obs uses: sampled operations, errors, database, data and API
// context, and memory metrics.
package tracing

import (
	"context"
	"errors"
	"fmt"
	"math"
	"runtime"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	oteltrace "go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"

	"github.com/bold-minds/obs/internal"
	"github.com/bold-minds/obs/sampling"
)

// StartSpan creates a new span with the given name and component
func StartSpan(ctx context.Context, component, operation string) (context.Context, oteltrace.Span) {
	tracer := GetTracer(component)
	return tracer.Start(ctx, fmt.Sprintf("%s.%s", component, operation))
}

// StartSpanWithSampling is StartSpan behind the global sampling manager:
// when the manager decides not to sample, it returns a non-recording span.
// With no manager set, every operation is sampled.
func StartSpanWithSampling(ctx context.Context, component, operation string, isError bool) (context.Context, oteltrace.Span) {
	// Check if we should sample this operation
	if sm := sampling.GetManager(); sm != nil {
		if !sm.ShouldSample(component, operation, isError) {
			// Return a proper no-op span so the parent span is not polluted
			// with attributes meant for the skipped operation.
			return noop.NewTracerProvider().Tracer("").Start(ctx, fmt.Sprintf("%s.%s", component, operation))
		}
	}
	return StartSpan(ctx, component, operation)
}

// GetTracer returns a tracer for the given component name
func GetTracer(name string) oteltrace.Tracer {
	return otel.Tracer(fmt.Sprintf("obs.%s", name))
}

// TraceError records an error on the span with structured attributes
func TraceError(span oteltrace.Span, err error, operation string) {
	if err == nil {
		return
	}

	span.RecordError(err)
	span.SetStatus(codes.Error, operation+" failed")

	// Add structured error attributes for analysis. errors.As also finds an
	// Exception wrapped with fmt.Errorf("...: %w", ex).
	var exErr internal.Exception
	if errors.As(err, &exErr) {
		span.SetAttributes(
			attribute.String("error.type", "exception"),
			attribute.Int("error.code", exErr.Code()),
			attribute.String("error.message", exErr.Message()),
			attribute.String("error.operation", operation),
			attribute.String("error.category", "business_logic"),
		)
	} else {
		span.SetAttributes(
			attribute.String("error.type", "generic"),
			attribute.String("error.message", err.Error()),
			attribute.String("error.operation", operation),
			attribute.String("error.category", "system"),
		)
	}
}

// AddBusinessContext adds common business context attributes to a span
func AddBusinessContext(span oteltrace.Span, scopeKey string, modelCount int, operation string) {
	span.SetAttributes(
		attribute.String("business.scope_key", scopeKey),
		attribute.Int("business.model_count", modelCount),
		attribute.String("business.operation", operation),
		attribute.String("business.category", "data_operation"),
	)
}

// AddDatabaseContext adds database operation context to a span.
// The dbSystem parameter should identify the database (e.g. "postgresql", "mysql").
// WARNING: statement is recorded as-is; remove sensitive values first.
func AddDatabaseContext(span oteltrace.Span, dbSystem, queryName, statement string, paramCount int) {
	span.SetAttributes(
		attribute.String("db.system", dbSystem),
		attribute.String("db.operation", queryName),
		attribute.String("db.statement", statement),
		attribute.Int("db.param_count", paramCount),
	)
}

// AddPerformanceMetrics adds performance-related attributes to a span
func AddPerformanceMetrics(span oteltrace.Span, duration time.Duration, resultCount int) {
	span.SetAttributes(
		attribute.Int64("performance.duration_ms", duration.Milliseconds()),
		attribute.Int("performance.result_count", resultCount),
	)
}

// AddMemoryMetrics adds current memory usage metrics to a span
func AddMemoryMetrics(span oteltrace.Span) {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	span.SetAttributes(
		attribute.Int64("memory.heap_bytes", clampInt64(m.HeapInuse)),
		attribute.Int64("memory.sys_bytes", clampInt64(m.Sys)),
		attribute.Int64("memory.gc_count", int64(m.NumGC)),
	)
}

// clampInt64 converts u to int64, capping it at math.MaxInt64 instead of
// wrapping to a negative number.
func clampInt64(u uint64) int64 {
	if u > math.MaxInt64 {
		return math.MaxInt64
	}
	return int64(u)
}

// TrackAPIOperation creates a span for API-level operations with the input
// size and memory metrics
func TrackAPIOperation(ctx context.Context, operation string, inputSize int) (context.Context, oteltrace.Span) {
	ctx, span := StartSpan(ctx, "api", operation)

	span.SetAttributes(
		attribute.String("api.operation", operation),
		attribute.Int("api.input_size_bytes", inputSize),
		attribute.String("api.category", "customer_facing"),
	)

	AddMemoryMetrics(span)
	return ctx, span
}

// TrackDatabaseOperation creates a span for database-level operations.
func TrackDatabaseOperation(ctx context.Context, operation, queryName string, querySize int) (context.Context, oteltrace.Span) {
	ctx, span := StartSpan(ctx, "db", operation)

	span.SetAttributes(
		attribute.String("db.operation", operation),
	)

	if queryName != "" {
		span.SetAttributes(attribute.String("db.statement.name", queryName))
	}

	if querySize > 0 {
		span.SetAttributes(attribute.Int("db.statement.size_bytes", querySize))
	}

	return ctx, span
}

// TrackDataOperation creates a span for data service operations
func TrackDataOperation(ctx context.Context, operation, scopeKey string, modelCount int, dryRun bool) (context.Context, oteltrace.Span) {
	ctx, span := StartSpan(ctx, "data", operation)

	span.SetAttributes(
		attribute.String("data.operation", operation),
		attribute.String("data.scope_key", scopeKey),
		attribute.Int("data.model_count", modelCount),
		attribute.Bool("data.dry_run", dryRun),
		attribute.String("data.category", "business_logic"),
	)

	return ctx, span
}

// TrackStoreOperation creates a span for store/database operations
func TrackStoreOperation(ctx context.Context, operation string) (context.Context, oteltrace.Span) {
	ctx, span := StartSpan(ctx, "store", operation)

	span.SetAttributes(
		attribute.String("store.operation", operation),
		attribute.String("store.category", "infrastructure"),
	)

	return ctx, span
}

// TrackQueryExecution creates a span for individual query execution.
// WARNING: The statement string is recorded as a span attribute. Sanitise it
// before passing if it may contain sensitive data.
func TrackQueryExecution(ctx context.Context, queryName, statement string, params map[string]any) (context.Context, oteltrace.Span) {
	ctx, span := StartSpan(ctx, "query", "exec")

	span.SetAttributes(
		attribute.String("query.name", queryName),
		attribute.String("query.statement", statement),
		attribute.Int("query.param_count", len(params)),
	)

	return ctx, span
}

// FinishSpanWithResult finishes a span with timing and result metrics.
// It calls span.End() — do not call End() separately after this.
func FinishSpanWithResult(span oteltrace.Span, duration time.Duration, resultCount int, err error) {
	span.SetAttributes(
		attribute.Int64("duration_ms", duration.Milliseconds()),
	)

	if err != nil {
		span.SetStatus(codes.Error, err.Error())
		span.SetAttributes(attribute.Bool("operation.success", false))
	} else {
		span.SetStatus(codes.Ok, "")
		span.SetAttributes(
			attribute.Bool("operation.success", true),
			attribute.Int("result.count", resultCount),
		)
	}

	span.End()
}

// TrackErrorAndFinish is a concise helper for error cases with optional attributes
func TrackErrorAndFinish(span oteltrace.Span, start time.Time, err error, errorType string, attrs ...attribute.KeyValue) {
	TraceError(span, err, errorType)
	if len(attrs) > 0 {
		span.SetAttributes(attrs...)
	}
	FinishSpanWithResult(span, time.Since(start), 0, err)
}

// TrackSuccessAndFinish is a concise helper for success cases with metrics
func TrackSuccessAndFinish(span oteltrace.Span, start time.Time, resultCount int, attrs ...attribute.KeyValue) {
	if len(attrs) > 0 {
		span.SetAttributes(attrs...)
	}
	FinishSpanWithResult(span, time.Since(start), resultCount, nil)
}

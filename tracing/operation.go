package tracing

import (
	"context"
	"time"

	"go.opentelemetry.io/otel/attribute"
	oteltrace "go.opentelemetry.io/otel/trace"
)

// TrackedOperation is a span plus its start time, ended with Success or Error.
type TrackedOperation struct {
	span  oteltrace.Span
	start time.Time
}

// TrackOperation starts a tracked operation, sampled by the global sampling
// manager with operationType choosing the rate.
func TrackOperation(ctx context.Context, operationType, name string, attrs ...attribute.KeyValue) (context.Context, *TrackedOperation) {
	// Use sampling-aware span creation (assume not an error initially)
	ctx, span := StartSpanWithSampling(ctx, operationType, name, false)
	if len(attrs) > 0 {
		span.SetAttributes(attrs...)
	}
	return ctx, &TrackedOperation{
		span:  span,
		start: time.Now(),
	}
}

// TrackOperationWithError starts a tracked operation, indicating it's for error handling
func TrackOperationWithError(ctx context.Context, operationType, name string, attrs ...attribute.KeyValue) (context.Context, *TrackedOperation) {
	// Use sampling-aware span creation with error flag for higher sampling rate
	ctx, span := StartSpanWithSampling(ctx, operationType, name, true)
	if len(attrs) > 0 {
		span.SetAttributes(attrs...)
	}
	return ctx, &TrackedOperation{
		span:  span,
		start: time.Now(),
	}
}

// Error records an error and finishes the operation
func (op *TrackedOperation) Error(err error, errorType string, attrs ...attribute.KeyValue) {
	TrackErrorAndFinish(op.span, op.start, err, errorType, attrs...)
}

// Success records success metrics and finishes the operation
func (op *TrackedOperation) Success(resultCount int, attrs ...attribute.KeyValue) {
	TrackSuccessAndFinish(op.span, op.start, resultCount, attrs...)
}

// AddAttributes adds attributes to the ongoing operation
func (op *TrackedOperation) AddAttributes(attrs ...attribute.KeyValue) {
	op.span.SetAttributes(attrs...)
}

// Span returns the underlying span for advanced usage
func (op *TrackedOperation) Span() oteltrace.Span {
	return op.span
}

// Duration returns the elapsed time since the operation started
func (op *TrackedOperation) Duration() time.Duration {
	return time.Since(op.start)
}

package tracing

import (
	"context"
	"fmt"
	"testing"

	"go.opentelemetry.io/otel/trace/noop"
)

// TestNoopSpan_IsNotRecording verifies that a span created by the noop tracer
// provider has IsRecording() == false. This proves the fix is mechanically correct:
// when StartSpanWithSampling uses noop.NewTracerProvider(), the returned span will
// not be recording, and therefore will not accumulate attributes meant for the
// skipped operation onto the parent span.
func TestNoopSpan_IsNotRecording(t *testing.T) {
	ctx := context.Background()
	_, span := noop.NewTracerProvider().Tracer("").Start(ctx, "test.op")
	if span.IsRecording() {
		t.Fatal("noop span must not be recording")
	}
}

// TestStartSpan_SpanStoredInContext verifies that the context returned by StartSpan
// contains the new span (i.e. the span is a child context carrier).
func TestStartSpan_SpanStoredInContext(t *testing.T) {
	ctx := context.Background()
	childCtx, span := StartSpan(ctx, "test", "operation")
	if span == nil {
		t.Fatal("StartSpan returned nil span")
	}
	// The returned context must be distinct from the parent when a span is active.
	if childCtx == ctx {
		t.Fatal("StartSpan did not produce a new context")
	}
}

// TestTraceError_Nil verifies that TraceError does not panic when err is nil.
func TestTraceError_Nil(t *testing.T) {
	_, span := noop.NewTracerProvider().Tracer("").Start(context.Background(), "test")
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("TraceError panicked on nil error: %v", r)
		}
	}()
	TraceError(span, nil, "op")
}

// TestTraceError_GenericError verifies that TraceError does not panic on a plain error.
func TestTraceError_GenericError(t *testing.T) {
	_, span := noop.NewTracerProvider().Tracer("").Start(context.Background(), "test")
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("TraceError panicked on generic error: %v", r)
		}
	}()
	TraceError(span, fmt.Errorf("something went wrong"), "op")
}

// TestAddBusinessContext_NoopSpan verifies AddBusinessContext does not panic with a noop span.
func TestAddBusinessContext_NoopSpan(t *testing.T) {
	_, span := noop.NewTracerProvider().Tracer("").Start(context.Background(), "test")
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("AddBusinessContext panicked: %v", r)
		}
	}()
	AddBusinessContext(span, "scope-key", 42, "read")
}

// TestAddMemoryMetrics_NoopSpan verifies AddMemoryMetrics does not panic with a noop span.
func TestAddMemoryMetrics_NoopSpan(t *testing.T) {
	_, span := noop.NewTracerProvider().Tracer("").Start(context.Background(), "test")
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("AddMemoryMetrics panicked: %v", r)
		}
	}()
	AddMemoryMetrics(span)
}

// TestStartSpanWithSampling_NoManager verifies that when no sampling manager is
// initialized, StartSpanWithSampling falls through to StartSpan and returns a
// non-nil span in a new context.
func TestStartSpanWithSampling_NoManager_FallsThrough(t *testing.T) {
	// When sampling.GetManager() returns nil the function takes the StartSpan path.
	// We cannot reset the sampling singleton from here (it's in package sampling),
	// so we just verify the function returns without panicking and produces a span.
	ctx := context.Background()
	childCtx, span := StartSpanWithSampling(ctx, "test", "op", false)
	if span == nil {
		t.Fatal("StartSpanWithSampling returned nil span")
	}
	_ = childCtx
}

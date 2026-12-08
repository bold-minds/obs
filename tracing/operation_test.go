package tracing

import (
	"context"
	"errors"
	"testing"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"

	"github.com/bold-minds/obs/sampling"
)

func TestTrackOperation_Success(t *testing.T) {
	rec := recordSpans(t)
	sampling.SetManager(rates(100, 100, 100, 100))

	_, op := TrackOperation(context.Background(), "api", "signup", attribute.String("plan", "pro"))
	op.AddAttributes(attribute.Int("step", 2))
	if !op.Span().IsRecording() {
		t.Fatal("Span() should return the live, recording span")
	}
	op.Success(3, attribute.Bool("welcome_sent", true))

	s := onlyEnded(t, rec)
	if s.Name() != "api.signup" {
		t.Errorf("name = %q, want api.signup", s.Name())
	}
	if s.Status().Code != codes.Ok {
		t.Errorf("status = %v, want Ok", s.Status().Code)
	}
	assertAttrs(t, s,
		attribute.String("plan", "pro"),
		attribute.Int("step", 2),
		attribute.Bool("welcome_sent", true),
		attribute.Bool("operation.success", true),
		attribute.Int("result.count", 3),
	)
}

func TestTrackOperationWithError_Error(t *testing.T) {
	rec := recordSpans(t)
	// Trace rate 0 but error rate 100: only the error path is sampled.
	sampling.SetManager(rates(0, 100, 0, 0))
	t.Cleanup(func() { sampling.SetManager(rates(100, 100, 100, 100)) })

	_, skipped := TrackOperation(context.Background(), "api", "pay")
	skipped.Success(1)
	if n := len(rec.Ended()); n != 0 {
		t.Fatalf("TrackOperation at trace rate 0 recorded %d spans, want 0", n)
	}

	_, op := TrackOperationWithError(context.Background(), "api", "pay", attribute.String("provider", "card"))
	op.Error(errors.New("declined"), "payment_failed", attribute.String("reason", "funds"))

	s := onlyEnded(t, rec)
	if s.Status().Code != codes.Error {
		t.Errorf("status = %v, want Error", s.Status().Code)
	}
	assertAttrs(t, s,
		attribute.String("provider", "card"),
		attribute.String("reason", "funds"),
		attribute.String("error.type", "generic"),
		attribute.String("error.message", "declined"),
		attribute.String("error.operation", "payment_failed"),
		attribute.Bool("operation.success", false),
	)
}

func TestTrackedOperation_Duration(t *testing.T) {
	recordSpans(t)
	_, op := TrackOperation(context.Background(), "test", "operation")
	time.Sleep(10 * time.Millisecond)
	if d := op.Duration(); d < 10*time.Millisecond {
		t.Fatalf("Duration() = %v, want >= 10ms", d)
	}
	op.Success(1)
}

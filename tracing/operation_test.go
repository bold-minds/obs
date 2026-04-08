package tracing

import (
	"context"
	"fmt"
	"testing"
	"time"

	"go.opentelemetry.io/otel/attribute"
)

// TestTrackOperation_ReturnsNonNil verifies that TrackOperation returns a non-nil
// TrackedOperation that can be used to record success.
func TestTrackOperation_ReturnsNonNil(t *testing.T) {
	ctx := context.Background()
	_, op := TrackOperation(ctx, "test", "operation")
	if op == nil {
		t.Fatal("TrackOperation returned nil operation")
	}

	// Verify we can call Success without panicking
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Success panicked: %v", r)
		}
	}()
	op.Success(1)
}

// TestTrackOperation_WithAttributes verifies that TrackOperation accepts multiple
// attributes of different types and does not panic when Success is called.
func TestTrackOperation_WithAttributes(t *testing.T) {
	ctx := context.Background()
	_, op := TrackOperation(
		ctx,
		"test",
		"operation",
		attribute.String("key1", "value1"),
		attribute.Int("key2", 42),
	)
	if op == nil {
		t.Fatal("TrackOperation returned nil operation")
	}

	// Verify Success does not panic with attributes
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Success panicked: %v", r)
		}
	}()
	op.Success(1)
}

// TestTrackOperationWithError_ReturnsNonNil verifies that TrackOperationWithError
// returns a non-nil TrackedOperation that can record errors.
func TestTrackOperationWithError_ReturnsNonNil(t *testing.T) {
	ctx := context.Background()
	_, op := TrackOperationWithError(ctx, "test", "operation")
	if op == nil {
		t.Fatal("TrackOperationWithError returned nil operation")
	}

	// Verify we can call Error without panicking
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("Error panicked: %v", r)
		}
	}()
	op.Error(fmt.Errorf("test"), "test_error")
}

// TestTrackedOperation_Duration verifies that Duration() returns the elapsed time
// since the operation was started, and that it's at least the time we slept.
func TestTrackedOperation_Duration(t *testing.T) {
	ctx := context.Background()
	_, op := TrackOperation(ctx, "test", "operation")
	if op == nil {
		t.Fatal("TrackOperation returned nil operation")
	}

	// Sleep for 10ms
	time.Sleep(10 * time.Millisecond)

	// Verify Duration is at least 10ms
	duration := op.Duration()
	if duration < 10*time.Millisecond {
		t.Fatalf("Duration() returned %v, expected >= 10ms", duration)
	}

	// Clean up the operation
	op.Success(1)
}

// TestTrackedOperation_Span verifies that Span() returns a non-nil span
// for advanced usage.
func TestTrackedOperation_Span(t *testing.T) {
	ctx := context.Background()
	_, op := TrackOperation(ctx, "test", "operation")
	if op == nil {
		t.Fatal("TrackOperation returned nil operation")
	}

	span := op.Span()
	if span == nil {
		t.Fatal("Span() returned nil")
	}

	// Clean up the operation
	op.Success(1)
}

// TestTrackedOperation_AddAttributes verifies that AddAttributes can add additional
// attributes to an ongoing operation without panicking.
func TestTrackedOperation_AddAttributes(t *testing.T) {
	ctx := context.Background()
	_, op := TrackOperation(ctx, "test", "operation")
	if op == nil {
		t.Fatal("TrackOperation returned nil operation")
	}

	// Verify AddAttributes does not panic
	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("AddAttributes panicked: %v", r)
		}
	}()
	op.AddAttributes(attribute.String("dynamic_key", "dynamic_value"))

	// Clean up the operation
	op.Success(1)
}

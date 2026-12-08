package business

import (
	"context"
	"testing"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

// recordSpans installs an in-memory span recorder as the global tracer
// provider for the duration of the test.
func recordSpans(t *testing.T) *tracetest.SpanRecorder {
	t.Helper()
	rec := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(rec))
	prev := otel.GetTracerProvider()
	otel.SetTracerProvider(tp)
	t.Cleanup(func() {
		otel.SetTracerProvider(prev)
		_ = tp.Shutdown(t.Context())
	})
	return rec
}

// endedSpan returns the single ended span and its attributes.
func endedSpan(t *testing.T, rec *tracetest.SpanRecorder) (string, map[attribute.Key]attribute.Value) {
	t.Helper()
	ended := rec.Ended()
	if len(ended) != 1 {
		t.Fatalf("got %d ended spans, want 1", len(ended))
	}
	attrs := map[attribute.Key]attribute.Value{}
	for _, kv := range ended[0].Attributes() {
		attrs[kv.Key] = kv.Value
	}
	return ended[0].Name(), attrs
}

func checkAttrs(t *testing.T, got map[attribute.Key]attribute.Value, want ...attribute.KeyValue) {
	t.Helper()
	for _, kv := range want {
		v, ok := got[kv.Key]
		if !ok {
			t.Errorf("attribute %s missing", kv.Key)
			continue
		}
		if v != kv.Value {
			t.Errorf("attribute %s = %v, want %v", kv.Key, v, kv.Value)
		}
	}
}

type point struct{ X, Y int }

func TestEvent_Track_ConvertsAttributeTypes(t *testing.T) {
	rec := recordSpans(t)

	NewEvent("order_placed", "sales", "shop").
		WithString("order_id", "ord_1").
		WithInt("items", 3).
		WithInt64("total_cents", 14999).
		WithFloat64("discount", 0.1).
		WithBool("gift", true).
		WithAttributes(map[string]any{"where": point{1, 2}, "tags": []string{"a", "b"}}).
		Track(context.Background())

	name, attrs := endedSpan(t, rec)
	if name != "business.order_placed" {
		t.Errorf("span name = %q, want business.order_placed", name)
	}
	checkAttrs(t, attrs,
		attribute.String("business.event", "order_placed"),
		attribute.String("business.category", "sales"),
		attribute.String("business.domain", "shop"),
		attribute.String("order_id", "ord_1"),
		attribute.Int("items", 3),
		attribute.Int64("total_cents", 14999),
		attribute.Float64("discount", 0.1),
		attribute.Bool("gift", true),
		// Other types are recorded with fmt's %v.
		attribute.String("where", "{1 2}"),
		attribute.String("tags", "[a b]"),
	)
}

func TestTrackEvent(t *testing.T) {
	rec := recordSpans(t)
	TrackEvent(context.Background(), "login", "auth", "user", map[string]any{"method": "password"})

	name, attrs := endedSpan(t, rec)
	if name != "business.login" {
		t.Errorf("span name = %q, want business.login", name)
	}
	checkAttrs(t, attrs,
		attribute.String("business.category", "auth"),
		attribute.String("method", "password"),
	)
}

func TestTrackHelpers(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name     string
		track    func()
		wantSpan string
		want     []attribute.KeyValue
	}{
		{
			name:     "TrackScopeOperation",
			track:    func() { TrackScopeOperation(ctx, "create", "account_123", true, 5) },
			wantSpan: "business.scope_operation",
			want: []attribute.KeyValue{
				attribute.String("business.category", "scope_management"),
				attribute.String("business.domain", "scope"),
				attribute.String("operation", "create"),
				attribute.String("scope_key", "account_123"),
				attribute.Bool("success", true),
				attribute.Int("records_affected", 5),
			},
		},
		{
			name:     "TrackDataModelChanges",
			track:    func() { TrackDataModelChanges(ctx, "User", "add_field", 1, 100, true) },
			wantSpan: "business.model_change",
			want: []attribute.KeyValue{
				attribute.String("business.category", "definition_management"),
				attribute.String("model", "User"),
				attribute.String("change_type", "add_field"),
				attribute.Int("field_count", 1),
				attribute.Int("records_affected", 100),
				attribute.Bool("success", true),
			},
		},
		{
			name:     "TrackFieldOperation",
			track:    func() { TrackFieldOperation(ctx, "User", "email", "retype", false, 7) },
			wantSpan: "business.field_operation",
			want: []attribute.KeyValue{
				attribute.String("business.domain", "field"),
				attribute.String("model", "User"),
				attribute.String("name", "email"),
				attribute.String("operation", "retype"),
				attribute.Bool("success", false),
				attribute.Int("values_affected", 7),
			},
		},
		{
			name:     "TrackDataOperationResult",
			track:    func() { TrackDataOperationResult(ctx, "save", "account_123", 5, 100, true, true) },
			wantSpan: "business.data_operation",
			want: []attribute.KeyValue{
				attribute.String("business.category", "data_management"),
				attribute.String("operation", "save"),
				attribute.String("scope_key", "account_123"),
				attribute.Int("model_count", 5),
				attribute.Int("records_affected", 100),
				attribute.Bool("success", true),
				attribute.Bool("dry_run", true),
			},
		},
		{
			name:     "TrackQueryPerformance",
			track:    func() { TrackQueryPerformance(ctx, "find_users", 45, 25, true, false) },
			wantSpan: "business.query_performance",
			want: []attribute.KeyValue{
				attribute.String("query_name", "find_users"),
				attribute.Int64("duration_ms", 45),
				attribute.Int("result_count", 25),
				attribute.Bool("success", true),
				attribute.Bool("cached", false),
			},
		},
		{
			name:     "TrackResourceUsage",
			track:    func() { TrackResourceUsage(ctx, "peak", 512.5, 75.2, 150) },
			wantSpan: "business.resource_usage",
			want: []attribute.KeyValue{
				attribute.String("operation", "peak"),
				attribute.Float64("memory_mb", 512.5),
				attribute.Float64("cpu_percent", 75.2),
				attribute.Int("connection_count", 150),
			},
		},
		{
			name:     "TrackUserActivity",
			track:    func() { TrackUserActivity(ctx, "api_call", "account_123", 1024, 150, true) },
			wantSpan: "business.user_activity",
			want: []attribute.KeyValue{
				attribute.String("business.category", "usage_analytics"),
				attribute.String("operation", "api_call"),
				attribute.String("scope_key", "account_123"),
				attribute.Int("input_size_kb", 1024),
				attribute.Int64("response_time_ms", 150),
				attribute.Bool("success", true),
			},
		},
		{
			name:     "TrackErrorPattern",
			track:    func() { TrackErrorPattern(ctx, "timeout", "E001", "pay", "billing", 3) },
			wantSpan: "business.error_pattern",
			want: []attribute.KeyValue{
				attribute.String("error_type", "timeout"),
				attribute.String("error_code", "E001"),
				attribute.String("operation", "pay"),
				attribute.String("component", "billing"),
				attribute.Int("frequency", 3),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := recordSpans(t)
			tt.track()
			name, attrs := endedSpan(t, rec)
			if name != tt.wantSpan {
				t.Errorf("span name = %q, want %q", name, tt.wantSpan)
			}
			checkAttrs(t, attrs, tt.want...)
		})
	}
}

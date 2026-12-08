package tracing

import (
	"context"
	"errors"
	"fmt"
	"math"
	"testing"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	oteltrace "go.opentelemetry.io/otel/trace"

	"github.com/bold-minds/obs/config"
	"github.com/bold-minds/obs/sampling"
)

// testException implements internal.Exception.
type testException struct {
	code int
	msg  string
}

func (e testException) Code() int       { return e.code }
func (e testException) Message() string { return e.msg }
func (e testException) Error() string   { return fmt.Sprintf("%d: %s", e.code, e.msg) }

func TestStartSpan_NameTracerAndParent(t *testing.T) {
	rec := recordSpans(t)

	ctx, parent := StartSpan(context.Background(), "api", "checkout")
	_, child := StartSpan(ctx, "db", "insert")
	child.End()
	parent.End()

	ended := rec.Ended()
	if len(ended) != 2 {
		t.Fatalf("got %d spans, want 2", len(ended))
	}
	c, p := ended[0], ended[1]
	if p.Name() != "api.checkout" || c.Name() != "db.insert" {
		t.Errorf("span names = %q, %q; want api.checkout, db.insert", p.Name(), c.Name())
	}
	if p.InstrumentationScope().Name != "obs.api" {
		t.Errorf("tracer = %q, want obs.api", p.InstrumentationScope().Name)
	}
	if c.Parent().SpanID() != p.SpanContext().SpanID() {
		t.Error("span started from the returned context should be a child")
	}
}

func TestStartSpanWithSampling(t *testing.T) {
	tests := []struct {
		name      string
		cfg       config.SamplingConfig
		component string
		isError   bool
		recorded  bool
	}{
		{"trace rate 100 records", rates(100, 0, 0, 0), "api", false, true},
		{"trace rate 0 skips", rates(0, 100, 100, 100), "api", false, false},
		{"db rate 0 skips db", rates(100, 100, 0, 100), "db", false, false},
		{"error rate 100 records errors at trace rate 0", rates(0, 100, 0, 0), "api", true, true},
		{"error rate 0 falls back to type rate", rates(0, 0, 0, 0), "api", true, false},
	}
	t.Cleanup(func() { sampling.SetManager(rates(100, 100, 100, 100)) })
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := recordSpans(t)
			sampling.SetManager(tt.cfg)

			parentCtx, parent := StartSpan(context.Background(), "test", "parent")
			_, span := StartSpanWithSampling(parentCtx, tt.component, "op", tt.isError)
			if span.IsRecording() != tt.recorded {
				t.Errorf("IsRecording() = %v, want %v", span.IsRecording(), tt.recorded)
			}
			span.SetAttributes(attribute.String("only.on.child", "x"))
			span.End()
			parent.End()

			ended := rec.Ended()
			var names []string
			for _, s := range ended {
				names = append(names, s.Name())
			}
			wantSpans := 1
			if tt.recorded {
				wantSpans = 2
			}
			if len(ended) != wantSpans {
				t.Fatalf("ended spans = %v, want %d", names, wantSpans)
			}
			// A skipped span must not leak its attributes onto the parent.
			last := ended[len(ended)-1]
			if _, ok := attrMap(last)["only.on.child"]; ok {
				t.Error("parent span carries the skipped child's attribute")
			}
		})
	}
}

// rates builds a sampling config with no high-volume endpoints.
func rates(trace, errRate, db, userEvent int) config.SamplingConfig {
	return config.SamplingConfig{
		TraceSampleRate:     trace,
		ErrorSampleRate:     errRate,
		DatabaseSampleRate:  db,
		UserEventSampleRate: userEvent,
	}
}

func TestTraceError(t *testing.T) {
	ex := testException{code: 404, msg: "not found"}
	tests := []struct {
		name       string
		err        error
		wantStatus codes.Code
		wantAttrs  []attribute.KeyValue
	}{
		{
			name:       "nil error leaves the span alone",
			err:        nil,
			wantStatus: codes.Unset,
		},
		{
			name:       "generic error",
			err:        errors.New("disk full"),
			wantStatus: codes.Error,
			wantAttrs: []attribute.KeyValue{
				attribute.String("error.type", "generic"),
				attribute.String("error.message", "disk full"),
				attribute.String("error.operation", "save"),
				attribute.String("error.category", "system"),
			},
		},
		{
			name:       "exception",
			err:        ex,
			wantStatus: codes.Error,
			wantAttrs: []attribute.KeyValue{
				attribute.String("error.type", "exception"),
				attribute.Int("error.code", 404),
				attribute.String("error.message", "not found"),
				attribute.String("error.operation", "save"),
				attribute.String("error.category", "business_logic"),
			},
		},
		{
			name:       "wrapped exception",
			err:        fmt.Errorf("loading user: %w", ex),
			wantStatus: codes.Error,
			wantAttrs: []attribute.KeyValue{
				attribute.String("error.type", "exception"),
				attribute.Int("error.code", 404),
				attribute.String("error.message", "not found"),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := recordSpans(t)
			_, span := StartSpan(context.Background(), "test", "op")
			TraceError(span, tt.err, "save")
			span.End()

			s := onlyEnded(t, rec)
			if s.Status().Code != tt.wantStatus {
				t.Errorf("status = %v, want %v", s.Status().Code, tt.wantStatus)
			}
			if tt.err == nil {
				if len(s.Events()) != 0 || len(s.Attributes()) != 0 {
					t.Error("nil error should add no events or attributes")
				}
				return
			}
			if s.Status().Description != "save failed" {
				t.Errorf("status description = %q, want %q", s.Status().Description, "save failed")
			}
			if len(s.Events()) != 1 || s.Events()[0].Name != "exception" {
				t.Errorf("want one recorded exception event, got %v", s.Events())
			}
			assertAttrs(t, s, tt.wantAttrs...)
		})
	}
}

func TestSpanAttributeHelpers(t *testing.T) {
	tests := []struct {
		name  string
		apply func(oteltrace.Span)
		want  []attribute.KeyValue
	}{
		{
			name:  "AddBusinessContext",
			apply: func(s oteltrace.Span) { AddBusinessContext(s, "account_123", 3, "import") },
			want: []attribute.KeyValue{
				attribute.String("business.scope_key", "account_123"),
				attribute.Int("business.model_count", 3),
				attribute.String("business.operation", "import"),
				attribute.String("business.category", "data_operation"),
			},
		},
		{
			name: "AddDatabaseContext",
			apply: func(s oteltrace.Span) {
				AddDatabaseContext(s, "postgresql", "find_user", "SELECT 1", 2)
			},
			want: []attribute.KeyValue{
				attribute.String("db.system", "postgresql"),
				attribute.String("db.operation", "find_user"),
				attribute.String("db.statement", "SELECT 1"),
				attribute.Int("db.param_count", 2),
			},
		},
		{
			name:  "AddPerformanceMetrics",
			apply: func(s oteltrace.Span) { AddPerformanceMetrics(s, 1500*time.Millisecond, 7) },
			want: []attribute.KeyValue{
				attribute.Int64("performance.duration_ms", 1500),
				attribute.Int("performance.result_count", 7),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := recordSpans(t)
			_, span := StartSpan(context.Background(), "test", "op")
			tt.apply(span)
			span.End()
			assertAttrs(t, onlyEnded(t, rec), tt.want...)
		})
	}
}

func TestAddMemoryMetrics(t *testing.T) {
	rec := recordSpans(t)
	_, span := StartSpan(context.Background(), "test", "op")
	AddMemoryMetrics(span)
	span.End()

	got := attrMap(onlyEnded(t, rec))
	for _, key := range []attribute.Key{"memory.heap_bytes", "memory.sys_bytes"} {
		v, ok := got[key]
		if !ok {
			t.Errorf("attribute %s missing", key)
			continue
		}
		if v.AsInt64() <= 0 {
			t.Errorf("%s = %d, want > 0", key, v.AsInt64())
		}
	}
	if _, ok := got["memory.gc_count"]; !ok {
		t.Error("attribute memory.gc_count missing")
	}
}

func TestClampInt64(t *testing.T) {
	tests := []struct {
		in   uint64
		want int64
	}{
		{0, 0},
		{42, 42},
		{math.MaxInt64, math.MaxInt64},
		{math.MaxInt64 + 1, math.MaxInt64},
		{math.MaxUint64, math.MaxInt64},
	}
	for _, tt := range tests {
		if got := clampInt64(tt.in); got != tt.want {
			t.Errorf("clampInt64(%d) = %d, want %d", tt.in, got, tt.want)
		}
	}
}

func TestSpanStarters(t *testing.T) {
	tests := []struct {
		name     string
		start    func(context.Context) (context.Context, oteltrace.Span)
		wantName string
		want     []attribute.KeyValue
		absent   []attribute.Key
	}{
		{
			name: "TrackAPIOperation",
			start: func(ctx context.Context) (context.Context, oteltrace.Span) {
				return TrackAPIOperation(ctx, "signup", 512)
			},
			wantName: "api.signup",
			want: []attribute.KeyValue{
				attribute.String("api.operation", "signup"),
				attribute.Int("api.input_size_bytes", 512),
				attribute.String("api.category", "customer_facing"),
			},
		},
		{
			name: "TrackDatabaseOperation with name and size",
			start: func(ctx context.Context) (context.Context, oteltrace.Span) {
				return TrackDatabaseOperation(ctx, "query", "find_users", 128)
			},
			wantName: "db.query",
			want: []attribute.KeyValue{
				attribute.String("db.operation", "query"),
				attribute.String("db.statement.name", "find_users"),
				attribute.Int("db.statement.size_bytes", 128),
			},
		},
		{
			name: "TrackDatabaseOperation without name and size",
			start: func(ctx context.Context) (context.Context, oteltrace.Span) {
				return TrackDatabaseOperation(ctx, "query", "", 0)
			},
			wantName: "db.query",
			want:     []attribute.KeyValue{attribute.String("db.operation", "query")},
			absent:   []attribute.Key{"db.statement.name", "db.statement.size_bytes"},
		},
		{
			name: "TrackDataOperation",
			start: func(ctx context.Context) (context.Context, oteltrace.Span) {
				return TrackDataOperation(ctx, "save", "account_123", 4, true)
			},
			wantName: "data.save",
			want: []attribute.KeyValue{
				attribute.String("data.operation", "save"),
				attribute.String("data.scope_key", "account_123"),
				attribute.Int("data.model_count", 4),
				attribute.Bool("data.dry_run", true),
				attribute.String("data.category", "business_logic"),
			},
		},
		{
			name:     "TrackStoreOperation",
			start:    func(ctx context.Context) (context.Context, oteltrace.Span) { return TrackStoreOperation(ctx, "flush") },
			wantName: "store.flush",
			want: []attribute.KeyValue{
				attribute.String("store.operation", "flush"),
				attribute.String("store.category", "infrastructure"),
			},
		},
		{
			name: "TrackQueryExecution",
			start: func(ctx context.Context) (context.Context, oteltrace.Span) {
				return TrackQueryExecution(ctx, "find_user", "SELECT * FROM users WHERE id = $1", map[string]any{"id": 1})
			},
			wantName: "query.exec",
			want: []attribute.KeyValue{
				attribute.String("query.name", "find_user"),
				attribute.String("query.statement", "SELECT * FROM users WHERE id = $1"),
				attribute.Int("query.param_count", 1),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := recordSpans(t)
			ctx, span := tt.start(context.Background())
			if oteltrace.SpanFromContext(ctx) != span {
				t.Error("returned context should carry the new span")
			}
			span.End()

			s := onlyEnded(t, rec)
			if s.Name() != tt.wantName {
				t.Errorf("name = %q, want %q", s.Name(), tt.wantName)
			}
			assertAttrs(t, s, tt.want...)
			got := attrMap(s)
			for _, k := range tt.absent {
				if _, ok := got[k]; ok {
					t.Errorf("attribute %s should be absent", k)
				}
			}
		})
	}
}

func TestFinishHelpers(t *testing.T) {
	start := time.Now().Add(-20 * time.Millisecond)
	tests := []struct {
		name        string
		finish      func(oteltrace.Span)
		wantStatus  codes.Code
		want        []attribute.KeyValue
		absent      []attribute.Key
		minDuration int64
	}{
		{
			name:       "FinishSpanWithResult success",
			finish:     func(s oteltrace.Span) { FinishSpanWithResult(s, 30*time.Millisecond, 5, nil) },
			wantStatus: codes.Ok,
			want: []attribute.KeyValue{
				attribute.Int64("duration_ms", 30),
				attribute.Bool("operation.success", true),
				attribute.Int("result.count", 5),
			},
		},
		{
			name:       "FinishSpanWithResult error",
			finish:     func(s oteltrace.Span) { FinishSpanWithResult(s, 30*time.Millisecond, 5, errors.New("boom")) },
			wantStatus: codes.Error,
			want: []attribute.KeyValue{
				attribute.Int64("duration_ms", 30),
				attribute.Bool("operation.success", false),
			},
			absent: []attribute.Key{"result.count"},
		},
		{
			name: "TrackErrorAndFinish",
			finish: func(s oteltrace.Span) {
				TrackErrorAndFinish(s, start, errors.New("boom"), "save", attribute.String("extra", "yes"))
			},
			wantStatus: codes.Error,
			want: []attribute.KeyValue{
				attribute.String("error.type", "generic"),
				attribute.String("extra", "yes"),
				attribute.Bool("operation.success", false),
			},
			minDuration: 20,
		},
		{
			name: "TrackSuccessAndFinish",
			finish: func(s oteltrace.Span) {
				TrackSuccessAndFinish(s, start, 9, attribute.String("extra", "yes"))
			},
			wantStatus: codes.Ok,
			want: []attribute.KeyValue{
				attribute.String("extra", "yes"),
				attribute.Bool("operation.success", true),
				attribute.Int("result.count", 9),
			},
			minDuration: 20,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := recordSpans(t)
			_, span := StartSpan(context.Background(), "test", "op")
			tt.finish(span)

			// The helpers end the span themselves.
			s := onlyEnded(t, rec)
			if s.Status().Code != tt.wantStatus {
				t.Errorf("status = %v, want %v", s.Status().Code, tt.wantStatus)
			}
			assertAttrs(t, s, tt.want...)
			got := attrMap(s)
			for _, k := range tt.absent {
				if _, ok := got[k]; ok {
					t.Errorf("attribute %s should be absent", k)
				}
			}
			if d := got["duration_ms"].AsInt64(); d < tt.minDuration {
				t.Errorf("duration_ms = %d, want >= %d", d, tt.minDuration)
			}
		})
	}
}

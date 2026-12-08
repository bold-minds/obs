package obs

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/bold-minds/obs/config"
	"github.com/bold-minds/obs/sampling"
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

// resetGlobal clears the global client before and after the test.
func resetGlobal(t *testing.T) {
	t.Helper()
	setGlobal := func(c *Client) {
		globalMu.Lock()
		globalClient = c
		globalMu.Unlock()
	}
	setGlobal(nil)
	t.Cleanup(func() { setGlobal(nil) })
}

func spanNames(rec *tracetest.SpanRecorder) []string {
	var names []string
	for _, s := range rec.Ended() {
		names = append(names, s.Name())
	}
	return names
}

func TestGetTracer_Name(t *testing.T) {
	rec := recordSpans(t)
	_, span := GetTracer("billing").Start(context.Background(), "charge")
	span.End()
	if got := rec.Ended()[0].InstrumentationScope().Name; got != "obs.billing" {
		t.Errorf("tracer name = %q, want obs.billing", got)
	}
}

func TestNew(t *testing.T) {
	tests := []struct {
		name    string
		modify  func(*config.Config)
		wantErr string
	}{
		{"disabled defaults", func(*config.Config) {}, ""},
		{"enabled without api key", func(c *config.Config) { c.Enabled = true }, "invalid config: api_key is required"},
		{"enabled with bad rate", func(c *config.Config) {
			c.Enabled, c.APIKey, c.Sampling.TraceSampleRate = true, "k", 0
		}, "invalid config: trace_sample_rate"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := config.DefaultConfig()
			tt.modify(&cfg)
			client, err := New(cfg)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("err = %v, want it to contain %q", err, tt.wantErr)
				}
				if client != nil {
					t.Error("client should be nil on error")
				}
				return
			}
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			if client.Config().ServiceName != cfg.ServiceName {
				t.Error("Config() should return the config passed to New")
			}
			if GetSamplingManager() == nil {
				t.Error("New should set the global sampling manager")
			}
		})
	}
}

func TestClient_InitAndShutdown(t *testing.T) {
	ctx := context.Background()
	client, err := New(config.DefaultConfig())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err = client.Init(ctx); err != nil {
		t.Fatalf("Init: %v", err)
	}
	if err = client.Shutdown(ctx); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}
}

func TestClient_UpdateSamplingConfig(t *testing.T) {
	client, err := New(config.DefaultConfig())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() { sampling.SetManager(config.DefaultConfig().Sampling) })

	off := config.SamplingConfig{} // every rate 0
	client.UpdateSamplingConfig(off)

	if got := client.Config().Sampling.TraceSampleRate; got != 0 {
		t.Errorf("client trace rate = %d, want 0", got)
	}
	if GetSamplingManager().ShouldSample("http", "op", false) {
		t.Error("the global manager should use the updated rates")
	}
}

func TestGlobalInit(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name    string
		init    func(t *testing.T) error
		wantErr string
	}{
		{
			name: "Init disabled",
			init: func(*testing.T) error { return Init(ctx, config.DefaultConfig()) },
		},
		{
			name:    "Init invalid",
			init:    func(*testing.T) error { return Init(ctx, config.Config{Enabled: true}) },
			wantErr: "api_key is required",
		},
		{
			name: "InitFromEnv disabled",
			init: func(t *testing.T) error {
				t.Setenv("OBS_ENABLED", "false")
				return InitFromEnv(ctx)
			},
		},
		{
			name: "InitFromEnv enabled without key",
			init: func(t *testing.T) error {
				t.Setenv("OBS_ENABLED", "true")
				t.Setenv("OBS_API_KEY", "")
				return InitFromEnv(ctx)
			},
			wantErr: "api_key is required",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resetGlobal(t)
			err := tt.init(t)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("err = %v, want it to contain %q", err, tt.wantErr)
				}
				if GetClient() != nil {
					t.Error("a failed init must not set the global client")
				}
				return
			}
			if err != nil {
				t.Fatalf("init: %v", err)
			}
			if GetClient() == nil {
				t.Fatal("GetClient should return the client after init")
			}
			if err = Shutdown(ctx); err != nil {
				t.Fatalf("Shutdown: %v", err)
			}
		})
	}
}

func TestShutdown_NoClient(t *testing.T) {
	resetGlobal(t)
	if err := Shutdown(context.Background()); err != nil {
		t.Errorf("Shutdown without a client should not error: %v", err)
	}
}

func TestInitHoneycomb(t *testing.T) {
	t.Run("disabled", func(t *testing.T) {
		cfg := config.DefaultConfig()
		cfg.Sampling.TraceSampleRate = 42
		provider, cleanup, err := InitHoneycomb(context.Background(), cfg)
		if err != nil {
			t.Fatalf("InitHoneycomb: %v", err)
		}
		if provider == nil || provider.GetTracerProvider() == nil {
			t.Fatal("want an initialized provider")
		}
		cleanup()
		if provider.GetTracerProvider() != nil {
			t.Error("cleanup should shut the provider down")
		}

		// InitSampling keeps the manager InitHoneycomb set.
		before := GetSamplingManager()
		InitSampling(config.DefaultConfig().Sampling)
		if GetSamplingManager() != before {
			t.Error("InitSampling should not replace an existing manager")
		}
	})
	t.Run("invalid", func(t *testing.T) {
		provider, cleanup, err := InitHoneycomb(context.Background(), config.Config{Enabled: true})
		if err == nil {
			t.Fatal("InitHoneycomb should fail on an invalid config")
		}
		if provider != nil || cleanup != nil {
			t.Error("provider and cleanup should be nil on error")
		}
	})
}

func TestSpanWrappers(t *testing.T) {
	rec := recordSpans(t)
	sampling.SetManager(config.DefaultConfig().Sampling) // every rate 100
	ctx := context.Background()
	start := time.Now()

	_, s := StartSpan(ctx, "test", "plain")
	AddBusinessContext(s, "account_123", 1, "import")
	AddDatabaseContext(s, "postgresql", "find", "SELECT 1", 0)
	AddPerformanceMetrics(s, time.Second, 2)
	AddMemoryMetrics(s)
	TraceError(s, errors.New("boom"), "import")
	s.End()

	_, s = StartSpanWithSampling(ctx, "test", "sampled", false)
	TrackSuccessAndFinish(s, start, 1)
	_, s = TrackAPIOperation(ctx, "signup", 10)
	FinishSpanWithResult(s, time.Millisecond, 1, nil)
	_, s = TrackDatabaseOperation(ctx, "query", "find", 10)
	TrackErrorAndFinish(s, start, errors.New("boom"), "query")
	_, s = TrackDataOperation(ctx, "save", "account_123", 1, false)
	s.End()
	_, s = TrackStoreOperation(ctx, "flush")
	s.End()
	_, s = TrackQueryExecution(ctx, "find", "SELECT 1", nil)
	s.End()
	_, op := TrackOperation(ctx, "api", "op")
	op.Success(1)
	_, op = TrackOperationWithError(ctx, "api", "op_err")
	op.Error(errors.New("boom"), "failed")

	want := []string{
		"test.plain", "test.sampled", "api.signup", "db.query", "data.save",
		"store.flush", "query.exec", "api.op", "api.op_err",
	}
	got := spanNames(rec)
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("spans = %v, want %v", got, want)
	}

	plain := rec.Ended()[0]
	if plain.Status().Code != codes.Error {
		t.Errorf("TraceError should set Error status, got %v", plain.Status().Code)
	}
	keys := map[attribute.Key]bool{}
	for _, kv := range plain.Attributes() {
		keys[kv.Key] = true
	}
	for _, k := range []attribute.Key{
		"business.scope_key", "db.statement", "performance.duration_ms",
		"memory.heap_bytes", "error.message",
	} {
		if !keys[k] {
			t.Errorf("attribute %s missing from test.plain", k)
		}
	}
}

func TestEventWrappers(t *testing.T) {
	rec := recordSpans(t)
	ctx := context.Background()

	TrackScopeOperation(ctx, "create", "account_123", true, 1)
	TrackDataModelChanges(ctx, "User", "add_field", 1, 1, true)
	TrackFieldOperation(ctx, "User", "email", "retype", true, 1)
	TrackDataOperationResult(ctx, "save", "account_123", 1, 1, true, false)
	TrackQueryPerformance(ctx, "find", 1, 1, true, false)
	TrackResourceUsage(ctx, "peak", 1, 1, 1)
	TrackUserActivity(ctx, "login", "account_123", 1, 1, true)
	TrackErrorPattern(ctx, "timeout", "E1", "pay", "billing", 1)
	TrackEvent(ctx, "custom", "cat", "dom", nil)
	DataOperationEvent("save", true, 1).Track(ctx)

	want := []string{
		"business.scope_operation", "business.model_change", "business.field_operation",
		"business.data_operation", "business.query_performance", "business.resource_usage",
		"business.user_activity", "business.error_pattern", "business.custom",
		"business.data_operation",
	}
	if got := spanNames(rec); strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("spans = %v, want %v", got, want)
	}
}

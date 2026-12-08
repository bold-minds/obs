package obs

import (
	"context"
	"testing"

	"github.com/bold-minds/obs/config"
)

func TestGetTracer(t *testing.T) {
	tracer := GetTracer("mycomp")
	if tracer == nil {
		t.Fatal("GetTracer returned nil")
	}
}

func TestNew_DisabledConfig(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.Enabled = false

	client, err := New(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if client == nil {
		t.Fatal("client should not be nil")
	}
}

func TestNew_InvalidConfig(t *testing.T) {
	cfg := config.Config{
		Enabled: true,
		// Missing required fields
	}
	_, err := New(cfg)
	if err == nil {
		t.Error("should fail with invalid enabled config")
	}
}

func TestClient_InitAndShutdown(t *testing.T) {
	ctx := context.Background()
	cfg := config.DefaultConfig()
	cfg.Enabled = false

	client, err := New(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err = client.Init(ctx); err != nil {
		t.Fatalf("Init failed: %v", err)
	}
	if err = client.Shutdown(ctx); err != nil {
		t.Fatalf("Shutdown failed: %v", err)
	}
}

func TestClient_Config(t *testing.T) {
	cfg := config.DefaultConfig()
	client, err := New(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if client.Config().ServiceName != cfg.ServiceName {
		t.Error("Config() should return the config passed to New()")
	}
}

func TestGlobalInit_Disabled(t *testing.T) {
	ctx := context.Background()
	cfg := config.DefaultConfig()
	cfg.Enabled = false

	if err := Init(ctx, cfg); err != nil {
		t.Fatalf("Init failed: %v", err)
	}
	if GetClient() == nil {
		t.Error("GetClient should return non-nil after Init")
	}
	if err := Shutdown(ctx); err != nil {
		t.Fatalf("Shutdown failed: %v", err)
	}
}

func TestGlobalInitFromEnv(t *testing.T) {
	ctx := context.Background()
	t.Setenv("OBS_ENABLED", "false")

	if err := InitFromEnv(ctx); err != nil {
		t.Fatalf("InitFromEnv failed: %v", err)
	}
	if err := Shutdown(ctx); err != nil {
		t.Fatalf("Shutdown failed: %v", err)
	}
}

func TestShutdown_NilClient(t *testing.T) {
	globalClient = nil
	ctx := context.Background()
	if err := Shutdown(ctx); err != nil {
		t.Errorf("Shutdown on nil client should not error: %v", err)
	}
}

func TestGlobalTracing_DoesNotPanic(t *testing.T) {
	ctx := context.Background()
	cfg := config.DefaultConfig()
	cfg.Enabled = false
	if err := Init(ctx, cfg); err != nil {
		t.Fatalf("Init failed: %v", err)
	}
	t.Cleanup(func() {
		if err := Shutdown(ctx); err != nil {
			t.Errorf("Shutdown failed: %v", err)
		}
	})

	// All of these should work without panicking
	TrackScopeOperation(ctx, "test", "t1", true, 5)
	TrackDataModelChanges(ctx, "Model", "add", 1, 10, true)
	TrackQueryPerformance(ctx, "q1", 50, 10, true, false)
	TrackUserActivity(ctx, "login", "t1", 100, 200, true)
	TrackResourceUsage(ctx, "handler", 256.0, 45.0, 10)
	TrackErrorPattern(ctx, "timeout", "E001", "save", "db", 3)

	ctx2, span := StartSpan(ctx, "test", "op")
	AddBusinessContext(span, "t1", 1, "test")
	AddMemoryMetrics(span)
	span.End()

	_, op := TrackOperation(ctx2, "api", "test_op")
	op.Success(1)

	NewEvent("test", "cat", "dom").WithString("k", "v").Track(ctx)
}

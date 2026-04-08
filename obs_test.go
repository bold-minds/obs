package obs

import (
	"context"
	"testing"
	"time"

	"github.com/bold-minds/obs/config"
)

func TestBasicFunctionality(t *testing.T) {
	ctx := context.Background()

	// Test configuration
	cfg := config.DefaultConfig()
	cfg.Enabled = false // Disable for testing

	// Test client creation
	client, err := New(cfg)
	if err != nil {
		t.Fatalf("Failed to create client: %v", err)
	}

	// Test initialization
	if err := client.Init(ctx); err != nil {
		t.Fatalf("Failed to initialize client: %v", err)
	}

	// Test shutdown
	if err := client.Shutdown(ctx); err != nil {
		t.Fatalf("Failed to shutdown client: %v", err)
	}
}

func TestGlobalFunctions(t *testing.T) {
	ctx := context.Background()

	// Test global initialization
	cfg := config.DefaultConfig()
	cfg.Enabled = false // Disable for testing

	if err := Init(ctx, cfg); err != nil {
		t.Fatalf("Failed to initialize global client: %v", err)
	}

	// Test business tracking functions (should not panic when disabled)
	TrackScopeOperation(ctx, "test", "tenant_123", true, 5)
	TrackDataModelChanges(ctx, "TestModel", "add_field", 1, 100, true)
	TrackQueryPerformance(ctx, "test_query", 50, 10, true, false)

	// Test tracing functions
	ctx, span := StartSpan(ctx, "test", "operation")
	AddBusinessContext(span, "tenant_123", 1, "test")
	span.End()

	// Test tracked operation
	ctx, op := TrackOperation(ctx, "test", "tracked_op")
	time.Sleep(1 * time.Millisecond) // Simulate work
	op.Success(1)

	// Test shutdown
	if err := Shutdown(ctx); err != nil {
		t.Fatalf("Failed to shutdown global client: %v", err)
	}
}

func TestConfigValidation(t *testing.T) {
	// Test valid config
	cfg := config.Config{
		Enabled:     false,
		ServiceName: "test",
		Dataset:     "test",
	}
	if err := cfg.Validate(); err != nil {
		t.Errorf("Valid config should not error: %v", err)
	}

	// Test invalid config (enabled but missing required fields)
	cfg = config.Config{
		Enabled: true,
		// Missing required fields
	}
	if err := cfg.Validate(); err == nil {
		t.Error("Invalid config should error")
	}
}

func TestEnvironmentConfig(t *testing.T) {
	// Test loading from environment (should work even with no env vars set)
	cfg, err := config.NewConfigFromEnv()
	if err != nil {
		t.Fatalf("Failed to load config from environment: %v", err)
	}

	// Should have defaults
	if cfg.ServiceName == "" {
		t.Error("Should have default service name")
	}
}

func TestGetTracer(t *testing.T) {
	// Test that GetTracer returns a non-nil tracer
	tracer := GetTracer("mycomp")
	if tracer == nil {
		t.Error("GetTracer should return a non-nil tracer")
	}

	// Test that it returns a tracer for different component names
	tracer2 := GetTracer("another_component")
	if tracer2 == nil {
		t.Error("GetTracer should return a non-nil tracer for different component names")
	}
}

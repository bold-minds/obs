// Package providers sets up the OpenTelemetry tracer provider and exporter.
// Honeycomb, over OTLP/HTTP, is the only provider.
package providers

import (
	"context"
	"fmt"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/sdk/resource"
	"go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.21.0"

	"github.com/bold-minds/obs/config"
)

// honeycombTracesURL is Honeycomb's OTLP/HTTP traces endpoint (US region).
const honeycombTracesURL = "https://api.honeycomb.io/v1/traces"

// HoneycombProvider implements the Provider interface for Honeycomb
type HoneycombProvider struct {
	config config.Config
	tp     *trace.TracerProvider
	// tracesURL is where spans are sent; tests point it at a local server.
	tracesURL string
}

// Provider defines the interface for observability providers
type Provider interface {
	Init(ctx context.Context) error
	Shutdown(ctx context.Context) error
	GetTracerProvider() *trace.TracerProvider
}

// NewHoneycombProvider creates a new Honeycomb provider
func NewHoneycombProvider(config config.Config) *HoneycombProvider {
	return &HoneycombProvider{
		config:    config,
		tracesURL: honeycombTracesURL,
	}
}

// Init initializes the provider. When the config is disabled it creates a
// tracer provider with no exporter and leaves the global provider alone.
// When enabled it validates the config, creates the OTLP/HTTP exporter and
// a batching tracer provider sampled at TraceSampleRate, and installs it as
// the global OpenTelemetry tracer provider.
func (h *HoneycombProvider) Init(ctx context.Context) error {
	if !h.config.Enabled {
		// A tracer provider with no exporter; it is not installed globally.
		h.tp = trace.NewTracerProvider()
		return nil
	}

	if err := h.config.Validate(); err != nil {
		return fmt.Errorf("invalid observability config: %w", err)
	}

	// Create OTLP HTTP exporter for Honeycomb
	exporter, err := otlptracehttp.New(ctx,
		otlptracehttp.WithEndpointURL(h.tracesURL),
		otlptracehttp.WithHeaders(map[string]string{
			"x-honeycomb-team":    h.config.APIKey,
			"x-honeycomb-dataset": h.config.Dataset,
		}),
		otlptracehttp.WithTimeout(10*time.Second),
	)
	if err != nil {
		return fmt.Errorf("failed to create OTLP exporter: %w", err)
	}

	// Create resource with service information.
	// If this fails, shut down the exporter we already created.
	res, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceNameKey.String(h.config.ServiceName),
			semconv.ServiceVersionKey.String(h.config.Version),
			semconv.DeploymentEnvironmentKey.String(h.config.Environment),
		),
	)
	if err != nil {
		_ = exporter.Shutdown(context.Background())
		return fmt.Errorf("failed to create resource: %w", err)
	}

	// Create tracer provider with batch span processor
	// Use TraceSampleRate as the base sampling rate
	sampleRatio := float64(h.config.Sampling.TraceSampleRate) / 100.0
	h.tp = trace.NewTracerProvider(
		trace.WithBatcher(exporter,
			trace.WithBatchTimeout(5*time.Second),
			trace.WithMaxExportBatchSize(512),
		),
		trace.WithResource(res),
		trace.WithSampler(trace.TraceIDRatioBased(sampleRatio)),
	)

	// Set as global tracer provider
	otel.SetTracerProvider(h.tp)

	return nil
}

// Shutdown gracefully shuts down the provider. The caller controls
// the deadline via ctx; this method does not add its own timeout.
func (h *HoneycombProvider) Shutdown(ctx context.Context) error {
	if h.tp == nil {
		return nil
	}

	if err := h.tp.Shutdown(ctx); err != nil {
		return fmt.Errorf("error shutting down tracer provider: %w", err)
	}
	h.tp = nil
	return nil
}

// GetTracerProvider returns the tracer provider
func (h *HoneycombProvider) GetTracerProvider() *trace.TracerProvider {
	return h.tp
}

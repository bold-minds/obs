package providers

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"go.opentelemetry.io/otel"
	coltracepb "go.opentelemetry.io/proto/otlp/collector/trace/v1"
	"google.golang.org/protobuf/proto"

	"github.com/bold-minds/obs/config"
)

func enabledConfig() config.Config {
	cfg := config.DefaultConfig()
	cfg.Enabled = true
	cfg.APIKey = "test-key"
	cfg.Dataset = "test-dataset"
	cfg.ServiceName = "test-service"
	cfg.Version = "1.2.3"
	cfg.Environment = "test"
	return cfg
}

// keepGlobalProvider restores the global tracer provider after the test.
func keepGlobalProvider(t *testing.T) {
	t.Helper()
	prev := otel.GetTracerProvider()
	t.Cleanup(func() {
		if otel.GetTracerProvider() != prev {
			otel.SetTracerProvider(prev)
		}
	})
}

// otlpRequest is one request received by the fake OTLP endpoint.
type otlpRequest struct {
	method, path, team, dataset string
	body                        []byte
}

// fakeOTLP starts a server that records every request and answers 200.
func fakeOTLP(t *testing.T) (*httptest.Server, func() []otlpRequest) {
	t.Helper()
	var (
		mu   sync.Mutex
		reqs []otlpRequest
	)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read body: %v", err)
		}
		mu.Lock()
		reqs = append(reqs, otlpRequest{
			method:  r.Method,
			path:    r.URL.Path,
			team:    r.Header.Get("x-honeycomb-team"),
			dataset: r.Header.Get("x-honeycomb-dataset"),
			body:    body,
		})
		mu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)
	return srv, func() []otlpRequest {
		mu.Lock()
		defer mu.Unlock()
		return append([]otlpRequest(nil), reqs...)
	}
}

func TestNewHoneycombProvider_SendsToHoneycomb(t *testing.T) {
	p := NewHoneycombProvider(enabledConfig())
	if p.tracesURL != "https://api.honeycomb.io/v1/traces" {
		t.Errorf("tracesURL = %q, want Honeycomb's OTLP traces URL", p.tracesURL)
	}
	if p.GetTracerProvider() != nil {
		t.Error("tracer provider should be nil before Init")
	}
}

func TestInit_Disabled(t *testing.T) {
	keepGlobalProvider(t)
	before := otel.GetTracerProvider()

	p := NewHoneycombProvider(config.DefaultConfig())
	if err := p.Init(context.Background()); err != nil {
		t.Fatalf("Init: %v", err)
	}
	if p.GetTracerProvider() == nil {
		t.Fatal("Init should create a tracer provider even when disabled")
	}
	if otel.GetTracerProvider() != before {
		t.Error("disabled Init must not replace the global tracer provider")
	}
	if err := p.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}
	if p.GetTracerProvider() != nil {
		t.Error("Shutdown should clear the tracer provider")
	}
}

func TestInit_InvalidConfig(t *testing.T) {
	tests := []struct {
		name   string
		modify func(*config.Config)
	}{
		{"missing api key", func(c *config.Config) { c.APIKey = "" }},
		{"missing dataset", func(c *config.Config) { c.Dataset = "" }},
		{"missing service name", func(c *config.Config) { c.ServiceName = "" }},
		{"trace rate out of range", func(c *config.Config) { c.Sampling.TraceSampleRate = 0 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			keepGlobalProvider(t)
			cfg := enabledConfig()
			tt.modify(&cfg)

			p := NewHoneycombProvider(cfg)
			err := p.Init(context.Background())
			if err == nil {
				t.Fatal("Init should fail")
			}
			if !strings.Contains(err.Error(), "invalid observability config") {
				t.Errorf("error = %q, want it to mention the invalid config", err)
			}
			if p.GetTracerProvider() != nil {
				t.Error("no tracer provider should be created on error")
			}
		})
	}
}

func TestInit_ExportsSpansWithHeadersAndResource(t *testing.T) {
	keepGlobalProvider(t)
	srv, received := fakeOTLP(t)

	p := NewHoneycombProvider(enabledConfig())
	p.tracesURL = srv.URL + "/v1/traces"
	ctx := context.Background()
	if err := p.Init(ctx); err != nil {
		t.Fatalf("Init: %v", err)
	}
	if otel.GetTracerProvider() != p.GetTracerProvider() {
		t.Fatal("enabled Init should install its tracer provider globally")
	}

	_, span := otel.Tracer("test").Start(ctx, "checkout")
	span.End()

	// Shutdown flushes the batch processor.
	if err := p.Shutdown(ctx); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}

	reqs := received()
	if len(reqs) != 1 {
		t.Fatalf("got %d export requests, want 1", len(reqs))
	}
	r := reqs[0]
	if r.method != http.MethodPost || r.path != "/v1/traces" {
		t.Errorf("request = %s %s, want POST /v1/traces", r.method, r.path)
	}
	if r.team != "test-key" {
		t.Errorf("x-honeycomb-team = %q, want %q", r.team, "test-key")
	}
	if r.dataset != "test-dataset" {
		t.Errorf("x-honeycomb-dataset = %q, want %q", r.dataset, "test-dataset")
	}

	var export coltracepb.ExportTraceServiceRequest
	if err := proto.Unmarshal(r.body, &export); err != nil {
		t.Fatalf("decode OTLP body: %v", err)
	}
	if len(export.GetResourceSpans()) != 1 {
		t.Fatalf("got %d resource spans, want 1", len(export.GetResourceSpans()))
	}
	rs := export.GetResourceSpans()[0]

	attrs := map[string]string{}
	for _, kv := range rs.GetResource().GetAttributes() {
		attrs[kv.GetKey()] = kv.GetValue().GetStringValue()
	}
	wantAttrs := map[string]string{
		"service.name":           "test-service",
		"service.version":        "1.2.3",
		"deployment.environment": "test",
	}
	for k, want := range wantAttrs {
		if attrs[k] != want {
			t.Errorf("resource %s = %q, want %q", k, attrs[k], want)
		}
	}

	var names []string
	for _, ss := range rs.GetScopeSpans() {
		for _, s := range ss.GetSpans() {
			names = append(names, s.GetName())
		}
	}
	if len(names) != 1 || names[0] != "checkout" {
		t.Errorf("exported spans = %v, want [checkout]", names)
	}
}

func TestShutdown_BeforeInitAndTwice(t *testing.T) {
	p := NewHoneycombProvider(config.DefaultConfig())
	if err := p.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown before Init: %v", err)
	}
	if err := p.Init(context.Background()); err != nil {
		t.Fatalf("Init: %v", err)
	}
	if err := p.Shutdown(context.Background()); err != nil {
		t.Fatalf("first Shutdown: %v", err)
	}
	if err := p.Shutdown(context.Background()); err != nil {
		t.Fatalf("second Shutdown: %v", err)
	}
}

func TestShutdown_ExpiredContext(t *testing.T) {
	keepGlobalProvider(t)
	srv, _ := fakeOTLP(t)

	p := NewHoneycombProvider(enabledConfig())
	p.tracesURL = srv.URL + "/v1/traces"
	if err := p.Init(context.Background()); err != nil {
		t.Fatalf("Init: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := p.Shutdown(ctx)
	if err == nil {
		t.Fatal("Shutdown with a cancelled context should fail")
	}
	if !strings.Contains(err.Error(), "error shutting down tracer provider") {
		t.Errorf("error = %q, want it wrapped by Shutdown", err)
	}
	// The provider is kept so a later Shutdown can retry.
	if p.GetTracerProvider() == nil {
		t.Error("a failed Shutdown should keep the tracer provider")
	}
	if err := p.Shutdown(context.Background()); err != nil {
		t.Errorf("retry Shutdown: %v", err)
	}
}

# obs

[![tests](https://github.com/bold-minds/obs/actions/workflows/test.yaml/badge.svg?branch=main)](https://github.com/bold-minds/obs/actions/workflows/test.yaml)
[![coverage](https://img.shields.io/endpoint?url=https://gist.githubusercontent.com/clairevnext/6da77a38bb9c5b76c0140755b3bd06f1/raw/coverage.json)](https://github.com/bold-minds/obs/actions/workflows/test.yaml)
[![Go Reference](https://pkg.go.dev/badge/github.com/bold-minds/obs.svg)](https://pkg.go.dev/github.com/bold-minds/obs)
[![License: MIT](https://img.shields.io/github/license/bold-minds/obs)](LICENSE)

Package obs wraps OpenTelemetry tracing with sampling and business-event helpers.
Exports to Honeycomb via OTLP/HTTP; other backends are not yet supported.

Status: pre-1.0 (v0.2.x). The API may change before v1.0. Changes are
listed in [CHANGELOG.md](CHANGELOG.md).

## Why

Setting up OpenTelemetry takes an exporter, a resource, a sampler and a
tracer provider, and then the same span-and-attribute code at every call
site. obs does the setup from `OBS_*` environment variables, adds
per-operation-type sampling rates on top of the trace sampler, and gives
one-line helpers for common spans (API, database, data operations) and
business events.

## Install

```bash
go get github.com/bold-minds/obs
```

Requires Go 1.26 or later.

## Quick start

A tracked operation with a business event inside it. The spans are
recorded in memory so the example can print them; in production,
`InitFromEnv` exports them to Honeycomb (next section).

```go
package main

import (
	"context"
	"fmt"
	"log"

	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/bold-minds/obs"
)

func main() {
	// Record spans in memory so this example can print them.
	rec := tracetest.NewSpanRecorder()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(rec)))

	ctx := context.Background()
	if err := obs.Init(ctx, obs.DefaultConfig()); err != nil { // disabled: nothing exported
		log.Fatal(err)
	}
	defer func() {
		if err := obs.Shutdown(ctx); err != nil {
			log.Print(err)
		}
	}()

	ctx, op := obs.TrackOperation(ctx, "api", "signup")
	obs.NewEvent("account_created", "accounts", "billing").
		WithString("plan", "pro").
		Track(ctx)
	op.Success(1)

	for _, s := range rec.Ended() {
		fmt.Println(s.Name(), s.Status().Code)
	}
}
```

Output:

```
business.account_created Unset
api.signup Ok
```

More examples, run as tests, are on
[pkg.go.dev](https://pkg.go.dev/github.com/bold-minds/obs#pkg-examples).

## Send spans to Honeycomb

```bash
export OBS_ENABLED=true
export OBS_API_KEY=your_honeycomb_api_key
export OBS_SERVICE_NAME=billing
```

```go
func main() {
	ctx := context.Background()
	if err := obs.InitFromEnv(ctx); err != nil {
		log.Fatal(err)
	}
	defer func() {
		if err := obs.Shutdown(ctx); err != nil {
			log.Print(err)
		}
	}()

	_, op := obs.TrackOperation(ctx, "api", "user_signup")
	// ... handle the signup ...
	op.Success(1)
}
```

When enabled, `Init` and `InitFromEnv` install a batching tracer provider
as the global OpenTelemetry provider. It sends to
`https://api.honeycomb.io/v1/traces` with the `x-honeycomb-team` (API
key) and `x-honeycomb-dataset` headers, and sets the `service.name`,
`service.version` and `deployment.environment` resource attributes.
`Shutdown` flushes buffered spans.

A database call, finished with its duration, result count and error:

```go
func findUsers(ctx context.Context, db *sql.DB) (resultCount int, err error) {
	const query = "SELECT id FROM users"
	start := time.Now()
	ctx, span := obs.TrackDatabaseOperation(ctx, "query", "find_users", len(query))
	defer func() {
		obs.FinishSpanWithResult(span, time.Since(start), resultCount, err)
	}()

	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	for rows.Next() {
		resultCount++
	}
	return resultCount, rows.Err()
}
```

Or set the configuration in code instead of the environment:

```go
cfg := obs.DefaultConfig()
cfg.Enabled = true
cfg.APIKey = os.Getenv("HONEYCOMB_API_KEY")
cfg.ServiceName = "billing"
cfg.Sampling.TraceSampleRate = 25 // keep 25% of traces
cfg.Sampling.HighVolumeEndpoints = []string{"Find", "List"}
cfg.Sampling.HighVolumeSampleRate = 5
if err := obs.Init(ctx, cfg); err != nil {
	log.Fatal(err)
}
```

## Configuration

`InitFromEnv` and `NewFromEnv` start from `DefaultConfig()` and override
each field whose variable is set and valid. A rate outside 1–100 or not a
number is ignored, keeping the default.

| Variable | Config field | Default |
|----------|--------------|---------|
| `OBS_ENABLED` | `Enabled` (only `true`, any case, enables) | `false` |
| `OBS_API_KEY` | `APIKey` (Honeycomb API key) | empty; required when enabled |
| `OBS_DATASET` | `Dataset` (sent as `x-honeycomb-dataset`) | `default` |
| `OBS_SERVICE_NAME` | `ServiceName` (`service.name`) | `service` |
| `OBS_VERSION` | `Version` (`service.version`) | `1.0.0` |
| `OBS_ENVIRONMENT` | `Environment` (`deployment.environment`) | `development` |
| `OBS_TRACE_SAMPLE_RATE` | `Sampling.TraceSampleRate`, 1–100 | `100` |
| `OBS_ERROR_SAMPLE_RATE` | `Sampling.ErrorSampleRate`, 1–100 | `100` |
| `OBS_DATABASE_SAMPLE_RATE` | `Sampling.DatabaseSampleRate`, 1–100 | `100` |
| `OBS_USER_EVENT_SAMPLE_RATE` | `Sampling.UserEventSampleRate`, 1–100 | `100` |
| `OBS_HIGH_VOLUME_ENDPOINTS` | `Sampling.HighVolumeEndpoints`, comma-separated | `Find,Save` |
| `OBS_HIGH_VOLUME_SAMPLE_RATE` | `Sampling.HighVolumeSampleRate`, 1–100 | `25` |

When `Enabled` is true, `Validate` (called by `New`, `Init` and
`InitFromEnv`) requires `APIKey`, `Dataset` and `ServiceName`, every rate
in 1–100, and `HighVolumeSampleRate` in 1–100 if `HighVolumeEndpoints` is
not empty. A disabled config always validates.

## Sampling

Two layers decide whether a span is kept:

1. **Trace sampler.** When enabled, the tracer provider samples every
   span by trace ID at `TraceSampleRate`.
2. **Sampling manager.** `TrackOperation`, `TrackOperationWithError` and
   `StartSpanWithSampling` also ask the manager, which uses the first
   rate that applies:
   1. `ErrorSampleRate`, for `TrackOperationWithError` (if the rate is above 0);
   2. `HighVolumeSampleRate`, if the operation name is in
      `HighVolumeEndpoints` (case-insensitive);
   3. `DatabaseSampleRate`, if the operation type is `db`, `store` or `query`;
   4. `UserEventSampleRate`, if the operation type is `user_event` or `analytics`;
   5. `TraceSampleRate` otherwise.

   A skipped operation gets a non-recording span, so its attributes do not
   land on the parent span.

`StartSpan`, the other `Track*Operation` span starters and business events
go through the trace sampler only.

## API

All of these are in package `obs`, which re-exports them from the
subpackages that implement them (`config`, `sampling`, `tracing`,
`business`, `providers`).

Setup and client:

```go
func Init(ctx context.Context, cfg Config) error
func InitFromEnv(ctx context.Context) error
func Shutdown(ctx context.Context) error
func GetClient() *Client
func New(cfg Config) (*Client, error)
func NewFromEnv() (*Client, error)
func (c *Client) Init(ctx context.Context) error
func (c *Client) Shutdown(ctx context.Context) error
func (c *Client) Config() Config
func (c *Client) UpdateSamplingConfig(samplingConfig SamplingConfig)
func InitHoneycomb(ctx context.Context, cfg Config) (*providers.HoneycombProvider, func(), error)

type Config = config.Config                 // Enabled, APIKey, Dataset, Environment, ServiceName, Version, Sampling
type SamplingConfig = config.SamplingConfig // TraceSampleRate, ErrorSampleRate, DatabaseSampleRate,
                                            // UserEventSampleRate, HighVolumeEndpoints, HighVolumeSampleRate
var DefaultConfig func() Config
func (c Config) Validate() error
```

Sampling:

```go
type SamplingManager = sampling.Manager
func InitSampling(cfg SamplingConfig)       // sets the manager only if none is set
func GetSamplingManager() *SamplingManager
func (sm *SamplingManager) ShouldSample(operationType, operationName string, isError bool) bool
func (sm *SamplingManager) UpdateConfig(cfg SamplingConfig)
```

Spans:

```go
func GetTracer(name string) trace.Tracer
func StartSpan(ctx context.Context, component, operation string) (context.Context, trace.Span)
func StartSpanWithSampling(ctx context.Context, component, operation string, isError bool) (context.Context, trace.Span)
func TrackAPIOperation(ctx context.Context, operation string, inputSize int) (context.Context, trace.Span)
func TrackDatabaseOperation(ctx context.Context, operation, queryName string, querySize int) (context.Context, trace.Span)
func TrackDataOperation(ctx context.Context, operation, scopeKey string, modelCount int, dryRun bool) (context.Context, trace.Span)
func TrackStoreOperation(ctx context.Context, operation string) (context.Context, trace.Span)
func TrackQueryExecution(ctx context.Context, queryName, statement string, params map[string]any) (context.Context, trace.Span)

func TraceError(span trace.Span, err error, operation string)
func AddBusinessContext(span trace.Span, scopeKey string, modelCount int, operation string)
func AddDatabaseContext(span trace.Span, dbSystem, queryName, statement string, paramCount int)
func AddPerformanceMetrics(span trace.Span, duration time.Duration, resultCount int)
func AddMemoryMetrics(span trace.Span)

// These end the span.
func FinishSpanWithResult(span trace.Span, duration time.Duration, resultCount int, err error)
func TrackErrorAndFinish(span trace.Span, start time.Time, err error, errorType string, attrs ...attribute.KeyValue)
func TrackSuccessAndFinish(span trace.Span, start time.Time, resultCount int, attrs ...attribute.KeyValue)
```

Tracked operations (sampled; see [Sampling](#sampling)):

```go
type TrackedOperation = tracing.TrackedOperation
func TrackOperation(ctx context.Context, operationType, name string, attrs ...attribute.KeyValue) (context.Context, *TrackedOperation)
func TrackOperationWithError(ctx context.Context, operationType, name string, attrs ...attribute.KeyValue) (context.Context, *TrackedOperation)
func (op *TrackedOperation) Success(resultCount int, attrs ...attribute.KeyValue)
func (op *TrackedOperation) Error(err error, errorType string, attrs ...attribute.KeyValue)
func (op *TrackedOperation) AddAttributes(attrs ...attribute.KeyValue)
func (op *TrackedOperation) Span() trace.Span
func (op *TrackedOperation) Duration() time.Duration
```

`TraceError` adds `error.code` and `error.message` from errors (wrapped or
not) that have `Code() int` and `Message() string` methods, and
`error.message` from `Error()` otherwise.

Business events, each recorded as one span named `business.<name>`:

```go
type Event = business.Event // Name, Category, Domain string; Attributes map[string]interface{}
func NewEvent(name, category, domain string) *Event
func TrackEvent(ctx context.Context, name, category, domain string, attributes map[string]interface{})
func (e *Event) WithString(key, value string) *Event
func (e *Event) WithInt(key string, value int) *Event
func (e *Event) WithInt64(key string, value int64) *Event
func (e *Event) WithFloat64(key string, value float64) *Event
func (e *Event) WithBool(key string, value bool) *Event
func (e *Event) WithAttributes(attrs map[string]interface{}) *Event
func (e *Event) Track(ctx context.Context)

// Builders for common events.
func DataOperationEvent(operation string, success bool, recordsAffected int) *Event
func UserActivityEvent(operation string, success bool) *Event
func QueryPerformanceEvent(queryName string, durationMs int64, resultCount int, success bool, cached bool) *Event
func ErrorPatternEvent(errorType, errorCode, operation, component string, frequency int) *Event
func ResourceUsageEvent(operation string, memoryMB, cpuPercent float64, connectionCount int) *Event

// Fixed-shape helpers: build and record one event.
func TrackScopeOperation(ctx context.Context, operation, scopeKey string, success bool, recordsAffected int)
func TrackDataModelChanges(ctx context.Context, modelName, changeType string, fieldCount, recordsAffected int, success bool)
func TrackFieldOperation(ctx context.Context, modelName, fieldName, operation string, success bool, valuesAffected int)
func TrackDataOperationResult(ctx context.Context, operation, scopeKey string, modelCount, recordsAffected int, success bool, dryRun bool)
func TrackQueryPerformance(ctx context.Context, queryName string, durationMs int64, resultCount int, success bool, cached bool)
func TrackResourceUsage(ctx context.Context, operation string, memoryMB, cpuPercent float64, connectionCount int)
func TrackUserActivity(ctx context.Context, operation, scopeKey string, inputSizeKB int, responseTimeMs int64, success bool)
func TrackErrorPattern(ctx context.Context, errorType, errorCode, operation, component string, frequency int)
```

Subpackage-only identifiers: `config.NewConfigFromEnv() (Config, error)`;
`sampling.Init`, `sampling.SetManager(cfg)` (replaces the manager) and
`sampling.GetManager`; `providers.Provider` (interface: `Init`,
`Shutdown`, `GetTracerProvider() *sdktrace.TracerProvider`) and
`providers.NewHoneycombProvider(cfg) *HoneycombProvider`, which
implements it.

## Non-goals and limitations

- **Honeycomb only.** The endpoint is fixed to Honeycomb's US region
  (`api.honeycomb.io`); there is no EU endpoint, custom OTLP endpoint or
  other exporter. Traces only: no metrics or logs.
- **The sampling layers multiply.** A tracked `db` operation with
  `DatabaseSampleRate` 10 and `TraceSampleRate` 50 is kept about 5% of
  the time, and `ErrorSampleRate` cannot keep error traces that the trace
  sampler drops.
- **Global state.** One client, one sampling manager and the global
  OpenTelemetry tracer provider per process. A disabled config leaves the
  global provider untouched, so spans go wherever it points (nowhere by
  default).
- **Statements are recorded as given.** `AddDatabaseContext` and
  `TrackQueryExecution` put the statement text on the span; remove
  sensitive values first.
- **Business events are spans**, not OpenTelemetry span events or logs.

## License

MIT. See [LICENSE](LICENSE).

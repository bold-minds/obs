package obs_test

import (
	"context"
	"errors"
	"fmt"
	"log"
	"sort"
	"time"

	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"

	"github.com/bold-minds/obs"
)

// A tracked operation with a business event inside it. The spans are
// recorded in memory here so the example can print them; with
// OBS_ENABLED=true and OBS_API_KEY set, InitFromEnv exports them to
// Honeycomb instead.
func Example() {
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
	// Output:
	// business.account_created Unset
	// api.signup Ok
}

// TrackOperationWithError samples at ErrorSampleRate; Error records the
// error and ends the span.
func ExampleTrackOperationWithError() {
	rec := tracetest.NewSpanRecorder()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(rec)))

	_, op := obs.TrackOperationWithError(context.Background(), "billing", "charge")
	op.Error(errors.New("card declined"), "payment_failed")

	s := rec.Ended()[0]
	fmt.Println(s.Name(), s.Status().Code, s.Status().Description)
	for _, kv := range s.Attributes() {
		if kv.Key == "error.message" {
			fmt.Println(kv.Key, "=", kv.Value.AsString())
		}
	}
	// Output:
	// billing.charge Error card declined
	// error.message = card declined
}

// A database span finished with its duration and result count.
func ExampleTrackDatabaseOperation() {
	rec := tracetest.NewSpanRecorder()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(rec)))

	ctx := context.Background()
	start := time.Now()
	_, span := obs.TrackDatabaseOperation(ctx, "query", "find_users", 64)
	// ... run the query ...
	var err error
	resultCount := 25
	obs.FinishSpanWithResult(span, time.Since(start), resultCount, err)

	s := rec.Ended()[0]
	fmt.Println(s.Name(), s.Status().Code)
	for _, kv := range s.Attributes() {
		if kv.Key == "db.statement.name" || kv.Key == "result.count" {
			fmt.Println(kv.Key, "=", kv.Value)
		}
	}
	// Output:
	// db.query Ok
	// db.statement.name = find_users
	// result.count = 25
}

// Events take any attributes; each becomes one span named
// "business.<name>".
func ExampleNewEvent() {
	rec := tracetest.NewSpanRecorder()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(rec)))

	obs.NewEvent("order_placed", "sales", "shop").
		WithString("order_id", "ord_67890").
		WithFloat64("order_value", 149.99).
		WithInt("item_count", 3).
		Track(context.Background())

	s := rec.Ended()[0]
	var lines []string
	for _, kv := range s.Attributes() {
		lines = append(lines, fmt.Sprintf("%s = %s", kv.Key, kv.Value))
	}
	sort.Strings(lines)
	fmt.Println(s.Name())
	for _, l := range lines {
		fmt.Println(l)
	}
	// Output:
	// business.order_placed
	// business.category = sales
	// business.domain = shop
	// business.event = order_placed
	// item_count = 3
	// order_id = ord_67890
	// order_value = 149.99
}

// The fixed-shape helpers record one event each.
func ExampleTrackUserActivity() {
	rec := tracetest.NewSpanRecorder()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(rec)))

	ctx := context.Background()
	obs.TrackUserActivity(ctx, "api_call", "account_123", 1024, 150, true)
	obs.TrackDataOperationResult(ctx, "save", "account_123", 5, 100, true, false)
	obs.TrackQueryPerformance(ctx, "find_users", 45, 25, true, false)

	for _, s := range rec.Ended() {
		fmt.Println(s.Name())
	}
	// Output:
	// business.user_activity
	// business.data_operation
	// business.query_performance
}

// Production setup: configuration from OBS_* environment variables.
// With OBS_ENABLED unset, nothing is exported.
func ExampleInitFromEnv() {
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
	defer op.Success(1)
}

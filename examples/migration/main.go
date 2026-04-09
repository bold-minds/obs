// This example shows how to migrate from the original observe package
// to the new obs library with ZERO code changes required!

package main

import (
	"context"
	"log"

	// Before migration:
	// "your_project/observe"
	
	// After migration - just change the import!
	"github.com/bold-minds/obs"
)

func main() {
	ctx := context.Background()

	// All the same function calls work exactly as before!
	config := obs.DefaultConfig()
	config.Enabled = true
	config.APIKey = "your_honeycomb_key"
	config.Dataset = "your_dataset"
	config.ServiceName = "your_service"

	// Initialize exactly as before
	provider, cleanup, err := obs.InitHoneycomb(ctx, config)
	if err != nil {
		log.Fatal(err)
	}
	defer cleanup()

	// All your existing business tracking functions work unchanged
	obs.TrackScopeOperation(ctx, "create", "tenant_123", true, 5)
	obs.TrackDataModelChanges(ctx, "User", "add_field", 1, 100, true)
	obs.TrackQueryPerformance(ctx, "find_users", 45, 25, true, false)

	// All your existing tracing functions work unchanged
	ctx, span := obs.StartSpan(ctx, "business", "complex_operation")
	obs.AddBusinessContext(span, "tenant_123", 5, "migration_test")
	obs.AddMemoryMetrics(span)
	span.End()

	// TrackedOperation works exactly the same
	ctx, op := obs.TrackOperation(ctx, "api", "test_operation")
	op.Success(1)

	log.Printf("Migration successful! Provider: %T", provider)
}

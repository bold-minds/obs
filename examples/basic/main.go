package main

import (
	"context"
	"log"
	"time"

	"github.com/bold-minds/obs"
)

func main() {
	ctx := context.Background()

	// Example 1: Initialize from environment variables
	// Set OBS_ENABLED=true, OBS_API_KEY=your_key, etc.
	if err := obs.InitFromEnv(ctx); err != nil {
		log.Printf("Failed to initialize observability: %v", err)
		// Continue without observability in this example
	}
	defer func() {
		if err := obs.Shutdown(ctx); err != nil {
			log.Printf("Failed to shut down observability: %v", err)
		}
	}()

	// Example 2: Track a business operation
	simulateUserSignup(ctx)

	// Example 3: Track database operations
	simulateDataOperation(ctx)

	// Example 4: Track API operations with error handling
	simulateAPIOperation(ctx)
}

func simulateUserSignup(ctx context.Context) {
	// High-level tracked operation
	ctx, op := obs.TrackOperation(ctx, "api", "user_signup")
	defer op.Success(1)

	// Simulate some work
	time.Sleep(50 * time.Millisecond)

	// Track user activity
	obs.TrackUserActivity(ctx, "signup", "account_123", 2048, 50, true)
}

func simulateDataOperation(ctx context.Context) {
	// Track data operation with business context
	ctx, span := obs.TrackDataOperation(ctx, "save", "account_123", 5, false)
	defer func() {
		obs.FinishSpanWithResult(span, 100*time.Millisecond, 5, nil)
	}()

	// Simulate database work
	time.Sleep(100 * time.Millisecond)

	// Track the result
	obs.TrackDataOperationResult(ctx, "save", "account_123", 5, 100, true, false)
}

func simulateAPIOperation(ctx context.Context) {
	// Track API operation with error handling
	_, op := obs.TrackOperationWithError(ctx, "critical", "payment_processing")

	// Simulate some processing
	time.Sleep(25 * time.Millisecond)

	// Simulate success (in real code, check for actual errors)
	if err := processPayment(); err != nil {
		op.Error(err, "payment_failed")
		return
	}

	op.Success(1)
}

func processPayment() error {
	// Simulate payment processing
	time.Sleep(10 * time.Millisecond)
	return nil // Success in this example
}

// This example shows how to use the new generic event system
// for maximum flexibility and reusability across different domains

package main

import (
	"context"
	"log"

	"github.com/bold-minds/obs"
)

func main() {
	ctx := context.Background()

	// Initialize observability
	if err := obs.InitFromEnv(ctx); err != nil {
		log.Printf("Failed to initialize observability: %v", err)
	}
	defer obs.Shutdown(ctx)

	// Example 1: Generic event tracking for any business domain
	trackECommerceEvents(ctx)

	// Example 2: Using pre-built event builders
	trackCommonEvents(ctx)

	// Example 3: Custom domain-specific events
	trackCustomDomainEvents(ctx)
}

func trackECommerceEvents(ctx context.Context) {
	// Track an e-commerce order event
	obs.NewEvent("order_placed", "sales", "ecommerce").
		WithString("customer_id", "cust_12345").
		WithString("order_id", "ord_67890").
		WithFloat64("order_value", 149.99).
		WithInt("item_count", 3).
		WithBool("success", true).
		WithString("payment_method", "credit_card").
		Track(ctx)

	// Track inventory update
	obs.NewEvent("inventory_updated", "operations", "warehouse").
		WithString("product_id", "prod_abc123").
		WithString("operation", "restock").
		WithInt("quantity_added", 50).
		WithInt("new_total", 125).
		WithBool("low_stock_alert", false).
		Track(ctx)

	// Track user behavior
	obs.NewEvent("page_view", "analytics", "website").
		WithString("user_id", "user_789").
		WithString("page", "/product/abc123").
		WithInt64("load_time_ms", 245).
		WithString("referrer", "google").
		WithBool("mobile", true).
		Track(ctx)
}

func trackCommonEvents(ctx context.Context) {
	// Use pre-built event builders for common scenarios

	// Data operation
	obs.DataOperationEvent("create_user", true, 1).
		WithString("user_type", "premium").
		WithString("source", "web_signup").
		Track(ctx)

	// Query performance
	obs.QueryPerformanceEvent("find_products", 45, 25, true, false).
		WithString("filter", "category:electronics").
		Track(ctx)

	// User activity
	obs.UserActivityEvent("api_call", true).
		WithString("endpoint", "/api/v1/products").
		WithString("method", "GET").
		WithInt("response_size", 2048).
		Track(ctx)

	// Error pattern
	obs.ErrorPatternEvent("timeout", "E001", "payment_processing", "stripe_api", 3).
		WithString("severity", "high").
		Track(ctx)

	// Resource usage
	obs.ResourceUsageEvent("peak_traffic", 512.5, 75.2, 150).
		WithString("instance", "web-01").
		Track(ctx)
}

func trackCustomDomainEvents(ctx context.Context) {
	// Example: Gaming domain events
	obs.NewEvent("player_level_up", "gameplay", "progression").
		WithString("player_id", "player_456").
		WithInt("old_level", 15).
		WithInt("new_level", 16).
		WithInt("xp_gained", 1250).
		WithString("achievement", "dragon_slayer").
		WithInt64("session_duration_ms", 3600000). // 1 hour
		Track(ctx)

	// Example: IoT sensor data
	obs.NewEvent("sensor_reading", "monitoring", "iot").
		WithString("sensor_id", "temp_001").
		WithString("location", "warehouse_a").
		WithFloat64("temperature", 22.5).
		WithFloat64("humidity", 45.2).
		WithBool("alert_triggered", false).
		WithString("unit", "celsius").
		Track(ctx)

	// Example: Financial transaction
	obs.NewEvent("transaction_processed", "finance", "payments").
		WithString("transaction_id", "txn_789123").
		WithString("account_from", "acc_111").
		WithString("account_to", "acc_222").
		WithFloat64("amount", 1500.00).
		WithString("currency", "USD").
		WithBool("fraud_check_passed", true).
		WithInt64("processing_time_ms", 125).
		Track(ctx)

	// Example: Content management
	obs.NewEvent("article_published", "content", "cms").
		WithString("article_id", "art_456").
		WithString("author_id", "auth_789").
		WithString("category", "technology").
		WithInt("word_count", 1200).
		WithBool("featured", true).
		WithString("status", "published").
		Track(ctx)
}

// Example: Batch event tracking
func trackBatchEvents(ctx context.Context) {
	// You can also use the TrackEvent convenience function
	obs.TrackEvent(ctx, "batch_job_completed", "operations", "etl", map[string]interface{}{
		"job_id":           "job_123",
		"records_processed": 10000,
		"duration_seconds":  300,
		"success":          true,
		"output_file":      "data_2024_01_15.csv",
	})
}

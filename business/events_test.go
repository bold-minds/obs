package business

import (
	"context"
	"testing"
)

// TestNewEvent verifies that NewEvent initializes Name, Category, Domain, and Attributes map
func TestNewEvent(t *testing.T) {
	name := "test_event"
	category := "test_category"
	domain := "test_domain"

	event := NewEvent(name, category, domain)

	if event.Name != name {
		t.Errorf("expected Name %q, got %q", name, event.Name)
	}
	if event.Category != category {
		t.Errorf("expected Category %q, got %q", category, event.Category)
	}
	if event.Domain != domain {
		t.Errorf("expected Domain %q, got %q", domain, event.Domain)
	}
	if event.Attributes == nil {
		t.Error("expected Attributes to be initialized, got nil")
	}
	if len(event.Attributes) != 0 {
		t.Errorf("expected empty Attributes map, got len %d", len(event.Attributes))
	}
}

// TestEvent_BuilderChain verifies that builder methods chain correctly and attributes are set
func TestEvent_BuilderChain(t *testing.T) {
	event := NewEvent("test_event", "test_category", "test_domain").
		WithString("string_key", "string_value").
		WithInt("int_key", 42).
		WithInt64("int64_key", int64(123456789)).
		WithFloat64("float64_key", 3.14159).
		WithBool("bool_key", true)

	// Verify chaining returns the same event
	if event == nil {
		t.Fatal("builder chain returned nil")
	}

	// Verify attributes
	if event.Attributes["string_key"] != "string_value" {
		t.Errorf("expected string_key value %q, got %v", "string_value", event.Attributes["string_key"])
	}
	if event.Attributes["int_key"] != 42 {
		t.Errorf("expected int_key value 42, got %v", event.Attributes["int_key"])
	}
	if event.Attributes["int64_key"] != int64(123456789) {
		t.Errorf("expected int64_key value 123456789, got %v", event.Attributes["int64_key"])
	}
	if event.Attributes["float64_key"] != 3.14159 {
		t.Errorf("expected float64_key value 3.14159, got %v", event.Attributes["float64_key"])
	}
	if event.Attributes["bool_key"] != true {
		t.Errorf("expected bool_key value true, got %v", event.Attributes["bool_key"])
	}
	if len(event.Attributes) != 5 {
		t.Errorf("expected 5 attributes, got %d", len(event.Attributes))
	}
}

// TestEvent_WithAttributes verifies that WithAttributes adds multiple attributes at once
func TestEvent_WithAttributes(t *testing.T) {
	attrs := map[string]interface{}{
		"key1": "value1",
		"key2": 42,
		"key3": 3.14,
	}

	event := NewEvent("test_event", "test_category", "test_domain").
		WithAttributes(attrs)

	if len(event.Attributes) != 3 {
		t.Errorf("expected 3 attributes, got %d", len(event.Attributes))
	}

	if event.Attributes["key1"] != "value1" {
		t.Errorf("expected key1 %q, got %v", "value1", event.Attributes["key1"])
	}
	if event.Attributes["key2"] != 42 {
		t.Errorf("expected key2 42, got %v", event.Attributes["key2"])
	}
	if event.Attributes["key3"] != 3.14 {
		t.Errorf("expected key3 3.14, got %v", event.Attributes["key3"])
	}
}

// TestEvent_Track_DoesNotPanic verifies that Track does not panic when called with attributes
func TestEvent_Track_DoesNotPanic(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("Track panicked: %v", r)
		}
	}()

	ctx := context.Background()
	event := NewEvent("test_event", "test_category", "test_domain").
		WithString("test_key", "test_value").
		WithInt("count", 10).
		WithBool("active", true)

	event.Track(ctx)
}

// TestTrackEvent_DoesNotPanic verifies that TrackEvent convenience function does not panic
func TestTrackEvent_DoesNotPanic(t *testing.T) {
	defer func() {
		if r := recover(); r != nil {
			t.Errorf("TrackEvent panicked: %v", r)
		}
	}()

	ctx := context.Background()
	attrs := map[string]interface{}{
		"key1": "value1",
		"key2": 42,
	}

	TrackEvent(ctx, "test_event", "test_category", "test_domain", attrs)
}

// TestDataOperationEvent verifies DataOperationEvent creates correct event structure
func TestDataOperationEvent(t *testing.T) {
	event := DataOperationEvent("insert", true, 5)

	if event.Name != "data_operation" {
		t.Errorf("expected name %q, got %q", "data_operation", event.Name)
	}
	if event.Category != "data_management" {
		t.Errorf("expected category %q, got %q", "data_management", event.Category)
	}
	if event.Domain != "records" {
		t.Errorf("expected domain %q, got %q", "records", event.Domain)
	}

	if event.Attributes["operation"] != "insert" {
		t.Errorf("expected operation %q, got %v", "insert", event.Attributes["operation"])
	}
	if event.Attributes["success"] != true {
		t.Errorf("expected success true, got %v", event.Attributes["success"])
	}
	if event.Attributes["records_affected"] != 5 {
		t.Errorf("expected records_affected 5, got %v", event.Attributes["records_affected"])
	}
}

// TestQueryPerformanceEvent verifies QueryPerformanceEvent creates correct event structure
func TestQueryPerformanceEvent(t *testing.T) {
	event := QueryPerformanceEvent("user_lookup", int64(150), 10, true, false)

	if event.Name != "query_performance" {
		t.Errorf("expected name %q, got %q", "query_performance", event.Name)
	}
	if event.Category != "performance_monitoring" {
		t.Errorf("expected category %q, got %q", "performance_monitoring", event.Category)
	}
	if event.Domain != "database" {
		t.Errorf("expected domain %q, got %q", "database", event.Domain)
	}

	if event.Attributes["query_name"] != "user_lookup" {
		t.Errorf("expected query_name %q, got %v", "user_lookup", event.Attributes["query_name"])
	}
	if event.Attributes["duration_ms"] != int64(150) {
		t.Errorf("expected duration_ms 150, got %v", event.Attributes["duration_ms"])
	}
	if event.Attributes["result_count"] != 10 {
		t.Errorf("expected result_count 10, got %v", event.Attributes["result_count"])
	}
	if event.Attributes["success"] != true {
		t.Errorf("expected success true, got %v", event.Attributes["success"])
	}
	if event.Attributes["cached"] != false {
		t.Errorf("expected cached false, got %v", event.Attributes["cached"])
	}
}

// TestErrorPatternEvent verifies ErrorPatternEvent creates correct event structure
func TestErrorPatternEvent(t *testing.T) {
	event := ErrorPatternEvent("timeout", "ERR_TIMEOUT_001", "fetch_user", "api", 3)

	if event.Name != "error_pattern" {
		t.Errorf("expected name %q, got %q", "error_pattern", event.Name)
	}
	if event.Category != "error_analysis" {
		t.Errorf("expected category %q, got %q", "error_analysis", event.Category)
	}
	if event.Domain != "reliability" {
		t.Errorf("expected domain %q, got %q", "reliability", event.Domain)
	}

	if event.Attributes["error_type"] != "timeout" {
		t.Errorf("expected error_type %q, got %v", "timeout", event.Attributes["error_type"])
	}
	if event.Attributes["frequency"] != 3 {
		t.Errorf("expected frequency 3, got %v", event.Attributes["frequency"])
	}
}

// TestUserActivityEvent verifies UserActivityEvent creates correct event structure
func TestUserActivityEvent(t *testing.T) {
	event := UserActivityEvent("login", true)

	if event.Name != "user_activity" {
		t.Errorf("expected name %q, got %q", "user_activity", event.Name)
	}
	if event.Category != "usage_analytics" {
		t.Errorf("expected category %q, got %q", "usage_analytics", event.Category)
	}
	if event.Domain != "user" {
		t.Errorf("expected domain %q, got %q", "user", event.Domain)
	}

	if event.Attributes["operation"] != "login" {
		t.Errorf("expected operation %q, got %v", "login", event.Attributes["operation"])
	}
	if event.Attributes["success"] != true {
		t.Errorf("expected success true, got %v", event.Attributes["success"])
	}
}

// TestResourceUsageEvent verifies ResourceUsageEvent creates correct event structure
func TestResourceUsageEvent(t *testing.T) {
	event := ResourceUsageEvent("api_call", 256.5, 45.2, 150)

	if event.Name != "resource_usage" {
		t.Errorf("expected name %q, got %q", "resource_usage", event.Name)
	}
	if event.Category != "resource_monitoring" {
		t.Errorf("expected category %q, got %q", "resource_monitoring", event.Category)
	}
	if event.Domain != "infrastructure" {
		t.Errorf("expected domain %q, got %q", "infrastructure", event.Domain)
	}

	if event.Attributes["memory_mb"] != 256.5 {
		t.Errorf("expected memory_mb 256.5, got %v", event.Attributes["memory_mb"])
	}
	if event.Attributes["connection_count"] != 150 {
		t.Errorf("expected connection_count 150, got %v", event.Attributes["connection_count"])
	}
}

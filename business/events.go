// Package business records business events as OpenTelemetry spans.
//
// An Event has a name, category, domain and free-form attributes; Track
// records it as one span named "business.<name>" on the global tracer
// provider. The builders (DataOperationEvent and so on) and the Track*
// helpers produce common event shapes.
package business

import (
	"context"
	"fmt"

	"go.opentelemetry.io/otel/attribute"

	"github.com/bold-minds/obs/tracing"
)

// Event represents a generic business event with flexible attributes
type Event struct {
	Name       string
	Category   string
	Domain     string
	Attributes map[string]interface{}
}

// NewEvent creates a new business event
func NewEvent(name, category, domain string) *Event {
	return &Event{
		Name:       name,
		Category:   category,
		Domain:     domain,
		Attributes: make(map[string]interface{}),
	}
}

// WithString adds a string attribute to the event
func (e *Event) WithString(key, value string) *Event {
	e.Attributes[key] = value
	return e
}

// WithInt adds an integer attribute to the event
func (e *Event) WithInt(key string, value int) *Event {
	e.Attributes[key] = value
	return e
}

// WithInt64 adds an int64 attribute to the event
func (e *Event) WithInt64(key string, value int64) *Event {
	e.Attributes[key] = value
	return e
}

// WithFloat64 adds a float64 attribute to the event
func (e *Event) WithFloat64(key string, value float64) *Event {
	e.Attributes[key] = value
	return e
}

// WithBool adds a boolean attribute to the event
func (e *Event) WithBool(key string, value bool) *Event {
	e.Attributes[key] = value
	return e
}

// WithAttributes adds multiple attributes at once
func (e *Event) WithAttributes(attrs map[string]interface{}) *Event {
	for k, v := range attrs {
		e.Attributes[k] = v
	}
	return e
}

// Track records the business event as a span
func (e *Event) Track(ctx context.Context) {
	_, span := tracing.StartSpan(ctx, "business", e.Name)
	defer span.End()

	// Convert attributes to OpenTelemetry attributes
	attrs := make([]attribute.KeyValue, 0, len(e.Attributes)+3)
	
	// Add standard attributes
	attrs = append(attrs,
		attribute.String("business.event", e.Name),
		attribute.String("business.category", e.Category),
		attribute.String("business.domain", e.Domain),
	)

	// Add custom attributes
	for key, value := range e.Attributes {
		switch v := value.(type) {
		case string:
			attrs = append(attrs, attribute.String(key, v))
		case int:
			attrs = append(attrs, attribute.Int(key, v))
		case int64:
			attrs = append(attrs, attribute.Int64(key, v))
		case float64:
			attrs = append(attrs, attribute.Float64(key, v))
		case bool:
			attrs = append(attrs, attribute.Bool(key, v))
		default:
			// Fallback to string representation
			attrs = append(attrs, attribute.String(key, fmt.Sprintf("%v", v)))
		}
	}

	span.SetAttributes(attrs...)
}

// TrackEvent is a convenience function for creating and tracking an event in one call
func TrackEvent(ctx context.Context, name, category, domain string, attributes map[string]interface{}) {
	event := NewEvent(name, category, domain).WithAttributes(attributes)
	event.Track(ctx)
}

// Common event builders for typical business scenarios

// DataOperationEvent creates an event for data operations
func DataOperationEvent(operation string, success bool, recordsAffected int) *Event {
	return NewEvent("data_operation", "data_management", "records").
		WithString("operation", operation).
		WithBool("success", success).
		WithInt("records_affected", recordsAffected)
}

// UserActivityEvent creates an event for user activity tracking
func UserActivityEvent(operation string, success bool) *Event {
	return NewEvent("user_activity", "usage_analytics", "user").
		WithString("operation", operation).
		WithBool("success", success)
}

// QueryPerformanceEvent creates an event for query performance tracking
func QueryPerformanceEvent(queryName string, durationMs int64, resultCount int, success bool, cached bool) *Event {
	return NewEvent("query_performance", "performance_monitoring", "database").
		WithString("query_name", queryName).
		WithInt64("duration_ms", durationMs).
		WithInt("result_count", resultCount).
		WithBool("success", success).
		WithBool("cached", cached)
}

// ErrorPatternEvent creates an event for error pattern tracking
func ErrorPatternEvent(errorType, errorCode, operation, component string, frequency int) *Event {
	return NewEvent("error_pattern", "error_analysis", "reliability").
		WithString("error_type", errorType).
		WithString("error_code", errorCode).
		WithString("operation", operation).
		WithString("component", component).
		WithInt("frequency", frequency)
}

// ResourceUsageEvent creates an event for system resource tracking
func ResourceUsageEvent(operation string, memoryMB, cpuPercent float64, connectionCount int) *Event {
	return NewEvent("resource_usage", "resource_monitoring", "infrastructure").
		WithString("operation", operation).
		WithFloat64("memory_mb", memoryMB).
		WithFloat64("cpu_percent", cpuPercent).
		WithInt("connection_count", connectionCount)
}

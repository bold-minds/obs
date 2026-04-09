// Package business provides domain-specific tracking functions.
// These are convenience wrappers around the generic event system for backward compatibility.
// For new projects, consider using the generic Event system in events.go instead.
package business

import (
	"context"
)

// TrackScopeOperation tracks tenant scope management operations
// DEPRECATED: This is a tvzr-specific function. Use the generic Event system for new projects.
func TrackScopeOperation(ctx context.Context, operation, scopeKey string, success bool, recordsAffected int) {
	NewEvent("scope_operation", "tenant_management", "scope").
		WithString("operation", operation).
		WithString("scope_key", scopeKey).
		WithBool("success", success).
		WithInt("records_affected", recordsAffected).
		Track(ctx)
}

// TrackDataModelChanges tracks schema/model definition changes
// DEPRECATED: This is a tvzr-specific function. Use the generic Event system for new projects.
func TrackDataModelChanges(ctx context.Context, modelName, changeType string, fieldCount, recordsAffected int, success bool) {
	NewEvent("model_change", "definition_management", "model").
		WithString("model", modelName).
		WithString("change_type", changeType).
		WithInt("field_count", fieldCount).
		WithInt("records_affected", recordsAffected).
		WithBool("success", success).
		Track(ctx)
}

// TrackFieldOperation tracks field-level operations (type changes, deletions, etc.)
// DEPRECATED: This is a tvzr-specific function. Use the generic Event system for new projects.
func TrackFieldOperation(ctx context.Context, modelName, fieldName, operation string, success bool, valuesAffected int) {
	NewEvent("field_operation", "definition_management", "field").
		WithString("model", modelName).
		WithString("name", fieldName).
		WithString("operation", operation).
		WithBool("success", success).
		WithInt("values_affected", valuesAffected).
		Track(ctx)
}

// TrackDataOperationResult tracks high-level data operations (save, find, delete)
// DEPRECATED: This is a tvzr-specific function. Use DataOperationEvent() or the generic Event system for new projects.
func TrackDataOperationResult(ctx context.Context, operation, scopeKey string, modelCount, recordsAffected int, success bool, dryRun bool) {
	NewEvent("data_operation", "data_management", "records").
		WithString("operation", operation).
		WithString("scope_key", scopeKey).
		WithInt("model_count", modelCount).
		WithInt("records_affected", recordsAffected).
		WithBool("success", success).
		WithBool("dry_run", dryRun).
		Track(ctx)
}

// TrackQueryPerformance tracks database query performance metrics
// Use QueryPerformanceEvent() for new projects.
func TrackQueryPerformance(ctx context.Context, queryName string, durationMs int64, resultCount int, success bool, cached bool) {
	QueryPerformanceEvent(queryName, durationMs, resultCount, success, cached).Track(ctx)
}

// TrackResourceUsage tracks system resource utilization
// Use ResourceUsageEvent() for new projects.
func TrackResourceUsage(ctx context.Context, operation string, memoryMB, cpuPercent float64, connectionCount int) {
	ResourceUsageEvent(operation, memoryMB, cpuPercent, connectionCount).Track(ctx)
}

// TrackUserActivity tracks customer/user activity patterns
// DEPRECATED: This is a tvzr-specific function. Use UserActivityEvent() or the generic Event system for new projects.
func TrackUserActivity(ctx context.Context, operation, scopeKey string, inputSizeKB int, responseTimeMs int64, success bool) {
	UserActivityEvent(operation, success).
		WithString("scope_key", scopeKey).
		WithInt("input_size_kb", inputSizeKB).
		WithInt64("response_time_ms", responseTimeMs).
		Track(ctx)
}

// TrackErrorPattern tracks error patterns for analysis
// Use ErrorPatternEvent() for new projects.
func TrackErrorPattern(ctx context.Context, errorType, errorCode, operation, component string, frequency int) {
	ErrorPatternEvent(errorType, errorCode, operation, component, frequency).Track(ctx)
}

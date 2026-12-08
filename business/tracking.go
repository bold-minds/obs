package business

import (
	"context"
)

// Fixed-shape event helpers. Each records one event with a fixed set of
// attributes. New code can use NewEvent or the builders in events.go,
// which accept any extra attributes.

// TrackScopeOperation records a scope_operation event.
func TrackScopeOperation(ctx context.Context, operation, scopeKey string, success bool, recordsAffected int) {
	NewEvent("scope_operation", "scope_management", "scope").
		WithString("operation", operation).
		WithString("scope_key", scopeKey).
		WithBool("success", success).
		WithInt("records_affected", recordsAffected).
		Track(ctx)
}

// TrackDataModelChanges records a model_change event for a schema or model
// definition change.
func TrackDataModelChanges(ctx context.Context, modelName, changeType string, fieldCount, recordsAffected int, success bool) {
	NewEvent("model_change", "definition_management", "model").
		WithString("model", modelName).
		WithString("change_type", changeType).
		WithInt("field_count", fieldCount).
		WithInt("records_affected", recordsAffected).
		WithBool("success", success).
		Track(ctx)
}

// TrackFieldOperation records a field_operation event (type change,
// deletion and so on).
func TrackFieldOperation(ctx context.Context, modelName, fieldName, operation string, success bool, valuesAffected int) {
	NewEvent("field_operation", "definition_management", "field").
		WithString("model", modelName).
		WithString("name", fieldName).
		WithString("operation", operation).
		WithBool("success", success).
		WithInt("values_affected", valuesAffected).
		Track(ctx)
}

// TrackDataOperationResult records a data_operation event (save, find,
// delete) with its scope key, counts and dry-run flag. DataOperationEvent
// builds the same event without the scope key, model count and dry-run flag.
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

// TrackQueryPerformance records QueryPerformanceEvent.
func TrackQueryPerformance(ctx context.Context, queryName string, durationMs int64, resultCount int, success bool, cached bool) {
	QueryPerformanceEvent(queryName, durationMs, resultCount, success, cached).Track(ctx)
}

// TrackResourceUsage records ResourceUsageEvent.
func TrackResourceUsage(ctx context.Context, operation string, memoryMB, cpuPercent float64, connectionCount int) {
	ResourceUsageEvent(operation, memoryMB, cpuPercent, connectionCount).Track(ctx)
}

// TrackUserActivity records UserActivityEvent with the scope key, input
// size and response time added.
func TrackUserActivity(ctx context.Context, operation, scopeKey string, inputSizeKB int, responseTimeMs int64, success bool) {
	UserActivityEvent(operation, success).
		WithString("scope_key", scopeKey).
		WithInt("input_size_kb", inputSizeKB).
		WithInt64("response_time_ms", responseTimeMs).
		Track(ctx)
}

// TrackErrorPattern records ErrorPatternEvent.
func TrackErrorPattern(ctx context.Context, errorType, errorCode, operation, component string, frequency int) {
	ErrorPatternEvent(errorType, errorCode, operation, component, frequency).Track(ctx)
}

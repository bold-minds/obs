// Package sampling decides whether a tracked operation is sampled, using
// per-operation-type rates from config.SamplingConfig.
package sampling

import (
	"math/rand/v2"
	"strings"
	"sync"

	"github.com/bold-minds/obs/config"
)

// Global sampling manager instance.
var (
	globalMu        sync.RWMutex
	samplingManager *Manager
)

// Manager makes sampling decisions based on operation type, operation name
// and whether the operation is an error. It is safe for concurrent use.
type Manager struct {
	config config.SamplingConfig
	mu     sync.RWMutex
}

// Init initializes the global sampling manager if it has not been set.
// Subsequent calls are no-ops. Use SetManager to replace the manager.
func Init(cfg config.SamplingConfig) {
	globalMu.Lock()
	defer globalMu.Unlock()
	if samplingManager == nil {
		samplingManager = &Manager{config: cfg}
	}
}

// SetManager replaces the global sampling manager with a new one.
func SetManager(cfg config.SamplingConfig) {
	globalMu.Lock()
	defer globalMu.Unlock()
	samplingManager = &Manager{config: cfg}
}

// GetManager returns the global sampling manager.
func GetManager() *Manager {
	globalMu.RLock()
	defer globalMu.RUnlock()
	return samplingManager
}

// ShouldSample determines if an operation should be sampled based on type and context.
func (sm *Manager) ShouldSample(operationType, operationName string, isError bool) bool {
	if sm == nil {
		return true // Default to sampling if not initialized
	}

	sm.mu.RLock()
	defer sm.mu.RUnlock()

	// Always sample errors if ErrorSampleRate > 0
	if isError && sm.config.ErrorSampleRate > 0 {
		return shouldSampleAtRate(sm.config.ErrorSampleRate)
	}

	// Check for high-volume endpoints first
	for _, endpoint := range sm.config.HighVolumeEndpoints {
		if strings.EqualFold(operationName, endpoint) {
			return shouldSampleAtRate(sm.config.HighVolumeSampleRate)
		}
	}

	// Sample based on operation type
	switch strings.ToLower(operationType) {
	case "db", "store", "query":
		return shouldSampleAtRate(sm.config.DatabaseSampleRate)
	case "user_event", "analytics":
		return shouldSampleAtRate(sm.config.UserEventSampleRate)
	default:
		return shouldSampleAtRate(sm.config.TraceSampleRate)
	}
}

// shouldSampleAtRate returns true if we should sample at the given rate (1-100).
// Uses the thread-safe global rand from math/rand/v2.
func shouldSampleAtRate(rate int) bool {
	if rate <= 0 {
		return false
	}
	if rate >= 100 {
		return true
	}
	return rand.IntN(100) < rate //nolint:gosec // G404: a sampling decision needs speed, not unpredictability
}

// UpdateConfig updates the sampling configuration at runtime.
func (sm *Manager) UpdateConfig(cfg config.SamplingConfig) {
	if sm == nil {
		return
	}

	sm.mu.Lock()
	defer sm.mu.Unlock()
	sm.config = cfg
}

package sampling

import (
	"math/rand/v2"
	"strings"
	"sync"

	"github.com/bold-minds/obs/config"
)

// Global sampling manager instance
var (
	samplingManager *Manager
	samplingOnce    sync.Once
)

// Manager handles intelligent sampling decisions based on operation type
type Manager struct {
	config config.SamplingConfig
	mu     sync.RWMutex
}

// Init initializes the global sampling manager
func Init(config config.SamplingConfig) {
	samplingOnce.Do(func() {
		samplingManager = &Manager{
			config: config,
		}
	})
}

// GetManager returns the global sampling manager
func GetManager() *Manager {
	return samplingManager
}

// resetGlobal resets the global singleton for test isolation.
// Must only be called from tests.
func resetGlobal() {
	samplingManager = nil
	samplingOnce = sync.Once{}
}

// ShouldSample determines if an operation should be sampled based on type and context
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
	return rand.IntN(100) < rate
}

// UpdateConfig updates the sampling configuration at runtime
func (sm *Manager) UpdateConfig(config config.SamplingConfig) {
	if sm == nil {
		return
	}

	sm.mu.Lock()
	defer sm.mu.Unlock()
	sm.config = config
}

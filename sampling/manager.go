package sampling

import (
	"math/rand"
	"strings"
	"sync"
	"time"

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
	rng    *rand.Rand
	mu     sync.RWMutex
}

// Init initializes the global sampling manager
func Init(config config.SamplingConfig) {
	samplingOnce.Do(func() {
		samplingManager = &Manager{
			config: config,
			rng:    rand.New(rand.NewSource(time.Now().UnixNano())),
		}
	})
}

// GetManager returns the global sampling manager
func GetManager() *Manager {
	return samplingManager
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
		return sm.shouldSampleAtRate(sm.config.ErrorSampleRate)
	}

	// Check for high-volume endpoints first
	for _, endpoint := range sm.config.HighVolumeEndpoints {
		if strings.EqualFold(operationName, endpoint) {
			return sm.shouldSampleAtRate(sm.config.HighVolumeSampleRate)
		}
	}

	// Sample based on operation type
	switch strings.ToLower(operationType) {
	case "db", "store", "query":
		return sm.shouldSampleAtRate(sm.config.DatabaseSampleRate)
	case "user_event", "analytics":
		return sm.shouldSampleAtRate(sm.config.UserEventSampleRate)
	default:
		return sm.shouldSampleAtRate(sm.config.TraceSampleRate)
	}
}

// shouldSampleAtRate returns true if we should sample at the given rate (1-100)
func (sm *Manager) shouldSampleAtRate(rate int) bool {
	if rate <= 0 {
		return false
	}
	if rate >= 100 {
		return true
	}
	return sm.rng.Intn(100) < rate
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

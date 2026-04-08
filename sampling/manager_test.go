package sampling

import (
	"sync"
	"testing"

	"github.com/bold-minds/obs/config"
)

func cfg(trace, errRate, db, userEvent, highVolume int, endpoints ...string) config.SamplingConfig {
	return config.SamplingConfig{
		TraceSampleRate:      trace,
		ErrorSampleRate:      errRate,
		DatabaseSampleRate:   db,
		UserEventSampleRate:  userEvent,
		HighVolumeSampleRate: highVolume,
		HighVolumeEndpoints:  endpoints,
	}
}

// TestShouldSample_ConcurrentAccess exercises ShouldSample from 100 goroutines
// simultaneously to verify there is no data race on the RNG.
func TestShouldSample_ConcurrentAccess(t *testing.T) {
	resetGlobal()
	Init(cfg(50, 100, 50, 50, 10))

	sm := GetManager()
	var wg sync.WaitGroup
	for i := range 100 {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for range 1000 {
				// Just verify no panic/race; discard result.
				_ = sm.ShouldSample("http", "someOp", false)
			}
		}(i)
	}
	wg.Wait()
}

// TestShouldSample_ErrorPriority verifies that errors are always sampled when
// ErrorSampleRate is 100, even if TraceSampleRate is 1.
func TestShouldSample_ErrorPriority(t *testing.T) {
	resetGlobal()
	Init(cfg(1, 100, 1, 1, 1))

	sm := GetManager()
	for range 100 {
		if !sm.ShouldSample("http", "someOp", true) {
			t.Fatal("expected error to always be sampled when ErrorSampleRate=100")
		}
	}
}

// TestShouldSample_HighVolumeEndpoints verifies endpoints in the list use
// HighVolumeSampleRate (0 here → never sampled) rather than TraceSampleRate (100).
func TestShouldSample_HighVolumeEndpoints(t *testing.T) {
	resetGlobal()
	// TraceSampleRate=100 but HighVolumeSampleRate=0 → high-volume endpoints never sampled.
	Init(cfg(100, 100, 100, 100, 0, "Find", "FetchScope"))

	sm := GetManager()
	for range 100 {
		if sm.ShouldSample("http", "Find", false) {
			t.Fatal("expected high-volume endpoint to never be sampled when HighVolumeSampleRate=0")
		}
		if sm.ShouldSample("http", "fetchscope", false) { // case-insensitive
			t.Fatal("expected case-insensitive high-volume endpoint to never be sampled")
		}
	}
	// Non-listed endpoint should use TraceSampleRate=100 → always sampled.
	for range 20 {
		if !sm.ShouldSample("http", "Other", false) {
			t.Fatal("expected non-high-volume endpoint to always be sampled when TraceSampleRate=100")
		}
	}
}

// TestShouldSample_OperationTypeRouting verifies db/store/query use DatabaseSampleRate
// and user_event/analytics use UserEventSampleRate.
func TestShouldSample_OperationTypeRouting(t *testing.T) {
	resetGlobal()
	// DatabaseSampleRate=0, UserEventSampleRate=0, TraceSampleRate=100
	Init(cfg(100, 100, 0, 0, 100))

	sm := GetManager()
	dbTypes := []string{"db", "store", "query", "DB", "STORE", "Query"}
	for _, opType := range dbTypes {
		for range 20 {
			if sm.ShouldSample(opType, "op", false) {
				t.Fatalf("expected opType %q to never be sampled when DatabaseSampleRate=0", opType)
			}
		}
	}

	userTypes := []string{"user_event", "analytics", "USER_EVENT", "Analytics"}
	for _, opType := range userTypes {
		for range 20 {
			if sm.ShouldSample(opType, "op", false) {
				t.Fatalf("expected opType %q to never be sampled when UserEventSampleRate=0", opType)
			}
		}
	}

	// Default type should use TraceSampleRate=100 → always sampled.
	for range 20 {
		if !sm.ShouldSample("http", "op", false) {
			t.Fatal("expected default opType to always be sampled when TraceSampleRate=100")
		}
	}
}

// TestShouldSample_NilManager verifies a nil *Manager returns true (default-sample).
func TestShouldSample_NilManager(t *testing.T) {
	var sm *Manager
	if !sm.ShouldSample("http", "op", false) {
		t.Fatal("expected nil manager to return true")
	}
	if !sm.ShouldSample("http", "op", true) {
		t.Fatal("expected nil manager to return true for errors too")
	}
}

// TestShouldSampleAtRate_Boundaries verifies that rate=0 never samples and
// rate=100 always samples.
func TestShouldSampleAtRate_Boundaries(t *testing.T) {
	for range 1000 {
		if shouldSampleAtRate(0) {
			t.Fatal("rate=0 should never sample")
		}
	}
	for range 1000 {
		if !shouldSampleAtRate(100) {
			t.Fatal("rate=100 should always sample")
		}
	}
}

// TestUpdateConfig verifies that UpdateConfig takes effect immediately so that
// subsequent ShouldSample calls respect the new 0% trace rate.
func TestUpdateConfig(t *testing.T) {
	resetGlobal()
	Init(cfg(100, 100, 100, 100, 100))

	sm := GetManager()

	// Confirm we're sampling before the update.
	sampled := false
	for range 20 {
		if sm.ShouldSample("http", "op", false) {
			sampled = true
			break
		}
	}
	if !sampled {
		t.Fatal("expected at least one sample before config update")
	}

	// Update to 0% trace rate (and 0% error rate so errors are not sampled via that path).
	sm.UpdateConfig(cfg(0, 0, 0, 0, 0))

	for range 1000 {
		if sm.ShouldSample("http", "op", false) {
			t.Fatal("expected no sampling after UpdateConfig to 0%")
		}
	}
}

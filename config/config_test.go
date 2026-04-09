package config

import (
	"testing"
)

// TestDefaultConfig verifies default configuration values
func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.Enabled {
		t.Error("expected disabled by default")
	}
	if cfg.ServiceName == "" {
		t.Error("expected service_name to have default value")
	}
	if cfg.Sampling.TraceSampleRate != 100 {
		t.Errorf("expected trace rate 100, got %d", cfg.Sampling.TraceSampleRate)
	}
}

// TestValidate_DisabledConfig verifies that disabled config always validates
func TestValidate_DisabledConfig(t *testing.T) {
	cfg := Config{
		Enabled: false,
		// All other fields empty
		Sampling: SamplingConfig{
			TraceSampleRate:      50,
			ErrorSampleRate:      50,
			DatabaseSampleRate:   50,
			UserEventSampleRate:  50,
			HighVolumeSampleRate: 50,
		},
	}

	err := cfg.Validate()
	if err != nil {
		t.Errorf("disabled config should always validate, got error: %v", err)
	}
}

// TestValidate_EnabledMissingAPIKey verifies validation fails without API key
func TestValidate_EnabledMissingAPIKey(t *testing.T) {
	cfg := Config{
		Enabled:     true,
		APIKey:      "",
		Dataset:     "test",
		ServiceName: "test-service",
		Sampling: SamplingConfig{
			TraceSampleRate:      100,
			ErrorSampleRate:      100,
			DatabaseSampleRate:   100,
			UserEventSampleRate:  100,
			HighVolumeSampleRate: 100,
		},
	}

	err := cfg.Validate()
	if err == nil {
		t.Error("expected validation to fail without api_key")
	}
}

// TestValidate_EnabledMissingDataset verifies validation fails without dataset
func TestValidate_EnabledMissingDataset(t *testing.T) {
	cfg := Config{
		Enabled:     true,
		APIKey:      "test-key",
		Dataset:     "",
		ServiceName: "test-service",
		Sampling: SamplingConfig{
			TraceSampleRate:      100,
			ErrorSampleRate:      100,
			DatabaseSampleRate:   100,
			UserEventSampleRate:  100,
			HighVolumeSampleRate: 100,
		},
	}

	err := cfg.Validate()
	if err == nil {
		t.Error("expected validation to fail without dataset")
	}
}

// TestValidate_EnabledMissingServiceName verifies validation fails without service name
func TestValidate_EnabledMissingServiceName(t *testing.T) {
	cfg := Config{
		Enabled:     true,
		APIKey:      "test-key",
		Dataset:     "test",
		ServiceName: "",
		Sampling: SamplingConfig{
			TraceSampleRate:      100,
			ErrorSampleRate:      100,
			DatabaseSampleRate:   100,
			UserEventSampleRate:  100,
			HighVolumeSampleRate: 100,
		},
	}

	err := cfg.Validate()
	if err == nil {
		t.Error("expected validation to fail without service_name")
	}
}

// TestValidate_InvalidSamplingRates tests table-driven validation of sampling rates
func TestValidate_InvalidSamplingRates(t *testing.T) {
	tests := []struct {
		name        string
		rateField   string
		rateValue   int
		shouldFail  bool
	}{
		{"TraceSampleRate 0", "trace", 0, true},
		{"TraceSampleRate 101", "trace", 101, true},
		{"ErrorSampleRate 0", "error", 0, true},
		{"ErrorSampleRate 101", "error", 101, true},
		{"DatabaseSampleRate 0", "database", 0, true},
		{"DatabaseSampleRate 101", "database", 101, true},
		{"UserEventSampleRate 0", "user", 0, true},
		{"UserEventSampleRate 101", "user", 101, true},
		{"HighVolumeSampleRate 0", "highvolume", 0, true},
		{"HighVolumeSampleRate 101", "highvolume", 101, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := Config{
				Enabled:     true,
				APIKey:      "test-key",
				Dataset:     "test",
				ServiceName: "test-service",
				Sampling: SamplingConfig{
					TraceSampleRate:      100,
					ErrorSampleRate:      100,
					DatabaseSampleRate:   100,
					UserEventSampleRate:  100,
					HighVolumeSampleRate: 100,
				},
			}

			// Set the rate field being tested
			switch tt.rateField {
			case "trace":
				cfg.Sampling.TraceSampleRate = tt.rateValue
			case "error":
				cfg.Sampling.ErrorSampleRate = tt.rateValue
			case "database":
				cfg.Sampling.DatabaseSampleRate = tt.rateValue
			case "user":
				cfg.Sampling.UserEventSampleRate = tt.rateValue
			case "highvolume":
				cfg.Sampling.HighVolumeSampleRate = tt.rateValue
				cfg.Sampling.HighVolumeEndpoints = []string{"Find"}
			}

			err := cfg.Validate()
			if tt.shouldFail && err == nil {
				t.Errorf("%s: expected validation to fail", tt.name)
			}
			if !tt.shouldFail && err != nil {
				t.Errorf("%s: expected validation to pass, got error: %v", tt.name, err)
			}
		})
	}
}

// TestNewConfigFromEnv_Defaults verifies default values when no env vars are set
func TestNewConfigFromEnv_Defaults(t *testing.T) {
	// Ensure no relevant env vars are set
	t.Setenv("OBS_ENABLED", "")
	t.Setenv("OBS_API_KEY", "")
	t.Setenv("OBS_DATASET", "")
	t.Setenv("OBS_ENVIRONMENT", "")
	t.Setenv("OBS_SERVICE_NAME", "")
	t.Setenv("OBS_VERSION", "")
	t.Setenv("OBS_TRACE_SAMPLE_RATE", "")
	t.Setenv("OBS_ERROR_SAMPLE_RATE", "")
	t.Setenv("OBS_DATABASE_SAMPLE_RATE", "")
	t.Setenv("OBS_USER_EVENT_SAMPLE_RATE", "")
	t.Setenv("OBS_HIGH_VOLUME_ENDPOINTS", "")
	t.Setenv("OBS_HIGH_VOLUME_SAMPLE_RATE", "")

	cfg, err := NewConfigFromEnv()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.Enabled {
		t.Error("expected disabled by default")
	}
	if cfg.ServiceName != "service" {
		t.Errorf("expected default service_name, got %q", cfg.ServiceName)
	}
	if cfg.Sampling.TraceSampleRate != 100 {
		t.Errorf("expected default trace rate 100, got %d", cfg.Sampling.TraceSampleRate)
	}
}

// TestNewConfigFromEnv_HighVolumeEndpoints_Empty verifies empty string doesn't produce [""]
func TestNewConfigFromEnv_HighVolumeEndpoints_Empty(t *testing.T) {
	t.Setenv("OBS_HIGH_VOLUME_ENDPOINTS", "")

	cfg, err := NewConfigFromEnv()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should use defaults, not empty string
	expected := []string{"Find", "Save"}
	if len(cfg.Sampling.HighVolumeEndpoints) != len(expected) {
		t.Errorf("expected %d endpoints, got %d", len(expected), len(cfg.Sampling.HighVolumeEndpoints))
	}
}

// TestNewConfigFromEnv_HighVolumeEndpoints_Set verifies parsing of comma-separated endpoints
func TestNewConfigFromEnv_HighVolumeEndpoints_Set(t *testing.T) {
	t.Setenv("OBS_HIGH_VOLUME_ENDPOINTS", "Find,List,GetAll")

	cfg, err := NewConfigFromEnv()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(cfg.Sampling.HighVolumeEndpoints) != 3 {
		t.Errorf("expected 3 endpoints, got %d", len(cfg.Sampling.HighVolumeEndpoints))
	}
	if cfg.Sampling.HighVolumeEndpoints[0] != "Find" {
		t.Errorf("expected first endpoint 'Find', got %q", cfg.Sampling.HighVolumeEndpoints[0])
	}
	if cfg.Sampling.HighVolumeEndpoints[1] != "List" {
		t.Errorf("expected second endpoint 'List', got %q", cfg.Sampling.HighVolumeEndpoints[1])
	}
	if cfg.Sampling.HighVolumeEndpoints[2] != "GetAll" {
		t.Errorf("expected third endpoint 'GetAll', got %q", cfg.Sampling.HighVolumeEndpoints[2])
	}
}

// TestNewConfigFromEnv_InvalidRate verifies non-numeric rate keeps default
func TestNewConfigFromEnv_InvalidRate(t *testing.T) {
	t.Setenv("OBS_TRACE_SAMPLE_RATE", "not-a-number")

	cfg, err := NewConfigFromEnv()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should keep default value of 100
	if cfg.Sampling.TraceSampleRate != 100 {
		t.Errorf("expected default trace rate 100 on invalid input, got %d", cfg.Sampling.TraceSampleRate)
	}
}

// TestNewConfigFromEnv_OutOfRangeRate verifies out-of-range rate keeps default
func TestNewConfigFromEnv_OutOfRangeRate(t *testing.T) {
	t.Setenv("OBS_ERROR_SAMPLE_RATE", "200")

	cfg, err := NewConfigFromEnv()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should keep default value of 100
	if cfg.Sampling.ErrorSampleRate != 100 {
		t.Errorf("expected default error rate 100 on out-of-range input, got %d", cfg.Sampling.ErrorSampleRate)
	}
}

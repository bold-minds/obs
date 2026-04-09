package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config holds the configuration for observability
type Config struct {
	Enabled     bool   `mapstructure:"enabled" json:"enabled"`
	APIKey      string `mapstructure:"api_key" json:"api_key"`
	Dataset     string `mapstructure:"dataset" json:"dataset"`
	Environment string `mapstructure:"environment" json:"environment"`
	ServiceName string `mapstructure:"service_name" json:"service_name"`
	Version     string `mapstructure:"version" json:"version"`

	// Sampling configuration for controlling event volume
	Sampling SamplingConfig `mapstructure:"sampling" json:"sampling"`
}

// SamplingConfig controls various sampling rates to manage event volume
type SamplingConfig struct {
	// TraceSampleRate controls what percentage of traces are sampled (1-100)
	// Lower values = fewer events. Example: 10 = 10% of traces sampled
	TraceSampleRate int `mapstructure:"trace_sample_rate" json:"trace_sample_rate"`

	// ErrorSampleRate controls sampling for error traces (1-100)
	// Typically higher than TraceSampleRate to ensure error visibility
	ErrorSampleRate int `mapstructure:"error_sample_rate" json:"error_sample_rate"`

	// DatabaseSampleRate controls sampling for database operation spans (1-100)
	// Can be lower since DB ops are high-volume
	DatabaseSampleRate int `mapstructure:"database_sample_rate" json:"database_sample_rate"`

	// UserEventSampleRate controls sampling for custom user activity events (1-100)
	// Business analytics events via TrackUserActivity
	UserEventSampleRate int `mapstructure:"user_event_sample_rate" json:"user_event_sample_rate"`

	// HighVolumeEndpoints lists API endpoints that should use reduced sampling
	// Example: ["Find", "FetchScope"] for read-heavy operations
	HighVolumeEndpoints []string `mapstructure:"high_volume_endpoints" json:"high_volume_endpoints"`

	// HighVolumeSampleRate is the reduced sample rate for high-volume endpoints (1-100)
	HighVolumeSampleRate int `mapstructure:"high_volume_sample_rate" json:"high_volume_sample_rate"`
}

// DefaultConfig returns a default observability configuration
func DefaultConfig() Config {
	return Config{
		Enabled:     false,
		Dataset:     "default",
		Environment: "development",
		ServiceName: "service",
		Version:     "1.0.0",
		Sampling: SamplingConfig{
			TraceSampleRate:      100,                      // 100% sampling for development
			ErrorSampleRate:      100,                      // Always sample errors
			DatabaseSampleRate:   100,                      // Full DB tracing in dev
			UserEventSampleRate:  100,                      // Full user event tracking
			HighVolumeEndpoints:  []string{"Find", "Save"}, // Common read operations
			HighVolumeSampleRate: 25,                       // 25% sampling for high-volume endpoints
		},
	}
}

// NewConfigFromEnv creates a configuration from environment variables
func NewConfigFromEnv() (Config, error) {
	config := DefaultConfig()

	// Basic configuration
	if enabled := os.Getenv("OBS_ENABLED"); enabled != "" {
		config.Enabled = strings.ToLower(enabled) == "true"
	}
	if apiKey := os.Getenv("OBS_API_KEY"); apiKey != "" {
		config.APIKey = apiKey
	}
	if dataset := os.Getenv("OBS_DATASET"); dataset != "" {
		config.Dataset = dataset
	}
	if env := os.Getenv("OBS_ENVIRONMENT"); env != "" {
		config.Environment = env
	}
	if serviceName := os.Getenv("OBS_SERVICE_NAME"); serviceName != "" {
		config.ServiceName = serviceName
	}
	if version := os.Getenv("OBS_VERSION"); version != "" {
		config.Version = version
	}

	// Sampling configuration
	if rate := os.Getenv("OBS_TRACE_SAMPLE_RATE"); rate != "" {
		if r, err := strconv.Atoi(rate); err == nil && r >= 1 && r <= 100 {
			config.Sampling.TraceSampleRate = r
		}
	}
	if rate := os.Getenv("OBS_ERROR_SAMPLE_RATE"); rate != "" {
		if r, err := strconv.Atoi(rate); err == nil && r >= 1 && r <= 100 {
			config.Sampling.ErrorSampleRate = r
		}
	}
	if rate := os.Getenv("OBS_DATABASE_SAMPLE_RATE"); rate != "" {
		if r, err := strconv.Atoi(rate); err == nil && r >= 1 && r <= 100 {
			config.Sampling.DatabaseSampleRate = r
		}
	}
	if rate := os.Getenv("OBS_USER_EVENT_SAMPLE_RATE"); rate != "" {
		if r, err := strconv.Atoi(rate); err == nil && r >= 1 && r <= 100 {
			config.Sampling.UserEventSampleRate = r
		}
	}
	if endpoints := os.Getenv("OBS_HIGH_VOLUME_ENDPOINTS"); endpoints != "" {
		parts := strings.Split(endpoints, ",")
		filtered := parts[:0]
		for _, p := range parts {
			if s := strings.TrimSpace(p); s != "" {
				filtered = append(filtered, s)
			}
		}
		if len(filtered) > 0 {
			config.Sampling.HighVolumeEndpoints = filtered
		}
	}
	if rate := os.Getenv("OBS_HIGH_VOLUME_SAMPLE_RATE"); rate != "" {
		if r, err := strconv.Atoi(rate); err == nil && r >= 1 && r <= 100 {
			config.Sampling.HighVolumeSampleRate = r
		}
	}

	return config, nil
}

// Validate checks if the configuration is valid
func (c Config) Validate() error {
	if !c.Enabled {
		return nil
	}
	if c.APIKey == "" {
		return fmt.Errorf("api_key is required when observability is enabled")
	}
	if c.Dataset == "" {
		return fmt.Errorf("dataset is required when observability is enabled")
	}
	if c.ServiceName == "" {
		return fmt.Errorf("service_name is required when observability is enabled")
	}
	
	// Validate sampling rates
	if c.Sampling.TraceSampleRate < 1 || c.Sampling.TraceSampleRate > 100 {
		return fmt.Errorf("trace_sample_rate must be between 1 and 100")
	}
	if c.Sampling.ErrorSampleRate < 1 || c.Sampling.ErrorSampleRate > 100 {
		return fmt.Errorf("error_sample_rate must be between 1 and 100")
	}
	if c.Sampling.DatabaseSampleRate < 1 || c.Sampling.DatabaseSampleRate > 100 {
		return fmt.Errorf("database_sample_rate must be between 1 and 100")
	}
	if c.Sampling.UserEventSampleRate < 1 || c.Sampling.UserEventSampleRate > 100 {
		return fmt.Errorf("user_event_sample_rate must be between 1 and 100")
	}
	if len(c.Sampling.HighVolumeEndpoints) > 0 {
		if c.Sampling.HighVolumeSampleRate < 1 || c.Sampling.HighVolumeSampleRate > 100 {
			return fmt.Errorf("high_volume_sample_rate must be between 1 and 100")
		}
	}

	return nil
}

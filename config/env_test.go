package config

import (
	"reflect"
	"testing"
)

// envVars lists every variable NewConfigFromEnv reads.
var envVars = []string{
	"OBS_ENABLED", "OBS_API_KEY", "OBS_DATASET", "OBS_ENVIRONMENT",
	"OBS_SERVICE_NAME", "OBS_VERSION", "OBS_TRACE_SAMPLE_RATE",
	"OBS_ERROR_SAMPLE_RATE", "OBS_DATABASE_SAMPLE_RATE",
	"OBS_USER_EVENT_SAMPLE_RATE", "OBS_HIGH_VOLUME_ENDPOINTS",
	"OBS_HIGH_VOLUME_SAMPLE_RATE",
}

func TestNewConfigFromEnv_EachVariable(t *testing.T) {
	tests := []struct {
		name  string
		env   map[string]string
		check func(Config) any // returns the value under test
		want  any
	}{
		{"enabled true", map[string]string{"OBS_ENABLED": "true"}, func(c Config) any { return c.Enabled }, true},
		{"enabled is case-insensitive", map[string]string{"OBS_ENABLED": "TRUE"}, func(c Config) any { return c.Enabled }, true},
		{"enabled only accepts true", map[string]string{"OBS_ENABLED": "1"}, func(c Config) any { return c.Enabled }, false},
		{"api key", map[string]string{"OBS_API_KEY": "k"}, func(c Config) any { return c.APIKey }, "k"},
		{"dataset", map[string]string{"OBS_DATASET": "ds"}, func(c Config) any { return c.Dataset }, "ds"},
		{"dataset default", nil, func(c Config) any { return c.Dataset }, "default"},
		{"environment", map[string]string{"OBS_ENVIRONMENT": "staging"}, func(c Config) any { return c.Environment }, "staging"},
		{"environment default", nil, func(c Config) any { return c.Environment }, "development"},
		{"service name", map[string]string{"OBS_SERVICE_NAME": "billing"}, func(c Config) any { return c.ServiceName }, "billing"},
		{"version", map[string]string{"OBS_VERSION": "2.0.1"}, func(c Config) any { return c.Version }, "2.0.1"},
		{"version default", nil, func(c Config) any { return c.Version }, "1.0.0"},
		{"trace rate", map[string]string{"OBS_TRACE_SAMPLE_RATE": "25"}, func(c Config) any { return c.Sampling.TraceSampleRate }, 25},
		{"error rate", map[string]string{"OBS_ERROR_SAMPLE_RATE": "1"}, func(c Config) any { return c.Sampling.ErrorSampleRate }, 1},
		{"error rate 0 ignored", map[string]string{"OBS_ERROR_SAMPLE_RATE": "0"}, func(c Config) any { return c.Sampling.ErrorSampleRate }, 100},
		{"database rate", map[string]string{"OBS_DATABASE_SAMPLE_RATE": "10"}, func(c Config) any { return c.Sampling.DatabaseSampleRate }, 10},
		{"database rate non-numeric ignored", map[string]string{"OBS_DATABASE_SAMPLE_RATE": "ten"}, func(c Config) any { return c.Sampling.DatabaseSampleRate }, 100},
		{"user event rate", map[string]string{"OBS_USER_EVENT_SAMPLE_RATE": "50"}, func(c Config) any { return c.Sampling.UserEventSampleRate }, 50},
		{"user event rate 101 ignored", map[string]string{"OBS_USER_EVENT_SAMPLE_RATE": "101"}, func(c Config) any { return c.Sampling.UserEventSampleRate }, 100},
		{"high volume rate", map[string]string{"OBS_HIGH_VOLUME_SAMPLE_RATE": "5"}, func(c Config) any { return c.Sampling.HighVolumeSampleRate }, 5},
		{"high volume rate default", nil, func(c Config) any { return c.Sampling.HighVolumeSampleRate }, 25},
		{"high volume rate negative ignored", map[string]string{"OBS_HIGH_VOLUME_SAMPLE_RATE": "-5"}, func(c Config) any { return c.Sampling.HighVolumeSampleRate }, 25},
		{
			"endpoints trimmed, blanks dropped",
			map[string]string{"OBS_HIGH_VOLUME_ENDPOINTS": " Find , ,List,"},
			func(c Config) any { return c.Sampling.HighVolumeEndpoints },
			[]string{"Find", "List"},
		},
		{
			"endpoints all blank keep default",
			map[string]string{"OBS_HIGH_VOLUME_ENDPOINTS": " , ,"},
			func(c Config) any { return c.Sampling.HighVolumeEndpoints },
			[]string{"Find", "Save"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, k := range envVars {
				t.Setenv(k, "")
			}
			for k, v := range tt.env {
				t.Setenv(k, v)
			}
			cfg, err := NewConfigFromEnv()
			if err != nil {
				t.Fatalf("NewConfigFromEnv: %v", err)
			}
			if got := tt.check(cfg); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestValidate_Accepts(t *testing.T) {
	valid := DefaultConfig()
	valid.Enabled = true
	valid.APIKey = "k"

	noEndpoints := valid
	noEndpoints.Sampling.HighVolumeEndpoints = nil
	noEndpoints.Sampling.HighVolumeSampleRate = 0 // unused without endpoints

	bounds := valid
	bounds.Sampling = SamplingConfig{
		TraceSampleRate:      1,
		ErrorSampleRate:      100,
		DatabaseSampleRate:   1,
		UserEventSampleRate:  100,
		HighVolumeEndpoints:  []string{"Find"},
		HighVolumeSampleRate: 1,
	}

	for name, cfg := range map[string]Config{
		"defaults with api key":             valid,
		"high volume rate unchecked":        noEndpoints,
		"rates at 1 and 100 are both valid": bounds,
	} {
		t.Run(name, func(t *testing.T) {
			if err := cfg.Validate(); err != nil {
				t.Errorf("Validate: %v", err)
			}
		})
	}
}

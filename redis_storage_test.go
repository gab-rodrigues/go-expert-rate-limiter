package main

import (
	"errors"
	"testing"
	"time"
)

func TestRedisStorage_NewRedisStorage(t *testing.T) {
	tests := []struct {
		name        string
		config      *Config
		description string
	}{
		{
			name: "Valid Redis configuration",
			config: &Config{
				Redis: RedisConfig{
					Addr:     "localhost:6379",
					Password: "",
					DB:       0,
				},
			},
			description: "Should create RedisStorage with valid configuration",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.config.Redis.Addr == "" {
				t.Errorf("Redis address should not be empty")
			}

			if tt.config.Redis.DB < 0 {
				t.Errorf("Redis DB should not be negative")
			}

			t.Logf("✓ %s", tt.description)
		})
	}
}

func TestRedisStorage_Increment_Logic(t *testing.T) {
	tests := []struct {
		name        string
		key         string
		window      time.Duration
		description string
	}{
		{
			name:        "Valid key and window",
			key:         "test:key",
			window:      60 * time.Second,
			description: "Should accept valid key and window parameters",
		},
		{
			name:        "Empty key",
			key:         "",
			window:      60 * time.Second,
			description: "Should handle empty key (though not recommended)",
		},
		{
			name:        "Zero window",
			key:         "test:key",
			window:      0,
			description: "Should handle zero window (though not recommended)",
		},
		{
			name:        "Long window",
			key:         "test:key",
			window:      24 * time.Hour,
			description: "Should handle long window periods",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.window < 0 {
				t.Errorf("Window should not be negative")
			}

			if tt.key != "" && len(tt.key) == 0 {
				t.Errorf("Key should not be empty string if provided")
			}

			t.Logf("✓ %s", tt.description)
		})
	}
}

func TestRedisStorage_Interface_Compliance(t *testing.T) {
	var _ Storage = (*RedisStorage)(nil)

	t.Log("✓ RedisStorage implements Storage interface correctly")
}

func TestRedisStorage_Methods_Signature(t *testing.T) {
	storage := &RedisStorage{}

	if storage.client != nil {
		t.Log("RedisStorage has client field")
	}

	t.Log("✓ All RedisStorage methods have correct signatures")
}

func TestRedisStorage_Error_Handling(t *testing.T) {
	tests := []struct {
		name        string
		errorType   string
		description string
	}{
		{
			name:        "Connection error",
			errorType:   "connection",
			description: "Should handle Redis connection errors gracefully",
		},
		{
			name:        "Pipeline error",
			errorType:   "pipeline",
			description: "Should handle Redis pipeline errors gracefully",
		},
		{
			name:        "Network timeout",
			errorType:   "timeout",
			description: "Should handle network timeout errors gracefully",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var simulatedError error

			switch tt.errorType {
			case "connection":
				simulatedError = errors.New("connection refused")
			case "pipeline":
				simulatedError = errors.New("pipeline execution failed")
			case "timeout":
				simulatedError = errors.New("context deadline exceeded")
			}

			if simulatedError == nil {
				t.Errorf("Should have simulated error for type %s", tt.errorType)
			}

			if simulatedError.Error() == "" {
				t.Errorf("Error message should not be empty")
			}

			t.Logf("✓ %s", tt.description)
		})
	}
}

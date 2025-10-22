package main

import (
	"context"
	"errors"
	"testing"
	"time"

	"rate-limiter/mocks"
)

func TestRateLimiter_IsAllowed(t *testing.T) {
	tests := []struct {
		name           string
		config         *Config
		ip             string
		token          string
		mockSetup      func(*mocks.MockStorage)
		expectedResult bool
		expectedError  bool
		description    string
	}{
		{
			name: "IP allowed under limit",
			config: &Config{
				IPRateLimit: IPRateLimitConfig{
					RequestsPerSecond:    10,
					BlockDurationSeconds: 60,
				},
				TokenConfigs: make(map[string]TokenConfig),
			},
			ip:    "192.168.1.1",
			token: "",
			mockSetup: func(mock *mocks.MockStorage) {
				mock.IncrementFunc = func(ctx context.Context, key string, window time.Duration) (int64, error) {
					if key != "ip:192.168.1.1" {
						t.Errorf("Expected key 'ip:192.168.1.1', got '%s'", key)
					}
					if window != 60*time.Second {
						t.Errorf("Expected window 60s, got %v", window)
					}
					return 5, nil
				}
			},
			expectedResult: true,
			expectedError:  false,
			description:    "Request should be allowed when under IP rate limit",
		},
		{
			name: "IP blocked over limit",
			config: &Config{
				IPRateLimit: IPRateLimitConfig{
					RequestsPerSecond:    10,
					BlockDurationSeconds: 60,
				},
				TokenConfigs: make(map[string]TokenConfig),
			},
			ip:    "192.168.1.1",
			token: "",
			mockSetup: func(mock *mocks.MockStorage) {
				mock.IncrementFunc = func(ctx context.Context, key string, window time.Duration) (int64, error) {
					return 15, nil
				}
			},
			expectedResult: false,
			expectedError:  false,
			description:    "Request should be blocked when over IP rate limit",
		},
		{
			name: "Valid token allowed under limit",
			config: &Config{
				IPRateLimit: IPRateLimitConfig{
					RequestsPerSecond:    10,
					BlockDurationSeconds: 60,
				},
				TokenConfigs: map[string]TokenConfig{
					"token123": {
						RequestsPerSecond:    100,
						BlockDurationSeconds: 30,
						Description:          "Test token",
					},
				},
			},
			ip:    "192.168.1.1",
			token: "token123",
			mockSetup: func(mock *mocks.MockStorage) {
				mock.IncrementFunc = func(ctx context.Context, key string, window time.Duration) (int64, error) {
					if key != "token:token123" {
						t.Errorf("Expected key 'token:token123', got '%s'", key)
					}
					if window != 30*time.Second {
						t.Errorf("Expected window 30s, got %v", window)
					}
					return 50, nil
				}
			},
			expectedResult: true,
			expectedError:  false,
			description:    "Request should be allowed when using valid token under limit",
		},
		{
			name: "Valid token blocked over limit",
			config: &Config{
				IPRateLimit: IPRateLimitConfig{
					RequestsPerSecond:    10,
					BlockDurationSeconds: 60,
				},
				TokenConfigs: map[string]TokenConfig{
					"token123": {
						RequestsPerSecond:    100,
						BlockDurationSeconds: 30,
						Description:          "Test token",
					},
				},
			},
			ip:    "192.168.1.1",
			token: "token123",
			mockSetup: func(mock *mocks.MockStorage) {
				mock.IncrementFunc = func(ctx context.Context, key string, window time.Duration) (int64, error) {
					return 150, nil
				}
			},
			expectedResult: false,
			expectedError:  false,
			description:    "Request should be blocked when using valid token over limit",
		},
		{
			name: "Invalid token falls back to IP limit",
			config: &Config{
				IPRateLimit: IPRateLimitConfig{
					RequestsPerSecond:    10,
					BlockDurationSeconds: 60,
				},
				TokenConfigs: map[string]TokenConfig{
					"validtoken": {
						RequestsPerSecond:    100,
						BlockDurationSeconds: 30,
						Description:          "Valid token",
					},
				},
			},
			ip:    "192.168.1.1",
			token: "invalidtoken",
			mockSetup: func(mock *mocks.MockStorage) {
				mock.IncrementFunc = func(ctx context.Context, key string, window time.Duration) (int64, error) {
					if key != "ip:192.168.1.1" {
						t.Errorf("Expected key 'ip:192.168.1.1', got '%s'", key)
					}
					if window != 60*time.Second {
						t.Errorf("Expected window 60s, got %v", window)
					}
					return 5, nil
				}
			},
			expectedResult: true,
			expectedError:  false,
			description:    "Request with invalid token should fall back to IP rate limiting",
		},
		{
			name: "Storage error handling",
			config: &Config{
				IPRateLimit: IPRateLimitConfig{
					RequestsPerSecond:    10,
					BlockDurationSeconds: 60,
				},
				TokenConfigs: make(map[string]TokenConfig),
			},
			ip:    "192.168.1.1",
			token: "",
			mockSetup: func(mock *mocks.MockStorage) {
				mock.IncrementFunc = func(ctx context.Context, key string, window time.Duration) (int64, error) {
					return 0, errors.New("storage connection failed")
				}
			},
			expectedResult: false,
			expectedError:  true,
			description:    "Should return error when storage fails",
		},
		{
			name: "Rate limit at exact boundary",
			config: &Config{
				IPRateLimit: IPRateLimitConfig{
					RequestsPerSecond:    10,
					BlockDurationSeconds: 60,
				},
				TokenConfigs: make(map[string]TokenConfig),
			},
			ip:    "192.168.1.1",
			token: "",
			mockSetup: func(mock *mocks.MockStorage) {
				mock.IncrementFunc = func(ctx context.Context, key string, window time.Duration) (int64, error) {
					return 10, nil
				}
			},
			expectedResult: true,
			expectedError:  false,
			description:    "Request should be allowed when exactly at rate limit",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockStorage := mocks.NewMockStorage()
			tt.mockSetup(mockStorage)

			rl := NewRateLimiter(mockStorage, tt.config)

			result, err := rl.IsAllowed(tt.ip, tt.token)

			if tt.expectedError {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
			}

			if result != tt.expectedResult {
				t.Errorf("Expected result %v, got %v", tt.expectedResult, result)
			}

			if !mockStorage.AssertCalled("Increment") {
				t.Errorf("Expected Increment to be called")
			}

			t.Logf("✓ %s", tt.description)
		})
	}
}

func TestRateLimiter_IsAllowed_EdgeCases(t *testing.T) {
	t.Run("Empty IP address", func(t *testing.T) {
		config := &Config{
			IPRateLimit: IPRateLimitConfig{
				RequestsPerSecond:    10,
				BlockDurationSeconds: 60,
			},
			TokenConfigs: make(map[string]TokenConfig),
		}

		mockStorage := mocks.NewMockStorage()
		mockStorage.IncrementFunc = func(ctx context.Context, key string, window time.Duration) (int64, error) {
			if key != "ip:" {
				t.Errorf("Expected key 'ip:', got '%s'", key)
			}
			return 5, nil
		}

		rl := NewRateLimiter(mockStorage, config)
		result, err := rl.IsAllowed("", "")

		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}
		if !result {
			t.Errorf("Expected request to be allowed")
		}
	})

	t.Run("Empty token string", func(t *testing.T) {
		config := &Config{
			IPRateLimit: IPRateLimitConfig{
				RequestsPerSecond:    10,
				BlockDurationSeconds: 60,
			},
			TokenConfigs: make(map[string]TokenConfig),
		}

		mockStorage := mocks.NewMockStorage()
		mockStorage.IncrementFunc = func(ctx context.Context, key string, window time.Duration) (int64, error) {
			return 5, nil
		}

		rl := NewRateLimiter(mockStorage, config)
		result, err := rl.IsAllowed("192.168.1.1", "")

		if err != nil {
			t.Errorf("Unexpected error: %v", err)
		}
		if !result {
			t.Errorf("Expected request to be allowed")
		}
	})
}

func BenchmarkRateLimiter_IsAllowed_IP(b *testing.B) {
	config := &Config{
		IPRateLimit: IPRateLimitConfig{
			RequestsPerSecond:    1000,
			BlockDurationSeconds: 60,
		},
		TokenConfigs: make(map[string]TokenConfig),
	}

	mockStorage := mocks.NewMockStorage()
	mockStorage.IncrementFunc = func(ctx context.Context, key string, window time.Duration) (int64, error) {
		return 500, nil
	}

	rl := NewRateLimiter(mockStorage, config)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = rl.IsAllowed("192.168.1.1", "")
	}
}

func BenchmarkRateLimiter_IsAllowed_Token(b *testing.B) {
	config := &Config{
		IPRateLimit: IPRateLimitConfig{
			RequestsPerSecond:    10,
			BlockDurationSeconds: 60,
		},
		TokenConfigs: map[string]TokenConfig{
			"benchtoken": {
				RequestsPerSecond:    1000,
				BlockDurationSeconds: 30,
				Description:          "Benchmark token",
			},
		},
	}

	mockStorage := mocks.NewMockStorage()
	mockStorage.IncrementFunc = func(ctx context.Context, key string, window time.Duration) (int64, error) {
		return 500, nil
	}

	rl := NewRateLimiter(mockStorage, config)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = rl.IsAllowed("192.168.1.1", "benchtoken")
	}
}

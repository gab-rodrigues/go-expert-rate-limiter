package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"rate-limiter/mocks"
)

func TestRateLimiterMiddleware(t *testing.T) {
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Success"))
	})

	tests := []struct {
		name               string
		config             *Config
		setupMock          func(*mocks.MockStorage)
		requestSetup       func(*http.Request)
		expectedStatusCode int
		expectedBody       string
		description        string
	}{
		{
			name: "Request allowed - IP under limit",
			config: &Config{
				IPRateLimit: IPRateLimitConfig{
					RequestsPerSecond:    10,
					BlockDurationSeconds: 60,
				},
				TokenConfigs: make(map[string]TokenConfig),
			},
			setupMock: func(mock *mocks.MockStorage) {
				mock.IncrementFunc = func(ctx context.Context, key string, window time.Duration) (int64, error) {
					return 5, nil
				}
			},
			requestSetup: func(r *http.Request) {
				r.RemoteAddr = "192.168.1.1:12345"
			},
			expectedStatusCode: http.StatusOK,
			expectedBody:       "Success",
			description:        "Should allow request when under IP rate limit",
		},
		{
			name: "Request blocked - IP over limit",
			config: &Config{
				IPRateLimit: IPRateLimitConfig{
					RequestsPerSecond:    10,
					BlockDurationSeconds: 60,
				},
				TokenConfigs: make(map[string]TokenConfig),
			},
			setupMock: func(mock *mocks.MockStorage) {
				mock.IncrementFunc = func(ctx context.Context, key string, window time.Duration) (int64, error) {
					return 15, nil
				}
			},
			requestSetup: func(r *http.Request) {
				r.RemoteAddr = "192.168.1.1:12345"
			},
			expectedStatusCode: http.StatusTooManyRequests,
			expectedBody:       `{"error": "you have reached the maximum number of requests or actions allowed within a certain time frame"}`,
			description:        "Should block request when over IP rate limit",
		},
		{
			name: "Request allowed with valid token",
			config: &Config{
				IPRateLimit: IPRateLimitConfig{
					RequestsPerSecond:    10,
					BlockDurationSeconds: 60,
				},
				TokenConfigs: map[string]TokenConfig{
					"valid-token": {
						RequestsPerSecond:    100,
						BlockDurationSeconds: 30,
						Description:          "Test token",
					},
				},
			},
			setupMock: func(mock *mocks.MockStorage) {
				mock.IncrementFunc = func(ctx context.Context, key string, window time.Duration) (int64, error) {
					if key != "token:valid-token" {
						t.Errorf("Expected key 'token:valid-token', got '%s'", key)
					}
					return 50, nil
				}
			},
			requestSetup: func(r *http.Request) {
				r.RemoteAddr = "192.168.1.1:12345"
				r.Header.Set("API_KEY", "valid-token")
			},
			expectedStatusCode: http.StatusOK,
			expectedBody:       "Success",
			description:        "Should allow request with valid token under limit",
		},
		{
			name: "Request blocked with valid token over limit",
			config: &Config{
				IPRateLimit: IPRateLimitConfig{
					RequestsPerSecond:    10,
					BlockDurationSeconds: 60,
				},
				TokenConfigs: map[string]TokenConfig{
					"valid-token": {
						RequestsPerSecond:    100,
						BlockDurationSeconds: 30,
						Description:          "Test token",
					},
				},
			},
			setupMock: func(mock *mocks.MockStorage) {
				mock.IncrementFunc = func(ctx context.Context, key string, window time.Duration) (int64, error) {
					return 150, nil
				}
			},
			requestSetup: func(r *http.Request) {
				r.RemoteAddr = "192.168.1.1:12345"
				r.Header.Set("API_KEY", "valid-token")
			},
			expectedStatusCode: http.StatusTooManyRequests,
			expectedBody:       `{"error": "you have reached the maximum number of requests or actions allowed within a certain time frame"}`,
			description:        "Should block request with valid token over limit",
		},
		{
			name: "Storage error returns internal server error",
			config: &Config{
				IPRateLimit: IPRateLimitConfig{
					RequestsPerSecond:    10,
					BlockDurationSeconds: 60,
				},
				TokenConfigs: make(map[string]TokenConfig),
			},
			setupMock: func(mock *mocks.MockStorage) {
				mock.IncrementFunc = func(ctx context.Context, key string, window time.Duration) (int64, error) {
					return 0, errors.New("storage error")
				}
			},
			requestSetup: func(r *http.Request) {
				r.RemoteAddr = "192.168.1.1:12345"
			},
			expectedStatusCode: http.StatusInternalServerError,
			expectedBody:       "Internal Server Error",
			description:        "Should return 500 when storage fails",
		},
		{
			name: "Invalid token falls back to IP rate limit",
			config: &Config{
				IPRateLimit: IPRateLimitConfig{
					RequestsPerSecond:    10,
					BlockDurationSeconds: 60,
				},
				TokenConfigs: map[string]TokenConfig{
					"valid-token": {
						RequestsPerSecond:    100,
						BlockDurationSeconds: 30,
						Description:          "Valid token",
					},
				},
			},
			setupMock: func(mock *mocks.MockStorage) {
				mock.IncrementFunc = func(ctx context.Context, key string, window time.Duration) (int64, error) {
					if key != "ip:192.168.1.1" {
						t.Errorf("Expected key 'ip:192.168.1.1', got '%s'", key)
					}
					return 5, nil
				}
			},
			requestSetup: func(r *http.Request) {
				r.RemoteAddr = "192.168.1.1:12345"
				r.Header.Set("API_KEY", "invalid-token")
			},
			expectedStatusCode: http.StatusOK,
			expectedBody:       "Success",
			description:        "Should fall back to IP rate limit for invalid token",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockStorage := mocks.NewMockStorage()
			tt.setupMock(mockStorage)

			rl := NewRateLimiter(mockStorage, tt.config)
			middleware := NewRateLimiterMiddleware(rl, nextHandler)

			req := httptest.NewRequest("GET", "/test", nil)
			tt.requestSetup(req)

			rr := httptest.NewRecorder()

			middleware.ServeHTTP(rr, req)

			if rr.Code != tt.expectedStatusCode {
				t.Errorf("Expected status code %d, got %d", tt.expectedStatusCode, rr.Code)
			}

			body := strings.TrimSpace(rr.Body.String())
			if body != tt.expectedBody {
				t.Errorf("Expected body '%s', got '%s'", tt.expectedBody, body)
			}

			if tt.expectedStatusCode == http.StatusTooManyRequests {
				contentType := rr.Header().Get("Content-Type")
				if contentType != "application/json" {
					t.Errorf("Expected Content-Type 'application/json', got '%s'", contentType)
				}
			}

			t.Logf("✓ %s", tt.description)
		})
	}
}

func TestRateLimiterMiddleware_IPExtraction(t *testing.T) {
	config := &Config{
		IPRateLimit: IPRateLimitConfig{
			RequestsPerSecond:    10,
			BlockDurationSeconds: 60,
		},
		TokenConfigs: make(map[string]TokenConfig),
	}

	tests := []struct {
		name        string
		remoteAddr  string
		expectedKey string
		description string
	}{
		{
			name:        "Standard IP with port",
			remoteAddr:  "192.168.1.1:12345",
			expectedKey: "ip:192.168.1.1",
			description: "Should extract IP from RemoteAddr with port",
		},
		{
			name:        "IPv6 with port",
			remoteAddr:  "[::1]:12345",
			expectedKey: "ip:::1",
			description: "Should extract IPv6 from RemoteAddr",
		},
		{
			name:        "IP without port",
			remoteAddr:  "10.0.0.1:0",
			expectedKey: "ip:10.0.0.1",
			description: "Should handle IP without explicit port",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockStorage := mocks.NewMockStorage()
			mockStorage.IncrementFunc = func(ctx context.Context, key string, window time.Duration) (int64, error) {
				if key != tt.expectedKey {
					t.Errorf("Expected key '%s', got '%s'", tt.expectedKey, key)
				}
				return 5, nil
			}

			rl := NewRateLimiter(mockStorage, config)
			nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			})
			middleware := NewRateLimiterMiddleware(rl, nextHandler)

			req := httptest.NewRequest("GET", "/test", nil)
			req.RemoteAddr = tt.remoteAddr
			rr := httptest.NewRecorder()

			middleware.ServeHTTP(rr, req)

			if rr.Code != http.StatusOK {
				t.Errorf("Expected request to succeed, got status %d", rr.Code)
			}

			t.Logf("✓ %s", tt.description)
		})
	}
}

func TestRateLimiterMiddleware_Headers(t *testing.T) {
	config := &Config{
		IPRateLimit: IPRateLimitConfig{
			RequestsPerSecond:    10,
			BlockDurationSeconds: 60,
		},
		TokenConfigs: make(map[string]TokenConfig),
	}

	t.Run("Case insensitive API key header", func(t *testing.T) {
		mockStorage := mocks.NewMockStorage()
		mockStorage.IncrementFunc = func(ctx context.Context, key string, window time.Duration) (int64, error) {
			return 5, nil
		}

		rl := NewRateLimiter(mockStorage, config)
		nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		})
		middleware := NewRateLimiterMiddleware(rl, nextHandler)

		req := httptest.NewRequest("GET", "/test", nil)
		req.RemoteAddr = "192.168.1.1:12345"
		req.Header.Set("api_key", "test-token")

		rr := httptest.NewRecorder()
		middleware.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("Expected request to succeed, got status %d", rr.Code)
		}
	})

	t.Run("Missing API key header", func(t *testing.T) {
		mockStorage := mocks.NewMockStorage()
		mockStorage.IncrementFunc = func(ctx context.Context, key string, window time.Duration) (int64, error) {
			if !strings.HasPrefix(key, "ip:") {
				t.Errorf("Expected IP-based key, got '%s'", key)
			}
			return 5, nil
		}

		rl := NewRateLimiter(mockStorage, config)
		nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		})
		middleware := NewRateLimiterMiddleware(rl, nextHandler)

		req := httptest.NewRequest("GET", "/test", nil)
		req.RemoteAddr = "192.168.1.1:12345"

		rr := httptest.NewRecorder()
		middleware.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("Expected request to succeed, got status %d", rr.Code)
		}
	})
}

func BenchmarkRateLimiterMiddleware_IP(b *testing.B) {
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
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	middleware := NewRateLimiterMiddleware(rl, nextHandler)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest("GET", "/test", nil)
		req.RemoteAddr = "192.168.1.1:12345"
		rr := httptest.NewRecorder()
		middleware.ServeHTTP(rr, req)
	}
}

func BenchmarkRateLimiterMiddleware_Token(b *testing.B) {
	config := &Config{
		IPRateLimit: IPRateLimitConfig{
			RequestsPerSecond:    10,
			BlockDurationSeconds: 60,
		},
		TokenConfigs: map[string]TokenConfig{
			"bench-token": {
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
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	middleware := NewRateLimiterMiddleware(rl, nextHandler)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest("GET", "/test", nil)
		req.RemoteAddr = "192.168.1.1:12345"
		req.Header.Set("API_KEY", "bench-token")
		rr := httptest.NewRecorder()
		middleware.ServeHTTP(rr, req)
	}
}

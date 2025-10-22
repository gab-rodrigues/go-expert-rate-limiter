package main

import (
	"os"
	"reflect"
	"testing"

	"github.com/spf13/viper"
)

func TestValidateConfig(t *testing.T) {
	tests := []struct {
		name          string
		config        *Config
		expectedError bool
		errorMessage  string
		description   string
	}{
		{
			name: "Valid configuration",
			config: &Config{
				Server: ServerConfig{
					Port: "8080",
				},
				Redis: RedisConfig{
					Addr:     "localhost:6379",
					Password: "",
					DB:       0,
				},
				IPRateLimit: IPRateLimitConfig{
					RequestsPerSecond:    10,
					BlockDurationSeconds: 60,
				},
				TokenConfigs: map[string]TokenConfig{
					"token1": {
						RequestsPerSecond:    100,
						BlockDurationSeconds: 30,
						Description:          "Test token",
					},
				},
				Debug: DebugConfig{
					Enabled:  false,
					LogLevel: "info",
				},
			},
			expectedError: false,
			description:   "Should validate a complete valid configuration",
		},
		{
			name: "Empty server port",
			config: &Config{
				Server: ServerConfig{
					Port: "",
				},
				Redis: RedisConfig{
					Addr: "localhost:6379",
				},
				IPRateLimit: IPRateLimitConfig{
					RequestsPerSecond:    10,
					BlockDurationSeconds: 60,
				},
				TokenConfigs: make(map[string]TokenConfig),
			},
			expectedError: true,
			errorMessage:  "server port cannot be empty",
			description:   "Should reject empty server port",
		},
		{
			name: "Empty Redis address",
			config: &Config{
				Server: ServerConfig{
					Port: "8080",
				},
				Redis: RedisConfig{
					Addr: "",
				},
				IPRateLimit: IPRateLimitConfig{
					RequestsPerSecond:    10,
					BlockDurationSeconds: 60,
				},
				TokenConfigs: make(map[string]TokenConfig),
			},
			expectedError: true,
			errorMessage:  "redis address cannot be empty",
			description:   "Should reject empty Redis address",
		},
		{
			name: "Zero IP rate limit",
			config: &Config{
				Server: ServerConfig{
					Port: "8080",
				},
				Redis: RedisConfig{
					Addr: "localhost:6379",
				},
				IPRateLimit: IPRateLimitConfig{
					RequestsPerSecond:    0,
					BlockDurationSeconds: 60,
				},
				TokenConfigs: make(map[string]TokenConfig),
			},
			expectedError: true,
			errorMessage:  "IP rate limit must be greater than 0",
			description:   "Should reject zero IP rate limit",
		},
		{
			name: "Negative IP rate limit",
			config: &Config{
				Server: ServerConfig{
					Port: "8080",
				},
				Redis: RedisConfig{
					Addr: "localhost:6379",
				},
				IPRateLimit: IPRateLimitConfig{
					RequestsPerSecond:    -1,
					BlockDurationSeconds: 60,
				},
				TokenConfigs: make(map[string]TokenConfig),
			},
			expectedError: true,
			errorMessage:  "IP rate limit must be greater than 0",
			description:   "Should reject negative IP rate limit",
		},
		{
			name: "Zero IP block duration",
			config: &Config{
				Server: ServerConfig{
					Port: "8080",
				},
				Redis: RedisConfig{
					Addr: "localhost:6379",
				},
				IPRateLimit: IPRateLimitConfig{
					RequestsPerSecond:    10,
					BlockDurationSeconds: 0,
				},
				TokenConfigs: make(map[string]TokenConfig),
			},
			expectedError: true,
			errorMessage:  "IP block duration must be greater than 0",
			description:   "Should reject zero IP block duration",
		},
		{
			name: "Invalid token configuration - zero rate limit",
			config: &Config{
				Server: ServerConfig{
					Port: "8080",
				},
				Redis: RedisConfig{
					Addr: "localhost:6379",
				},
				IPRateLimit: IPRateLimitConfig{
					RequestsPerSecond:    10,
					BlockDurationSeconds: 60,
				},
				TokenConfigs: map[string]TokenConfig{
					"invalid-token": {
						RequestsPerSecond:    0,
						BlockDurationSeconds: 30,
						Description:          "Invalid token",
					},
				},
			},
			expectedError: true,
			errorMessage:  "token invalid-token: requests per second must be greater than 0",
			description:   "Should reject token with zero rate limit",
		},
		{
			name: "Invalid token configuration - zero block duration",
			config: &Config{
				Server: ServerConfig{
					Port: "8080",
				},
				Redis: RedisConfig{
					Addr: "localhost:6379",
				},
				IPRateLimit: IPRateLimitConfig{
					RequestsPerSecond:    10,
					BlockDurationSeconds: 60,
				},
				TokenConfigs: map[string]TokenConfig{
					"invalid-token": {
						RequestsPerSecond:    100,
						BlockDurationSeconds: 0,
						Description:          "Invalid token",
					},
				},
			},
			expectedError: true,
			errorMessage:  "token invalid-token: block duration must be greater than 0",
			description:   "Should reject token with zero block duration",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateConfig(tt.config)

			if tt.expectedError {
				if err == nil {
					t.Errorf("Expected error but got none")
				} else if err.Error() != tt.errorMessage {
					t.Errorf("Expected error message '%s', got '%s'", tt.errorMessage, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
			}

			t.Logf("✓ %s", tt.description)
		})
	}
}

func TestLoadConfig_Defaults(t *testing.T) {
	viper.Reset()

	oldConfigPaths := []string{"."}
	defer func() {
		for _, path := range oldConfigPaths {
			viper.AddConfigPath(path)
		}
	}()

	config, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	expectedDefaults := &Config{
		Server: ServerConfig{
			Port: "8080",
		},
		Redis: RedisConfig{
			Addr:     "localhost:6379",
			Password: "",
			DB:       0,
		},
		IPRateLimit: IPRateLimitConfig{
			RequestsPerSecond:    10,
			BlockDurationSeconds: 60,
		},
		TokenConfigs: make(map[string]TokenConfig),
		Debug: DebugConfig{
			Enabled:  false,
			LogLevel: "info",
		},
	}

	if config.Server.Port != expectedDefaults.Server.Port {
		t.Errorf("Expected default server port %s, got %s", expectedDefaults.Server.Port, config.Server.Port)
	}

	if config.Redis.Addr != expectedDefaults.Redis.Addr {
		t.Errorf("Expected default Redis addr %s, got %s", expectedDefaults.Redis.Addr, config.Redis.Addr)
	}

	if config.IPRateLimit.RequestsPerSecond != expectedDefaults.IPRateLimit.RequestsPerSecond {
		t.Errorf("Expected default IP rate limit %d, got %d",
			expectedDefaults.IPRateLimit.RequestsPerSecond, config.IPRateLimit.RequestsPerSecond)
	}

	if config.IPRateLimit.BlockDurationSeconds != expectedDefaults.IPRateLimit.BlockDurationSeconds {
		t.Errorf("Expected default IP block duration %d, got %d",
			expectedDefaults.IPRateLimit.BlockDurationSeconds, config.IPRateLimit.BlockDurationSeconds)
	}

	if config.Debug.Enabled != expectedDefaults.Debug.Enabled {
		t.Errorf("Expected default debug enabled %v, got %v", expectedDefaults.Debug.Enabled, config.Debug.Enabled)
	}

	if config.Debug.LogLevel != expectedDefaults.Debug.LogLevel {
		t.Errorf("Expected default log level %s, got %s", expectedDefaults.Debug.LogLevel, config.Debug.LogLevel)
	}

	t.Log("✓ Default configuration values loaded correctly")
}

func TestLoadConfig_EnvironmentVariables(t *testing.T) {
	viper.Reset()

	envVars := map[string]string{
		"RATE_LIMITER_SERVER_PORT":                          "9090",
		"RATE_LIMITER_REDIS_ADDR":                           "redis:6379",
		"RATE_LIMITER_REDIS_PASSWORD":                       "secret",
		"RATE_LIMITER_REDIS_DB":                             "1",
		"RATE_LIMITER_IP_RATE_LIMIT_REQUESTS_PER_SECOND":    "20",
		"RATE_LIMITER_IP_RATE_LIMIT_BLOCK_DURATION_SECONDS": "120",
		"RATE_LIMITER_DEBUG_ENABLED":                        "true",
		"RATE_LIMITER_DEBUG_LOG_LEVEL":                      "debug",
	}

	for key, value := range envVars {
		os.Setenv(key, value)
	}

	defer func() {
		for key := range envVars {
			os.Unsetenv(key)
		}
	}()

	config, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	if config.Server.Port != "9090" {
		t.Errorf("Expected server port from env '9090', got '%s'", config.Server.Port)
	}

	if config.Redis.Addr != "redis:6379" {
		t.Errorf("Expected Redis addr from env 'redis:6379', got '%s'", config.Redis.Addr)
	}

	if config.Redis.Password != "secret" {
		t.Errorf("Expected Redis password from env 'secret', got '%s'", config.Redis.Password)
	}

	if config.Redis.DB != 1 {
		t.Errorf("Expected Redis DB from env 1, got %d", config.Redis.DB)
	}

	if config.IPRateLimit.RequestsPerSecond != 20 {
		t.Errorf("Expected IP rate limit from env 20, got %d", config.IPRateLimit.RequestsPerSecond)
	}

	if config.IPRateLimit.BlockDurationSeconds != 120 {
		t.Errorf("Expected IP block duration from env 120, got %d", config.IPRateLimit.BlockDurationSeconds)
	}

	if !config.Debug.Enabled {
		t.Errorf("Expected debug enabled from env true, got %v", config.Debug.Enabled)
	}

	if config.Debug.LogLevel != "debug" {
		t.Errorf("Expected log level from env 'debug', got '%s'", config.Debug.LogLevel)
	}

	t.Log("✓ Environment variables loaded correctly")
}

func TestConfig_StructTypes(t *testing.T) {
	config := &Config{}

	configType := reflect.TypeOf(*config)

	expectedFields := []string{"Server", "Redis", "IPRateLimit", "TokenConfigs", "Debug"}
	for _, fieldName := range expectedFields {
		_, found := configType.FieldByName(fieldName)
		if !found {
			t.Errorf("Expected field '%s' not found in Config struct", fieldName)
		}
	}

	serverConfig := ServerConfig{}
	serverType := reflect.TypeOf(serverConfig)
	if _, found := serverType.FieldByName("Port"); !found {
		t.Errorf("Expected field 'Port' not found in ServerConfig struct")
	}

	redisConfig := RedisConfig{}
	redisType := reflect.TypeOf(redisConfig)
	expectedRedisFields := []string{"Addr", "Password", "DB"}
	for _, fieldName := range expectedRedisFields {
		if _, found := redisType.FieldByName(fieldName); !found {
			t.Errorf("Expected field '%s' not found in RedisConfig struct", fieldName)
		}
	}

	ipRateConfig := IPRateLimitConfig{}
	ipRateType := reflect.TypeOf(ipRateConfig)
	expectedIPRateFields := []string{"RequestsPerSecond", "BlockDurationSeconds"}
	for _, fieldName := range expectedIPRateFields {
		if _, found := ipRateType.FieldByName(fieldName); !found {
			t.Errorf("Expected field '%s' not found in IPRateLimitConfig struct", fieldName)
		}
	}

	tokenConfig := TokenConfig{}
	tokenType := reflect.TypeOf(tokenConfig)
	expectedTokenFields := []string{"RequestsPerSecond", "BlockDurationSeconds", "Description"}
	for _, fieldName := range expectedTokenFields {
		if _, found := tokenType.FieldByName(fieldName); !found {
			t.Errorf("Expected field '%s' not found in TokenConfig struct", fieldName)
		}
	}

	debugConfig := DebugConfig{}
	debugType := reflect.TypeOf(debugConfig)
	expectedDebugFields := []string{"Enabled", "LogLevel"}
	for _, fieldName := range expectedDebugFields {
		if _, found := debugType.FieldByName(fieldName); !found {
			t.Errorf("Expected field '%s' not found in DebugConfig struct", fieldName)
		}
	}

	t.Log("✓ All configuration struct types are properly defined")
}

func BenchmarkLoadConfig(b *testing.B) {
	for i := 0; i < b.N; i++ {
		viper.Reset()
		_, _ = LoadConfig()
	}
}

func BenchmarkValidateConfig(b *testing.B) {
	config := &Config{
		Server: ServerConfig{
			Port: "8080",
		},
		Redis: RedisConfig{
			Addr:     "localhost:6379",
			Password: "",
			DB:       0,
		},
		IPRateLimit: IPRateLimitConfig{
			RequestsPerSecond:    10,
			BlockDurationSeconds: 60,
		},
		TokenConfigs: map[string]TokenConfig{
			"token1": {
				RequestsPerSecond:    100,
				BlockDurationSeconds: 30,
				Description:          "Test token",
			},
		},
		Debug: DebugConfig{
			Enabled:  false,
			LogLevel: "info",
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = validateConfig(config)
	}
}

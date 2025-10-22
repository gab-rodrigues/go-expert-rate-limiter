package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/spf13/viper"
)

// Config holds all configuration for the rate limiter
type Config struct {
	Server       ServerConfig              `mapstructure:"server"`
	Redis        RedisConfig               `mapstructure:"redis"`
	IPRateLimit  IPRateLimitConfig         `mapstructure:"ip_rate_limit"`
	TokenConfigs map[string]TokenConfig    `mapstructure:"token_configs"`
	Debug        DebugConfig               `mapstructure:"debug"`
}

// ServerConfig represents server configuration
type ServerConfig struct {
	Port string `mapstructure:"port"`
}

// RedisConfig represents Redis connection configuration
type RedisConfig struct {
	Addr     string `mapstructure:"addr"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

// IPRateLimitConfig represents IP rate limiting configuration
type IPRateLimitConfig struct {
	RequestsPerSecond    int `mapstructure:"requests_per_second"`
	BlockDurationSeconds int `mapstructure:"block_duration_seconds"`
}

// TokenConfig represents rate limiting configuration for a specific token
type TokenConfig struct {
	RequestsPerSecond    int    `mapstructure:"requests_per_second"`
	BlockDurationSeconds int    `mapstructure:"block_duration_seconds"`
	Description          string `mapstructure:"description"`
}

// DebugConfig represents debug/development configuration
type DebugConfig struct {
	Enabled  bool   `mapstructure:"enabled"`
	LogLevel string `mapstructure:"log_level"`
}

// LoadConfig loads configuration using Viper with multiple sources
func LoadConfig() (*Config, error) {
	// Set defaults
	viper.SetDefault("server.port", "8080")
	viper.SetDefault("redis.addr", "localhost:6379")
	viper.SetDefault("redis.password", "")
	viper.SetDefault("redis.db", 0)
	viper.SetDefault("ip_rate_limit.requests_per_second", 10)
	viper.SetDefault("ip_rate_limit.block_duration_seconds", 60)
	viper.SetDefault("debug.enabled", false)
	viper.SetDefault("debug.log_level", "info")

	// Configure Viper
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./config")
	viper.AddConfigPath("/etc/rate-limiter/")

	// Enable environment variable support
	viper.AutomaticEnv()
	viper.SetEnvPrefix("RATE_LIMITER")

	// Replace dots with underscores in env vars
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// Read configuration file
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			log.Println("Config file not found, using defaults and environment variables")
		} else {
			return nil, fmt.Errorf("error reading config file: %w", err)
		}
	} else {
		log.Printf("Using config file: %s", viper.ConfigFileUsed())
	}

	// Unmarshal configuration into struct
	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("error unmarshaling config: %w", err)
	}

	// Validate configuration
	if err := validateConfig(&config); err != nil {
		return nil, fmt.Errorf("configuration validation failed: %w", err)
	}

	return &config, nil
}

// validateConfig validates the loaded configuration
func validateConfig(config *Config) error {
	if config.Server.Port == "" {
		return fmt.Errorf("server port cannot be empty")
	}

	if config.Redis.Addr == "" {
		return fmt.Errorf("redis address cannot be empty")
	}

	if config.IPRateLimit.RequestsPerSecond <= 0 {
		return fmt.Errorf("IP rate limit must be greater than 0")
	}

	if config.IPRateLimit.BlockDurationSeconds <= 0 {
		return fmt.Errorf("IP block duration must be greater than 0")
	}

	// Validate token configurations
	for token, tokenConfig := range config.TokenConfigs {
		if tokenConfig.RequestsPerSecond <= 0 {
			return fmt.Errorf("token %s: requests per second must be greater than 0", token)
		}
		if tokenConfig.BlockDurationSeconds <= 0 {
			return fmt.Errorf("token %s: block duration must be greater than 0", token)
		}
	}

	return nil
}

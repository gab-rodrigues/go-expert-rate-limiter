package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"time"

	"github.com/go-redis/redis/v8"
)

type Storage interface {
	Increment(ctx context.Context, key string, window time.Duration) (int64, error)
	Close() error
}

type RedisStorage struct {
	client *redis.Client
}

type RateLimiter struct {
	storage Storage
	config  *Config
	ctx     context.Context
}

func main() {
	config, err := LoadConfig()
	if err != nil {
		log.Fatal("Failed to load configuration:", err)
	}

	storage, err := NewRedisStorage(config)
	if err != nil {
		log.Fatal("Failed to initialize Redis storage:", err)
	}
	defer storage.Close()

	rl := NewRateLimiter(storage, config)

	router := http.NewServeMux()
	router.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Hello World")
	})

	handler := NewRateLimiterMiddleware(rl, router)

	fmt.Printf("Rate Limiter server starting on port %s...\n", config.Server.Port)
	fmt.Printf("IP Rate Limit: %d requests/second, Block Duration: %ds\n",
		config.IPRateLimit.RequestsPerSecond, config.IPRateLimit.BlockDurationSeconds)

	for token, tokenConfig := range config.TokenConfigs {
		fmt.Printf("Token %s (%s): %d requests/second, Block Duration: %ds\n",
			token, tokenConfig.Description, tokenConfig.RequestsPerSecond, tokenConfig.BlockDurationSeconds)
	}

	if config.Debug.Enabled {
		fmt.Printf("Debug mode enabled, log level: %s\n", config.Debug.LogLevel)
	}

	if err := http.ListenAndServe(":"+config.Server.Port, handler); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}

func NewRedisStorage(config *Config) (*RedisStorage, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     config.Redis.Addr,
		Password: config.Redis.Password,
		DB:       config.Redis.DB,
	})

	ctx := context.Background()
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	return &RedisStorage{client: client}, nil
}

func (r *RedisStorage) Increment(ctx context.Context, key string, window time.Duration) (int64, error) {
	pipe := r.client.Pipeline()
	incr := pipe.Incr(ctx, key)
	pipe.Expire(ctx, key, window)
	_, err := pipe.Exec(ctx)
	if err != nil {
		return 0, err
	}
	return incr.Val(), nil
}

func (r *RedisStorage) Close() error {
	return r.client.Close()
}

func NewRateLimiter(storage Storage, config *Config) *RateLimiter {
	return &RateLimiter{
		storage: storage,
		config:  config,
		ctx:     context.Background(),
	}
}

func NewRateLimiterMiddleware(rl *RateLimiter, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip, _, _ := net.SplitHostPort(r.RemoteAddr)
		token := r.Header.Get("API_KEY")

		allowed, err := rl.IsAllowed(ip, token)
		if err != nil {
			log.Printf("Rate limiter error: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		if !allowed {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusTooManyRequests)
			fmt.Fprint(w, `{"error": "you have reached the maximum number of requests or actions allowed within a certain time frame"}`)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func (rl *RateLimiter) IsAllowed(ip, token string) (bool, error) {
	var key string
	var limit int
	var blockTime time.Duration

	if token != "" {
		if tokenConfig, exists := rl.config.TokenConfigs[token]; exists {
			key = "token:" + token
			limit = tokenConfig.RequestsPerSecond
			blockTime = time.Duration(tokenConfig.BlockDurationSeconds) * time.Second
		} else {
			key = "ip:" + ip
			limit = rl.config.IPRateLimit.RequestsPerSecond
			blockTime = time.Duration(rl.config.IPRateLimit.BlockDurationSeconds) * time.Second
		}
	} else {
		key = "ip:" + ip
		limit = rl.config.IPRateLimit.RequestsPerSecond
		blockTime = time.Duration(rl.config.IPRateLimit.BlockDurationSeconds) * time.Second
	}

	count, err := rl.storage.Increment(rl.ctx, key, blockTime)
	if err != nil {
		return false, fmt.Errorf("failed to increment counter: %w", err)
	}

	return count <= int64(limit), nil
}
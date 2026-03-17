package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port                     string
	DBHost                   string
	DBPort                   string
	DBUser                   string
	DBPassword               string
	DBName                   string
	MaxOpenConns             int
	MaxIdleConns             int
	ConnMaxLifetime          time.Duration
	ConnMaxIdleTime          time.Duration
	QueryTimeout             time.Duration
	TruckCacheTTL            time.Duration
	TruckCacheStaleTTL       time.Duration
	TruckCacheRefreshTimeout time.Duration
	TruckCacheMaxEntries     int
}

func Load() Config {
	return Config{
		Port:                     getEnv("PORT", "8080"),
		DBHost:                   getEnv("DB_HOST", "172.17.1.11"),
		DBPort:                   getEnv("DB_PORT", "3306"),
		DBUser:                   getEnv("DB_USER", "programmer"),
		DBPassword:               getEnv("DB_PASSWORD", "algoritma321!"),
		DBName:                   getEnv("DB_NAME", "dnxapps"),
		MaxOpenConns:             getEnvInt("DB_MAX_OPEN_CONNS", 25),
		MaxIdleConns:             getEnvInt("DB_MAX_IDLE_CONNS", 25),
		ConnMaxLifetime:          getEnvDuration("DB_CONN_MAX_LIFETIME", 30*time.Minute),
		ConnMaxIdleTime:          getEnvDuration("DB_CONN_MAX_IDLE_TIME", 5*time.Minute),
		QueryTimeout:             getEnvDuration("DB_QUERY_TIMEOUT", 90*time.Second),
		TruckCacheTTL:            getEnvDuration("TRUCK_CACHE_TTL", 30*time.Second),
		TruckCacheStaleTTL:       getEnvDuration("TRUCK_CACHE_STALE_TTL", 5*time.Minute),
		TruckCacheRefreshTimeout: getEnvDuration("TRUCK_CACHE_REFRESH_TIMEOUT", 90*time.Second),
		TruckCacheMaxEntries:     getEnvInt("TRUCK_CACHE_MAX_ENTRIES", 128),
	}
}

func (c Config) HTTPAddress() string {
	return fmt.Sprintf(":%s", c.Port)
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	value := getEnv(key, "")
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func getEnvDuration(key string, fallback time.Duration) time.Duration {
	value := getEnv(key, "")
	if value == "" {
		return fallback
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return fallback
	}
	return parsed
}

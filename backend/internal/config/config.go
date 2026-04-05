package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	App      AppConfig
	Database DatabaseConfig
	Redis    RedisConfig
	JWT      JWTConfig
	Claude   ClaudeConfig
	AI       AIConfig
}

type AppConfig struct {
	Env    string
	Port   string
	Secret string
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
}

type RedisConfig struct {
	Host     string
	Port     string
	Password string
}

type JWTConfig struct {
	AccessTTLMinutes int
	RefreshTTLDays   int
}

type ClaudeConfig struct {
	APIKey string
}

type AIConfig struct {
	Provider  string
	GeminiKey string
}

func Load() *Config {

	if os.Getenv("APP_ENV") != "production" {
		_ = godotenv.Load()
	}

	cfg := &Config{
		App: AppConfig{
			Env:    requireEnv("APP_ENV"),
			Port:   getEnvOrDefault("APP_PORT", "8080"),
			Secret: requireEnv("APP_SECRET"),
		},
		Database: DatabaseConfig{
			Host:     requireEnv("DB_HOST"),
			Port:     requireEnv("DB_PORT"),
			User:     requireEnv("DB_USER"),
			Password: requireEnv("DB_PASSWORD"),
			Name:     requireEnv("DB_NAME"),
			SSLMode:  getEnvOrDefault("DB_SSL_MODE", "disable"),
		},
		Redis: RedisConfig{
			Host:     requireEnv("REDIS_HOST"),
			Port:     getEnvOrDefault("REDIS_PORT", "6379"),
			Password: getEnvOrDefault("REDIS_PASSWORD", ""),
		},
		JWT: JWTConfig{
			AccessTTLMinutes: requireEnvInt("JWT_ACCESS_TTL_MINUTES"),
			RefreshTTLDays:   requireEnvInt("JWT_REFRESH_TTL_DAYS"),
		},
		Claude: ClaudeConfig{
			APIKey: requireEnv("ANTHROPIC_API_KEY"),
		},
		AI: AIConfig{
			Provider:  getEnvOrDefault("AI_PROVIDER", "mock"),
			GeminiKey: getEnvOrDefault("GEMINI_API_KEY", ""),
		},
	}

	return cfg
}

// this will be used to create the DSN string for connecting to the database

func (d DatabaseConfig) DSN() string {
	return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s TimeZone=UTC",
		d.Host, d.Port, d.User, d.Password, d.Name, d.SSLMode)
}

// this will be used to create the address string for connecting to Redis

func (r RedisConfig) Addr() string {
	return fmt.Sprintf("%s:%s", r.Host, r.Port)
}

// these will panic if the env variable is not set or if it's not a valid integer

func requireEnv(key string) string {
	val := os.Getenv(key)

	if val == "" {
		panic(fmt.Sprintf("required environment variable %q is not set", key))
	}

	return val
}

func requireEnvInt(key string) int {
	val := os.Getenv(key)

	if val == "" {
		panic(fmt.Sprintf("required environment variable %q is not set", key))
	}

	intVal, err := strconv.Atoi(val)

	if err != nil {
		panic(fmt.Sprintf("environment variable %q must be an integer", key))
	}

	return intVal
}

func getEnvOrDefault(key, defaultVal string) string {

	val := os.Getenv(key)

	if val == "" {
		return defaultVal
	}
	return val
}

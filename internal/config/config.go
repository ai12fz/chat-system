package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Server    ServerConfig
	Database  DatabaseConfig
	JWT       JWTConfig
	WebSocket WebSocketConfig
	Relay     RelayConfig
}

type ServerConfig struct {
	Host string
	Port int
	Mode string
}

type DatabaseConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
	SSLMode  string
	Schema   string
	MaxOpen  int
	MaxIdle  int
}

type JWTConfig struct {
	Secret     string
	AccessTTL  time.Duration
	RefreshTTL time.Duration
}

type WebSocketConfig struct {
	ReadTimeout       time.Duration
	WriteTimeout      time.Duration
	MaxMessageSize    int64
	HeartbeatInterval time.Duration
}

type RelayConfig struct {
	URL         string
	PollInterval time.Duration
	BotName     string
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}

func getEnvDur(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return fallback
}

func Load() *Config {
	return &Config{
		Server: ServerConfig{
			Host: getEnv("SERVER_HOST", "0.0.0.0"),
			Port: getEnvInt("SERVER_PORT", 8081),
			Mode: getEnv("SERVER_MODE", "debug"),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "10.10.10.202"),
			Port:     getEnvInt("DB_PORT", 5432),
			User:     getEnv("DB_USER", "chat"),
			Password: getEnv("DB_PASSWORD", ""),
			DBName:   getEnv("DB_NAME", "12fz"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
			Schema:   getEnv("DB_SCHEMA", "chat"),
			MaxOpen:  getEnvInt("DB_MAX_OPEN", 25),
			MaxIdle:  getEnvInt("DB_MAX_IDLE", 10),
		},
		JWT: JWTConfig{
			Secret:     getEnv("JWT_SECRET", "dev-secret-change-in-prod"),
			AccessTTL:  getEnvDur("JWT_ACCESS_TTL", 15*time.Minute),
			RefreshTTL: getEnvDur("JWT_REFRESH_TTL", 30*24*time.Hour),
		},
		WebSocket: WebSocketConfig{
			ReadTimeout:       getEnvDur("WS_READ_TIMEOUT", 60*time.Second),
			WriteTimeout:      getEnvDur("WS_WRITE_TIMEOUT", 10*time.Second),
			MaxMessageSize:    int64(getEnvInt("WS_MAX_MSG_SIZE", 65536)),
			HeartbeatInterval: getEnvDur("WS_HEARTBEAT_INTERVAL", 30*time.Second),
		},
		Relay: RelayConfig{
			URL:          getEnv("RELAY_URL", "http://ai.12fz.com:8086"),
			PollInterval: getEnvDur("RELAY_POLL_INTERVAL", 3*time.Second),
			BotName:      getEnv("RELAY_BOT_NAME", "chaogu-ai"),
		},
	}
}

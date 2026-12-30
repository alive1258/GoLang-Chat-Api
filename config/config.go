package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv       string
	ServerPort   string
	DBHost       string
	DBPort       string
	DBUser       string
	DBPassword   string
	DBName       string
	DBSSLMode    string
	RedisAddr    string
	RedisPass    string
	RedisDB      int
	JWTSecret    string
	JWTExpiryHrs int

	// AI
	LLMProvider      string
	LLMBaseURL       string
	LLMAPIKey        string
	LLMChatModel     string
	LLMEmbedModel    string
	LLMEmbedDim      int
	AIBotUsername    string
	AIMaxContextTurns int
}

func Load() *Config {
	_ = godotenv.Load()
	redisDB, _ := strconv.Atoi(getEnv("REDIS_DB", "0"))
	jwtExp, _ := strconv.Atoi(getEnv("JWT_EXPIRY_HOURS", "24"))
	embedDim, _ := strconv.Atoi(getEnv("LLM_EMBED_DIM", "1536"))
	maxTurns, _ := strconv.Atoi(getEnv("AI_MAX_CONTEXT_TURNS", "10"))

	return &Config{
		AppEnv:       getEnv("APP_ENV", "development"),
		ServerPort:   getEnv("SERVER_PORT", "8080"),
		DBHost:       getEnv("DB_HOST", "localhost"),
		DBPort:       getEnv("DB_PORT", "5432"),
		DBUser:       getEnv("DB_USER", "chatuser"),
		DBPassword:   getEnv("DB_PASSWORD", "chatpass"),
		DBName:       getEnv("DB_NAME", "chatdb"),
		DBSSLMode:    getEnv("DB_SSLMODE", "disable"),
		RedisAddr:    getEnv("REDIS_ADDR", "localhost:6379"),
		RedisPass:    getEnv("REDIS_PASSWORD", ""),
		RedisDB:      redisDB,
		JWTSecret:    getEnv("JWT_SECRET", "change-me-to-a-32-byte-secret-key-here"),
		JWTExpiryHrs: jwtExp,

		LLMProvider:      getEnv("LLM_PROVIDER", "openai"),
		LLMBaseURL:       getEnv("LLM_BASE_URL", "https://api.openai.com/v1"),
		LLMAPIKey:        getEnv("LLM_API_KEY", ""),
		LLMChatModel:     getEnv("LLM_CHAT_MODEL", "gpt-4o-mini"),
		LLMEmbedModel:    getEnv("LLM_EMBED_MODEL", "text-embedding-3-small"),
		LLMEmbedDim:      embedDim,
		AIBotUsername:    getEnv("AI_BOT_USERNAME", "ai-bot"),
		AIMaxContextTurns: maxTurns,
	}
}

func (c *Config) DBDSN() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
		c.DBUser, c.DBPassword, c.DBHost, c.DBPort, c.DBName, c.DBSSLMode)
}

func getEnv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
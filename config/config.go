package config

import (
	"time"

	"github.com/spf13/viper"
)

type Config struct {
    AppName string
    AppEnv  string
    AppPort string

    DBHost     string
    DBPort     string
    DBUser     string
    DBPassword string
    DBName     string
    DBSSLMode  string

    RedisHost     string
    RedisPort     string
    RedisPassword string

    JWTAccessSecret  string
    JWTRefreshSecret string
    JWTAccessExpiry  time.Duration
    JWTRefreshExpiry time.Duration

    SMTPHost     string
    SMTPPort     int
    SMTPUsername string
    SMTPPassword string
    SMTPFrom     string
}

func Load() (*Config, error) {
    viper.SetDefault("APP_NAME", "appointment-booking-api")
    viper.SetDefault("APP_ENV", "development")
    viper.SetDefault("APP_PORT", "8080")
    viper.SetDefault("DB_HOST", "localhost")
    viper.SetDefault("DB_PORT", "5432")
    viper.SetDefault("DB_USER", "postgres")
    viper.SetDefault("DB_PASSWORD", "password")
    viper.SetDefault("DB_NAME", "appointment_db")
    viper.SetDefault("DB_SSLMODE", "disable")
    viper.SetDefault("REDIS_HOST", "localhost")
    viper.SetDefault("REDIS_PORT", "6379")
    viper.SetDefault("REDIS_PASSWORD", "")
    viper.SetDefault("JWT_ACCESS_SECRET", "change-me-access")
    viper.SetDefault("JWT_REFRESH_SECRET", "change-me-refresh")
    viper.SetDefault("JWT_ACCESS_EXPIRY", "15m")
    viper.SetDefault("JWT_REFRESH_EXPIRY", "168h")
    viper.SetDefault("SMTP_HOST", "")
    viper.SetDefault("SMTP_PORT", 587)
    viper.SetDefault("SMTP_USERNAME", "")
    viper.SetDefault("SMTP_PASSWORD", "")
    viper.SetDefault("SMTP_FROM", "")

    viper.AutomaticEnv()
    viper.SetConfigFile(".env")
    _ = viper.ReadInConfig()

    cfg := &Config{
        AppName:          viper.GetString("APP_NAME"),
        AppEnv:           viper.GetString("APP_ENV"),
        AppPort:          viper.GetString("APP_PORT"),
        DBHost:           viper.GetString("DB_HOST"),
        DBPort:           viper.GetString("DB_PORT"),
        DBUser:           viper.GetString("DB_USER"),
        DBPassword:       viper.GetString("DB_PASSWORD"),
        DBName:           viper.GetString("DB_NAME"),
        DBSSLMode:        viper.GetString("DB_SSLMODE"),
        RedisHost:        viper.GetString("REDIS_HOST"),
        RedisPort:        viper.GetString("REDIS_PORT"),
        RedisPassword:    viper.GetString("REDIS_PASSWORD"),
        JWTAccessSecret:  viper.GetString("JWT_ACCESS_SECRET"),
        JWTRefreshSecret: viper.GetString("JWT_REFRESH_SECRET"),
        JWTAccessExpiry:  viper.GetDuration("JWT_ACCESS_EXPIRY"),
        JWTRefreshExpiry: viper.GetDuration("JWT_REFRESH_EXPIRY"),
        SMTPHost:         viper.GetString("SMTP_HOST"),
        SMTPPort:         viper.GetInt("SMTP_PORT"),
        SMTPUsername:     viper.GetString("SMTP_USERNAME"),
        SMTPPassword:     viper.GetString("SMTP_PASSWORD"),
        SMTPFrom:         viper.GetString("SMTP_FROM"),
    }
    return cfg, nil
}
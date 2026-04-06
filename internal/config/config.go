package config

import (
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	DatabaseURL             string `mapstructure:"DATABASE_URL"`
	JWTSecret               string `mapstructure:"JWT_SECRET"`
	JWTExpiryHours          int    `mapstructure:"JWT_EXPIRY_HOURS"`
	RefreshExpiryDays       int    `mapstructure:"REFRESH_EXPIRY_DAYS"`
	Port                    string `mapstructure:"PORT"`
	Env                     string `mapstructure:"ENV"`
	LogLevel                string `mapstructure:"LOG_LEVEL"`
	LogFile                 string `mapstructure:"LOG_FILE"`
	RateLimitRequests       int    `mapstructure:"RATE_LIMIT_REQUESTS"`
	RateLimitWindowSeconds int    `mapstructure:"RATE_LIMIT_WINDOW_SECONDS"`
}

func LoadConfig() (*Config, error) {
	viper.SetConfigFile(".env")
	viper.AutomaticEnv()
	// Leer keys de environment directo e ignorar si el file no existe (ej env variables docker)
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	_ = viper.ReadInConfig()

	// Defaults fallbacks
	viper.SetDefault("PORT", "8080")
	viper.SetDefault("ENV", "development")
	viper.SetDefault("LOG_LEVEL", "info")
	viper.SetDefault("RATE_LIMIT_REQUESTS", 100)
	viper.SetDefault("RATE_LIMIT_WINDOW_SECONDS", 60)
	viper.SetDefault("LOG_FILE", "app.log")

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

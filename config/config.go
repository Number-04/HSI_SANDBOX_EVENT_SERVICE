package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DB_HOSTNAME    string
	DB_PORT        string
	DB_USERNAME    string
	DB_PASSWORD    string
	DB_NAME        string
	APP_PORT       string
	JWT_SECRET_KEY string
}

func LoadConfig() *Config {
	if err := godotenv.Load(); err != nil {
		fmt.Println("Maaf file .env tidak ditemukan!!!")
	}

	cfg := &Config{
		DB_HOSTNAME:    getEnv("DB_HOSTNAME", "localhost"),
		DB_PORT:        getEnv("DB_PORT", "3306"),
		DB_USERNAME:    getEnv("DB_USERNAME", "root"),
		DB_PASSWORD:    getEnv("DB_PASSWORD", ""),
		DB_NAME:        getEnv("DB_NAME", ""),
		APP_PORT:       getEnv("APP_PORT", ":3000"),
		JWT_SECRET_KEY: getEnv("JWT_SECRET_KEY", "-"),
	}

	return cfg
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}

	return defaultVal
}

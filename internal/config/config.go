package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DB  DBConfig
	App AppConfig
}

type DBConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
}

type AppConfig struct {
	Port string
}

func LoadConfig() *Config {
	// Загружаем .env
	err := godotenv.Load()
	if err != nil {
		log.Println("⚠ .env not found, using system environment variables")
	}

	cfg := &Config{
		DB: DBConfig{
			Host:     getEnv("LIBRARY_DB_HOST", "localhost"),
			Port:     getEnv("LIBRARY_DB_PORT", "5432"),
			User:     getEnv("LIBRARY_DB_USER", "postgres"),
			Password: getEnv("LIBRARY_DB_PASSWORD", "postgres"),
			Name:     getEnv("LIBRARY_DB_NAME", "librarydb"),
			SSLMode:  getEnv("LIBRARY_DB_SSLMODE", "disable"),
		},
		App: AppConfig{
			Port: getEnv("APP_PORT", "8080"),
		},
	}

	return cfg
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

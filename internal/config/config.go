package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL    string
	Port           string
	AllowedOrigin  string
	MigrationsPath string
	CloudinaryCloudName string
	CloudinaryAPIKey string
	CloudinaryAPISecret string
}

func LoadConfig() *Config {
	_ = godotenv.Load()

	cfg := &Config{
		DatabaseURL:    		getEnv("DATABASE_URL"),
		Port:           		":" + getEnv("PORT"),
		MigrationsPath: 		getEnv("MIGRATIONS_PATH"),
		AllowedOrigin:  		getEnv("ALLOWED_ORIGIN"),
		CloudinaryCloudName: 	getEnv("CLOUDINARY_CLOUD_NAME"),
		CloudinaryAPIKey: 		getEnv("CLOUDINARY_API_KEY"),
		CloudinaryAPISecret: 	getEnv("CLOUDINARY_API_SECRET"),
	}

	return cfg
}

func getEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		panic(fmt.Sprintf("required environment variable %s is not set", key))
	}
	return v
}

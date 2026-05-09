package config

import (
	"os"
	"log"

	"github.com/joho/godotenv"
)

type Config struct {
	Port        string
	JWTSecret   string
	DBHost      string
	DBUser      string
	DBPassword  string
	DBName      string
	HLSBasePath string
	FFmpegBinary string
}

var AppConfig *Config

func Load() {
	_ = godotenv.Load()

	AppConfig = &Config{
		Port:         getEnv("PORT", "3000"),
		JWTSecret:    getEnv("JWT_SECRET", "your-secret-key"),
		DBHost:       getEnv("DB_HOST", "localhost"),
		DBUser:       getEnv("DB_USER", "root"),
		DBPassword:   getEnv("DB_PASSWORD", ""),
		DBName:       getEnv("DB_NAME", "iptv"),
		HLSBasePath:  getEnv("HLS_BASE_PATH", "/var/www/stream/channels"),
		FFmpegBinary: getEnv("FFMPEG_BINARY", "/usr/bin/ffmpeg"),
	}
	log.Println("Configuration loaded")
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return fallback
}
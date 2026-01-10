package config

import (
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

func init() {
	// Load .env file if it exists (ignore error if not found)
	_ = godotenv.Load()
}

type Config struct {
	Server   ServerConfig
	OCR      OCRConfig
	Detector DetectorConfig
	Database DatabaseConfig
	Redis    RedisConfig
	Admin    AdminConfig
}

type ServerConfig struct {
	Port         string
	ReadTimeout  int
	WriteTimeout int
}

type OCRConfig struct {
	Enabled  bool
	Language string
	DataPath string
}

type DetectorConfig struct {
	EnableKoreanPII bool
	EnableGlobalPII bool
	MinConfidence   float64
}

type DatabaseConfig struct {
	Host            string
	Port            int
	User            string
	Password        string
	Database        string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

type RedisConfig struct {
	Host     string
	Port     int
	Password string
	DB       int
	Enabled  bool
}

type AdminConfig struct {
	APIKey string
}

func DefaultConfig() *Config {
	return &Config{
		Server: ServerConfig{
			Port:         getEnv("SERVER_PORT", ":8080"),
			ReadTimeout:  getEnvInt("SERVER_READ_TIMEOUT", 30),
			WriteTimeout: getEnvInt("SERVER_WRITE_TIMEOUT", 30),
		},
		OCR: OCRConfig{
			Enabled:  getEnvBool("OCR_ENABLED", true),
			Language: getEnv("OCR_LANGUAGE", "kor+eng"),
			DataPath: getEnv("OCR_DATA_PATH", ""),
		},
		Detector: DetectorConfig{
			EnableKoreanPII: getEnvBool("DETECTOR_KOREAN_PII", true),
			EnableGlobalPII: getEnvBool("DETECTOR_GLOBAL_PII", true),
			MinConfidence:   getEnvFloat("DETECTOR_MIN_CONFIDENCE", 0.7),
		},
		Database: DatabaseConfig{
			Host:            getEnv("DB_HOST", "localhost"),
			Port:            getEnvInt("DB_PORT", 3306),
			User:            getEnv("DB_USER", "root"),
			Password:        getEnv("DB_PASSWORD", ""),
			Database:        getEnv("DB_NAME", "manty_dlp"),
			MaxOpenConns:    getEnvInt("DB_MAX_OPEN_CONNS", 25),
			MaxIdleConns:    getEnvInt("DB_MAX_IDLE_CONNS", 5),
			ConnMaxLifetime: time.Duration(getEnvInt("DB_CONN_MAX_LIFETIME", 5)) * time.Minute,
		},
		Redis: RedisConfig{
			Host:     getEnv("REDIS_HOST", "localhost"),
			Port:     getEnvInt("REDIS_PORT", 6379),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       getEnvInt("REDIS_DB", 0),
			Enabled:  getEnvBool("REDIS_ENABLED", true),
		},
		Admin: AdminConfig{
			APIKey: getEnv("ADMIN_API_KEY", "admin-secret-key"),
		},
	}
}

func getEnv(key, defaultVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return defaultVal
}

func getEnvInt(key string, defaultVal int) int {
	if val := os.Getenv(key); val != "" {
		if i, err := strconv.Atoi(val); err == nil {
			return i
		}
	}
	return defaultVal
}

func getEnvFloat(key string, defaultVal float64) float64 {
	if val := os.Getenv(key); val != "" {
		if f, err := strconv.ParseFloat(val, 64); err == nil {
			return f
		}
	}
	return defaultVal
}

func getEnvBool(key string, defaultVal bool) bool {
	if val := os.Getenv(key); val != "" {
		if b, err := strconv.ParseBool(val); err == nil {
			return b
		}
	}
	return defaultVal
}

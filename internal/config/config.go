package config

import (
	"log"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Environment       string
	ServerAddress     string
	DatabaseURL       string
	GLMAPIKey         string
	TikaServerURL     string
	MaxUploadSizeMB   int
	MaxRetrieveChunks int
	// 数据库连接池配置
	DBMaxConns        int
	DBMinConns        int
	DBMaxConnLifetime time.Duration
	DBMaxConnIdleTime time.Duration
	DBHealthCheckPeriod time.Duration
}

func Load() *Config {
	// 加载.env文件
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	maxUploadSize, _ := strconv.Atoi(getEnv("MAX_UPLOAD_SIZE_MB", "10"))
	maxChunks, _ := strconv.Atoi(getEnv("MAX_RETRIEVE_CHUNKS", "5"))
	
	// 数据库连接池配置
	dbMaxConns, _ := strconv.Atoi(getEnv("DB_MAX_CONNS", "10"))
	dbMinConns, _ := strconv.Atoi(getEnv("DB_MIN_CONNS", "2"))
	dbMaxConnLifetime, _ := time.ParseDuration(getEnv("DB_MAX_CONN_LIFETIME", "1h"))
	dbMaxConnIdleTime, _ := time.ParseDuration(getEnv("DB_MAX_CONN_IDLE_TIME", "30m"))
	dbHealthCheckPeriod, _ := time.ParseDuration(getEnv("DB_HEALTH_CHECK_PERIOD", "1m"))

	return &Config{
		Environment:       getEnv("ENVIRONMENT", "development"),
		ServerAddress:     getEnv("SERVER_ADDRESS", ":8080"),
		DatabaseURL:       getEnv("DATABASE_URL", "postgres://user:password@localhost:5432/knowledgebase"),
		GLMAPIKey:         getEnv("GLM_API_KEY", ""),
		TikaServerURL:     getEnv("TIKA_SERVER_URL", "http://localhost:9998"),
		MaxUploadSizeMB:   maxUploadSize,
		MaxRetrieveChunks: maxChunks,
		// 数据库连接池配置
		DBMaxConns:        dbMaxConns,
		DBMinConns:        dbMinConns,
		DBMaxConnLifetime: dbMaxConnLifetime,
		DBMaxConnIdleTime: dbMaxConnIdleTime,
		DBHealthCheckPeriod: dbHealthCheckPeriod,
	}
}

func SetupLogger(env string) *log.Logger {
	return log.New(os.Stdout, "KNOWLEDGE-BASE: ", log.LstdFlags|log.Lshortfile)
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

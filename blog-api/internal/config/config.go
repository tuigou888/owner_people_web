package config

import (
	"os"
	"time"
)

type Config struct {
	Port       string
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	RedisAddr  string
	JWTSecret  string
	JWTTTL     time.Duration
	AdminUser  string
	AdminPass  string

	MinioEndpoint      string // 容器内网地址 host:port
	MinioPublicBaseURL string // 浏览器可达的公开地址（带协议）
	MinioBucket        string
	MinioAccessKey     string
	MinioSecretKey     string

	MeiliHost      string
	MeiliMasterKey string
}

func get(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func Load() *Config {
	ttl, err := time.ParseDuration(get("JWT_TTL", "2h"))
	if err != nil {
		ttl = 2 * time.Hour
	}
	return &Config{
		Port:               get("APP_PORT", "8080"),
		DBHost:             get("DB_HOST", "127.0.0.1"),
		DBPort:             get("DB_PORT", "5432"),
		DBUser:             get("DB_USER", "blog"),
		DBPassword:         get("DB_PASSWORD", "blog123"),
		DBName:             get("DB_NAME", "blog"),
		RedisAddr:          get("REDIS_ADDR", "127.0.0.1:6379"),
		JWTSecret:          get("JWT_SECRET", "dev_secret_change_me"),
		JWTTTL:             ttl,
		AdminUser:          get("ADMIN_USER", "admin"),
		AdminPass:          get("ADMIN_PASSWORD", "admin123"),
		MinioEndpoint:      get("MINIO_ENDPOINT", "minio:9000"),
		MinioPublicBaseURL: get("MINIO_PUBLIC_BASE_URL", "http://localhost:9002"),
		MinioBucket:        get("MINIO_BUCKET", "blog"),
		MinioAccessKey:     get("MINIO_ACCESS_KEY", "blogadmin"),
		MinioSecretKey:     get("MINIO_SECRET_KEY", "blog123456"),
		MeiliHost:          get("MEILI_HOST", "http://127.0.0.1:7700"),
		MeiliMasterKey:     get("MEILI_MASTER_KEY", "dev_meili_master_key"),
	}
}

package config

import (
	"errors"
	"os"
	"time"

	"github.com/joho/godotenv"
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
	// 本地开发直接 go run：自动加载当前目录 .env；文件不存在或已注入环境变量时忽略
	_ = godotenv.Load()
	ttl, err := time.ParseDuration(get("JWT_TTL", "2h"))
	if err != nil {
		ttl = 2 * time.Hour
	}
	return &Config{
		Port:               get("APP_PORT", "8080"),
		DBHost:             get("DB_HOST", "127.0.0.1"),
		DBPort:             get("DB_PORT", "5432"),
		DBUser:             get("DB_USER", "blog"),
		DBPassword:         get("DB_PASSWORD", ""),
		DBName:             get("DB_NAME", "blog"),
		RedisAddr:          get("REDIS_ADDR", "127.0.0.1:6379"),
		JWTSecret:          get("JWT_SECRET", ""),
		JWTTTL:             ttl,
		AdminUser:          get("ADMIN_USER", "admin"),
		AdminPass:          get("ADMIN_PASSWORD", ""),
		MinioEndpoint:      get("MINIO_ENDPOINT", "minio:9000"),
		MinioPublicBaseURL: get("MINIO_PUBLIC_BASE_URL", "http://localhost:9002"),
		MinioBucket:        get("MINIO_BUCKET", "blog"),
		MinioAccessKey:     get("MINIO_ACCESS_KEY", ""),
		MinioSecretKey:     get("MINIO_SECRET_KEY", ""),
		MeiliHost:          get("MEILI_HOST", "http://127.0.0.1:7700"),
		MeiliMasterKey:     get("MEILI_MASTER_KEY", ""),
	}
}

// Validate 校验必须显式提供的敏感配置，避免用弱默认值启动
func (c *Config) Validate() error {
	if len(c.JWTSecret) < 16 {
		return errors.New("JWT_SECRET 未设置或不足 16 位，请用 openssl rand -hex 32 生成")
	}
	if len(c.AdminPass) < 8 {
		return errors.New("ADMIN_PASSWORD 未设置或不足 8 位")
	}
	if c.DBPassword == "" {
		return errors.New("DB_PASSWORD 未设置")
	}
	return nil
}

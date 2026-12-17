package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"blog-api/internal/config"
	"blog-api/internal/model"
	"blog-api/internal/repository"
	"blog-api/internal/router"
	"blog-api/internal/search"
	"blog-api/internal/service"
	"blog-api/internal/storage"
)

func main() {
	cfg := config.Load()
	if err := cfg.Validate(); err != nil {
		log.Fatalf("配置校验失败: %v", err)
	}

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable TimeZone=Asia/Shanghai",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName,
	)

	// 容器网络可能晚于进程就绪，重试连接数据库
	var db *gorm.DB
	for i := 0; i < 10; i++ {
		d, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
		if err == nil {
			db = d
			break
		}
		log.Printf("等待数据库就绪 (%d/10): %v", i+1, err)
		time.Sleep(3 * time.Second)
	}
	if db == nil {
		log.Fatal("数据库连接失败")
	}

	// 开发期用 AutoMigrate；生产环境建议改用 migrations/ 下的受控 SQL 迁移
	if err := db.AutoMigrate(
		&model.Post{}, &model.Tag{}, &model.Comment{}, &model.User{}, &model.ViewLog{},
		&model.ViewDaily{}, &model.SiteSetting{},
	); err != nil {
		log.Fatalf("数据库迁移失败: %v", err)
	}

	// 首次启动记录建站日期（老站点按最早业务时间推算，之后不再自动改动）
	if err := service.NewSettingsService(&repository.SettingRepository{DB: db}).EnsureStartedAt(); err != nil {
		log.Printf("初始化建站日期失败: %v", err)
	}

	rdb := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		log.Fatalf("Redis 连接失败: %v", err)
	}

	// MinIO 就绪较慢，重试初始化；失败不致命，仅图片上传接口返回 503
	var store *storage.Client
	for i := 0; i < 10; i++ {
		s, err := storage.New(cfg.MinioEndpoint, cfg.MinioPublicBaseURL, cfg.MinioBucket,
			cfg.MinioAccessKey, cfg.MinioSecretKey)
		if err == nil {
			store = s
			break
		}
		log.Printf("等待 MinIO 就绪 (%d/10): %v", i+1, err)
		time.Sleep(3 * time.Second)
	}
	if store == nil {
		log.Printf("警告：MinIO 未就绪，图片上传暂不可用，其余功能不受影响")
	}

	// Meilisearch 同样重试初始化；失败则搜索接口 503，发文不受影响
	var meili *search.Client
	for i := 0; i < 10; i++ {
		m, err := search.New(cfg.MeiliHost, cfg.MeiliMasterKey)
		if err == nil {
			meili = m
			break
		}
		log.Printf("等待 Meilisearch 就绪 (%d/10): %v", i+1, err)
		time.Sleep(3 * time.Second)
	}
	if meili == nil {
		log.Printf("警告：Meilisearch 未就绪，搜索接口返回 503，其余功能不受影响")
	} else if posts, err := (&repository.PostRepository{DB: db}).ListPublishedAll(); err == nil {
		// 存量文章回填索引（幂等，重复写入会按 id 覆盖）
		meili.IndexPosts(posts)
	}

	// 阅读计数：Redis 实时累加，后台每分钟落库（避免每次访问写数据库）
	statsSvc := service.NewStatsService(db, rdb)
	go statsSvc.StartFlusher(context.Background(), time.Minute)

	r := router.Setup(db, rdb, cfg, store, meili, statsSvc)
	log.Printf("blog-api 监听 :%s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}

package router

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"blog-api/internal/cache"
	"blog-api/internal/config"
	"blog-api/internal/handler"
	"blog-api/internal/middleware"
	"blog-api/internal/repository"
	"blog-api/internal/search"
	"blog-api/internal/service"
	"blog-api/internal/storage"
)

func Setup(db *gorm.DB, rdb *redis.Client, cfg *config.Config, store *storage.Client, meili *search.Client, stats *service.StatsService) *gin.Engine {
	r := gin.Default()
	r.Use(middleware.CORS())

	health := &handler.HealthHandler{DB: db, RDB: rdb}
	settingRepo := &repository.SettingRepository{DB: db}
	settingsSvc := service.NewSettingsService(settingRepo)
	settingsH := &handler.SettingsHandler{Svc: settingsSvc}

	post := &handler.PostHandler{
		Svc: &service.PostService{
			Repo:    &repository.PostRepository{DB: db},
			TagRepo: &repository.TagRepository{DB: db},
			Search:  meili,
			Cache:   cache.New(rdb, 5*time.Minute),
			Stats:   stats,
		},
	}
	auth := &handler.AuthHandler{Svc: &service.AuthService{Cfg: cfg}}
	upload := &handler.UploadHandler{Store: store}
	tag := &handler.TagHandler{Svc: post.Svc}

	commentSvc := &service.CommentService{
		Repo:     &repository.CommentRepository{DB: db},
		PostRepo: &repository.PostRepository{DB: db},
		Settings: settingsSvc,
	}
	comment := &handler.CommentHandler{Svc: commentSvc}
	searchH := &handler.SearchHandler{Client: meili}
	statsH := &handler.StatsHandler{Svc: stats}
	siteH := &handler.SiteHandler{Svc: service.NewSiteService(db)}

	r.GET("/healthz", health.Check)

	v1 := r.Group("/api/v1")
	v1.GET("/posts", post.List)
	v1.GET("/posts/:slug", post.GetBySlug)
	v1.GET("/posts/:slug/comments", comment.List)
	v1.GET("/search", searchH.Search)
	v1.GET("/site/overview", siteH.Overview)
	v1.GET("/site/settings", settingsH.Public)
	// 提交评论：每 IP 每分钟最多 1 条
	v1.POST("/posts/:slug/comments",
		middleware.RateLimit(rdb, "comment", 1, time.Minute), comment.Submit)
	v1.POST("/admin/login", auth.Login)

	admin := v1.Group("/admin", middleware.JWTAuth(cfg.JWTSecret))
	admin.POST("/posts", post.Create)
	admin.GET("/posts", post.AdminList)
	admin.GET("/posts/:id", post.AdminGet)
	admin.PUT("/posts/:id", post.Update)
	admin.PUT("/posts/:id/status", post.SetStatus)
	admin.DELETE("/posts/:id", post.Delete)
	// 回收站（列表路径避开 /posts/:id，避免 Gin 静态/通配路由冲突）
	admin.GET("/trash/posts", post.TrashList)
	admin.POST("/posts/:id/restore", post.Restore)
	admin.DELETE("/posts/:id/purge", post.Purge)
	admin.DELETE("/trash", post.PurgeAll)
	admin.POST("/upload/presign", upload.Presign)
	admin.GET("/uploads", upload.List)
	admin.DELETE("/uploads", upload.Delete)
	admin.GET("/tags", tag.AdminList)
	admin.POST("/tags", tag.Create)
	admin.DELETE("/tags/:id", tag.Delete)
	admin.GET("/comments", comment.AdminList)
	admin.GET("/comments/counts", comment.AdminCounts)
	admin.PUT("/comments/:id/status", comment.Review)
	admin.POST("/comments/batch/status", comment.BatchReview)
	admin.POST("/comments/batch/delete", comment.BatchDelete)
	admin.DELETE("/comments/:id", comment.Delete)
	admin.GET("/stats/overview", statsH.Overview)
	admin.GET("/settings", settingsH.AdminGet)
	admin.PUT("/settings", settingsH.AdminUpdate)

	return r
}

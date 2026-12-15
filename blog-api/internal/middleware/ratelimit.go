package middleware

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

// RateLimit 基于客户端 IP 的 Redis 计数窗口限流
// key 为业务前缀，limit 为窗口内允许的最大次数
func RateLimit(rdb *redis.Client, key string, limit int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		k := fmt.Sprintf("rl:%s:%s", key, c.ClientIP())
		ctx := c.Request.Context()
		n, err := rdb.Incr(ctx, k).Result()
		if err == nil {
			if n == 1 {
				rdb.Expire(ctx, k, window)
			}
			if n > int64(limit) {
				c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "操作太频繁，请稍后再试"})
				return
			}
		}
		c.Next()
	}
}

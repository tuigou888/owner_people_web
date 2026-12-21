package middleware

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

// Allow 基于 Redis 的计数窗口限流（非中间件版本）：记一次计数并返回是否放行。
// 供 handler 在业务校验通过后再消费配额，避免非法输入占用正常用户的额度。
// rdb 为 nil 或 Redis 异常时降级放行，不阻塞主流程。
func Allow(rdb *redis.Client, key string, limit int, window time.Duration, clientIP string) bool {
	if rdb == nil {
		return true
	}
	k := fmt.Sprintf("rl:%s:%s", key, clientIP)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	n, err := rdb.Incr(ctx, k).Result()
	if err != nil {
		return true
	}
	if n == 1 {
		rdb.Expire(ctx, k, window)
	}
	return n <= int64(limit)
}

// RateLimit 基于客户端 IP 的 Redis 计数窗口限流中间件（保留给不需要区分成功/失败的场景）
func RateLimit(rdb *redis.Client, key string, limit int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !Allow(rdb, key, limit, window, c.ClientIP()) {
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{"error": "操作太频繁，请稍后再试"})
			return
		}
		c.Next()
	}
}

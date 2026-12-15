package cache

import (
	"context"
	"encoding/json"
	"time"

	"github.com/redis/go-redis/v9"
)

// Cache 基于 Redis 的 JSON 读写封装；nil 安全，未启用时不报错只降级
type Cache struct {
	rdb *redis.Client
	ttl time.Duration
}

func New(rdb *redis.Client, ttl time.Duration) *Cache {
	return &Cache{rdb: rdb, ttl: ttl}
}

func (c *Cache) Get(ctx context.Context, key string, dst any) bool {
	if c == nil || c.rdb == nil {
		return false
	}
	b, err := c.rdb.Get(ctx, key).Bytes()
	if err != nil {
		return false
	}
	return json.Unmarshal(b, dst) == nil
}

func (c *Cache) Set(ctx context.Context, key string, v any) {
	if c == nil || c.rdb == nil {
		return
	}
	b, err := json.Marshal(v)
	if err != nil {
		return
	}
	c.rdb.Set(ctx, key, b, c.ttl)
}

func (c *Cache) Del(ctx context.Context, keys ...string) {
	if c == nil || c.rdb == nil || len(keys) == 0 {
		return
	}
	c.rdb.Del(ctx, keys...)
}

// BumpListVersion 列表缓存版本号自增：写操作后旧版本的 key 自然过期，无需扫描删除
func (c *Cache) BumpListVersion(ctx context.Context) {
	if c == nil || c.rdb == nil {
		return
	}
	c.rdb.Incr(ctx, "blog:listver")
}

func (c *Cache) ListVersion(ctx context.Context) int64 {
	if c == nil || c.rdb == nil {
		return 0
	}
	v, _ := c.rdb.Get(ctx, "blog:listver").Int64()
	return v
}

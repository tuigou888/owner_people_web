package service

import (
	"context"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"blog-api/internal/model"
)

const (
	viewsTotalPrefix = "stats:views:total:" // + postID → 累计阅读数
	dailyHashPrefix  = "stats:daily:"       // + 日期 → hash{postID: 当日阅读数}
	pvPrefix         = "stats:pv:"          // + 日期 → 当日总 PV
)

type StatsService struct {
	DB  *gorm.DB
	RDB *redis.Client
}

func NewStatsService(db *gorm.DB, rdb *redis.Client) *StatsService {
	return &StatsService{DB: db, RDB: rdb}
}

// TrackView 记录一次阅读。Redis 是实时计数器，PostgreSQL 由后台定时器落库，
// 避免每次页面访问都写数据库。
func (s *StatsService) TrackView(ctx context.Context, postID uint64, dbViews int64) int64 {
	if s == nil || s.RDB == nil {
		return dbViews + 1
	}
	key := viewsTotalPrefix + strconv.FormatUint(postID, 10)
	// 首次计数用数据库已有值播种，避免从 0 重新累计
	s.RDB.SetNX(ctx, key, dbViews, 0)

	day := time.Now().Format("2006-01-02")
	pipe := s.RDB.Pipeline()
	incr := pipe.Incr(ctx, key)
	pipe.Incr(ctx, pvPrefix+day)
	pipe.HIncrBy(ctx, dailyHashPrefix+day, strconv.FormatUint(postID, 10), 1)
	pipe.Expire(ctx, dailyHashPrefix+day, 8*24*time.Hour)
	if _, err := pipe.Exec(ctx); err != nil {
		log.Printf("阅读计数失败 post=%d: %v", postID, err)
		return dbViews + 1
	}
	return incr.Val()
}

// CurrentViews 读取实时阅读数（不计数），用于缓存命中时刷新展示值
func (s *StatsService) CurrentViews(ctx context.Context, postID uint64, fallback int64) int64 {
	if s == nil || s.RDB == nil {
		return fallback
	}
	v, err := s.RDB.Get(ctx, viewsTotalPrefix+strconv.FormatUint(postID, 10)).Int64()
	if err != nil {
		return fallback
	}
	return v
}

// StartFlusher 启动后台定时落库
func (s *StatsService) StartFlusher(ctx context.Context, interval time.Duration) {
	t := time.NewTicker(interval)
	defer t.Stop()
	s.Flush(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			s.Flush(ctx)
		}
	}
}

// Flush 把 Redis 计数落到 PostgreSQL：posts.views 累计值 + view_dailies 每日明细
func (s *StatsService) Flush(ctx context.Context) {
	if s == nil || s.RDB == nil || s.DB == nil {
		return
	}
	s.flushTotalViews(ctx)
	s.flushDaily(ctx)
}

func (s *StatsService) flushTotalViews(ctx context.Context) {
	var cursor uint64
	for {
		keys, next, err := s.RDB.Scan(ctx, cursor, viewsTotalPrefix+"*", 200).Result()
		if err != nil {
			log.Printf("扫描阅读计数失败: %v", err)
			return
		}
		for _, k := range keys {
			id, err := strconv.ParseUint(strings.TrimPrefix(k, viewsTotalPrefix), 10, 64)
			if err != nil {
				continue
			}
			v, err := s.RDB.Get(ctx, k).Int64()
			if err != nil {
				continue
			}
			// 只增不减，避免并发时回退
			if err := s.DB.Model(&model.Post{}).
				Where("id = ? AND views < ?", id, v).
				UpdateColumn("views", v).Error; err != nil {
				log.Printf("阅读数落库失败 post=%d: %v", id, err)
			}
		}
		cursor = next
		if cursor == 0 {
			return
		}
	}
}

func (s *StatsService) flushDaily(ctx context.Context) {
	now := time.Now()
	// 今天 + 昨天：跨零点时补刷前一天的尾数
	for _, day := range []string{now.Format("2006-01-02"), now.AddDate(0, 0, -1).Format("2006-01-02")} {
		m, err := s.RDB.HGetAll(ctx, dailyHashPrefix+day).Result()
		if err != nil || len(m) == 0 {
			continue
		}
		rows := make([]model.ViewDaily, 0, len(m))
		for pid, cnt := range m {
			id, err1 := strconv.ParseUint(pid, 10, 64)
			n, err2 := strconv.ParseInt(cnt, 10, 64)
			if err1 != nil || err2 != nil {
				continue
			}
			rows = append(rows, model.ViewDaily{Day: day, PostID: id, Count: n})
		}
		if err := s.DB.Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "day"}, {Name: "post_id"}},
			// Redis 重启后当日计数会从头开始，用 GREATEST 保证明细只增不减
			DoUpdates: clause.Assignments(map[string]any{
				"count": gorm.Expr("GREATEST(view_dailies.count, EXCLUDED.count)"),
			}),
		}).Create(&rows).Error; err != nil {
			log.Printf("每日阅读明细落库失败 %s: %v", day, err)
		}
	}
}

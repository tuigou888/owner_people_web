#!/bin/sh
# 博客数据备份：PostgreSQL 逻辑备份 + Redis RDB 快照 + MinIO 对象（可选）
# 脚本按镜像内可用命令自适应：postgres 镜像跑数据库备份，redis 镜像跑 RDB 备份，
# 都装在同一运行时也可一次跑完。保留最近 KEEP 天。
set -u
# 容器内可能是非 root 用户，固定掩码保证宿主机可读备份产物
umask 022

STAMP=$(date +%Y%m%d_%H%M%S)
DIR="${BACKUP_DIR:-/backups}"
KEEP="${BACKUP_KEEP:-7}"

log() { echo "[$(date '+%F %T')] $*"; }

mkdir -p "$DIR" || { log "无法创建备份目录 $DIR"; exit 1; }
log "开始备份 → $DIR"

# 1) PostgreSQL：逻辑备份 + gzip
if command -v pg_dump >/dev/null 2>&1; then
  if PGPASSWORD="${DB_PASSWORD:-}" pg_dump \
      -h "${DB_HOST:-postgres}" -p "${DB_PORT:-5432}" \
      -U "${DB_USER:-blog}" -d "${DB_NAME:-blog}" \
      --no-owner --no-privileges \
      | gzip > "$DIR/db_${STAMP}.sql.gz"; then
    log "数据库备份完成: db_${STAMP}.sql.gz ($(du -h "$DIR/db_${STAMP}.sql.gz" | cut -f1))"
  else
    log "错误：数据库备份失败"
    rm -f "$DIR/db_${STAMP}.sql.gz"
  fi
else
  log "跳过数据库备份（当前环境无 pg_dump）"
fi

# 2) Redis：BGSAVE 后拉取 RDB
if command -v redis-cli >/dev/null 2>&1; then
  RH="${REDIS_HOST:-redis}"
  RP="${REDIS_PORT:-6379}"
  redis-cli -h "$RH" -p "$RP" BGSAVE >/dev/null 2>&1
  ok=0
  for _ in 1 2 3 4 5; do
    if redis-cli -h "$RH" -p "$RP" --rdb "/tmp/redis_${STAMP}.rdb" >/dev/null 2>&1; then
      ok=1
      break
    fi
    sleep 2
  done
  if [ "$ok" = "1" ] && [ -f "/tmp/redis_${STAMP}.rdb" ]; then
    gzip -c "/tmp/redis_${STAMP}.rdb" > "$DIR/redis_${STAMP}.rdb.gz"
    rm -f "/tmp/redis_${STAMP}.rdb"
    log "Redis 备份完成: redis_${STAMP}.rdb.gz"
  else
    log "警告：Redis RDB 拉取失败"
  fi
else
  log "跳过 Redis 备份（当前环境无 redis-cli）"
fi

# 3) MinIO 图片：需要 mc 与已配置别名，未安装则跳过
if command -v mc >/dev/null 2>&1; then
  if mc mirror --overwrite --quiet local/blog "$DIR/minio_${STAMP}" >/dev/null 2>&1; then
    log "MinIO 图片已镜像: minio_${STAMP}/"
  else
    log "警告：MinIO 镜像失败（检查 mc alias local）"
  fi
else
  log "跳过 MinIO 图片（未安装 mc）"
fi

# 4) 清理过期备份
find "$DIR" -maxdepth 1 -name 'db_*.sql.gz' -mtime +"$KEEP" -delete 2>/dev/null
find "$DIR" -maxdepth 1 -name 'redis_*.rdb.gz' -mtime +"$KEEP" -delete 2>/dev/null
find "$DIR" -maxdepth 1 -type d -name 'minio_*' -mtime +"$KEEP" -exec rm -rf {} + 2>/dev/null

log "备份结束，当前文件："
ls -1 "$DIR" | tail -10

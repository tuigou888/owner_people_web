#!/usr/bin/env bash
#
# dev.sh —— 本地开发环境一键启动（对应 README「方式一：本地开发」，仅限开发环境）
#
# 用法:
#   ./dev.sh            一键启动（默认）：依赖容器 + API + 读者端 + 管理端
#                       - 已在运行的服务会自动探测并跳过
#                       - Ctrl+C 一次性停掉本脚本启动的所有进程
#   ./dev.sh stop       停掉最近一次 ./dev.sh 启动的所有服务
#   ./dev.sh check      只检查环境（依赖 / .env / 端口 / 容器），不启动任何服务
#   ./dev.sh status     查看各服务运行状态
#
# 注意:
#   - 请直接在终端里运行本脚本（不要 source），否则进程组清理不可靠
#   - stop 只停本脚本启动的进程；依赖容器（PG/Redis/Meili/MinIO）保持运行，
#     需要停止时用: cd blog-api && docker compose -f docker-compose.yml -f docker-compose.dev.yml down

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
API_DIR="$ROOT/blog-api"
WEB_DIR="$ROOT/blog-web"
ADMIN_DIR="$ROOT/blog-admin"

API_URL="http://127.0.0.1:8080"
# 端口可通过环境变量覆盖（如 3000 被其他项目占用时：WEB_PORT=3001 ./dev.sh）
WEB_PORT="${WEB_PORT:-3000}"
ADMIN_PORT="${ADMIN_PORT:-5173}"
WEB_URL="http://localhost:${WEB_PORT}"
ADMIN_URL="http://localhost:${ADMIN_PORT}"

PIDFILE="${TMPDIR:-/tmp}/blog-dev-$(printf '%s' "$ROOT" | md5sum | cut -c1-8).pid"

# ---------- 输出 ----------
if [ -t 1 ] && [ -z "${NO_COLOR:-}" ]; then
  C_INFO=$'\033[36m'; C_OK=$'\033[32m'; C_WARN=$'\033[33m'; C_ERR=$'\033[31m'; C_DIM=$'\033[2m'; C_OFF=$'\033[0m'
else
  C_INFO=''; C_OK=''; C_WARN=''; C_ERR=''; C_DIM=''; C_OFF=''
fi
info() { printf '%s[dev]%s %s\n'  "$C_INFO" "$C_OFF" "$*"; }
ok()   { printf '%s[ ok ]%s %s\n' "$C_OK"   "$C_OFF" "$*"; }
warn() { printf '%s[warn]%s %s\n' "$C_WARN" "$C_OFF" "$*" >&2; }
die()  { printf '%s[fail]%s %s\n' "$C_ERR"  "$C_OFF" "$*" >&2; exit 1; }

# ---------- 工具函数 ----------
compose() { (cd "$API_DIR" && docker compose -f docker-compose.yml -f docker-compose.dev.yml "$@"); }

http_ok()    { curl -fsS -m 3 -o /dev/null "$1" >/dev/null 2>&1; }
# 按服务身份探测（而非仅看端口是否有响应），避免把占用端口的其他项目误判为本项目服务
api_up()     { curl -fsS -m 3 "$API_URL/healthz" 2>/dev/null | grep -q '"postgres":"ok"'; }
web_up()     { curl -fsS -m 3 "$WEB_URL/" 2>/dev/null | grep -q 'id="__nuxt"'; }
admin_up()   { curl -fsS -m 3 "$ADMIN_URL/" 2>/dev/null | grep -q '<title>博客管理端'; }
port_busy()  { (exec 3<>"/dev/tcp/127.0.0.1/$1") 2>/dev/null; }
my_pgid()    { ps -o pgid= -p "$$" | tr -d '[:space:]'; }

# 进程存在且不是僵尸（僵尸 = 子进程已退出但还没被回收）
proc_alive() {
  local st
  st="$(ps -o stat= -p "$1" 2>/dev/null | tr -d '[:space:]')" || return 1
  [ -n "$st" ] && [ "${st#Z}" = "$st" ]
}

# wait_for <最大秒数> <命令...>：每秒重试，超时返回 1
wait_for() {
  local max="$1"; shift
  local i=1
  until "$@" >/dev/null 2>&1; do
    [ "$i" -ge "$max" ] && return 1
    sleep 1
    i=$((i + 1))
  done
}

# ---------- 启动状态 ----------
TAGS=()
CHILD_PIDS=()
STARTED=0

cleanup() {
  trap - INT TERM EXIT
  rm -f "$PIDFILE"
  [ "$STARTED" -gt 0 ] || return 0
  printf '\n'
  info "正在停止本脚本启动的服务..."
  local pgid; pgid="$(my_pgid)"
  if [ "$pgid" = "$$" ]; then
    # 自身是进程组长：整组发送 SIGTERM，覆盖 go run 编译产物、npm 子节点等孙进程
    kill -TERM 0 2>/dev/null || true
  else
    # 兜底：脚本不在独立进程组里（例如被其他脚本调起），只能清理直接子进程
    warn "脚本未运行在独立进程组，仅停止直接子进程，可能有残留"
    local pid
    if [ "${#CHILD_PIDS[@]}" -gt 0 ]; then
      for pid in "${CHILD_PIDS[@]}"; do kill -TERM "$pid" 2>/dev/null || true; done
    fi
  fi
  wait 2>/dev/null || true
}

# launch <标签> <颜色> <工作目录> <命令...>：后台启动，日志加彩色前缀
launch() {
  local tag="$1" color="$2" dir="$3"; shift 3
  info "启动 ${tag}: ${color}$*${C_OFF} ${C_DIM}(目录: ${dir#"$ROOT"/})${C_OFF}"
  ( cd "$dir" && exec "$@" ) 2>&1 | awk -v p="${color}[${tag}]${C_OFF} " '{ print p $0; fflush() }' &
  TAGS+=("$tag")
  CHILD_PIDS+=("$!")
  STARTED=$((STARTED + 1))
}

# ---------- 启动流程 ----------
preflight() {
  command -v docker >/dev/null 2>&1 || die "未找到 docker"
  docker info >/dev/null 2>&1        || die "Docker 守护进程未运行，请先启动 Docker"
  command -v go   >/dev/null 2>&1    || die "未找到 go"
  command -v node >/dev/null 2>&1    || die "未找到 node"
  command -v npm  >/dev/null 2>&1    || die "未找到 npm"
  command -v curl >/dev/null 2>&1    || die "未找到 curl"

  if [ ! -f "$API_DIR/.env" ]; then
    cp "$API_DIR/.env.example" "$API_DIR/.env"
    warn "已从 .env.example 生成 blog-api/.env"
    die "请编辑 blog-api/.env 填入各项密钥（openssl rand -hex 32 生成）后重新运行 ./dev.sh"
  fi

  local d
  for d in "$WEB_DIR" "$ADMIN_DIR"; do
    if [ ! -d "$d/node_modules" ]; then
      info "未安装前端依赖，在 ${d#"$ROOT"/} 执行 npm install（首次可能较慢）"
      (cd "$d" && npm install) || die "npm install 失败: $d"
    fi
  done
}

start_infra() {
  info "启动依赖容器（postgres / redis / meilisearch / minio）..."
  compose up -d postgres redis meilisearch minio >/dev/null \
    || die "依赖容器启动失败，详见上方 docker compose 输出"

  if ! wait_for 90 compose exec -T postgres pg_isready -U blog -d blog -q; then
    die "PostgreSQL 90 秒内未就绪，查看: docker compose -f docker-compose.yml -f docker-compose.dev.yml logs postgres"
  fi
  if ! wait_for 30 compose exec -T redis redis-cli ping; then
    die "Redis 30 秒内未就绪"
  fi
  if ! wait_for 30 curl -fsS -m 3 http://127.0.0.1:7700/health; then
    die "Meilisearch 30 秒内未就绪"
  fi
  if ! wait_for 30 curl -fsS -m 3 http://127.0.0.1:9002/minio/health/live; then
    die "MinIO 30 秒内未就绪"
  fi
  ok "依赖容器全部就绪"
}

start_services() {
  # API
  if api_up; then
    ok "API 已在运行（${API_URL}），跳过"
  elif port_busy 8080; then
    die "端口 8080 被占用且健康检查无响应，请先释放（lsof -i :8080）再重试"
  else
    launch api "$C_INFO" "$API_DIR" go run ./cmd/server
    if wait_for 120 curl -fsS -m 3 "$API_URL/healthz"; then
      ok "API 就绪: $API_URL"
    else
      warn "API 120 秒内未通过健康检查，请查看上方 [api] 日志"
    fi
  fi

  # 读者端
  if web_up; then
    ok "读者端已在运行（$WEB_URL），跳过"
  elif port_busy "$WEB_PORT"; then
    die "端口 ${WEB_PORT} 被其他服务占用（不是本博客读者端）；可指定空闲端口启动：WEB_PORT=3001 ./dev.sh"
  else
    launch web "$C_OK" "$WEB_DIR" npm run dev -- --port "$WEB_PORT"
  fi

  # 管理端（VITE_SITE_URL 让「查看站点」指向实际读者端地址）
  if admin_up; then
    ok "管理端已在运行（$ADMIN_URL），跳过"
  elif port_busy "$ADMIN_PORT"; then
    die "端口 ${ADMIN_PORT} 被其他服务占用（不是本项目管理端）；可指定空闲端口启动：ADMIN_PORT=5174 ./dev.sh"
  else
    launch admin "$C_WARN" "$ADMIN_DIR" env VITE_SITE_URL="$WEB_URL" npm run dev -- --port "$ADMIN_PORT"
  fi
}

summary() {
  printf '\n'
  info "访问地址："
  printf '  读者端      %s\n' "$WEB_URL"
  printf '  管理端      %s\n' "$ADMIN_URL"
  printf '  API         %s/healthz\n' "$API_URL"
  printf '  MinIO 控制台  http://localhost:9001\n'
  printf '  Meilisearch   http://localhost:7700\n'
  printf '\n'
  if [ "$STARTED" -gt 0 ]; then
    info "按 Ctrl+C 停止本脚本启动的所有服务（依赖容器保持运行）"
  else
    info "所有服务均已在运行，本脚本无需保持；停止请手动处理对应进程"
  fi
}

# 监控：任一服务退出（崩溃 / 被单独杀掉）则整体停止，避免半死不活的状态
monitor() {
  while :; do
    local i=0
    while [ "$i" -lt "${#CHILD_PIDS[@]}" ]; do
      if ! proc_alive "${CHILD_PIDS[$i]}"; then
        warn "[${TAGS[$i]}] 已退出，正在停止其余服务"
        return 1
      fi
      i=$((i + 1))
    done
    sleep 1
  done
}

# ---------- 子命令 ----------
cmd_stop() {
  if [ ! -f "$PIDFILE" ]; then
    info "没有发现运行中的 dev.sh 记录，无需停止"
    return 0
  fi
  local pid; pid="$(cat "$PIDFILE" 2>/dev/null || true)"
  if [ -n "$pid" ] && kill -0 "$pid" 2>/dev/null; then
    local pgid; pgid="$(ps -o pgid= -p "$pid" 2>/dev/null | tr -d '[:space:]')"
    if [ "$pgid" = "$pid" ]; then
      if kill -TERM -- "-$pgid" 2>/dev/null; then
        ok "已停止（进程组 $pgid）"
      else
        warn "停止失败，可手动执行: kill -- -$pgid"
      fi
    else
      kill -TERM "$pid" 2>/dev/null && ok "已停止 dev.sh 主进程（pid $pid）"
      warn "其启动的服务可能仍在运行，请手动检查"
    fi
  else
    info "dev.sh 进程（pid ${pid:-未知}）已不存在"
  fi
  rm -f "$PIDFILE"
}

cmd_check() {
  local fail=0

  if command -v docker >/dev/null 2>&1; then
    ok "docker: $(command -v docker)"
  else
    warn "未安装 docker"; fail=1
  fi
  if docker info >/dev/null 2>&1; then
    ok "Docker 守护进程运行中"
  else
    warn "Docker 守护进程未运行"; fail=1
  fi
  command -v go   >/dev/null 2>&1 && ok "go:   $(go version 2>/dev/null | awk '{print $3}')" || { warn "未安装 go";   fail=1; }
  command -v node >/dev/null 2>&1 && ok "node: $(node -v 2>/dev/null)"                       || { warn "未安装 node"; fail=1; }
  command -v npm  >/dev/null 2>&1 && ok "npm:  $(npm -v 2>/dev/null)"                        || { warn "未安装 npm";  fail=1; }

  if [ -f "$API_DIR/.env" ]; then
    ok "blog-api/.env 存在"
  else
    warn "blog-api/.env 缺失（cp .env.example .env 并填写）"; fail=1
  fi
  [ -d "$WEB_DIR/node_modules" ]   && ok "blog-web 依赖已安装"   || warn "blog-web 依赖未安装（启动时会自动 npm install）"
  [ -d "$ADMIN_DIR/node_modules" ] && ok "blog-admin 依赖已安装" || warn "blog-admin 依赖未安装（启动时会自动 npm install）"

  if api_up; then
    ok "API 正在运行: $API_URL"
  elif port_busy 8080; then
    warn "端口 8080 被占用（但健康检查无响应或不是本项目 API）"
  else
    info "API 未启动（端口 8080 空闲）"
  fi
  if web_up; then
    ok "读者端正在运行: $WEB_URL"
  elif port_busy "$WEB_PORT"; then
    warn "端口 ${WEB_PORT} 被其他服务占用（不是本博客读者端），可用 WEB_PORT=3001 ./dev.sh 指定端口"
  else
    info "读者端未启动"
  fi
  if admin_up; then
    ok "管理端正在运行: $ADMIN_URL"
  elif port_busy "$ADMIN_PORT"; then
    warn "端口 ${ADMIN_PORT} 被其他服务占用（不是本项目管理端），可用 ADMIN_PORT=5174 ./dev.sh 指定端口"
  else
    info "管理端未启动"
  fi

  info "依赖容器状态："
  compose ps postgres redis meilisearch minio 2>/dev/null | sed 's/^/  /' || warn "无法读取容器状态"

  printf '\n'
  if [ "$fail" -eq 0 ]; then
    ok "环境检查通过，可直接运行 ./dev.sh 一键启动"
  else
    warn "发现问题，请先修复再运行 ./dev.sh"
    return 1
  fi
}

cmd_status() {
  if api_up; then ok "API    运行中  $API_URL"; else info "API    未运行"; fi
  if web_up; then ok "读者端 运行中  $WEB_URL"
  elif port_busy "$WEB_PORT"; then info "读者端 未运行（端口 ${WEB_PORT} 被其他服务占用）"
  else info "读者端 未运行"; fi
  if admin_up; then ok "管理端 运行中  $ADMIN_URL"
  elif port_busy "$ADMIN_PORT"; then info "管理端 未运行（端口 ${ADMIN_PORT} 被其他服务占用）"
  else info "管理端 未运行"; fi
  info "依赖容器："
  compose ps postgres redis meilisearch minio 2>/dev/null | sed 's/^/  /' || true
}

usage() {
  cat <<'EOF'
用法: ./dev.sh [命令]

命令:
  start    一键启动开发环境（默认命令）：依赖容器 + API + 读者端 + 管理端
  stop     停止最近一次 ./dev.sh 启动的所有服务
           （要一键停止全部开发进程、包括手动启动的，用 ./stop.sh）
  check    检查环境（依赖 / .env / 端口 / 容器），不启动任何服务
  status   查看各服务运行状态
  help     显示本帮助

已在运行的服务会自动跳过；Ctrl+C 停止本脚本启动的全部进程。
端口被其他项目占用时可指定空闲端口：WEB_PORT=3001 ./dev.sh 或 ADMIN_PORT=5174 ./dev.sh
详见 README.md「快速启动」。
EOF
}

# ---------- 入口 ----------
case "${1:-start}" in
  start)
    if [ -f "$PIDFILE" ]; then
      oldpid="$(cat "$PIDFILE" 2>/dev/null || true)"
      if [ -n "$oldpid" ] && kill -0 "$oldpid" 2>/dev/null; then
        die "dev.sh 已在运行（pid $oldpid）。请先 ./dev.sh stop，或到那个终端按 Ctrl+C"
      fi
      rm -f "$PIDFILE"
    fi
    preflight
    echo "$$" > "$PIDFILE" 2>/dev/null \
      || warn "无法写入 pidfile（$PIDFILE），./dev.sh stop 将不可用"
    trap cleanup EXIT INT TERM
    start_infra
    start_services
    summary
    monitor
    ;;
  stop)   cmd_stop ;;
  check)  cmd_check ;;
  status) cmd_status ;;
  help|-h|--help) usage ;;
  *) warn "未知命令: $1"; usage; exit 1 ;;
esac
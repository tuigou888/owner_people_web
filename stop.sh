#!/usr/bin/env bash
#
# stop.sh —— 一键停止本项目全部开发进程（仅限开发环境）
#
# 用法:
#   ./stop.sh               停止所有开发进程（包括手动启动的）
#   ./stop.sh --dry-run     只列出将被停止的进程，不真正停止 (-n)
#   ./stop.sh --with-infra  连依赖容器 PG/Redis/Meili/MinIO 一起停 (-i，数据卷保留)
#   ./stop.sh --help        显示帮助
#
# 停止范围：blog-api / blog-web / blog-admin 三个子目录下、
# 命令行符合开发特征的进程（go run / server.run / nuxt / nitro / vite /
# esbuild / npm / node 等）。不会碰你的终端 shell、编辑器或其他目录的进程。
# 依赖容器默认不停（保持下次秒启动），需要时加 --with-infra。

set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
API_DIR="$ROOT/blog-api"
WEB_DIR="$ROOT/blog-web"
ADMIN_DIR="$ROOT/blog-admin"
PIDFILE="${TMPDIR:-/tmp}/blog-dev-$(printf '%s' "$ROOT" | md5sum | cut -c1-8).pid"

WITH_INFRA=0
DRY_RUN=0
for arg in "$@"; do
  case "$arg" in
    -i|--with-infra) WITH_INFRA=1 ;;
    -n|--dry-run)    DRY_RUN=1 ;;
    -h|--help)
      cat <<'EOF'
用法: ./stop.sh [选项]

选项:
  (无参数)          停止所有开发进程（包括手动启动的）
  -n, --dry-run     只列出将被停止的进程，不真正停止
  -i, --with-infra  连依赖容器一起停（PG/Redis/Meili/MinIO，数据卷保留）
  -h, --help        显示本帮助

停止范围：blog-api / blog-web / blog-admin 目录下、命令行符合开发特征
（go run / server.run / nuxt / vite / npm / esbuild 等）的进程；
不会碰终端 shell 与其他目录的进程。
EOF
      exit 0 ;;
    *) printf '未知参数: %s（用 --help 查看用法）\n' "$arg" >&2; exit 1 ;;
  esac
done

# ---------- 输出 ----------
if [ -t 1 ] && [ -z "${NO_COLOR:-}" ]; then
  C_INFO=$'\033[36m'; C_OK=$'\033[32m'; C_WARN=$'\033[33m'; C_OFF=$'\033[0m'
else
  C_INFO=''; C_OK=''; C_WARN=''; C_OFF=''
fi
info() { printf '%s[dev]%s %s\n'  "$C_INFO" "$C_OFF" "$*"; }
ok()   { printf '%s[ ok ]%s %s\n' "$C_OK"   "$C_OFF" "$*"; }
warn() { printf '%s[warn]%s %s\n' "$C_WARN" "$C_OFF" "$*" >&2; }

# 进程存在且不是僵尸（僵尸 = 已退出还没被回收，视作已停止）
proc_alive() {
  local st
  st="$(ps -o stat= -p "$1" 2>/dev/null | tr -d '[:space:]')" || return 1
  [ -n "$st" ] && [ "${st#Z}" = "$st" ]
}

trunc() {
  local s="$1"
  if [ "${#s}" -gt 96 ]; then s="${s:0:96}..."; fi
  printf '%s' "$s"
}

# 输出每个匹配进程: pid<TAB>目录标签<TAB>命令行
scan_targets() {
  local pdir pid cwd cmd dirtag pat
  for pdir in /proc/[0-9]*/; do
    pdir="${pdir%/}"
    pid="${pdir#/proc/}"
    case "$pid" in ''|*[!0-9]*) continue ;; esac
    [ "$pid" = "$$" ] && continue
    [ "$pid" = "$PPID" ] && continue

    cwd="$(readlink "$pdir/cwd" 2>/dev/null)" || continue
    cmd="$(tr '\0' ' ' < "$pdir/cmdline" 2>/dev/null)" || continue
    cmd="${cmd% }"
    [ -n "$cmd" ] || continue

    # 排除无参数的 shell（你的交互式终端）与登录 shell
    if [[ "$cmd" != *" "* ]]; then
      case "${cmd##*/}" in
        bash|sh|zsh|fish|dash|ksh|csh|tcsh) continue ;;
      esac
    fi
    case "$cmd" in
      -bash|-zsh|-sh|-fish|-dash|-ksh|-csh|-tcsh) continue ;;
    esac

    # 只认三个开发子目录（含其子目录，如 node_modules/.vite、.nuxt）
    case "$cwd" in
      "$API_DIR"|"$API_DIR"/*)
        dirtag="api"
        pat='go run|go-build|server\.run|cmd/server|(^|/)(air|dlv)([ /]|$)'
        ;;
      "$WEB_DIR"|"$WEB_DIR"/*)
        dirtag="web"
        pat='nuxt|nitro|vite|esbuild|(^|/)(npm|npx|node)([ /]|$)'
        ;;
      "$ADMIN_DIR"|"$ADMIN_DIR"/*)
        dirtag="admin"
        pat='vite|esbuild|nuxt|nitro|(^|/)(npm|npx|node)([ /]|$)'
        ;;
      *) continue ;;
    esac

    [[ "$cmd" =~ $pat ]] || continue
    printf '%s\t%s\t%s\n' "$pid" "$dirtag" "$cmd"
  done
}

main() {
  local -a PIDS=() TAGS=() DESCS=()
  local devsh_pid="" devsh_pgid=""
  local i t alive pid tag cmd

  # 1) pidfile 里记录的 dev.sh 实例（如有）
  if [ -f "$PIDFILE" ]; then
    local dpid
    dpid="$(cat "$PIDFILE" 2>/dev/null || true)"
    if [ -n "$dpid" ] && kill -0 "$dpid" 2>/dev/null; then
      devsh_pid="$dpid"
      devsh_pgid="$(ps -o pgid= -p "$dpid" 2>/dev/null | tr -d '[:space:]')"
      info "发现运行中的 dev.sh（pid $devsh_pid）"
    fi
  fi

  # 2) dry-run：只列出不执行
  if [ "$DRY_RUN" -eq 1 ]; then
    while IFS=$'\t' read -r pid tag cmd; do
      [ -n "$pid" ] || continue
      PIDS+=("$pid"); TAGS+=("$tag"); DESCS+=("[$tag] pid=$pid  $(trunc "$cmd")")
    done < <(scan_targets)
    if [ -z "$devsh_pid" ] && [ "${#PIDS[@]}" -eq 0 ]; then
      ok "没有发现需要停止的开发进程"
      return 0
    fi
    info "以下目标将被停止（dry-run，未真正执行）："
    if [ -n "$devsh_pid" ]; then
      printf '  [dev.sh] pid=%s（整个进程组 -%s）\n' "$devsh_pid" "$devsh_pgid"
    fi
    for i in "${!PIDS[@]}"; do
      printf '  %s\n' "${DESCS[$i]}"
    done
    return 0
  fi

  # 3) 先停 dev.sh 的进程组（连带其全部子进程）
  if [ -n "$devsh_pid" ]; then
    if [ -n "$devsh_pgid" ] && kill -TERM -- "-$devsh_pgid" 2>/dev/null; then
      ok "已停止 dev.sh 进程组（-$devsh_pgid）"
    else
      kill -TERM "$devsh_pid" 2>/dev/null || true
      warn "dev.sh 进程组未停掉，转为逐个处理"
    fi
    sleep 1
  fi

  # 4) 扫描并停止其余进程（手动启动的、dev.sh 漏掉的）
  while IFS=$'\t' read -r pid tag cmd; do
    [ -n "$pid" ] || continue
    PIDS+=("$pid"); TAGS+=("$tag"); DESCS+=("[$tag] pid=$pid  $(trunc "$cmd")")
  done < <(scan_targets)

  for i in "${!PIDS[@]}"; do
    info "停止 ${DESCS[$i]}"
    kill -TERM "${PIDS[$i]}" 2>/dev/null || true
  done

  # 5) 最多等 5 秒优雅退出，未退出的强杀
  t=1
  while [ "$t" -le 5 ]; do
    alive=0
    for i in "${!PIDS[@]}"; do
      if proc_alive "${PIDS[$i]}"; then alive=1; fi
    done
    if [ "$alive" -eq 0 ]; then break; fi
    sleep 1
    t=$((t + 1))
  done
  for i in "${!PIDS[@]}"; do
    if proc_alive "${PIDS[$i]}"; then
      warn "[${TAGS[$i]}] pid=${PIDS[$i]} 5 秒未退出，强制结束"
      kill -9 "${PIDS[$i]}" 2>/dev/null || true
    fi
  done

  rm -f "$PIDFILE"

  # 6) 可选：停依赖容器（数据卷保留，不丢数据）
  if [ "$WITH_INFRA" -eq 1 ]; then
    info "停止依赖容器（数据卷保留）..."
    if (cd "$API_DIR" && docker compose -f docker-compose.yml -f docker-compose.dev.yml down postgres redis meilisearch minio); then
      ok "依赖容器已停止"
    else
      warn "依赖容器停止失败"
    fi
  fi

  if [ -n "$devsh_pid" ] || [ "${#PIDS[@]}" -gt 0 ]; then
    ok "完成：所有开发进程已停止"
  else
    ok "没有发现需要停止的开发进程"
  fi
}

main "$@"
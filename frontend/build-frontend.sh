#!/usr/bin/env bash
# Vue 前端构建/部署脚本（与 Go 后端 build.sh 分离）
# 用法：
#   ./build-frontend.sh              # 安装依赖 + 构建 + 发布（默认）
#   ./build-frontend.sh build        # 仅 npm run build → frontend/dist
#   ./build-frontend.sh deploy       # 将 dist 同步到 WEB_ROOT（需 root）
#   ./build-frontend.sh install      # npm ci / npm install
#
# 环境变量：
#   WEB_ROOT=/var/www/rbac           静态站点目录，默认 /var/www/rbac
#   NGINX_RELOAD=1                   deploy 后执行 nginx -s reload（默认 0）

set -euo pipefail

ROOT="$(cd "$(dirname "$0")" && pwd)"
FRONTEND_DIR="$ROOT/frontend"
DIST_DIR="$FRONTEND_DIR/dist"
WEB_ROOT="${WEB_ROOT:-/var/www/rbac}"
NGINX_RELOAD="${NGINX_RELOAD:-0}"

log()  { printf '==> %s\n' "$*"; }
die()  { printf 'ERROR: %s\n' "$*" >&2; exit 1; }
need() { command -v "$1" >/dev/null 2>&1 || die "缺少命令: $1"; }

print_env() {
  cat <<EOF
============================================
  FRONTEND_DIR  $FRONTEND_DIR
  DIST_DIR      $DIST_DIR
  WEB_ROOT      $WEB_ROOT
  NGINX_RELOAD  $NGINX_RELOAD
  CMD           ${1:-all}
============================================
EOF
}

require_root() {
  if [[ "$(id -u)" -ne 0 ]]; then
    die "部署需要 root，请使用: sudo WEB_ROOT=$WEB_ROOT $0 $*"
  fi
}

npm_install() {
  need npm
  [[ -d "$FRONTEND_DIR" ]] || die "找不到前端目录: $FRONTEND_DIR"
  log "安装前端依赖 ..."
  (
    cd "$FRONTEND_DIR"
    if [[ -f package-lock.json ]]; then
      npm ci
    else
      npm install
    fi
  )
}

build_web() {
  need npm
  [[ -d "$FRONTEND_DIR" ]] || die "找不到前端目录: $FRONTEND_DIR"
  if [[ ! -d "$FRONTEND_DIR/node_modules" ]]; then
    npm_install
  fi
  log "构建前端 ..."
  (
    cd "$FRONTEND_DIR"
    npm run build
  )
  [[ -d "$DIST_DIR" ]] || die "构建失败: $DIST_DIR 不存在"
  log "构建完成: $DIST_DIR ($(du -sh "$DIST_DIR" | awk '{print $1}'))"
}

deploy_web() {
  [[ -d "$DIST_DIR" ]] || die "请先执行 build，找不到 $DIST_DIR"
  log "发布静态资源 -> $WEB_ROOT ..."
  mkdir -p "$WEB_ROOT"
  # 先同步到临时目录再切换，减少半发布窗口
  local tmp="${WEB_ROOT}.new.$$"
  rm -rf "$tmp"
  mkdir -p "$tmp"
  cp -a "$DIST_DIR"/. "$tmp"/
  # 保留旧目录备份一次
  if [[ -d "$WEB_ROOT" ]] && [[ "$(ls -A "$WEB_ROOT" 2>/dev/null || true)" ]]; then
    rm -rf "${WEB_ROOT}.bak"
    mv "$WEB_ROOT" "${WEB_ROOT}.bak"
  else
    rm -rf "$WEB_ROOT"
  fi
  mv "$tmp" "$WEB_ROOT"
  log "已发布到 $WEB_ROOT"

  if [[ "$NGINX_RELOAD" == "1" ]]; then
    if command -v nginx >/dev/null 2>&1; then
      log "reload nginx ..."
      nginx -t && nginx -s reload
    else
      log "跳过 nginx reload（未安装 nginx）"
    fi
  fi
}

usage() {
  cat <<EOF
用法: $0 [install|build|deploy|all]

  install   npm ci / npm install
  build     仅构建到 $DIST_DIR
  deploy    同步到 $WEB_ROOT（需 root）
  all       依赖 + 构建 + 发布（默认）

环境变量:
  WEB_ROOT=$WEB_ROOT
  NGINX_RELOAD=$NGINX_RELOAD   # 设为 1 时 deploy 后 reload nginx
EOF
}

main() {
  local cmd="${1:-all}"
  case "$cmd" in
    install)
      print_env install
      npm_install
      ;;
    build)
      print_env build
      build_web
      ;;
    deploy)
      print_env deploy
      [[ -d "$DIST_DIR" ]] || build_web
      require_root deploy
      deploy_web
      ;;
    all|"")
      print_env all
      build_web
      require_root all
      deploy_web
      log "完成。静态目录: $WEB_ROOT"
      ;;
    -h|--help|help)
      usage
      ;;
    *)
      usage
      die "未知命令: $cmd"
      ;;
  esac
}

main "$@"

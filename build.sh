#!/usr/bin/env bash
# Go 后端构建/部署（Ubuntu systemd）
# Vue 前端请用：./build-frontend.sh
#
# 用法：
#   ./build.sh              # 编译 + 安装 + 重启服务（默认）
#   ./build.sh build        # 仅编译到 ./dist
#   ./build.sh deploy       # 安装到 RELEASE_DIR 并配置 systemd
#   ./build.sh restart|stop|status|logs
#
# 环境变量：
#   ENV=production|test     配置目录，默认 production
#   RELEASE_DIR=/var/local/rbac

set -euo pipefail

APP_NAME="rbac"
ENV="${ENV:-production}"
ROOT="$(cd "$(dirname "$0")" && pwd)"
APP_DIR="$ROOT/app"
DIST_DIR="$ROOT/dist"
RELEASE_DIR="${RELEASE_DIR:-/var/local/rbac}"
SERVICE_NAME="rbac"
SERVICE_SRC="$ROOT/rbac.service"
SERVICE_DST="/etc/systemd/system/${SERVICE_NAME}.service"
BIN_OUT="$DIST_DIR/$APP_NAME"

log()  { printf '==> %s\n' "$*"; }
die()  { printf 'ERROR: %s\n' "$*" >&2; exit 1; }
need() { command -v "$1" >/dev/null 2>&1 || die "缺少命令: $1"; }

print_env() {
  cat <<EOF
============================================
  APP_NAME      $APP_NAME
  ENV           $ENV
  ROOT          $ROOT
  DIST_DIR      $DIST_DIR
  RELEASE_DIR   $RELEASE_DIR
  SERVICE       $SERVICE_NAME
  CMD           ${1:-all}
============================================
EOF
}

require_root() {
  if [[ "$(id -u)" -ne 0 ]]; then
    die "部署/管理 systemd 需要 root，请使用: sudo $0 $*"
  fi
}

build_bin() {
  need go
  log "编译 $APP_NAME ..."
  mkdir -p "$DIST_DIR"
  (
    cd "$ROOT"
    go mod tidy
    CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o "$BIN_OUT" ./app
  )
  [[ -x "$BIN_OUT" ]] || die "编译失败: $BIN_OUT 不存在"
  log "编译完成: $BIN_OUT ($(du -h "$BIN_OUT" | awk '{print $1}'))"
}

install_files() {
  [[ -x "$BIN_OUT" ]] || die "请先执行 build，找不到 $BIN_OUT"
  local cfg_src="$APP_DIR/config/$ENV/config.toml"
  [[ -f "$cfg_src" ]] || die "配置不存在: $cfg_src"

  log "安装到 $RELEASE_DIR ..."
  mkdir -p "$RELEASE_DIR/config" "$RELEASE_DIR/logs"

  # 原子替换二进制，避免覆盖正在运行的文件失败
  install -m 755 "$BIN_OUT" "$RELEASE_DIR/${APP_NAME}.new"
  mv -f "$RELEASE_DIR/${APP_NAME}.new" "$RELEASE_DIR/$APP_NAME"

  install -m 644 "$cfg_src" "$RELEASE_DIR/config/config.toml"
  log "已写入配置: $RELEASE_DIR/config/config.toml"
}

install_service() {
  [[ -f "$SERVICE_SRC" ]] || die "缺少 unit 文件: $SERVICE_SRC"
  log "安装 systemd unit -> $SERVICE_DST"
  install -m 644 "$SERVICE_SRC" "$SERVICE_DST"
  systemctl daemon-reload
  systemctl enable "$SERVICE_NAME" >/dev/null
}

restart_service() {
  log "重启服务 $SERVICE_NAME ..."
  systemctl restart "$SERVICE_NAME"
  sleep 1
  systemctl --no-pager --full status "$SERVICE_NAME" || true
}

stop_service() {
  log "停止服务 $SERVICE_NAME ..."
  systemctl stop "$SERVICE_NAME"
}

show_status() {
  systemctl --no-pager --full status "$SERVICE_NAME"
}

show_logs() {
  journalctl -u "$SERVICE_NAME" -n "${2:-100}" -f
}

cmd_all() {
  print_env all
  build_bin
  require_root all
  install_files
  install_service
  restart_service
  log "完成。工作目录: $RELEASE_DIR （config/config.toml 相对此目录）"
}

usage() {
  cat <<EOF
用法: $0 [build|deploy|restart|stop|status|logs|all]

  build     仅编译到 $DIST_DIR
  deploy    安装二进制/配置 + systemd（需 root）
  restart   systemctl restart $SERVICE_NAME
  stop      systemctl stop $SERVICE_NAME
  status    systemctl status $SERVICE_NAME
  logs      journalctl -u $SERVICE_NAME -f
  all       编译 + 部署 + 重启（默认）

环境变量:
  ENV=$ENV
  RELEASE_DIR=$RELEASE_DIR
EOF
}

main() {
  local cmd="${1:-all}"
  case "$cmd" in
    build)
      print_env build
      build_bin
      ;;
    deploy)
      print_env deploy
      [[ -x "$BIN_OUT" ]] || build_bin
      require_root deploy
      install_files
      install_service
      restart_service
      ;;
    restart)
      require_root restart
      restart_service
      ;;
    stop)
      require_root stop
      stop_service
      ;;
    status)
      show_status
      ;;
    logs)
      show_logs "$@"
      ;;
    all|"")
      cmd_all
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

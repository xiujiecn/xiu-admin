#!/usr/bin/env bash
# ==============================================================================
# XiuAdmin 一键部署脚本
#
# 用法：
#   ./run.sh            # 首次运行：生成 .env（随机密码）并启动全部服务
#   ./run.sh up         # 同上，已存在 .env 时直接启动
#   ./run.sh status     # 查看容器状态与健康检查
#   ./run.sh logs       # 跟踪应用日志
#   ./run.sh restart    # 重启应用容器（改配置后用）
#   ./run.sh down       # 停止并移除容器（保留数据卷）
#   ./run.sh destroy    # 停止并删除容器与数据卷（数据会丢失）
#
# 说明：
#   - 首次启动 MySQL 会自动导入 mysql/init/01-xiu_admin.sql 建表并写入初始数据
#   - 初始账号 admin / 123456，登录后请立即修改
#   - 数据卷删除后重新执行 ./run.sh 即可恢复为初始状态
# ==============================================================================
set -euo pipefail

SCRIPT_DIR=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
cd "${SCRIPT_DIR}"

ENV_FILE=".env"
COMPOSE="docker compose"

log() { printf '\033[32m[xiuadmin]\033[0m %s\n' "$*"; }
warn() { printf '\033[33m[xiuadmin]\033[0m %s\n' "$*" >&2; }
die() { printf '\033[31m[xiuadmin]\033[0m %s\n' "$*" >&2; exit 1; }

rand_hex() {
    if command -v openssl >/dev/null 2>&1; then
        openssl rand -hex "$1"
    else
        head -c "$1" /dev/urandom | od -An -tx1 | tr -d ' \n'
    fi
}

check_deps() {
    command -v docker >/dev/null 2>&1 || die "未安装 docker"
    docker compose version >/dev/null 2>&1 || die "未安装 docker compose 插件（docker compose version 不可用）"
}

gen_env() {
    [ -f "${ENV_FILE}" ] && return 0

    log "未发现 ${ENV_FILE}，生成随机密码配置"
    local root_pw db_pw redis_pw jwt_key
    root_pw=$(rand_hex 16)
    db_pw=$(rand_hex 16)
    redis_pw=$(rand_hex 16)
    jwt_key=$(rand_hex 32)

    cat > "${ENV_FILE}" <<EOF
# 由 run.sh 自动生成，请妥善保管，不要提交到代码仓库
REGISTRY=crpi-svwhn8x8nvask31h.cn-beijing.personal.cr.aliyuncs.com/xjzlpublic
APP_TAG=${APP_TAG:-latest}
APP_PORT=${APP_PORT:-8199}

MYSQL_ROOT_PASSWORD=${root_pw}
MYSQL_DATABASE=xiu_admin
MYSQL_USER=xiu_admin
MYSQL_PASSWORD=${db_pw}

REDIS_PASSWORD=${redis_pw}

JWT_SIGNING_KEY=${jwt_key}
EOF
    chmod 600 "${ENV_FILE}"
    log "已生成 ${ENV_FILE}（含随机数据库/Redis 密码与 JWT 密钥）"
}

app_port() {
    # shellcheck disable=SC1091
    ( set -a; . "./${ENV_FILE}"; set +a; echo "${APP_PORT:-8199}" )
}

wait_healthy() {
    local port timeout=180 start
    port=$(app_port)
    start=$(date +%s)

    log "等待应用就绪（最长 180 秒）..."
    while :; do
        if curl -fsS "http://127.0.0.1:${port}/api/v1/info" >/dev/null 2>&1; then
            log "应用已就绪：http://127.0.0.1:${port}/"
            log "初始账号：admin / 123456（登录后请立即修改密码）"
            return 0
        fi
        if [ $(( $(date +%s) - start )) -ge "${timeout}" ]; then
            warn "等待超时，查看日志：./run.sh logs"
            ${COMPOSE} ps
            return 1
        fi
        sleep 3
    done
}

cmd_up() {
    check_deps
    gen_env
    log "拉取镜像并启动服务"
    ${COMPOSE} pull --quiet || warn "镜像拉取失败，尝试使用本地缓存继续"
    ${COMPOSE} up -d
    wait_healthy || exit 1
}

cmd_status() {
    check_deps
    ${COMPOSE} ps
    echo
    docker inspect --format '{{.Name}}  {{.State.Health.Status}}' \
        xiuadmin-mysql xiuadmin-redis xiuadmin-app 2>/dev/null || true
}

cmd_logs() {
    check_deps
    ${COMPOSE} logs -f --tail=200 app
}

cmd_restart() {
    check_deps
    ${COMPOSE} up -d --force-recreate app
    wait_healthy || exit 1
}

cmd_down() {
    check_deps
    log "停止并移除容器（数据卷保留）"
    ${COMPOSE} down
}

cmd_destroy() {
    check_deps
    warn "将删除容器与全部数据卷，数据库数据不可恢复"
    read -r -p "确认继续？输入 yes 执行：" answer
    [ "${answer}" = "yes" ] || die "已取消"
    ${COMPOSE} down -v
    log "已清理，重新执行 ./run.sh 可恢复初始状态"
}

case "${1:-up}" in
    up)       cmd_up ;;
    status|ps) cmd_status ;;
    logs)     cmd_logs ;;
    restart)  cmd_restart ;;
    down|stop) cmd_down ;;
    destroy)  cmd_destroy ;;
    *)        die "未知命令：$1（可用：up|status|logs|restart|down|destroy）" ;;
esac

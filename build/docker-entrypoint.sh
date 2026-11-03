#!/bin/sh
# ==============================================================================
# XiuAdmin 单容器启动脚本
#
# 职责：
#   1. 首次启动时从模板生成运行配置（config.yaml 不入镜像，凭据由环境变量注入）
#   2. 修正前端接口前缀，使 /api 请求命中后端 /api/v1 路由
#   3. 保证运行时目录存在
# ==============================================================================
set -eu

APP_DIR="/app"
CONFIG_DIR="${APP_DIR}/config"
CONFIG_FILE="${CONFIG_DIR}/config.yaml"
CONFIG_TEMPLATE="${CONFIG_DIR}/config_default.yaml"
PUBLIC_DIR="${APP_DIR}/resource/public"

log() {
    printf '[entrypoint] %s\n' "$*"
}

# ------------------------------------------------------------------------------
# 运行目录
# ------------------------------------------------------------------------------
mkdir -p "${APP_DIR}/resource/log" "${APP_DIR}/resource/upload" \
         "${APP_DIR}/resource/cache" "${PUBLIC_DIR}"

# ------------------------------------------------------------------------------
# 修正前端接口前缀
#
# 前端生产构建里 VITE_GLOB_API_URL=/api，后端接口实际挂在 /api/v1。
# 开发环境由 Vite 代理做 /api -> /api/v1 重写，容器内没有该代理，
# 因此这里直接改写外置配置文件 _app.config.js，把接口前缀指向 /api/v1。
# 该文件由 vite-extra-app-config 插件生成，是运行时可改的 window 全局变量。
# ------------------------------------------------------------------------------
API_PREFIX="${XGEN_API_PREFIX:-/api/v1}"
APP_CONFIG_FILE="${PUBLIC_DIR}/_app.config.js"

if [ -f "${APP_CONFIG_FILE}" ]; then
    if grep -q '"VITE_GLOB_API_URL"' "${APP_CONFIG_FILE}"; then
        API_PREFIX="${API_PREFIX}" awk '
            BEGIN { prefix = ENVIRON["API_PREFIX"] }
            {
                gsub(/"VITE_GLOB_API_URL":"[^"]*"/, "\"VITE_GLOB_API_URL\":\"" prefix "\"")
                print
            }
        ' "${APP_CONFIG_FILE}" > "${APP_CONFIG_FILE}.tmp"
        mv "${APP_CONFIG_FILE}.tmp" "${APP_CONFIG_FILE}"
        log "接口前缀已设置为 ${API_PREFIX}"
    else
        log "警告：_app.config.js 中未找到 VITE_GLOB_API_URL，跳过前缀修正"
    fi
else
    log "警告：未找到 ${APP_CONFIG_FILE}，前端可能无法正常请求接口"
fi

# ------------------------------------------------------------------------------
# 生成运行配置
#
# 优先级：已挂载的 config.yaml > 由环境变量渲染出的 config.yaml
# 支持的环境变量：
#   XGEN_DB_LINK         database.default.link（完整 MySQL 连接串）
#   XGEN_REDIS_ADDRESS   redis.default.address
#   XGEN_REDIS_PASS      redis.default.pass
#   XGEN_JWT_KEY         jwt.signingKey
#   XGEN_SERVER_ADDRESS  server.address
# ------------------------------------------------------------------------------
if [ ! -f "${CONFIG_FILE}" ]; then
    if [ ! -f "${CONFIG_TEMPLATE}" ]; then
        log "ERROR: 缺少配置模板 ${CONFIG_TEMPLATE}"
        exit 1
    fi

    log "未发现 ${CONFIG_FILE}，从模板生成"
    cp "${CONFIG_TEMPLATE}" "${CONFIG_FILE}"

    # 简单标量替换：按 key 精确匹配，保留缩进
    apply_scalar() {
        key="$1"
        value="$2"
        [ -n "${value}" ] || return 0
        KEY="${key}" VALUE="${value}" awk '
            BEGIN { key = ENVIRON["KEY"]; value = ENVIRON["VALUE"] }
            index($0, key ":") > 0 && $0 !~ /^[[:space:]]*#/ {
                match($0, /^[[:space:]]*/)
                print substr($0, 1, RLENGTH) key ": " value
                next
            }
            { print }
        ' "${CONFIG_FILE}" > "${CONFIG_FILE}.tmp"
        mv "${CONFIG_FILE}.tmp" "${CONFIG_FILE}"
    }

    apply_scalar "signingKey" "${XGEN_JWT_KEY:-}"

    # server.address 只改 server: 段下的那一处，避免误伤 redis 的 address
    if [ -n "${XGEN_SERVER_ADDRESS:-}" ]; then
        SERVER_ADDR="${XGEN_SERVER_ADDRESS}" awk '
            BEGIN { addr = ENVIRON["SERVER_ADDR"]; inServer = 0 }
            /^[^[:space:]#]/ { inServer = ($0 ~ /^server:[[:space:]]*$/) }
            inServer && /^[[:space:]]*address:/ {
                match($0, /^[[:space:]]*/)
                print substr($0, 1, RLENGTH) "address:          \"" addr "\""
                next
            }
            { print }
        ' "${CONFIG_FILE}" > "${CONFIG_FILE}.tmp"
        mv "${CONFIG_FILE}.tmp" "${CONFIG_FILE}"
    fi

    # 数据库连接串：仅替换 mysql 开头的 link 行
    if [ -n "${XGEN_DB_LINK:-}" ]; then
        DB_LINK="${XGEN_DB_LINK}" awk '
            BEGIN { link = ENVIRON["DB_LINK"] }
            /^[[:space:]]*link:[[:space:]]*"mysql:/ {
                match($0, /^[[:space:]]*/)
                print substr($0, 1, RLENGTH) "link: \"" link "\""
                next
            }
            { print }
        ' "${CONFIG_FILE}" > "${CONFIG_FILE}.tmp"
        mv "${CONFIG_FILE}.tmp" "${CONFIG_FILE}"
    fi

    # Redis 密码与地址。模板里 redis.default 与 queue.asynq.redis 各有一份，
    # 两处都要改，否则队列会继续连 127.0.0.1。
    if [ -n "${XGEN_REDIS_PASS:-}" ]; then
        REDIS_PASS="${XGEN_REDIS_PASS}" awk '
            BEGIN { pass = ENVIRON["REDIS_PASS"] }
            /^[[:space:]]*pass:/ {
                match($0, /^[[:space:]]*/)
                print substr($0, 1, RLENGTH) "pass: " pass
                next
            }
            { print }
        ' "${CONFIG_FILE}" > "${CONFIG_FILE}.tmp"
        mv "${CONFIG_FILE}.tmp" "${CONFIG_FILE}"
    fi

    if [ -n "${XGEN_REDIS_ADDRESS:-}" ]; then
        REDIS_ADDR="${XGEN_REDIS_ADDRESS}" awk '
            BEGIN { addr = ENVIRON["REDIS_ADDR"] }
            /^[[:space:]]*address:[[:space:]]*[0-9a-zA-Z._-]+:6379/ {
                match($0, /^[[:space:]]*/)
                print substr($0, 1, RLENGTH) "address: " addr
                next
            }
            { print }
        ' "${CONFIG_FILE}" > "${CONFIG_FILE}.tmp"
        mv "${CONFIG_FILE}.tmp" "${CONFIG_FILE}"
    fi

    log "配置生成完成"
else
    log "使用已存在的配置：${CONFIG_FILE}"
fi

# 校验关键配置是否仍为空（防止带着空 JWT 密钥启动）
if grep -qE '^[[:space:]]*signingKey:[[:space:]]*""' "${CONFIG_FILE}"; then
    log "警告：jwt.signingKey 为空，请通过 XGEN_JWT_KEY 注入，否则登录会失败"
fi

log "启动服务"
exec "$@"

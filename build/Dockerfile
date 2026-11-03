# syntax=docker/dockerfile:1.7
# ==============================================================================
# XiuAdmin 单容器镜像（前端静态资源 + 后端 Go 服务）
#
# 构建：docker build -f build/Dockerfile -t xiuadmin:latest .
#       （必须在仓库根目录执行，构建上下文需同时包含 server/ 与 vue/）
#
# 架构说明：
#   前端产物 dist/ 拷贝进 server/resource/public/，由 GoFrame 静态文件服务
#   统一对外提供；后端 API 仍挂在 /api/v1，因此容器内把 /api/* 反向重写
#   到 /api/v1/*（见 Caddyfile 或启动脚本），无需改动业务代码。
# ==============================================================================

ARG REGISTRY=crpi-svwhn8x8nvask31h.cn-beijing.personal.cr.aliyuncs.com/xjzlpublic

# Go 模块代理：默认走国内镜像，海外构建可通过 --build-arg GOPROXY=https://proxy.golang.org,direct 覆盖
ARG GOPROXY=https://goproxy.cn,https://mirrors.aliyun.com/goproxy/,direct

# ------------------------------------------------------------------------------
# 阶段一：前端编译（Node）
# ------------------------------------------------------------------------------
FROM ${REGISTRY}/node:26-alpine3.24 AS frontend-builder

ENV PNPM_HOME="/pnpm" \
    PATH="$PNPM_HOME:$PATH" \
    NODE_OPTIONS="--max-old-space-size=8192" \
    TZ=Asia/Shanghai

# corepack 用于按 package.json 的 packageManager 字段锁定 pnpm 版本
RUN npm install -g corepack@latest \
    && corepack enable \
    && corepack prepare pnpm@10.22.0 --activate

WORKDIR /app

# 一次性拷贝前端源码后再安装。
# 不能拆分「先拷清单装依赖、再拷源码」：本项目 internal/* 与 packages/* 互为
# workspace 依赖，且 vite 通过 jiti 加载 TS 配置，分层拷贝会产生 pnpm 软链
# 自引用（jiti@x/node_modules/.pnpm/jiti@x/...）导致构建失败。
COPY vue/ ./

# 依赖安装（锁定版本，保证可重复构建）
RUN --mount=type=cache,id=pnpm-store,target=/pnpm/store \
    pnpm install --frozen-lockfile

# 构建前端主应用
#
# 不能只执行 `pnpm --filter @vben/web-antd run build`：workspace 内部包
# （@core/*、@vben/*）的 package.json 把 "development" 条件导出指向 src/*.ts，
# 只有 dist 存在时才会走 "default" 分支。dist 被 .gitignore 排除，全新检出时
# 不存在，Vite 会退回解析 TS 源码，产物里残留 /app/packages/**/src/*.ts 绝对
# 路径，运行时报 importModule is not defined 并卡在加载页。
# 根目录 build 脚本经 turbo 按依赖顺序先构建各内部包，再构建应用。
RUN pnpm run build:antd

# ------------------------------------------------------------------------------
# 阶段二：后端编译（Go）
# ------------------------------------------------------------------------------
FROM ${REGISTRY}/golangalpine:1.27-alpine3.24 AS backend-builder

# 在阶段内重新声明，才能拿到 FROM 之前定义的 ARG 值
ARG GOPROXY=https://goproxy.cn,https://mirrors.aliyun.com/goproxy/,direct
ARG VERSION=0.0.1
ARG COMMIT_ID=unknown
ARG BUILD_TIME=unknown

ENV CGO_ENABLED=0 \
    GOOS=linux \
    GOARCH=amd64 \
    TZ=Asia/Shanghai

# 基础镜像在 /root/.config/go/env 里预置了 GOPROXY=https://proxy.golang.org,direct，
# 该文件优先级高于环境变量，国内会直接超时，必须用 go env -w 覆盖。
RUN go env -w GOPROXY="${GOPROXY}" \
    && go env GOPROXY

WORKDIR /src

# 依赖层缓存
COPY server/go.mod server/go.sum ./
RUN --mount=type=cache,id=go-mod,target=/go/pkg/mod \
    go mod download

COPY server/ ./

# 注入版本信息到 main 包变量
RUN --mount=type=cache,id=go-mod,target=/go/pkg/mod \
    --mount=type=cache,id=go-build,target=/root/.cache/go-build \
    go build -trimpath \
      -ldflags "-s -w \
        -X main.BuildVersion=${VERSION} \
        -X main.BuildTime=${BUILD_TIME} \
        -X main.CommitID=${COMMIT_ID}" \
      -o /out/xiuadmin .

# ------------------------------------------------------------------------------
# 阶段三：运行镜像（Alpine，单容器同时承载前端与后端）
# ------------------------------------------------------------------------------
FROM ${REGISTRY}/alpine:3.24 AS runtime

ENV TZ=Asia/Shanghai \
    XGEN_MODE=prod

RUN apk add --no-cache tzdata ca-certificates curl \
    && ln -sf /usr/share/zoneinfo/${TZ} /etc/localtime \
    && echo "${TZ}" > /etc/timezone \
    && addgroup -g 1000 -S app \
    && adduser -u 1000 -S app -G app

WORKDIR /app

# 后端二进制
COPY --from=backend-builder /out/xiuadmin /app/xiuadmin

# 后端运行时目录结构（配置、静态资源、上传、日志）
COPY server/resource/generate /app/resource/generate
COPY server/config/config_default.yaml /app/config/config_default.yaml

# 前端产物落到后端静态目录，由 GoFrame 直接提供
COPY --from=frontend-builder /app/apps/web-antd/dist /app/resource/public

# 启动脚本：负责首次生成运行配置并处理 /api -> /api/v1 的路径前缀
COPY build/docker-entrypoint.sh /app/docker-entrypoint.sh
RUN chmod +x /app/docker-entrypoint.sh \
    && mkdir -p /app/resource/log /app/resource/upload /app/resource/cache \
    && chown -R app:app /app

USER app

# 后端监听端口（同时提供前端页面与 API）
EXPOSE 8199

HEALTHCHECK --interval=30s --timeout=5s --start-period=40s --retries=3 \
    CMD curl -fsS http://127.0.0.1:8199/api/v1/info || exit 1

ENTRYPOINT ["/app/docker-entrypoint.sh"]
CMD ["/app/xiuadmin"]

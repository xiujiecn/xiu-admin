#!/bin/sh
# ==============================================================================
# XiuAdmin 镜像构建脚本
#
# 用法：
#   ./build/build.sh                      # 构建 linux/amd64，标签 xiuadmin:latest
#   ./build/build.sh v0.0.1               # 指定标签
#   REGISTRY_PUSH=1 ./build/build.sh v0.0.1  # 构建后推送
#
# 环境变量：
#   IMAGE_NAME   镜像名，默认 xiuadmin
#   PLATFORM     目标平台，默认 linux/amd64
#   PUSH_REGISTRY 推送目标仓库前缀（配合 REGISTRY_PUSH=1）
# ==============================================================================
set -eu

SCRIPT_DIR=$(cd -- "$(dirname -- "$0")" && pwd)
ROOT_DIR=$(dirname "${SCRIPT_DIR}")

IMAGE_NAME="${IMAGE_NAME:-xiuadmin}"
PLATFORM="${PLATFORM:-linux/amd64}"
TAG="${1:-latest}"
VERSION="${TAG#v}"

# 版本信息注入到 Go 二进制
COMMIT_ID=$(git -C "${ROOT_DIR}" rev-parse --short HEAD 2>/dev/null || echo unknown)
BUILD_TIME=$(date -u +%Y-%m-%dT%H:%M:%SZ)

echo "==> 构建 ${IMAGE_NAME}:${TAG} (${PLATFORM})"
echo "    commit=${COMMIT_ID} build_time=${BUILD_TIME}"

cd "${ROOT_DIR}"

DOCKER_BUILDKIT=1 docker build \
    --platform "${PLATFORM}" \
    -f build/Dockerfile \
    --build-arg VERSION="${VERSION}" \
    --build-arg COMMIT_ID="${COMMIT_ID}" \
    --build-arg BUILD_TIME="${BUILD_TIME}" \
    -t "${IMAGE_NAME}:${TAG}" \
    .

echo "==> 构建完成：${IMAGE_NAME}:${TAG}"

if [ "${REGISTRY_PUSH:-0}" = "1" ]; then
    if [ -z "${PUSH_REGISTRY:-}" ]; then
        echo "ERROR: 设置了 REGISTRY_PUSH=1 但未提供 PUSH_REGISTRY" >&2
        exit 1
    fi
    FULL_REF="${PUSH_REGISTRY}/${IMAGE_NAME}:${TAG}"
    docker tag "${IMAGE_NAME}:${TAG}" "${FULL_REF}"
    echo "==> 推送 ${FULL_REF}"
    docker push "${FULL_REF}"
fi

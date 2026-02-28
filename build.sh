#!/usr/bin/env bash
set -e

IMAGE_NAME="${IMAGE_NAME:-cloudlink}"
IMAGE_TAG="${IMAGE_TAG:-latest}"
PLATFORMS="${PLATFORMS:-linux/amd64,linux/arm64}"

usage() {
    echo "用法: $0 [build|push]"
    echo ""
    echo "命令:"
    echo "  build   本地构建 Docker 镜像"
    echo "  push    构建并推送多平台镜像到 registry"
    echo ""
    echo "环境变量:"
    echo "  IMAGE_NAME   镜像名称 (默认: cloudlink)"
    echo "  IMAGE_TAG    镜像标签 (默认: latest)"
    echo "  PLATFORMS    目标平台 (默认: linux/amd64,linux/arm64)"
}

# 确保 buildx builder 存在
ensure_builder() {
    if ! docker buildx inspect cloudlink-builder >/dev/null 2>&1; then
        echo "创建 buildx builder..."
        docker buildx create --name cloudlink-builder --use
    else
        docker buildx use cloudlink-builder
    fi
}

# 本地构建（加载到 docker）
build() {
    echo "构建镜像: ${IMAGE_NAME}:${IMAGE_TAG}"
    docker build -t "${IMAGE_NAME}:${IMAGE_TAG}" .
    echo "构建完成: ${IMAGE_NAME}:${IMAGE_TAG}"
}

# 多平台构建并推送
push() {
    ensure_builder
    echo "多平台构建并推送: ${IMAGE_NAME}:${IMAGE_TAG}"
    echo "目标平台: ${PLATFORMS}"
    docker buildx build \
        --platform "${PLATFORMS}" \
        -t "${IMAGE_NAME}:${IMAGE_TAG}" \
        --push \
        .
    echo "推送完成: ${IMAGE_NAME}:${IMAGE_TAG}"
}

case "${1:-build}" in
    build)
        build
        ;;
    push)
        push
        ;;
    *)
        usage
        exit 1
        ;;
esac

#!/bin/bash
set -e
CONTAINER_NAME="cloudsx-wordpress"

if docker ps --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    docker stop "$CONTAINER_NAME"
fi

if docker ps -a --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    echo "正在删除 WordPress 容器..."
    docker rm -f "$CONTAINER_NAME"
    echo "WordPress 容器已删除"
fi

echo "数据目录未被删除，如需完全清理请手动删除 /opt/cloudsx-wordpress/html"

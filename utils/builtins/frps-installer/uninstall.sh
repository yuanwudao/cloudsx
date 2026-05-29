#!/bin/bash
set -e
CONTAINER_NAME="cloudsx-frps"

if docker ps --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    docker stop "$CONTAINER_NAME"
fi

if docker ps -a --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    echo "正在删除 FRP 服务端容器..."
    docker rm -f "$CONTAINER_NAME"
    echo "FRP 服务端容器已删除"
fi

echo "配置文件未被删除，如需完全清理请手动删除 /opt/cloudsx-frps"

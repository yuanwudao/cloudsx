#!/bin/bash
set -e
CONTAINER_NAME="cloudsx-frpc"

if docker ps --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    echo "正在停止 FRP 客户端..."
    docker stop "$CONTAINER_NAME"
    echo "FRP 客户端已停止"
else
    echo "FRP 客户端未在运行"
fi

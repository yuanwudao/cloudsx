#!/bin/bash
set -e
CONTAINER_NAME="cloudsx-frps"

if docker ps --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    echo "正在停止 FRP 服务端..."
    docker stop "$CONTAINER_NAME"
    echo "FRP 服务端已停止"
else
    echo "FRP 服务端未在运行"
fi

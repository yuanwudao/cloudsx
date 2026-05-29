#!/bin/bash
set -e
CONTAINER_NAME="cloudsx-mongodb"

if docker ps --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    echo "正在停止 MongoDB..."
    docker stop "$CONTAINER_NAME"
    echo "MongoDB 已停止"
else
    echo "MongoDB 未在运行"
fi

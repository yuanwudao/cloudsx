#!/bin/bash
set -e
CONTAINER_NAME="cloudsx-redis"

if docker ps --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    echo "正在停止 Redis..."
    docker stop "$CONTAINER_NAME"
    echo "Redis 已停止"
else
    echo "Redis 未在运行"
fi

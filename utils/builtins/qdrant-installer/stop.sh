#!/bin/bash
set -e
CONTAINER_NAME="cloudsx-qdrant"

if docker ps --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    echo "正在停止 Qdrant..."
    docker stop "$CONTAINER_NAME"
    echo "Qdrant 已停止"
else
    echo "Qdrant 未在运行"
fi

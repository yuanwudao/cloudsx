#!/bin/bash
set -e
CONTAINER_NAME="cloudsx-minio"

if docker ps --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    echo "正在停止 MinIO..."
    docker stop "$CONTAINER_NAME"
    echo "MinIO 已停止"
else
    echo "MinIO 未在运行"
fi

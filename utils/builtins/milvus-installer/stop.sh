#!/bin/bash
set -e
CONTAINER_NAME="cloudsx-milvus"

if docker ps --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    echo "正在停止 Milvus..."
    docker stop "$CONTAINER_NAME"
    echo "Milvus 已停止"
else
    echo "Milvus 未在运行"
fi

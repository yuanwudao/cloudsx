#!/bin/bash
set -e
CONTAINER_NAME="cloudsx-elasticsearch"

if docker ps --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    echo "正在停止 Elasticsearch..."
    docker stop "$CONTAINER_NAME"
    echo "Elasticsearch 已停止"
else
    echo "Elasticsearch 未在运行"
fi

#!/bin/bash
set -e
CONTAINER_NAME="cloudsx-apache"

if docker ps --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    echo "正在停止 Apache..."
    docker stop "$CONTAINER_NAME"
    echo "Apache 已停止"
else
    echo "Apache 未在运行"
fi

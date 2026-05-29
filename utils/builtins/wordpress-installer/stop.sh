#!/bin/bash
set -e
CONTAINER_NAME="cloudsx-wordpress"

if docker ps --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    echo "正在停止 WordPress..."
    docker stop "$CONTAINER_NAME"
    echo "WordPress 已停止"
else
    echo "WordPress 未在运行"
fi

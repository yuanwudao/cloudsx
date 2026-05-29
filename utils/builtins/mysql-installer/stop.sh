#!/bin/bash
set -e
CONTAINER_NAME="cloudsx-mysql"

if docker ps --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    echo "正在停止 MySQL..."
    docker stop "$CONTAINER_NAME"
    echo "MySQL 已停止"
else
    echo "MySQL 未在运行"
fi

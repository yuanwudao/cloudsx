#!/bin/bash
set -e
CONTAINER_NAME="cloudsx-postgresql"

if docker ps --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    echo "正在停止 PostgreSQL..."
    docker stop "$CONTAINER_NAME"
    echo "PostgreSQL 已停止"
else
    echo "PostgreSQL 未在运行"
fi

#!/bin/bash
set -e
CONTAINER_NAME="cloudsx-mariadb"

if docker ps --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    echo "正在停止 MariaDB..."
    docker stop "$CONTAINER_NAME"
    echo "MariaDB 已停止"
else
    echo "MariaDB 未在运行"
fi

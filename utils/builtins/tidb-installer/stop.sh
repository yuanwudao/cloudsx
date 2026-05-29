#!/bin/bash
set -e
CONTAINER_NAME="cloudsx-tidb"

if docker ps --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    echo "正在停止 TiDB..."
    docker stop "$CONTAINER_NAME"
    echo "TiDB 已停止"
else
    echo "TiDB 未在运行"
fi

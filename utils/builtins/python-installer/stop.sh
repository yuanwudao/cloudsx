#!/bin/bash
set -e
CONTAINER_NAME="cloudsx-python"

if docker ps --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    echo "正在停止 Python..."
    docker stop "$CONTAINER_NAME"
    echo "Python 已停止"
else
    echo "Python 未在运行"
fi

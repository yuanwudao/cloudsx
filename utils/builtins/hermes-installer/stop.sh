#!/bin/bash
set -e
CONTAINER_NAME="cloudsx-hermes"

if docker ps --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    echo "正在停止 Hermes..."
    docker stop "$CONTAINER_NAME"
    echo "Hermes 已停止"
else
    echo "Hermes 未在运行"
fi

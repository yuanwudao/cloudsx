#!/bin/bash
set -e
CONTAINER_NAME="cloudsx-homeassistant"

if docker ps --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    echo "正在停止 Home Assistant..."
    docker stop "$CONTAINER_NAME"
    echo "Home Assistant 已停止"
else
    echo "Home Assistant 未在运行"
fi

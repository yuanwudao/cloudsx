#!/bin/bash
set -e
CONTAINER_NAME="cloudsx-openclaw"

if docker ps --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    echo "正在停止 OpenClaw..."
    docker stop "$CONTAINER_NAME"
    echo "OpenClaw 已停止"
else
    echo "OpenClaw 未在运行"
fi

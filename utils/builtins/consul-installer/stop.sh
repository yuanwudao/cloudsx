#!/bin/bash
set -e
CONTAINER_NAME="cloudsx-consul"

if docker ps --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    echo "正在停止 Consul..."
    docker stop "$CONTAINER_NAME"
    echo "Consul 已停止"
else
    echo "Consul 未在运行"
fi

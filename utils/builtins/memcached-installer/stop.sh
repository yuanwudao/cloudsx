#!/bin/bash
set -e
CONTAINER_NAME="cloudsx-memcached"

if docker ps --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    echo "正在停止 Memcached..."
    docker stop "$CONTAINER_NAME"
    echo "Memcached 已停止"
else
    echo "Memcached 未在运行"
fi

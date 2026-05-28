#!/bin/bash
set -e
CONTAINER_NAME="posteio"

if docker ps --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    echo "poste.io 已在运行"
    exit 0
fi

if docker ps -a --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    echo "正在启动 poste.io..."
    docker start "$CONTAINER_NAME"
    echo "poste.io 已启动"
else
    echo "poste.io 容器不存在，正在创建..."
    PLUGIN_DIR="$(cd "$(dirname "$0")/.." && pwd)"
    bash "$PLUGIN_DIR/install.sh"
fi

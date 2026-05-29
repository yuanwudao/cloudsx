#!/bin/bash
set -e
CONTAINER_NAME="cloudsx-posteio"

if docker ps --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    echo "正在停止 poste.io..."
    docker stop "$CONTAINER_NAME"
    echo "poste.io 已停止"
else
    echo "poste.io 未在运行"
fi

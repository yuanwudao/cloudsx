#!/bin/bash
set -e
CONTAINER_NAME="cloudsx-kibana"

if docker ps --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    docker stop "$CONTAINER_NAME"
fi

if docker ps -a --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    echo "正在删除 Kibana 容器..."
    docker rm -f "$CONTAINER_NAME"
    echo "Kibana 容器已删除"
fi

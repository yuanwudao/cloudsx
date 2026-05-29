#!/bin/bash
set -e
CONTAINER_NAME="cloudsx-kibana"

if docker ps --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    echo "正在停止 Kibana..."
    docker stop "$CONTAINER_NAME"
    echo "Kibana 已停止"
else
    echo "Kibana 未在运行"
fi

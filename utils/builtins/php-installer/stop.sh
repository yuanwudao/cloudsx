#!/bin/bash
set -e
CONTAINER_NAME="cloudsx-php"

if docker ps --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    echo "正在停止 PHP..."
    docker stop "$CONTAINER_NAME"
    echo "PHP 已停止"
else
    echo "PHP 未在运行"
fi

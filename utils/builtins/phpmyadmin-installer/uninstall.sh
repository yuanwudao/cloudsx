#!/bin/bash
set -e
CONTAINER_NAME="cloudsx-phpmyadmin"

if docker ps --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    docker stop "$CONTAINER_NAME"
fi

if docker ps -a --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    echo "正在删除 phpMyAdmin 容器..."
    docker rm -f "$CONTAINER_NAME"
    echo "phpMyAdmin 容器已删除"
fi

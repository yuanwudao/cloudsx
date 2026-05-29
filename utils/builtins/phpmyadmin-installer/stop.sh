#!/bin/bash
set -e
CONTAINER_NAME="cloudsx-phpmyadmin"

if docker ps --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    echo "正在停止 phpMyAdmin..."
    docker stop "$CONTAINER_NAME"
    echo "phpMyAdmin 已停止"
else
    echo "phpMyAdmin 未在运行"
fi

#!/bin/bash
set -e
CONTAINER_NAME="cloudsx-rabbitmq"

if docker ps --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    echo "正在停止 RabbitMQ..."
    docker stop "$CONTAINER_NAME"
    echo "RabbitMQ 已停止"
else
    echo "RabbitMQ 未在运行"
fi

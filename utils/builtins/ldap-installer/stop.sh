#!/bin/bash
set -e
CONTAINER_NAME="cloudsx-ldap"

if docker ps --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    echo "正在停止 OpenLDAP..."
    docker stop "$CONTAINER_NAME"
    echo "OpenLDAP 已停止"
else
    echo "OpenLDAP 未在运行"
fi

#!/bin/bash
set -e

CONTAINER_NAME="posteio"
IMAGE="analogic/poste.io:latest"

# 读取配置
PLUGIN_DIR="$(cd "$(dirname "$0")/.." && pwd)"
CONFIG_FILE="$PLUGIN_DIR/config.json"
DOMAIN="mail.example.com"
HTTP_PORT="8080"
HTTPS_PORT="8443"
SMTP_PORT="25"
IMAP_PORT="143"
DATA_DIR="/opt/posteio/data"

if [ -f "$CONFIG_FILE" ]; then
    DOMAIN=$(grep -o '"domain"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | cut -d'"' -f4 || echo "mail.example.com")
    HTTP_PORT=$(grep -o '"http_port"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | cut -d'"' -f4 || echo "8080")
    HTTPS_PORT=$(grep -o '"https_port"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | cut -d'"' -f4 || echo "8443")
    SMTP_PORT=$(grep -o '"smtp_port"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | cut -d'"' -f4 || echo "25")
    IMAP_PORT=$(grep -o '"imap_port"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | cut -d'"' -f4 || echo "143")
    DATA_DIR=$(grep -o '"data_dir"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | cut -d'"' -f4 || echo "/opt/posteio/data")
fi

mkdir -p "$DATA_DIR"

# 检查容器是否已存在
if docker ps -a --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    echo "poste.io 容器已存在"
    exit 0
fi

echo "正在拉取 poste.io 镜像..."
docker pull "$IMAGE"

echo "正在创建 poste.io 容器..."
docker run -d \
    --name "$CONTAINER_NAME" \
    --restart unless-stopped \
    -p "$SMTP_PORT":25 \
    -p "$IMAP_PORT":143 \
    -p "$HTTP_PORT":8080 \
    -p "$HTTPS_PORT":8443 \
    -p 110:110 \
    -p 465:465 \
    -p 587:587 \
    -p 993:993 \
    -p 995:995 \
    -p 4190:4190 \
    -v "$DATA_DIR":/data \
    -e "TZ=Asia/Shanghai" \
    -e "DISABLE_CLAMAV=TRUE" \
    -h "$DOMAIN" \
    "$IMAGE"

echo "poste.io 安装完成"
echo "Web 管理地址: https://${DOMAIN}:${HTTPS_PORT}"
echo "首次访问需要设置管理员密码"

#!/bin/bash
set -e

CONTAINER_NAME="cloudsx-posteio"
IMAGE="analogic/poste.io:latest"

# 读取配置（优先使用环境变量，由 Go 层通过 buildEnvVars 注入）
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
CONFIG_FILE="$SCRIPT_DIR/config.json"
DOMAIN="${PLUGIN_DOMAIN:-mail.example.com}"
HTTP_PORT="${PLUGIN_HTTP_PORT:-8280}"
HTTPS_PORT="${PLUGIN_HTTPS_PORT:-8443}"
SMTP_PORT="${PLUGIN_SMTP_PORT:-25}"
IMAP_PORT="${PLUGIN_IMAP_PORT:-143}"
DATA_DIR="${PLUGIN_DATA_DIR:-/opt/posteio/data}"

if [ -f "$CONFIG_FILE" ]; then
    DOMAIN=$(grep -o '"domain"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | cut -d'"' -f4 || echo "$DOMAIN")
    HTTP_PORT=$(grep -o '"http_port"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | cut -d'"' -f4 || echo "$HTTP_PORT")
    HTTPS_PORT=$(grep -o '"https_port"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | cut -d'"' -f4 || echo "$HTTPS_PORT")
    SMTP_PORT=$(grep -o '"smtp_port"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | cut -d'"' -f4 || echo "$SMTP_PORT")
    IMAP_PORT=$(grep -o '"imap_port"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | cut -d'"' -f4 || echo "$IMAP_PORT")
    DATA_DIR=$(grep -o '"data_dir"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | cut -d'"' -f4 || echo "$DATA_DIR")
fi

mkdir -p "$DATA_DIR"

# 检查容器是否已存在
if docker ps -a --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    echo "poste.io 容器已存在"
    exit 0
fi

echo "正在检查 poste.io 镜像..."
if docker image inspect "$IMAGE" >/dev/null 2>&1; then
    echo "镜像已存在，跳过拉取"
else
    echo "正在拉取 poste.io 镜像..."
    MIRRORS=("docker.1ms.run" "docker.xuanyuan.me" "docker.rainbond.cc")
    PULLED=false
    for mirror in "${MIRRORS[@]}"; do
        mirror_image="$mirror/$IMAGE"
        echo "尝试镜像源: $mirror ..."
        if docker pull "$mirror_image"; then
            docker tag "$mirror_image" "$IMAGE" 2>/dev/null || true
            PULLED=true
            break
        fi
    done
    if [ "$PULLED" = false ]; then
        echo "镜像源均失败，尝试官方源..."
        docker pull "$IMAGE"
    fi
fi

fix_iptables() {
    echo "检测到 iptables 链缺失，正在修复..."
    iptables -t nat -N DOCKER 2>/dev/null || true
    iptables -t filter -N DOCKER 2>/dev/null || true
    systemctl restart docker
    echo "等待 Docker 服务就绪..."
    for i in $(seq 1 30); do
        if [ "$(systemctl is-active docker 2>/dev/null)" = "active" ]; then
            sleep 2
            echo "Docker 已就绪"
            return 0
        fi
        sleep 1
    done
    echo "Docker 服务重启后未就绪"
    return 1
}

docker_run_with_fix() {
    local output
    if output=$(docker run -d \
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
        "$IMAGE" 2>&1); then
        return 0
    fi
    if echo "$output" | grep -q "No chain/target/match by that name"; then
        fix_iptables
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
        return $?
    fi
    echo "$output"
    return 1
}

echo "正在创建 poste.io 容器..."
docker_run_with_fix

echo "poste.io 安装完成"
echo "Web 管理地址: https://${DOMAIN}:${HTTPS_PORT}"
echo "首次访问需要设置管理员密码"

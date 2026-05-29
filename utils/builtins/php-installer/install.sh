#!/bin/bash
set -e

CONTAINER_NAME="cloudsx-php"
IMAGE="php:8.2-fpm"

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
CONFIG_FILE="$SCRIPT_DIR/config.json"
PORT="${PLUGIN_PORT:-9000}"
WWW_ROOT="${PLUGIN_WWW_ROOT:-/opt/cloudsx-php/www}"

if [ -f "$CONFIG_FILE" ]; then
    PORT=$(grep -o '"port"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | cut -d'"' -f4 || echo "$PORT")
    WWW_ROOT=$(grep -o '"www_root"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | cut -d'"' -f4 || echo "$WWW_ROOT")
fi

mkdir -p "$WWW_ROOT"

if docker ps -a --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    echo "PHP 容器已存在"
    exit 0
fi

echo "正在检查 PHP 镜像..."
if docker image inspect "$IMAGE" >/dev/null 2>&1; then
    echo "镜像已存在，跳过拉取"
else
    echo "正在拉取 PHP 镜像..."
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
        -p "$PORT":9000 \
        -v "$WWW_ROOT":/var/www/html \
        -e "TZ=Asia/Shanghai" \
        "$IMAGE" 2>&1); then
        return 0
    fi
    if echo "$output" | grep -q "No chain/target/match by that name"; then
        fix_iptables
        docker run -d \
            --name "$CONTAINER_NAME" \
            --restart unless-stopped \
            -p "$PORT":9000 \
            -v "$WWW_ROOT":/var/www/html \
            -e "TZ=Asia/Shanghai" \
            "$IMAGE"
        return $?
    fi
    echo "$output"
    return 1
}

echo "正在创建 PHP 容器..."
docker_run_with_fix

echo "PHP 8.2-FPM 安装完成"
echo "监听端口: $PORT"
echo "网站根目录: $WWW_ROOT"

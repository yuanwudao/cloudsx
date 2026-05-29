#!/bin/bash
set -e

CONTAINER_NAME="cloudsx-homeassistant"
IMAGE="homeassistant/home-assistant:2024.12"

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
CONFIG_FILE="$SCRIPT_DIR/config.json"
PORT="${PLUGIN_PORT:-8123}"
TIMEZONE="${PLUGIN_TIMEZONE:-Asia/Shanghai}"
CONFIG_DIR="${PLUGIN_CONFIG_DIR:-/opt/cloudsx-homeassistant/config}"

if [ -f "$CONFIG_FILE" ]; then
    PORT=$(grep -o '"port"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | cut -d'"' -f4 || echo "$PORT")
    TIMEZONE=$(grep -o '"timezone"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | cut -d'"' -f4 || echo "$TIMEZONE")
    CONFIG_DIR=$(grep -o '"config_dir"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | cut -d'"' -f4 || echo "$CONFIG_DIR")
fi

mkdir -p "$CONFIG_DIR"

if docker ps -a --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    echo "Home Assistant 容器已存在"
    exit 0
fi

echo "正在检查 Home Assistant 镜像..."
if docker image inspect "$IMAGE" >/dev/null 2>&1; then
    echo "镜像已存在，跳过拉取"
else
    echo "正在拉取 Home Assistant 镜像..."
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
        -p "$PORT":8123 \
        -v "$CONFIG_DIR":/config \
        -e "TZ=$TIMEZONE" \
        "$IMAGE" 2>&1); then
        return 0
    fi
    if echo "$output" | grep -q "No chain/target/match by that name"; then
        fix_iptables
        docker run -d \
            --name "$CONTAINER_NAME" \
            --restart unless-stopped \
            -p "$PORT":8123 \
            -v "$CONFIG_DIR":/config \
            -e "TZ=$TIMEZONE" \
            "$IMAGE"
        return $?
    fi
    echo "$output"
    return 1
}

echo "正在创建 Home Assistant 容器..."
docker_run_with_fix

echo "Home Assistant 安装完成"
echo "访问地址: http://localhost:$PORT"
echo "时区: $TIMEZONE"

#!/bin/bash
set -e

CONTAINER_NAME="cloudsx-milvus"
IMAGE="milvusdb/milvus:v2.4.17"

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
CONFIG_FILE="$SCRIPT_DIR/config.json"
API_PORT="${PLUGIN_API_PORT:-19530}"
DATA_DIR="${PLUGIN_DATA_DIR:-/opt/cloudsx-milvus/data}"
METRICS_PORT="${PLUGIN_METRICS_PORT:-9091}"

if [ -f "$CONFIG_FILE" ]; then
    API_PORT=$(grep -o '"api_port"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | cut -d'"' -f4 || echo "$API_PORT")
    DATA_DIR=$(grep -o '"data_dir"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | cut -d'"' -f4 || echo "$DATA_DIR")
    METRICS_PORT=$(grep -o '"metrics_port"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | cut -d'"' -f4 || echo "$METRICS_PORT")
fi

mkdir -p "$DATA_DIR"

# 检查容器是否已存在
if docker ps -a --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    echo "Milvus 容器已存在"
    exit 0
fi

echo "正在检查 Milvus 镜像..."
if docker image inspect "$IMAGE" >/dev/null 2>&1; then
    echo "镜像已存在，跳过拉取"
else
    echo "正在拉取 Milvus 镜像..."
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
        -p "$API_PORT":19530 \
        -p "$METRICS_PORT":9091 \
        -v "$DATA_DIR":/var/lib/milvus \
        -e "EMBEDDED_MILVUS=1" \
        -e "TZ=Asia/Shanghai" \
        "$IMAGE" \
        milvus run standalone 2>&1); then
        return 0
    fi
    if echo "$output" | grep -q "No chain/target/match by that name"; then
        fix_iptables
        docker run -d \
            --name "$CONTAINER_NAME" \
            --restart unless-stopped \
            -p "$API_PORT":19530 \
            -p "$METRICS_PORT":9091 \
            -v "$DATA_DIR":/var/lib/milvus \
            -e "EMBEDDED_MILVUS=1" \
            -e "TZ=Asia/Shanghai" \
            "$IMAGE" \
            milvus run standalone
        return $?
    fi
    echo "$output"
    return 1
}

echo "正在创建 Milvus 容器..."
docker_run_with_fix

echo "Milvus 安装完成"
echo "API 端口: $API_PORT"
echo "连接信息: http://127.0.0.1:$API_PORT"

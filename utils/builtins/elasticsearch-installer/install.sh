#!/bin/bash
set -e

CONTAINER_NAME="cloudsx-elasticsearch"
IMAGE="elasticsearch:8.12.0"

# 读取配置（优先使用环境变量，由 Go 层通过 buildEnvVars 注入）
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
CONFIG_FILE="$SCRIPT_DIR/config.json"
HTTP_PORT="${PLUGIN_HTTP_PORT:-9200}"
TRANSPORT_PORT="${PLUGIN_TRANSPORT_PORT:-9300}"
HEAP_SIZE="${PLUGIN_HEAP_SIZE:-512m}"
DATA_DIR="${PLUGIN_DATA_DIR:-/opt/cloudsx-elasticsearch/data}"
ELASTIC_PASSWORD="${PLUGIN_PASSWORD:-}"

if [ -f "$CONFIG_FILE" ]; then
    HTTP_PORT=$(grep -o '"http_port"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | cut -d'"' -f4 || echo "$HTTP_PORT")
    TRANSPORT_PORT=$(grep -o '"transport_port"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | cut -d'"' -f4 || echo "$TRANSPORT_PORT")
    HEAP_SIZE=$(grep -o '"heap_size"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | cut -d'"' -f4 || echo "$HEAP_SIZE")
    DATA_DIR=$(grep -o '"data_dir"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | cut -d'"' -f4 || echo "$DATA_DIR")
    ELASTIC_PASSWORD=$(grep -o '"password"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | head -1 | cut -d'"' -f4 || echo "$ELASTIC_PASSWORD")
fi

generate_password() {
    tr -dc 'A-Za-z0-9' < /dev/urandom 2>/dev/null | head -c 16 || cat /proc/sys/kernel/random/uuid | tr -d '-' | head -c 16
}

if [ -z "$ELASTIC_PASSWORD" ]; then
    ELASTIC_PASSWORD=$(generate_password)
    if [ -f "$CONFIG_FILE" ]; then
        sed -i "s/\"password\"[[:space:]]*:[[:space:]]*\"\"/\"password\": \"$ELASTIC_PASSWORD\"/" "$CONFIG_FILE" 2>/dev/null || true
        chmod 600 "$CONFIG_FILE" 2>/dev/null || true
    fi
fi

mkdir -p "$DATA_DIR"

# 检查容器是否已存在
if docker ps -a --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    echo "Elasticsearch 容器已存在"
    exit 0
fi

echo "正在检查 Elasticsearch 镜像..."
if docker image inspect "$IMAGE" >/dev/null 2>&1; then
    echo "镜像已存在，跳过拉取"
else
    echo "正在拉取 Elasticsearch 镜像..."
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
        -p "$HTTP_PORT":9200 \
        -p "$TRANSPORT_PORT":9300 \
        -v "$DATA_DIR":/usr/share/elasticsearch/data \
        -e "discovery.type=single-node" \
        -e "xpack.security.enabled=true" \
        -e "xpack.security.http.ssl.enabled=false" \
        -e "ELASTIC_PASSWORD=$ELASTIC_PASSWORD" \
        -e "ES_JAVA_OPTS=-Xms${HEAP_SIZE} -Xmx${HEAP_SIZE}" \
        -e "TZ=Asia/Shanghai" \
        "$IMAGE" 2>&1); then
        return 0
    fi
    if echo "$output" | grep -q "No chain/target/match by that name"; then
        fix_iptables
        docker run -d \
            --name "$CONTAINER_NAME" \
            --restart unless-stopped \
            -p "$HTTP_PORT":9200 \
            -p "$TRANSPORT_PORT":9300 \
            -v "$DATA_DIR":/usr/share/elasticsearch/data \
            -e "discovery.type=single-node" \
            -e "xpack.security.enabled=true" \
            -e "xpack.security.http.ssl.enabled=false" \
            -e "ELASTIC_PASSWORD=$ELASTIC_PASSWORD" \
            -e "ES_JAVA_OPTS=-Xms${HEAP_SIZE} -Xmx${HEAP_SIZE}" \
            -e "TZ=Asia/Shanghai" \
            "$IMAGE"
        return $?
    fi
    echo "$output"
    return 1
}

echo "正在创建 Elasticsearch 容器..."
docker_run_with_fix

echo "Elasticsearch 安装完成"
echo "HTTP 地址: http://localhost:${HTTP_PORT}"

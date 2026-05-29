#!/bin/bash
set -e

CONTAINER_NAME="cloudsx-rabbitmq"
IMAGE="rabbitmq:3-management"

# 读取配置（优先使用环境变量，由 Go 层通过 buildEnvVars 注入）
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
CONFIG_FILE="$SCRIPT_DIR/config.json"
AMQP_PORT="${PLUGIN_AMQP_PORT:-5672}"
MANAGEMENT_PORT="${PLUGIN_MANAGEMENT_PORT:-15672}"
DEFAULT_USER="${PLUGIN_DEFAULT_USER:-admin}"
DEFAULT_PASSWORD="${PLUGIN_DEFAULT_PASSWORD:-}"
DATA_DIR="${PLUGIN_DATA_DIR:-/opt/cloudsx-rabbitmq/data}"

generate_password() {
    tr -dc 'A-Za-z0-9' < /dev/urandom 2>/dev/null | head -c 16 || cat /proc/sys/kernel/random/uuid | tr -d '-' | head -c 16
}

if [ -f "$CONFIG_FILE" ]; then
    AMQP_PORT=$(grep -o '"amqp_port"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | cut -d'"' -f4 || echo "$AMQP_PORT")
    MANAGEMENT_PORT=$(grep -o '"management_port"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | cut -d'"' -f4 || echo "$MANAGEMENT_PORT")
    DEFAULT_USER=$(grep -o '"default_user"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | cut -d'"' -f4 || echo "$DEFAULT_USER")
    DEFAULT_PASSWORD=$(grep -o '"default_password"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | cut -d'"' -f4 || echo "$DEFAULT_PASSWORD")
    DATA_DIR=$(grep -o '"data_dir"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | cut -d'"' -f4 || echo "$DATA_DIR")
fi

if [ -z "$DEFAULT_PASSWORD" ]; then
    DEFAULT_PASSWORD=$(generate_password)
    if [ -f "$CONFIG_FILE" ]; then
        sed -i "s/\"default_password\"[[:space:]]*:[[:space:]]*\"\"/\"default_password\": \"$DEFAULT_PASSWORD\"/" "$CONFIG_FILE" 2>/dev/null || true
        chmod 600 "$CONFIG_FILE" 2>/dev/null || true
    fi
fi

mkdir -p "$DATA_DIR"

# 将敏感信息写入env文件，避免通过docker inspect泄露密码
ENV_FILE="$DATA_DIR/.env"
cat > "$ENV_FILE" <<ENVEOF
RABBITMQ_DEFAULT_USER=${DEFAULT_USER}
RABBITMQ_DEFAULT_PASS=${DEFAULT_PASSWORD}
ENVEOF
chmod 600 "$ENV_FILE"

# 检查容器是否已存在
if docker ps -a --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    echo "RabbitMQ 容器已存在"
    exit 0
fi

echo "正在检查 RabbitMQ 镜像..."
if docker image inspect "$IMAGE" >/dev/null 2>&1; then
    echo "镜像已存在，跳过拉取"
else
    echo "正在拉取 RabbitMQ 镜像..."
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
        -p "$AMQP_PORT":5672 \
        -p "$MANAGEMENT_PORT":15672 \
        -v "$DATA_DIR":/var/lib/rabbitmq \
        --env-file "$ENV_FILE" \
        -e "TZ=Asia/Shanghai" \
        "$IMAGE" 2>&1); then
        return 0
    fi
    if echo "$output" | grep -q "No chain/target/match by that name"; then
        fix_iptables
        docker run -d \
            --name "$CONTAINER_NAME" \
            --restart unless-stopped \
            -p "$AMQP_PORT":5672 \
            -p "$MANAGEMENT_PORT":15672 \
            -v "$DATA_DIR":/var/lib/rabbitmq \
            --env-file "$ENV_FILE" \
            -e "TZ=Asia/Shanghai" \
            "$IMAGE"
        return $?
    fi
    echo "$output"
    return 1
}

echo "正在创建 RabbitMQ 容器..."
docker_run_with_fix

echo "RabbitMQ 安装完成"
echo "AMQP 端口: ${AMQP_PORT}"
echo "管理界面: http://localhost:${MANAGEMENT_PORT}"
echo "用户名: ${DEFAULT_USER}"
echo "密码: 已保存到配置文件"

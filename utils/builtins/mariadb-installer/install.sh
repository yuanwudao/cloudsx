#!/bin/bash
set -e

CONTAINER_NAME="cloudsx-mariadb"
IMAGE="mariadb:11"

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
CONFIG_FILE="$SCRIPT_DIR/config.json"
ROOT_PASSWORD="${PLUGIN_ROOT_PASSWORD:-}"
PORT="${PLUGIN_PORT:-3307}"
DATA_DIR="${PLUGIN_DATA_DIR:-/opt/cloudsx-mariadb/data}"
MAX_CONNECTIONS="${PLUGIN_MAX_CONNECTIONS:-151}"

if [ -f "$CONFIG_FILE" ]; then
    ROOT_PASSWORD=$(grep -o '"root_password"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | cut -d'"' -f4 || echo "$ROOT_PASSWORD")
    PORT=$(grep -o '"port"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | head -1 | cut -d'"' -f4 || echo "$PORT")
    DATA_DIR=$(grep -o '"data_dir"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | cut -d'"' -f4 || echo "$DATA_DIR")
    MAX_CONNECTIONS=$(grep -o '"max_connections"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | cut -d'"' -f4 || echo "$MAX_CONNECTIONS")
fi

generate_password() {
    tr -dc 'A-Za-z0-9' < /dev/urandom 2>/dev/null | head -c 16 || cat /proc/sys/kernel/random/uuid | tr -d '-' | head -c 16
}

if [ -z "$ROOT_PASSWORD" ]; then
    ROOT_PASSWORD=$(generate_password)
    if [ -f "$CONFIG_FILE" ]; then
        sed -i "s/\"root_password\"[[:space:]]*:[[:space:]]*\"\"/\"root_password\": \"$ROOT_PASSWORD\"/" "$CONFIG_FILE" 2>/dev/null || true
        chmod 600 "$CONFIG_FILE" 2>/dev/null || true
    fi
fi

mkdir -p "$DATA_DIR"

# 将敏感信息写入env文件，避免通过docker inspect泄露密码
ENV_FILE="$DATA_DIR/.env"
cat > "$ENV_FILE" <<ENVEOF
MARIADB_ROOT_PASSWORD=$ROOT_PASSWORD
ENVEOF
chmod 600 "$ENV_FILE"

# 检查容器是否已存在
if docker ps -a --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    echo "MariaDB 容器已存在"
    exit 0
fi

echo "正在检查 MariaDB 镜像..."
if docker image inspect "$IMAGE" >/dev/null 2>&1; then
    echo "镜像已存在，跳过拉取"
else
    echo "正在拉取 MariaDB 镜像..."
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
        -p "$PORT":3306 \
        -v "$DATA_DIR":/var/lib/mysql \
        --env-file "$ENV_FILE" \
        -e "TZ=Asia/Shanghai" \
        "$IMAGE" \
        --max-connections="$MAX_CONNECTIONS" \
        --character-set-server=utf8mb4 \
        --collation-server=utf8mb4_unicode_ci 2>&1); then
        return 0
    fi
    if echo "$output" | grep -q "No chain/target/match by that name"; then
        fix_iptables
        docker run -d \
            --name "$CONTAINER_NAME" \
            --restart unless-stopped \
            -p "$PORT":3306 \
            -v "$DATA_DIR":/var/lib/mysql \
            --env-file "$ENV_FILE" \
            -e "TZ=Asia/Shanghai" \
            "$IMAGE" \
            --max-connections="$MAX_CONNECTIONS" \
            --character-set-server=utf8mb4 \
            --collation-server=utf8mb4_unicode_ci
        return $?
    fi
    echo "$output"
    return 1
}

echo "正在创建 MariaDB 容器..."
docker_run_with_fix

echo "MariaDB 安装完成"
echo "连接信息: mysql -h 127.0.0.1 -P $PORT -u root -p"

#!/bin/bash
set -e

CONTAINER_NAME="cloudsx-ldap"
IMAGE="osixia/openldap:1.5.0"

# 读取配置（优先使用环境变量，由 Go 层通过 buildEnvVars 注入）
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
CONFIG_FILE="$SCRIPT_DIR/config.json"
DOMAIN="${PLUGIN_DOMAIN:-example.org}"
ADMIN_PASSWORD="${PLUGIN_ADMIN_PASSWORD:-}"
PORT="${PLUGIN_PORT:-389}"
SSL_PORT="${PLUGIN_SSL_PORT:-636}"
DATA_DIR="${PLUGIN_DATA_DIR:-/opt/cloudsx-ldap/data}"
CONFIG_DIR="/opt/cloudsx-ldap/config"

generate_password() {
    tr -dc 'A-Za-z0-9' < /dev/urandom 2>/dev/null | head -c 16 || cat /proc/sys/kernel/random/uuid | tr -d '-' | head -c 16
}

if [ -f "$CONFIG_FILE" ]; then
    DOMAIN=$(grep -o '"domain"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | cut -d'"' -f4 || echo "$DOMAIN")
    ADMIN_PASSWORD=$(grep -o '"admin_password"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | cut -d'"' -f4 || echo "$ADMIN_PASSWORD")
    PORT=$(grep -o '"port"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | head -1 | cut -d'"' -f4 || echo "$PORT")
    SSL_PORT=$(grep -o '"ssl_port"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | cut -d'"' -f4 || echo "$SSL_PORT")
    DATA_DIR=$(grep -o '"data_dir"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | cut -d'"' -f4 || echo "$DATA_DIR")
fi

if [ -z "$ADMIN_PASSWORD" ]; then
    ADMIN_PASSWORD=$(generate_password)
    if [ -f "$CONFIG_FILE" ]; then
        sed -i "s/\"admin_password\"[[:space:]]*:[[:space:]]*\"\"/\"admin_password\": \"$ADMIN_PASSWORD\"/" "$CONFIG_FILE" 2>/dev/null || true
        chmod 600 "$CONFIG_FILE" 2>/dev/null || true
    fi
fi

mkdir -p "$DATA_DIR" "$CONFIG_DIR"

# 将敏感信息写入env文件，避免通过docker inspect泄露密码
ENV_FILE="$DATA_DIR/.env"
cat > "$ENV_FILE" <<ENVEOF
LDAP_ADMIN_PASSWORD=${ADMIN_PASSWORD}
ENVEOF
chmod 600 "$ENV_FILE"

# 检查容器是否已存在
if docker ps -a --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    echo "OpenLDAP 容器已存在"
    exit 0
fi

echo "正在检查 OpenLDAP 镜像..."
if docker image inspect "$IMAGE" >/dev/null 2>&1; then
    echo "镜像已存在，跳过拉取"
else
    echo "正在拉取 OpenLDAP 镜像..."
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
        -p "$PORT":389 \
        -p "$SSL_PORT":636 \
        -v "$DATA_DIR":/var/lib/ldap \
        -v "$CONFIG_DIR":/etc/ldap/slapd.d \
        -e "LDAP_DOMAIN=${DOMAIN}" \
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
            -p "$PORT":389 \
            -p "$SSL_PORT":636 \
            -v "$DATA_DIR":/var/lib/ldap \
            -v "$CONFIG_DIR":/etc/ldap/slapd.d \
            -e "LDAP_DOMAIN=${DOMAIN}" \
            --env-file "$ENV_FILE" \
            -e "TZ=Asia/Shanghai" \
            "$IMAGE"
        return $?
    fi
    echo "$output"
    return 1
}

echo "正在创建 OpenLDAP 容器..."
docker_run_with_fix

echo "OpenLDAP 安装完成"
echo "LDAP 地址: ldap://localhost:${PORT}"
echo "LDAPS 地址: ldaps://localhost:${SSL_PORT}"
echo "域名: ${DOMAIN}"
echo "管理员 DN: cn=admin,dc=$(echo "$DOMAIN" | sed 's/\./,dc=/g')"

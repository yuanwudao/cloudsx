#!/bin/bash
set -e

CONTAINER_NAME="cloudsx-frps"
IMAGE="snowdreamtech/frps:0.61.1"

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
CONFIG_FILE="$SCRIPT_DIR/config.json"
BIND_PORT="${PLUGIN_BIND_PORT:-7000}"
DASHBOARD_PORT="${PLUGIN_DASHBOARD_PORT:-7500}"
DASHBOARD_USER="${PLUGIN_DASHBOARD_USER:-admin}"
DASHBOARD_PASSWORD="${PLUGIN_DASHBOARD_PASSWORD:-}"
TOKEN="${PLUGIN_TOKEN:-}"

generate_password() {
    tr -dc 'A-Za-z0-9' < /dev/urandom 2>/dev/null | head -c 16 || cat /proc/sys/kernel/random/uuid | tr -d '-' | head -c 16
}

if [ -f "$CONFIG_FILE" ]; then
    BIND_PORT=$(grep -o '"bind_port"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | cut -d'"' -f4 || echo "$BIND_PORT")
    DASHBOARD_PORT=$(grep -o '"dashboard_port"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | cut -d'"' -f4 || echo "$DASHBOARD_PORT")
    DASHBOARD_USER=$(grep -o '"dashboard_user"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | cut -d'"' -f4 || echo "$DASHBOARD_USER")
    DASHBOARD_PASSWORD=$(grep -o '"dashboard_password"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | cut -d'"' -f4 || echo "$DASHBOARD_PASSWORD")
    TOKEN=$(grep -o '"token"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | cut -d'"' -f4 || echo "$TOKEN")
fi

if [ -z "$DASHBOARD_PASSWORD" ]; then
    DASHBOARD_PASSWORD=$(generate_password)
    if [ -f "$CONFIG_FILE" ]; then
        sed -i "s/\"dashboard_password\"[[:space:]]*:[[:space:]]*\"\"/\"dashboard_password\": \"$DASHBOARD_PASSWORD\"/" "$CONFIG_FILE" 2>/dev/null || true
        chmod 600 "$CONFIG_FILE" 2>/dev/null || true
    fi
fi

if [ -z "$TOKEN" ]; then
    TOKEN=$(generate_password)
    if [ -f "$CONFIG_FILE" ]; then
        sed -i "s/\"token\"[[:space:]]*:[[:space:]]*\"\"/\"token\": \"$TOKEN\"/" "$CONFIG_FILE" 2>/dev/null || true
        chmod 600 "$CONFIG_FILE" 2>/dev/null || true
    fi
fi

mkdir -p /opt/cloudsx-frps

# 生成 frps.toml 配置文件
cat > /opt/cloudsx-frps/frps.toml <<EOF
bindPort = $BIND_PORT

auth.method = "token"
auth.token = "$TOKEN"

webServer.addr = "0.0.0.0"
webServer.port = $DASHBOARD_PORT
webServer.user = "$DASHBOARD_USER"
webServer.password = "$DASHBOARD_PASSWORD"
EOF
chmod 600 /opt/cloudsx-frps/frps.toml

echo "frps 配置文件已生成: /opt/cloudsx-frps/frps.toml"

if docker ps -a --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    echo "FRP 服务端容器已存在"
    exit 0
fi

echo "正在检查 FRP 服务端镜像..."
if docker image inspect "$IMAGE" >/dev/null 2>&1; then
    echo "镜像已存在，跳过拉取"
else
    echo "正在拉取 FRP 服务端镜像..."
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
        -p "${BIND_PORT}:${BIND_PORT}" \
        -p "${DASHBOARD_PORT}:${DASHBOARD_PORT}" \
        -v /opt/cloudsx-frps/frps.toml:/etc/frp/frps.toml \
        -e "TZ=Asia/Shanghai" \
        "$IMAGE" 2>&1); then
        return 0
    fi
    if echo "$output" | grep -q "No chain/target/match by that name"; then
        fix_iptables
        docker run -d \
            --name "$CONTAINER_NAME" \
            --restart unless-stopped \
            -p "${BIND_PORT}:${BIND_PORT}" \
            -p "${DASHBOARD_PORT}:${DASHBOARD_PORT}" \
            -v /opt/cloudsx-frps/frps.toml:/etc/frp/frps.toml \
            -e "TZ=Asia/Shanghai" \
            "$IMAGE"
        return $?
    fi
    echo "$output"
    return 1
}

echo "正在创建 FRP 服务端容器..."
docker_run_with_fix

echo "FRP 服务端安装完成"
echo "绑定端口: $BIND_PORT"
echo "仪表盘地址: http://localhost:$DASHBOARD_PORT"
echo "仪表盘账号: $DASHBOARD_USER / 已保存到配置文件"

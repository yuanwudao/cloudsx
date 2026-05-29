#!/bin/bash
set -e

CONTAINER_NAME="cloudsx-frpc"
IMAGE="snowdreamtech/frpc:latest"

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
CONFIG_FILE="$SCRIPT_DIR/config.json"
SERVER_ADDR="${PLUGIN_SERVER_ADDR:-your-server-ip}"
SERVER_PORT="${PLUGIN_SERVER_PORT:-7000}"
TOKEN="${PLUGIN_TOKEN:-}"

generate_password() {
    tr -dc 'A-Za-z0-9' < /dev/urandom 2>/dev/null | head -c 16 || cat /proc/sys/kernel/random/uuid | tr -d '-' | head -c 16
}

if [ -f "$CONFIG_FILE" ]; then
    SERVER_ADDR=$(grep -o '"server_addr"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | cut -d'"' -f4 || echo "$SERVER_ADDR")
    SERVER_PORT=$(grep -o '"server_port"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | cut -d'"' -f4 || echo "$SERVER_PORT")
    TOKEN=$(grep -o '"token"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | cut -d'"' -f4 || echo "$TOKEN")
fi

if [ -z "$TOKEN" ]; then
    TOKEN=$(generate_password)
    if [ -f "$CONFIG_FILE" ]; then
        sed -i "s/\"token\"[[:space:]]*:[[:space:]]*\"\"/\"token\": \"$TOKEN\"/" "$CONFIG_FILE" 2>/dev/null || true
    fi
fi

mkdir -p /opt/cloudsx-frpc

# 生成 frpc.toml 配置文件
cat > /opt/cloudsx-frpc/frpc.toml <<EOF
serverAddr = "$SERVER_ADDR"
serverPort = $SERVER_PORT

auth.method = "token"
auth.token = "$TOKEN"
EOF

echo "frpc 配置文件已生成: /opt/cloudsx-frpc/frpc.toml"

if docker ps -a --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    echo "FRP 客户端容器已存在"
    exit 0
fi

echo "正在检查 FRP 客户端镜像..."
if docker image inspect "$IMAGE" >/dev/null 2>&1; then
    echo "镜像已存在，跳过拉取"
else
    echo "正在拉取 FRP 客户端镜像..."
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
        --network host \
        -v /opt/cloudsx-frpc/frpc.toml:/etc/frp/frpc.toml \
        -e "TZ=Asia/Shanghai" \
        "$IMAGE" 2>&1); then
        return 0
    fi
    if echo "$output" | grep -q "No chain/target/match by that name"; then
        fix_iptables
        docker run -d \
            --name "$CONTAINER_NAME" \
            --restart unless-stopped \
            --network host \
            -v /opt/cloudsx-frpc/frpc.toml:/etc/frp/frpc.toml \
            -e "TZ=Asia/Shanghai" \
            "$IMAGE"
        return $?
    fi
    echo "$output"
    return 1
}

echo "正在创建 FRP 客户端容器..."
docker_run_with_fix

echo "FRP 客户端安装完成"
echo "服务端地址: $SERVER_ADDR:$SERVER_PORT"
echo "请编辑 /opt/cloudsx-frpc/frpc.toml 添加代理规则后重启容器"

#!/bin/bash
set -e
CONTAINER_NAME="cloudsx-homeassistant"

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

docker_start_with_fix() {
    local output
    if output=$(docker start "$CONTAINER_NAME" 2>&1); then
        return 0
    fi
    if echo "$output" | grep -q "No chain/target/match by that name"; then
        fix_iptables
        docker start "$CONTAINER_NAME"
        return $?
    fi
    echo "$output"
    return 1
}

if docker ps --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    echo "Home Assistant 已在运行"
    exit 0
fi

if docker ps -a --format '{{.Names}}' | grep -q "^${CONTAINER_NAME}$"; then
    echo "正在启动 Home Assistant..."
    docker_start_with_fix
    echo "Home Assistant 已启动"
else
    echo "Home Assistant 容器不存在，正在创建..."
    bash "$(cd "$(dirname "$0")" && pwd)/install.sh"
fi

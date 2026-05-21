#!/bin/bash
set -e

# 如果 Docker 未安装，先执行安装
if ! command -v docker &>/dev/null; then
    echo "Docker is not installed, running install script..."
    bash "$PLUGIN_DIR/install.sh"
fi

echo "Starting Docker service..."
systemctl start docker
systemctl enable docker

# PID=0，让 checkAliveStatus 不重置状态（系统服务不适合 PID 追踪）
echo "0" > "$PLUGIN_DIR/plugin.pid"
echo "Docker service started"

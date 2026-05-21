#!/bin/bash

echo "Stopping Docker service..."
systemctl stop docker 2>/dev/null || true
systemctl stop docker.socket 2>/dev/null || true
systemctl stop containerd 2>/dev/null || true

# 等待 Docker 完全停止
for i in $(seq 1 10); do
    if ! docker info &>/dev/null; then
        break
    fi
    sleep 1
done

echo "0" > "$PLUGIN_DIR/plugin.pid"
echo "Docker service stopped"

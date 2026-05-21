#!/bin/bash

echo "Stopping Nginx service..."
systemctl stop nginx 2>/dev/null || true

# 等待 Nginx 完全停止
for i in $(seq 1 5); do
    if ! systemctl is-active --quiet nginx 2>/dev/null; then
        break
    fi
    sleep 1
done

echo "0" > "$PLUGIN_DIR/plugin.pid"
echo "Nginx service stopped"

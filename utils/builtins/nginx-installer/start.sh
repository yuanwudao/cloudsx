#!/bin/bash

# 如果 Nginx 未安装，先执行安装
if ! command -v nginx &>/dev/null; then
    echo "Nginx is not installed, running install script..."
    bash "$PLUGIN_DIR/install.sh"
fi

echo "Starting Nginx service..."
systemctl start nginx
systemctl enable nginx

echo "0" > "$PLUGIN_DIR/plugin.pid"
echo "Nginx service started"

#!/bin/bash
set -e

echo "Stopping Nginx service..."
systemctl stop nginx 2>/dev/null || true
systemctl disable nginx 2>/dev/null || true

echo "Uninstalling Nginx..."

if [ ! -f /etc/os-release ]; then
    echo "Error: Cannot detect Linux distribution"
    exit 1
fi

source /etc/os-release
DISTRO="$ID"

case "$DISTRO" in
    centos|rhel)
        if command -v dnf &>/dev/null; then
            dnf remove -y nginx 2>/dev/null || true
        else
            yum remove -y nginx 2>/dev/null || true
        fi
        ;;
    fedora)
        dnf remove -y nginx 2>/dev/null || true
        ;;
    ubuntu|debian)
        apt remove -y nginx nginx-common nginx-core 2>/dev/null || true
        ;;
esac

echo "0" > "$PLUGIN_DIR/plugin.pid"
echo "============================================"
echo "Nginx uninstalled successfully!"
echo "Note: Configuration files may still exist in /etc/nginx/"
echo "============================================"

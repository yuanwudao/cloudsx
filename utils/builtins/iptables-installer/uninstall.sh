#!/bin/bash
set -e

echo "Stopping Iptables service..."

source /etc/os-release
case "$ID" in
    centos|rhel|fedora)
        systemctl stop iptables 2>/dev/null || true
        systemctl disable iptables 2>/dev/null || true
        if command -v dnf &>/dev/null; then
            dnf remove -y iptables-services 2>/dev/null || true
        else
            yum remove -y iptables-services 2>/dev/null || true
        fi
        ;;
    ubuntu|debian)
        systemctl stop netfilter-persistent 2>/dev/null || true
        systemctl disable netfilter-persistent 2>/dev/null || true
        apt remove -y iptables-persistent 2>/dev/null || true
        ;;
esac

echo "0" > "$PLUGIN_DIR/plugin.pid"
echo "============================================"
echo "Iptables uninstalled successfully!"
echo "============================================"

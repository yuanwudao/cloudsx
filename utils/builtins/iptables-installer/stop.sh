#!/bin/bash

echo "Stopping Firewall..."

# Detect firewall type
if command -v firewall-cmd &>/dev/null && systemctl is-active --quiet firewalld 2>/dev/null; then
    echo "Detected firewalld, stopping..."
    systemctl stop firewalld 2>/dev/null || true
    echo "0" > "$PLUGIN_DIR/plugin.pid"
    echo "Firewall (firewalld) stopped"
    exit 0
fi

if command -v ufw &>/dev/null; then
    STATUS=$(ufw status 2>/dev/null | head -1)
    if echo "$STATUS" | grep -q "active"; then
        echo "Detected ufw, disabling..."
        ufw --force disable 2>/dev/null || true
        echo "0" > "$PLUGIN_DIR/plugin.pid"
        echo "Firewall (ufw) stopped"
        exit 0
    fi
fi

# Fallback to iptables
echo "Stopping iptables..."
iptables -F 2>/dev/null || true
iptables -X 2>/dev/null || true
iptables -t nat -F 2>/dev/null || true
iptables -t mangle -F 2>/dev/null || true
iptables -P INPUT ACCEPT 2>/dev/null || true
iptables -P FORWARD ACCEPT 2>/dev/null || true
iptables -P OUTPUT ACCEPT 2>/dev/null || true

source /etc/os-release
case "$ID" in
    centos|rhel|fedora)
        iptables-save > /etc/sysconfig/iptables 2>/dev/null || true
        systemctl stop iptables 2>/dev/null || true
        ;;
    ubuntu|debian)
        mkdir -p /etc/iptables
        iptables-save > /etc/iptables/rules.v4 2>/dev/null || true
        systemctl stop netfilter-persistent 2>/dev/null || true
        ;;
esac

echo "0" > "$PLUGIN_DIR/plugin.pid"
echo "Firewall (iptables) stopped"

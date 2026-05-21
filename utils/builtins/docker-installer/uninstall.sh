#!/bin/bash
set -e

echo "Uninstalling Docker..."

source /etc/os-release 2>/dev/null || true

case "$ID" in
    centos|rhel|fedora)
        yum remove -y docker-ce docker-ce-cli containerd.io docker-compose-plugin 2>/dev/null || \
        dnf remove -y docker-ce docker-ce-cli containerd.io docker-compose-plugin 2>/dev/null || true
        rm -f /etc/yum.repos.d/docker-ce.repo
        ;;
    ubuntu|debian)
        apt remove -y docker-ce docker-ce-cli containerd.io docker-compose-plugin || true
        rm -f /etc/apt/sources.list.d/docker.list
        rm -f /etc/apt/keyrings/docker.asc
        ;;
    *)
        echo "Unsupported distribution: $ID"
        exit 1
        ;;
esac

rm -rf /var/lib/docker /var/lib/containerd
echo "0" > "$PLUGIN_DIR/plugin.pid"
echo "Docker has been uninstalled"

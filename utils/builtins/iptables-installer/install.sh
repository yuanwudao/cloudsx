#!/bin/bash
set -e

if [ "$(id -u)" -ne 0 ]; then
    echo "Error: This script must be run as root"
    exit 1
fi

if [ ! -f /etc/os-release ]; then
    echo "Error: Cannot detect Linux distribution"
    exit 1
fi

source /etc/os-release
DISTRO="$ID"
VERSION_ID="${VERSION_ID:-}"
echo "Detected distribution: $DISTRO $VERSION_ID"

case "$DISTRO" in
    centos|rhel|fedora|ubuntu|debian) ;;
    *)
        echo "Error: Unsupported distribution: $DISTRO"
        exit 1
        ;;
esac

# 修复 CentOS 8 过期源
if [ "$DISTRO" = "centos" ] && [[ "$VERSION_ID" == 8* ]]; then
    if ! grep -q 'mirrors.aliyun.com/centos-vault' /etc/yum.repos.d/CentOS-AppStream.repo 2>/dev/null; then
        echo "Fixing CentOS 8 expired repositories..."
        sed -i 's|^mirrorlist=|#mirrorlist=|' /etc/yum.repos.d/CentOS-*.repo 2>/dev/null || true
        sed -i 's|^#baseurl=http://mirror.centos.org|baseurl=https://mirrors.aliyun.com/centos-vault/8.5.2111|' /etc/yum.repos.d/CentOS-*.repo 2>/dev/null || true
        sed -i 's|^baseurl=https://vault.centos.org/\$releasever|baseurl=https://mirrors.aliyun.com/centos-vault/8.5.2111|' /etc/yum.repos.d/CentOS-*.repo 2>/dev/null || true
        echo "CentOS 8 repositories updated to aliyun mirror"
    fi
fi

rm -f /var/lib/rpm/.rpm.lock /var/lib/dnf/rpmdb_lock.pid /var/run/yum.pid 2>/dev/null || true

if command -v iptables &>/dev/null; then
    echo "Iptables is already installed"
    echo "0" > "$PLUGIN_DIR/plugin.pid"
    exit 0
fi

echo "Installing Iptables..."

case "$DISTRO" in
    centos|rhel|fedora)
        if command -v dnf &>/dev/null; then
            dnf install -y iptables iptables-services
        else
            yum install -y iptables iptables-services
        fi
        systemctl start iptables 2>/dev/null || true
        systemctl enable iptables 2>/dev/null || true
        ;;
    ubuntu|debian)
        apt update -qq
        apt install -y iptables iptables-persistent
        systemctl start netfilter-persistent 2>/dev/null || true
        systemctl enable netfilter-persistent 2>/dev/null || true
        ;;
esac

echo "0" > "$PLUGIN_DIR/plugin.pid"
echo "============================================"
echo "Iptables installed successfully!"
echo "============================================"

#!/bin/bash
set -e

# 检查 root 权限
if [ "$(id -u)" -ne 0 ]; then
    echo "Error: This script must be run as root"
    exit 1
fi

# 检测发行版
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

# 清理包管理器锁
rm -f /var/lib/rpm/.rpm.lock /var/lib/dnf/rpmdb_lock.pid /var/run/yum.pid 2>/dev/null || true

# 检查是否已安装
if command -v nginx &>/dev/null; then
    echo "Nginx is already installed"
    systemctl start nginx 2>/dev/null || true
    systemctl enable nginx 2>/dev/null || true
    echo "0" > "$PLUGIN_DIR/plugin.pid"
    echo "Nginx service started"
    exit 0
fi

echo "Installing Nginx..."

case "$DISTRO" in
    centos|rhel)
        if command -v dnf &>/dev/null; then
            dnf install -y nginx
        else
            yum install -y nginx
        fi
        ;;
    fedora)
        dnf install -y nginx
        ;;
    ubuntu|debian)
        apt update -qq
        apt install -y nginx
        ;;
esac

# 启动 Nginx
echo "Starting Nginx service..."
systemctl start nginx
systemctl enable nginx

echo "0" > "$PLUGIN_DIR/plugin.pid"

echo "============================================"
echo "Nginx installed successfully!"
echo "============================================"

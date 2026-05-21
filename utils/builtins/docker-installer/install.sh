#!/bin/bash
set -e

# Docker 安装脚本 - 支持 CentOS/Ubuntu/Debian
# 由 CloudSX Docker 安装器插件调用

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
        echo "Supported: CentOS, Ubuntu, Debian, Fedora"
        exit 1
        ;;
esac

# 修复 CentOS 8 过期源（换用阿里云镜像）
if [ "$DISTRO" = "centos" ] && [[ "$VERSION_ID" == 8* ]]; then
    if ! grep -q 'mirrors.aliyun.com/centos-vault' /etc/yum.repos.d/CentOS-AppStream.repo 2>/dev/null; then
        echo "Fixing CentOS 8 expired repositories..."
        sed -i 's|^mirrorlist=|#mirrorlist=|' /etc/yum.repos.d/CentOS-*.repo 2>/dev/null || true
        sed -i 's|^#baseurl=http://mirror.centos.org|baseurl=https://mirrors.aliyun.com/centos-vault/8.5.2111|' /etc/yum.repos.d/CentOS-*.repo 2>/dev/null || true
        sed -i 's|^baseurl=https://vault.centos.org/\$releasever|baseurl=https://mirrors.aliyun.com/centos-vault/8.5.2111|' /etc/yum.repos.d/CentOS-*.repo 2>/dev/null || true
        echo "CentOS 8 repositories updated to aliyun mirror"
    fi
fi

# 处理 SELinux (CentOS/RHEL/Fedora)
if [[ "$DISTRO" =~ ^(centos|rhel|fedora)$ ]]; then
    if command -v getenforce &>/dev/null; then
        SELINUX_STATUS=$(getenforce 2>/dev/null || echo "Unknown")
        echo "SELinux status: $SELINUX_STATUS"

        if [ "$SELINUX_STATUS" = "Enforcing" ] || [ "$SELINUX_STATUS" = "Permissive" ]; then
            echo "Disabling SELinux..."
            setenforce 0 2>/dev/null || true

            if [ -f /etc/selinux/config ]; then
                sed -i 's/^SELINUX=enforcing/SELINUX=disabled/' /etc/selinux/config
                sed -i 's/^SELINUX=permissive/SELINUX=disabled/' /etc/selinux/config
            fi
            echo "SELinux disabled (reboot required to take full effect)"
        fi
    fi
fi

# 安装 iptables
echo "Installing iptables..."
case "$DISTRO" in
    centos|rhel|fedora)
        if ! rpm -q iptables &>/dev/null; then
            if command -v dnf &>/dev/null; then
                dnf install -y iptables iptables-services
            else
                yum install -y iptables iptables-services
            fi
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
echo "iptables installed"

# 检查 Docker 是否已安装
if command -v docker &>/dev/null; then
    echo "Docker is already installed"
    systemctl start docker 2>/dev/null || true
    systemctl enable docker 2>/dev/null || true

    PID=$(pidof dockerd 2>/dev/null || pgrep -x dockerd || echo "0")
    echo "$PID" > "$PLUGIN_DIR/plugin.pid"
    echo "Docker service started (PID: $PID)"
    exit 0
fi

echo "Installing Docker..."

# 清理包管理器锁和残留进程
rm -f /var/lib/rpm/.rpm.lock /var/lib/dnf/rpmdb_lock.pid /var/run/yum.pid 2>/dev/null || true
for pid in $(ps aux | grep -E 'yum|dnf|rpm' | grep -v grep | grep -v "$$" | awk '{print $2}'); do
    kill -9 "$pid" 2>/dev/null || true
done
sleep 1

# 停止并清理旧 Docker 进程
echo "Stopping existing Docker processes..."
systemctl stop docker docker.socket containerd 2>/dev/null || true
sleep 1
for pid in $(ps aux | grep -E 'dockerd|containerd|docker-proxy' | grep -v grep | awk '{print $2}'); do
    kill -9 "$pid" 2>/dev/null || true
done
sleep 2

# 卸载旧版本（仅当有已安装的 Docker 包时）
echo "Removing old Docker versions (if any)..."
case "$DISTRO" in
    centos|rhel|fedora)
        if rpm -qa | grep -q -E 'docker-(ce|cli|engine)|containerd\.io'; then
            yum remove -y docker docker-client docker-client-latest docker-common \
                docker-latest docker-latest-logrotate docker-logrotate docker-engine \
                docker-ce docker-ce-cli containerd.io 2>/dev/null || true
        fi
        ;;
    ubuntu|debian)
        if dpkg -l | grep -q -E 'docker\.io|containerd|runc'; then
            apt remove -y docker.io docker-doc docker-compose podman-docker containerd runc 2>/dev/null || true
        fi
        ;;
esac

# 安装依赖
echo "Installing dependencies..."
case "$DISTRO" in
    centos)
        yum install -y yum-utils device-mapper-persistent-data lvm2
        ;;
    fedora)
        dnf install -y dnf-plugins-core device-mapper-persistent-data lvm2
        ;;
    ubuntu|debian)
        apt install -y ca-certificates curl gnupg lsb-release
        ;;
esac

# 清理旧的 Docker 源和缓存
rm -f /etc/yum.repos.d/docker-ce*.repo 2>/dev/null
if command -v dnf &>/dev/null; then
    dnf clean all 2>/dev/null || true
else
    yum clean all 2>/dev/null || true
fi

# 添加 Docker 源（阿里云镜像）
echo "Adding Docker repository..."
case "$DISTRO" in
    centos|rhel|fedora)
        cat > /etc/yum.repos.d/docker-ce.repo << 'REPOEOF'
[docker-ce-stable]
name=Docker CE Stable - $basearch
baseurl=http://mirrors.aliyun.com/docker-ce/linux/centos/$releasever/$basearch/stable
enabled=1
gpgcheck=0
[docker-ce-stable-debuginfo]
name=Docker CE Stable - Debuginfo $basearch
baseurl=http://mirrors.aliyun.com/docker-ce/linux/centos/$releasever/debug-$basearch/stable
enabled=0
[docker-ce-stable-source]
name=Docker CE Stable - Sources
baseurl=http://mirrors.aliyun.com/docker-ce/linux/centos/$releasever/source/stable
enabled=0
REPOEOF
        ;;
    ubuntu|debian)
        mkdir -p /etc/apt/keyrings
        curl -fsSL http://mirrors.aliyun.com/docker-ce/linux/ubuntu/gpg -o /etc/apt/keyrings/docker.asc
        chmod a+r /etc/apt/keyrings/docker.asc

        if [ "$DISTRO" = "ubuntu" ]; then
            echo "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.asc] http://mirrors.aliyun.com/docker-ce/linux/ubuntu $(lsb_release -cs) stable" | tee /etc/apt/sources.list.d/docker.list > /dev/null
        else
            echo "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.asc] http://mirrors.aliyun.com/docker-ce/linux/debian $(lsb_release -cs) stable" | tee /etc/apt/sources.list.d/docker.list > /dev/null
        fi
        apt update -qq
        ;;
esac

# 安装 Docker
echo "Installing Docker CE..."
case "$DISTRO" in
    centos|rhel)
        if command -v dnf &>/dev/null; then
            dnf install -y docker-ce docker-ce-cli containerd.io docker-compose-plugin || \
            dnf install -y docker-ce docker-ce-cli containerd.io
        else
            yum install -y docker-ce docker-ce-cli containerd.io docker-compose-plugin || \
            yum install -y docker-ce docker-ce-cli containerd.io
        fi
        ;;
    fedora)
        dnf install -y docker-ce docker-ce-cli containerd.io docker-compose-plugin || \
        dnf install -y docker-ce docker-ce-cli containerd.io
        ;;
    ubuntu|debian)
        apt install -y docker-ce docker-ce-cli containerd.io docker-compose-plugin
        ;;
esac

# 启动 Docker
echo "Starting Docker service..."
systemctl start docker
systemctl enable docker

# 写入 PID（0 表示系统服务，不由插件进程管理）
echo "0" > "$PLUGIN_DIR/plugin.pid"

echo "============================================"
echo "Docker installed successfully!"
echo "PID: $PID"
echo "============================================"

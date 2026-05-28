#!/bin/bash
set -e

if ! command -v vsftpd &>/dev/null; then
    echo "vsftpd 未安装，正在安装..."
    bash "$(cd "$(dirname "$0")" && pwd)/install.sh"
fi

if command -v systemctl &>/dev/null; then
    systemctl start vsftpd
    systemctl enable vsftpd
else
    service vsftpd start
fi
echo "FTP 服务已启动"

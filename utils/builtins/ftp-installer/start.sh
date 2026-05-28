#!/bin/bash
set -e

need_install=false

if ! command -v vsftpd &>/dev/null; then
    need_install=true
elif command -v systemctl &>/dev/null && ! systemctl list-unit-files vsftpd.service 2>/dev/null | grep -q "vsftpd"; then
    need_install=true
fi

if [ "$need_install" = true ]; then
    echo "vsftpd 未就绪，正在安装..."
    bash "$(cd "$(dirname "$0")" && pwd)/install.sh"
fi

if command -v systemctl &>/dev/null; then
    systemctl start vsftpd
    systemctl enable vsftpd
else
    service vsftpd start
fi
echo "FTP 服务已启动"

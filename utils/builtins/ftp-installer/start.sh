#!/bin/bash
set -e

if ! command -v vsftpd &>/dev/null; then
    echo "vsftpd 未安装，正在安装..."
    bash "$(cd "$(dirname "$0")" && pwd)/install.sh"
fi

if command -v systemctl &>/dev/null; then
    if ! systemctl list-unit-files vsftpd.service &>/dev/null 2>&1 || \
       ! systemctl list-unit-files vsftpd.service | grep -q "vsftpd"; then
        echo "vsftpd.service 单元文件不存在，重新安装..."
        bash "$(cd "$(dirname "$0")" && pwd)/install.sh"
    fi
    systemctl start vsftpd
    systemctl enable vsftpd
else
    service vsftpd start
fi
echo "FTP 服务已启动"

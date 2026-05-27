#!/bin/bash
set -e
if command -v systemctl &>/dev/null; then
    systemctl stop vsftpd
    systemctl disable vsftpd
else
    service vsftpd stop
fi
echo "FTP 服务已停止"

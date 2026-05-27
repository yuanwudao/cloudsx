#!/bin/bash
set -e
if command -v systemctl &>/dev/null; then
    systemctl start vsftpd
    systemctl enable vsftpd
else
    service vsftpd start
fi
echo "FTP 服务已启动"

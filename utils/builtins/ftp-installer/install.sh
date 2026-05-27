#!/bin/bash
set -e
if command -v vsftpd &>/dev/null; then
    echo "vsftpd 已安装"
    exit 0
fi
echo "正在安装 vsftpd..."
if command -v apt-get &>/dev/null; then
    apt-get update && apt-get install -y vsftpd
elif command -v yum &>/dev/null; then
    yum install -y vsftpd
elif command -v dnf &>/dev/null; then
    dnf install -y vsftpd
else
    echo "不支持的包管理器"
    exit 1
fi
echo "vsftpd 安装完成"

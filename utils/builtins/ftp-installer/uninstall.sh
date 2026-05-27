#!/bin/bash
set -e
echo "正在卸载 vsftpd..."
if command -v apt-get &>/dev/null; then
    apt-get remove -y vsftpd
elif command -v yum &>/dev/null; then
    yum remove -y vsftpd
elif command -v dnf &>/dev/null; then
    dnf remove -y vsftpd
fi
echo "vsftpd 已卸载"

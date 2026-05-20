#!/bin/bash
# CloudSX 构建脚本 - 前端编译 + Go编译（静态文件嵌入二进制）

set -e
cd "$(dirname "$0")"

echo "=== 1. 编译前端 ==="
cd frontend
if [ ! -d "node_modules" ]; then
    echo "安装前端依赖..."
    npm install
fi
npm run build
cd ..

echo "=== 2. 复制静态文件 ==="
rm -rf web
cp -r frontend/dist web

echo "=== 3. 清理前端构建产物 ==="
rm -rf frontend/dist

echo "=== 4. 编译 Go 二进制 ==="
go build -o cloudsx .
echo "=== 构建完成 ==="
ls -lh cloudsx* 2>/dev/null | head -1

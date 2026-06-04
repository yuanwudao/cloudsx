#!/bin/bash
# CloudSX 发布脚本 - 前端编译 + 多架构交叉编译 + 打包
#
# 用法: ./release.sh <版本号> [更新说明]
# 示例: ./release.sh 0.16.0 "添加多架构支持"

set -e
cd "$(dirname "$0")"

VERSION="${1:?用法: $0 <版本号> [更新说明]}"
CHANGELOG="${2:-版本 $VERSION}"

# GOARCH=编译架构 → 对外显示名
COMPILE_ARCHS=("amd64" "arm64")
DISPLAY_NAMES=("x86_64" "arm64")

echo "=== CloudSX v${VERSION} 发布构建 ==="

# 1. 编译前端
echo ""
echo "=== 1. 编译前端 ==="
cd frontend
if [ ! -d "node_modules" ]; then
    echo "安装前端依赖..."
    npm install
fi
npm run build
cd ..

# 2. 复制静态文件
echo ""
echo "=== 2. 复制静态文件 ==="
rm -rf web
cp -r frontend/dist web
rm -rf frontend/dist

# 3. 多架构交叉编译 + 打包
echo ""
echo "=== 3. 编译 & 打包 ==="
for i in "${!COMPILE_ARCHS[@]}"; do
    GOARCH="${COMPILE_ARCHS[$i]}"
    DISPLAY="${DISPLAY_NAMES[$i]}"
    echo ""
    echo "--- linux-${DISPLAY} ---"

    GOOS=linux GOARCH=$GOARCH go build \
        -ldflags "-X main.BuildVersion=${VERSION}" \
        -o cloudsx .

    mkdir -p "cloudsx-${VERSION}"
    mv cloudsx "cloudsx-${VERSION}/"
    tar -czf "cloudsx-${VERSION}-linux-${DISPLAY}.tar.gz" "cloudsx-${VERSION}/"
    rm -rf "cloudsx-${VERSION}"

    HASH=$(sha256sum "cloudsx-${VERSION}-linux-${DISPLAY}.tar.gz" | awk '{print $1}')
    SIZE=$(ls -lh "cloudsx-${VERSION}-linux-${DISPLAY}.tar.gz" | awk '{print $5}')
    echo "  文件: cloudsx-${VERSION}-linux-${DISPLAY}.tar.gz ($SIZE)"
    echo "  哈希: $HASH"
done

# 4. 生成 version.json
echo ""
echo "=== 4. 生成 version.json ==="

PLATFORMS=""
FIRST=true
for i in "${!COMPILE_ARCHS[@]}"; do
    DISPLAY="${DISPLAY_NAMES[$i]}"
    HASH=$(sha256sum "cloudsx-${VERSION}-linux-${DISPLAY}.tar.gz" | awk '{print $1}')
    if [ "$FIRST" = true ]; then
        FIRST=false
    else
        PLATFORMS="$PLATFORMS,"
    fi
    PLATFORMS="${PLATFORMS}
        \"linux-${DISPLAY}\": {
            \"url\": \"https://www.yuanwudao.cn/files/public/cloudsx/cloudsx-${VERSION}-linux-${DISPLAY}.tar.gz\",
            \"hash\": \"${HASH}\"
        }"
done

cat > version.json << EOF
{
    "version": "${VERSION}",
    "changelog": "${CHANGELOG}",
    "platforms": {${PLATFORMS}
    }
}
EOF

echo "  version.json 已生成"

# 5. 输出汇总
echo ""
echo "=== 5. 发布文件 ==="
for DISPLAY in "${DISPLAY_NAMES[@]}"; do
    ls -lh "cloudsx-${VERSION}-linux-${DISPLAY}.tar.gz" | awk '{print "  " $NF " (" $5 ")"}'
done
echo ""
echo "=== 完成 ==="
echo "上传以下文件到 https://www.yuanwudao.cn/files/public/cloudsx/ ："
for DISPLAY in "${DISPLAY_NAMES[@]}"; do
    echo "  - cloudsx-${VERSION}-linux-${DISPLAY}.tar.gz"
done
echo "  - version.json"

# CloudSX 服务器管理面板

Go + Gin 开发的 Linux 服务器管理面板。

## 构建

```bash
go build -o cloudsx .
```

## 更新包发布流程

使用 `release.sh` 一键发布（推荐）：

```bash
./release.sh <版本号> "<更新说明>"
# 示例：
./release.sh 0.16.0 "添加多架构支持"
```

脚本会自动完成：前端编译 → amd64/arm64 双架构编译 → 打包 → 计算哈希 → 生成 `version.json`。

### 手动发布

<details>
<summary>点击展开手动步骤</summary>

#### 1. 前端构建

```bash
cd frontend && npm run build && cd ..
rm -rf web/* && cp -r frontend/dist/* web/
```

#### 2. 编译（需要几个架构就编译几次）

```bash
# x86_64 服务器（GOARCH 仍用 amd64）
GOOS=linux GOARCH=amd64 go build -ldflags "-X main.BuildVersion=<版本号>" -o cloudsx .

# arm64（ARM 服务器）
GOOS=linux GOARCH=arm64 go build -ldflags "-X main.BuildVersion=<版本号>" -o cloudsx .
```

#### 3. 打包

每个架构单独打包，包内必须包含 `cloudsx-<版本号>/` 目录结构：

```bash
mkdir -p cloudsx-<版本号> && mv cloudsx cloudsx-<版本号>/
tar -czf cloudsx-<版本号>-linux-<架构>.tar.gz cloudsx-<版本号>/
# 示例: cloudsx-0.16.0-linux-x86_64.tar.gz
```

#### 4. 计算哈希 & 更新 version.json

```bash
sha256sum cloudsx-<版本号>-linux-*.tar.gz
```

`version.json` 格式：

```json
{
    "version": "<版本号>",
    "changelog": "<更新说明>",
    "platforms": {
        "linux-x86_64": {
            "url": "https://www.yuanwudao.cn/files/public/cloudsx/cloudsx-<版本号>-linux-x86_64.tar.gz",
            "hash": "<SHA256>"
        },
        "linux-arm64": {
            "url": "https://www.yuanwudao.cn/files/public/cloudsx/cloudsx-<版本号>-linux-arm64.tar.gz",
            "hash": "<SHA256>"
        }
    }
}
```

#### 5. 上传到 CDN

将所有 tar.gz 包和 `version.json` 上传到 `https://www.yuanwudao.cn/files/public/cloudsx/`。

</details>

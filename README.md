# CloudSX 服务器管理面板

Go + Gin 开发的 Linux 服务器管理面板。

## 构建

```bash
go build -o cloudsx .
```

## 更新包发布流程

### 1. 前端构建

```bash
cd frontend
npm run build
cd ..
rm -rf web/*
cp -r frontend/dist/* web/
```

### 2. 编译可执行文件

```bash
GOOS=linux GOARCH=amd64 go build -ldflags "-X main.BuildVersion=<版本号>" -o cloudsx .
```

示例（v0.15.2）：

```bash
GOOS=linux GOARCH=amd64 go build -ldflags "-X main.BuildVersion=0.15.2" -o cloudsx .
```

### 3. 打更新包

更新包必须包含 `cloudsx-<版本号>/` 目录结构：

```bash
mkdir -p cloudsx-<版本号>
mv cloudsx cloudsx-<版本号>/
tar -czf cloudsx-<版本号>-linux-amd64.tar.gz cloudsx-<版本号>/
```

示例（v0.15.2）：

```bash
mkdir -p cloudsx-0.15.2
mv cloudsx cloudsx-0.15.2/
tar -czf cloudsx-0.15.2-linux-amd64.tar.gz cloudsx-0.15.2/
```

### 4. 计算 SHA256

```bash
sha256sum cloudsx-<版本号>-linux-amd64.tar.gz
```

### 5. 更新 version.json

```json
{
    "version": "<版本号>",
    "changelog": "<更新说明>",
    "platforms": {
        "linux-amd64": {
            "url": "https://www.yuanwudao.cn/files/public/cloudsx/cloudsx-<版本号>-linux-amd64.tar.gz",
            "hash": "<SHA256值>"
        }
    }
}
```

### 6. 上传到 CDN

将以下文件上传到 `https://www.yuanwudao.cn/files/public/cloudsx/`：

- `cloudsx-<版本号>-linux-amd64.tar.gz` — 更新包
- `version.json` — 版本信息文件

### 完整示例（发布 v0.15.2）

```bash
# 前端
cd frontend && npm run build && cd ..
rm -rf web/* && cp -r frontend/dist/* web/

# 编译
GOOS=linux GOARCH=amd64 go build -ldflags "-X main.BuildVersion=0.15.2" -o cloudsx .

# 打包
mkdir -p cloudsx-0.15.2
mv cloudsx cloudsx-0.15.2/
tar -czf cloudsx-0.15.2-linux-amd64.tar.gz cloudsx-0.15.2/

# 计算哈希
sha256sum cloudsx-0.15.2-linux-amd64.tar.gz
# 输出: d25d40a4353973e5746f8daf15b6037f87a71d8bcda8386fddd369e9d15053eb

# 更新 version.json 并上传到 CDN
```

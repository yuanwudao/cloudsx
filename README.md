# CloudSX

轻量级 Linux 服务器管理面板，Go + Vue 3 开发，开箱即用。

## 功能特性

- **系统监控** — CPU、内存、磁盘、网络、IO 实时监控，支持告警阈值配置和 Webhook 通知
- **文件管理** — 在线文件浏览器，支持上传、下载、编辑、压缩、解压
- **Docker 管理** — 容器、镜像、网络、存储卷、Compose 编排、镜像仓库
- **网站管理** — Nginx 站点配置管理，支持反向代理、静态站点、SSL
- **数据库管理** — 连接 MySQL、PostgreSQL、SQLite、ClickHouse、Oracle、SQL Server
- **防火墙** — iptables/firewalld/ufw 规则管理，自动检测防火墙后端
- **计划任务** — crontab 定时任务管理
- **FTP 管理** — FTP 用户管理，支持独立密码和目录权限
- **终端** — WebSocket 在线终端（基于 pty）
- **在线更新** — 一键检测并更新到最新版本，SHA256 校验
- **应用商店** — 一键安装常用服务（Docker、Nginx、Poste.io 等）
- **多架构支持** — 支持 amd64 和 arm64，自动匹配当前架构

## 技术栈

| 层 | 技术 |
|---|---|
| 后端 | Go 1.25 + Gin |
| 前端 | Vue 3 + Element Plus + ECharts + Vite |
| 数据库 | SQLite（默认），支持外部 MySQL/PostgreSQL 等 |
| 终端 | gorilla/websocket + pty |
| 监控 | gopsutil |
| 配置 | Viper |

## 快速开始

### 安装运行

```bash
go build -o cloudsx .
./cloudsx
```

首次运行会进入交互式配置向导，设置端口、管理员账号等。默认监听 `5106` 端口。

### 配置项

| 配置 | 说明 | 默认值 |
|------|------|--------|
| port | 监听端口 | 5106 |
| jwt_secret | JWT 签名密钥 | 自动生成 |
| salt | 密码盐值 | 自动生成 |
| data | 数据目录 | ./data |
| web | 前端路径前缀 | 空 |
| update_url | 更新检查地址 | GitHub |

## API

所有接口在 `/api/` 下，除登录外均需 JWT 认证。

| 路径 | 说明 |
|------|------|
| `/api/user` | 用户认证 |
| `/api/monitor` | 系统监控数据 |
| `/api/file` | 文件管理 |
| `/api/docker` | Docker 容器管理 |
| `/api/web` | Nginx 站点管理 |
| `/api/db` | 数据库管理 |
| `/api/security` | 防火墙规则 |
| `/api/crontab` | 计划任务 |
| `/api/ftp` | FTP 用户管理 |
| `/api/ws` | WebSocket 终端 |
| `/api/shop` | 应用商店 |
| `/api/log` | 操作日志 |
| `/api/config` | 运行时配置 |
| `/api/account` | 账号管理 |

## 发布

使用 `release.sh` 一键构建发布：

```bash
./release.sh <版本号> "<更新说明>"
# 示例：
./release.sh 0.18.0 "添加新功能"
```

脚本会自动完成：前端编译 → amd64/arm64 双架构编译 → 打包 → 计算哈希 → 生成 `version.json`。

然后通过 GitHub Releases 发布：

```bash
gh release create v<版本号> cloudsx-<版本号>-linux-*.tar.gz version.json \
  --title "v<版本号>" --notes "<更新说明>"
```

## License

[MIT](LICENSE)

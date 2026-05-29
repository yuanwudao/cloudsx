# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Build & Run

```bash
go build -o cloudsx .
./cloudsx                    # starts on port 5106 by default
```

First run triggers an interactive setup wizard (`commands/init.go`) that generates config.json with port, JWT secret, salt, data directory, and admin credentials.

No Makefile, no test files, no CI pipeline exists.

## Architecture

Go + Gin server management panel (v0.14.2). All user-facing strings are in Chinese.

### Layers

- **`config/`** — Viper-based singleton config. Reads `config.json`, supports runtime updates via `SetConfigValue()`.
- **`commands/`** — CLI operations: init wizard, version, Linux system installer (Docker/iptables), daemon (double-fork on Linux, stub on Windows).
- **`models/`** — GORM models with business logic (fat models). JWT generation, password hashing, FTP syncing all live here. Uses GORM AutoMigrate on startup (no versioned migrations).
- **`controllers/`** — Thin Gin HTTP handlers. Bind JSON, call model/utils, return responses. Constructed via `New*Controller()` functions.
- **`routes/`** — Route registration and middleware. `router_registry.go` is the hub that wires everything. Package declares `package routers` but the directory is `routes/`.
- **`utils/`** — System-level helpers: Docker Engine API, nginx config parsing, iptables, crontab, file ops, WebSocket terminal (gorilla/websocket + pty), gopsutil monitoring.
- **`frontend/`** — Vue 3 + Element Plus SPA source code. Build output goes to `web/`.
- **`web/`** — Pre-built SPA frontend (compiled from `frontend/`). Served as static files under a configurable security path prefix.

### Data Flow

`main.go` → `config.LoadConfig()` → `connectDB()` (SQLite via glebarez/sqlite, pure Go no CGO) → `models.Migrate()` → `routers.InitRoutes(engine, db)` creates all controllers and registers routes under `/api/`.

### Key Patterns

- **Auth:** JWT HS256, 12h expiry, in-memory token blacklist (lost on restart). `AuthMiddleware` in `router_registry.go` extracts Bearer token, sets `user_id` in context.
- **Password hashing:** MD5(password + salt) for app users, bcrypt for FTP users.
- **Monitoring:** Background goroutine collects CPU/memory/disk/network/IO via gopsutil every 5 seconds, ring buffer holds ~30 days of data. Supports configurable alert thresholds (CPU, memory, disk per partition, TCP connections) with cooldown, webhook notifications, and gzip-compressed persistence to disk.
- **Web serving:** If `web` config is set, registers `/{web_prefix}/*any` catch-all route that serves `web/` directory with SPA fallback to `index.html`.
- **Database:** Default SQLite (`cloudsx.db`). The database management feature supports connecting to external MySQL, PostgreSQL, and remote SQLite instances.
- **Updates:** Downloads tar.gz from external CDN, extracts, replaces binary, restarts via `syscall.Exec`.
- **Release packaging:** Only build update packages when the user explicitly requests it. When building, follow the instructions in `README.md` (ldflags version injection, `cloudsx-<version>/` directory structure inside tar.gz, SHA256 hash, version.json update). If an update package already exists in the project root, the new package version must be one minor version higher than the latest existing one.

### API Routes

All under `/api/`. Most require JWT auth except user login and WebSocket terminal.

| Prefix | Purpose |
|--------|---------|
| `/api/user` | User auth (login public, rest protected) |
| `/api/monitor` | System metrics |
| `/api/db` | Database credentials & management |
| `/api/file` | File browser/operations |
| `/api/docker` | Docker container management |
| `/api/shop` | App store (calls external API) |
| `/api/account` | Account management |
| `/api/config` | Runtime config updates |
| `/api/ftp` | FTP user management |
| `/api/crontab` | Scheduled tasks |
| `/api/web` | Nginx site management |
| `/api/ws` | WebSocket terminal (no auth) |
| `/api/security` | Firewall (iptables) rules |
| `/api/log` | Admin operation logs |

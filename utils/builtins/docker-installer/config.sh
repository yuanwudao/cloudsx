#!/bin/bash

# 读取插件配置生成 Docker daemon.json
CONFIG_FILE="$PLUGIN_DIR/config.json"

if [ ! -f "$CONFIG_FILE" ]; then
    echo "No config file found"
    exit 0
fi

REGISTRY_MIRRORS=$(grep -o '"registry_mirrors"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | sed 's/.*: *"\(.*\)"/\1/')
DATA_DIR=$(grep -o '"data_dir"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | sed 's/.*: *"\(.*\)"/\1/')
LOG_MAX_SIZE=$(grep -o '"log_max_size"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | sed 's/.*: *"\(.*\)"/\1/')
LOG_MAX_FILE=$(grep -o '"log_max_file"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | sed 's/.*: *"\(.*\)"/\1/')

# 构建 daemon.json
ENTRIES=""

if [ -n "$REGISTRY_MIRRORS" ]; then
    ENTRIES="${ENTRIES}\"registry-mirrors\": [\"$REGISTRY_MIRRORS\"]"
fi

if [ -n "$DATA_DIR" ]; then
    if [ -n "$ENTRIES" ]; then ENTRIES="${ENTRIES},"; fi
    ENTRIES="${ENTRIES}\"data-root\": \"$DATA_DIR\""
fi

if [ -n "$LOG_MAX_SIZE" ]; then
    if [ -n "$ENTRIES" ]; then ENTRIES="${ENTRIES},"; fi
    ENTRIES="${ENTRIES}\"log-opts\": {\"max-size\": \"${LOG_MAX_SIZE}m\", \"max-file\": \"$LOG_MAX_FILE\"}"
fi

if [ -n "$ENTRIES" ]; then
    mkdir -p /etc/docker
    DAEMON_JSON="{$ENTRIES}"
    echo "$DAEMON_JSON" | python3 -m json.tool > /etc/docker/daemon.json 2>/dev/null || echo "$DAEMON_JSON" > /etc/docker/daemon.json
    echo "Docker daemon.json updated"

    if command -v docker &>/dev/null && docker info &>/dev/null; then
        echo "Restarting Docker to apply config..."
        systemctl restart docker 2>/dev/null || true
        echo "Docker restarted"
    fi
else
    echo "No config to apply"
fi

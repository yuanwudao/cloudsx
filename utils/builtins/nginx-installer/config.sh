#!/bin/bash

CONFIG_FILE="$PLUGIN_DIR/config.json"

if [ ! -f "$CONFIG_FILE" ]; then
    echo "No config file found"
    exit 0
fi

if ! command -v nginx &>/dev/null; then
    echo "Nginx is not installed"
    exit 0
fi

WORKER_PROCESSES=$(grep -o '"worker_processes"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | sed 's/.*: *"\(.*\)"/\1/')
WORKER_CONNECTIONS=$(grep -o '"worker_connections"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | sed 's/.*: *"\(.*\)"/\1/')
CLIENT_MAX_BODY_SIZE=$(grep -o '"client_max_body_size"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | sed 's/.*: *"\(.*\)"/\1/')
GZIP=$(grep -o '"gzip"[[:space:]]*:[[:space:]]*"[^"]*"' "$CONFIG_FILE" | sed 's/.*: *"\(.*\)"/\1/')

CONF_DIR="/etc/nginx/conf.d"
mkdir -p "$CONF_DIR"

cat > "$CONF_DIR/cloudsx.conf" << EOF
worker_processes ${WORKER_PROCESSES:-auto};

events {
    worker_connections ${WORKER_CONNECTIONS:-1024};
}

http {
    client_max_body_size ${CLIENT_MAX_BODY_SIZE:-50m};
    gzip ${GZIP:-on};
}
EOF

echo "Config written to $CONF_DIR/cloudsx.conf"

if nginx -t 2>/dev/null; then
    echo "Config test passed"
    if systemctl is-active --quiet nginx 2>/dev/null; then
        echo "Reloading Nginx..."
        systemctl reload nginx 2>/dev/null || true
        echo "Nginx reloaded"
    fi
else
    echo "Warning: Config test failed, reverting..."
    rm -f "$CONF_DIR/cloudsx.conf"
    echo "Reverted to previous config"
fi

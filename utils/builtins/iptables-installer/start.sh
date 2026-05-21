#!/bin/bash

echo "Starting Firewall..."

# Detect firewall type
if command -v firewall-cmd &>/dev/null; then
    echo "Detected firewalld"
    systemctl start firewalld 2>/dev/null || true
    systemctl enable firewalld 2>/dev/null || true
    echo "0" > "$PLUGIN_DIR/plugin.pid"
    echo "Firewall (firewalld) started"
    exit 0
fi

if command -v ufw &>/dev/null; then
    echo "Detected ufw"
    ufw --force enable 2>/dev/null || true
    echo "0" > "$PLUGIN_DIR/plugin.pid"
    echo "Firewall (ufw) started"
    exit 0
fi

# Fallback to iptables
if ! command -v iptables &>/dev/null; then
    echo "No firewall found, running install script..."
    bash "$PLUGIN_DIR/install.sh"
fi

source /etc/os-release

case "$ID" in
    centos|rhel|fedora)
        if ! rpm -q iptables-services &>/dev/null; then
            echo "Installing iptables-services..."
            if command -v dnf &>/dev/null; then
                dnf install -y iptables-services
            else
                yum install -y iptables-services
            fi
        fi
        systemctl enable iptables 2>/dev/null || true
        ;;
    ubuntu|debian)
        if ! dpkg -s iptables-persistent &>/dev/null 2>&1; then
            echo "Installing iptables-persistent..."
            DEBIAN_FRONTEND=noninteractive apt install -y iptables-persistent
        fi
        systemctl enable netfilter-persistent 2>/dev/null || true
        ;;
esac

RULE_COUNT=$(iptables -S 2>/dev/null | grep -vE "^-P " | grep -vE "^-N " | grep -vE "^$" | wc -l)
if [ "$RULE_COUNT" -eq 0 ]; then
    echo "No rules found, adding default rules..."
    iptables -A INPUT -m conntrack --ctstate ESTABLISHED,RELATED -j ACCEPT
    iptables -A INPUT -i lo -j ACCEPT
    iptables -P INPUT ACCEPT
    iptables -P FORWARD ACCEPT
    iptables -P OUTPUT ACCEPT
fi

case "$ID" in
    centos|rhel|fedora)
        iptables-save > /etc/sysconfig/iptables 2>/dev/null || true
        systemctl start iptables 2>/dev/null || true
        ;;
    ubuntu|debian)
        mkdir -p /etc/iptables
        iptables-save > /etc/iptables/rules.v4 2>/dev/null || true
        ip6tables-save > /etc/iptables/rules.v6 2>/dev/null || true
        systemctl start netfilter-persistent 2>/dev/null || true
        ;;
esac

echo "0" > "$PLUGIN_DIR/plugin.pid"
echo "Firewall (iptables) started"

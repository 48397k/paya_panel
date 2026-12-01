#!/usr/bin/env bash
set -Eeuo pipefail

APP_DIR="/opt/paya-vpn"
DATA_DIR="/var/lib/paya-vpn"
CONF_DIR="/etc/paya-vpn"
BIN="/usr/local/bin/paya-vpn"
SERVICE="/etc/systemd/system/paya-vpn.service"
SB_CONF="/etc/sing-box/config.json"

if [[ $EUID -ne 0 ]]; then echo "Run as root: sudo bash install.sh"; exit 1; fi
if ! command -v apt-get >/dev/null; then echo "This installer supports Debian/Ubuntu only."; exit 1; fi

read -rp "Dashboard port [8088]: " PANEL_PORT; PANEL_PORT=${PANEL_PORT:-8088}
[[ "$PANEL_PORT" =~ ^[0-9]+$ ]] && ((PANEL_PORT>=1024 && PANEL_PORT<=65535)) || { echo "Invalid port"; exit 1; }
read -rp "Dashboard URL path [/paya]: " BASE_PATH; BASE_PATH=${BASE_PATH:-/paya}
[[ "$BASE_PATH" == /* && "$BASE_PATH" != *".."* ]] || { echo "Path must start with / and cannot contain .."; exit 1; }
read -rp "Dashboard bind address [127.0.0.1]: " LISTEN_ADDR; LISTEN_ADDR=${LISTEN_ADDR:-127.0.0.1}
[[ "$LISTEN_ADDR" == "127.0.0.1" || "$LISTEN_ADDR" == "0.0.0.0" ]] || { echo "Use 127.0.0.1 or 0.0.0.0"; exit 1; }
read -rp "Public domain or server IP: " PUBLIC_HOST
[[ -n "$PUBLIC_HOST" ]] || { echo "Host is required"; exit 1; }
read -rp "TLS certificate fullchain path (leave empty to configure TLS later): " TLS_CERT
read -rp "TLS private key path (leave empty to configure TLS later): " TLS_KEY
read -rp "Dashboard username [paya]: " ADMIN_USER; ADMIN_USER=${ADMIN_USER:-paya}
read -rsp "Dashboard password (minimum 16 characters): " ADMIN_PASSWORD; echo
(( ${#ADMIN_PASSWORD} >= 16 )) || { echo "Use at least 16 characters."; exit 1; }

echo "[1/6] Installing dependencies..."
apt-get update
DEBIAN_FRONTEND=noninteractive apt-get install -y ca-certificates curl golang-go ufw

echo "[2/6] Installing official sing-box package..."
install -d -m 0755 /etc/apt/keyrings
curl -fsSL https://sing-box.app/gpg.key -o /etc/apt/keyrings/sagernet.asc
chmod a+r /etc/apt/keyrings/sagernet.asc
cat >/etc/apt/sources.list.d/sagernet.sources <<'EOF'
Types: deb
URIs: https://deb.sagernet.org/
Suites: *
Components: *
Enabled: yes
Signed-By: /etc/apt/keyrings/sagernet.asc
EOF
apt-get update
DEBIAN_FRONTEND=noninteractive apt-get install -y sing-box

echo "[3/6] Building PAYA panel..."
install -d -m 0755 "$APP_DIR/web" "$DATA_DIR" "$CONF_DIR"
cp -a . "$APP_DIR/source"
cd "$APP_DIR/source"
go build -trimpath -ldflags="-s -w" -o "$BIN" ./main.go
install -m 0644 web/index.html "$APP_DIR/web/index.html"
chmod 0700 "$DATA_DIR"

echo "[4/6] Preparing configuration..."
cat >"$SB_CONF" <<'JSON'
{
  "log": {"level": "info", "timestamp": true},
  "inbounds": [],
  "outbounds": [{"type": "direct", "tag": "direct"}],
  "route": {"final": "direct"}
}
JSON
chmod 0600 "$SB_CONF"
cat >"$CONF_DIR/paya.env" <<EOF
PANEL_PORT=$PANEL_PORT
BASE_PATH=$BASE_PATH
PUBLIC_HOST=$PUBLIC_HOST
ADMIN_USER=$ADMIN_USER
ADMIN_PASSWORD=$ADMIN_PASSWORD
TLS_CERT=${TLS_CERT:-/etc/letsencrypt/live/CHANGE_ME/fullchain.pem}
TLS_KEY=${TLS_KEY:-/etc/letsencrypt/live/CHANGE_ME/privkey.pem}
DATA_FILE=$DATA_DIR/users.json
SINGBOX_CONFIG=$SB_CONF
WEB_DIR=$APP_DIR/web
LISTEN_ADDR=$LISTEN_ADDR
EOF
chmod 0600 "$CONF_DIR/paya.env"

cat >"$SERVICE" <<EOF
[Unit]
Description=PAYA VPN Panel
After=network.target sing-box.service
Wants=sing-box.service

[Service]
Type=simple
User=root
EnvironmentFile=$CONF_DIR/paya.env
ExecStart=$BIN
Restart=on-failure
RestartSec=3
NoNewPrivileges=true
PrivateTmp=true
ProtectHome=true
ProtectSystem=full
ReadWritePaths=$DATA_DIR /etc/sing-box

[Install]
WantedBy=multi-user.target
EOF

echo "[5/6] Configuring firewall..."
if [[ "$LISTEN_ADDR" == "0.0.0.0" ]]; then
  ufw allow "$PANEL_PORT/tcp" >/dev/null || true
fi
ufw allow 80/tcp >/dev/null || true
ufw allow 443/tcp >/dev/null || true
# VPN protocol ports are selected by the administrator per user; open them in the provider firewall too.

echo "[6/6] Starting services..."
systemctl daemon-reload
systemctl enable --now sing-box
systemctl enable --now paya-vpn
sleep 2
systemctl --no-pager --full status paya-vpn || true

echo
echo "PAYA VPN PANEL installed."
if [[ "$LISTEN_ADDR" == "127.0.0.1" ]]; then
  echo "Dashboard is private on 127.0.0.1:$PANEL_PORT$BASE_PATH/"
  echo "From your PC run: ssh -L $PANEL_PORT:127.0.0.1:$PANEL_PORT root@$PUBLIC_HOST"
  echo "Then open: http://127.0.0.1:$PANEL_PORT$BASE_PATH/"
else
  echo "URL: http://$PUBLIC_HOST:$PANEL_PORT$BASE_PATH/"
  echo "WARNING: public HTTP is not encrypted. Configure HTTPS reverse proxy before use."
fi
echo "Username: $ADMIN_USER"
echo "Important: HTTP basic authentication is not encrypted. Put the dashboard behind HTTPS/reverse proxy before exposing it publicly."
echo "TLS proxy protocol users require a valid certificate/key. Add users only after configuring certificate paths."
echo "Logs: journalctl -u paya-vpn -f"

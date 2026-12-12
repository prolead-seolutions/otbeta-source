#!/bin/bash
# ==============================================================================
# OT Beta — Production Angular Frontend Deployment Script
# Builds Angular 18 SPA & Configures Nginx Static Hosting + /api/ Proxy
# Usage: sudo bash scripts/deploy-frontend.sh
# ==============================================================================

set -e
trap 'echo -e "\033[0;31m[ERROR] deploy-frontend.sh failed at line $LINENO — exit code $?\033[0m" >&2' ERR

APP_NAME="otbeta-frontend"
BUILD_DIR="/opt/otbeta/frontend-build"
WEB_DIR="/var/www/otbeta-frontend"
SERVICE_USER="otbeta"
GROUP="www-data"
DEFAULT_DOMAIN="otbeta.com"
API_BASE_URL="/api/v1"

GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
BLUE='\033[0;34m'
CYAN='\033[0;36m'
NC='\033[0m'

if [ "$EUID" -ne 0 ]; then
    echo -e "${RED}Please run as root (use: sudo bash scripts/deploy-frontend.sh)${NC}"
    exit 1
fi

echo -e "${BLUE}=====================================================${NC}"
echo -e "${CYAN}       OT Beta - Production Frontend Deployment      ${NC}"
echo -e "${BLUE}=====================================================${NC}"

if ! id "$SERVICE_USER" &>/dev/null; then
    useradd -m -s /bin/bash "$SERVICE_USER" || true
fi

if ! command -v node &> /dev/null; then
    echo -e "${YELLOW}Installing Node.js 20 LTS...${NC}"
    curl -fsSL https://deb.nodesource.com/setup_20.x | bash -
    apt-get install -y -qq nodejs
fi
echo -e "${GREEN}✓ Node $(node -v) / npm $(npm -v) active${NC}"

apt-get update -qq
apt-get install -y -qq nginx certbot python3-certbot-nginx rsync

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
SRC_DIR="$REPO_ROOT/frontend"

if [ ! -f "$SRC_DIR/package.json" ]; then
    echo -e "${RED}Error: frontend/package.json not found at $SRC_DIR${NC}"
    exit 1
fi

mkdir -p "$BUILD_DIR" "$WEB_DIR"
chmod 755 /var/www "$WEB_DIR"

rsync -a --delete \
    --exclude='node_modules' \
    --exclude='dist' \
    --exclude='.angular' \
    --exclude='.git' \
    "$SRC_DIR/" "$BUILD_DIR/"
chown -R "$SERVICE_USER:$GROUP" "$BUILD_DIR"

read -p "Enter API base URL for Angular [default: $API_BASE_URL]: " INPUT_API_URL
API_BASE_URL=${INPUT_API_URL:-$API_BASE_URL}

ENV_FILE="$BUILD_DIR/src/environments/environment.ts"
if [ -f "$ENV_FILE" ]; then
    sed -i "s|apiBaseUrl:.*|apiBaseUrl: '$API_BASE_URL'|g" "$ENV_FILE"
    sed -i "s|production:.*|production: true,|g" "$ENV_FILE"
fi

echo -e "${YELLOW}Installing npm dependencies & building Angular production bundle...${NC}"
sudo -u "$SERVICE_USER" bash -c "cd '$BUILD_DIR' && (npm ci || npm install) && npm run build"

DIST_DIR="$BUILD_DIR/dist/cdi-platform/browser"
if [ ! -f "$DIST_DIR/index.html" ]; then
    DIST_DIR=$(find "$BUILD_DIR/dist" -name "index.html" -type f -exec dirname {} \; 2>/dev/null | head -n 1 || true)
fi

if [ -z "$DIST_DIR" ] || [ ! -f "$DIST_DIR/index.html" ]; then
    echo -e "${RED}Error: Angular build output (index.html) not found in $BUILD_DIR/dist${NC}"
    exit 1
fi

rsync -a --delete "$DIST_DIR/" "$WEB_DIR/"
chown -R www-data:www-data "$WEB_DIR"
chmod -R 755 "$WEB_DIR"
echo -e "${GREEN}✓ Static assets deployed to $WEB_DIR${NC}"

read -p "Enter primary frontend domain [default: $DEFAULT_DOMAIN]: " MAIN_DOMAIN
MAIN_DOMAIN=${MAIN_DOMAIN:-$DEFAULT_DOMAIN}

cat << EOF > /etc/nginx/sites-available/$APP_NAME
server {
    listen 80;
    server_name $MAIN_DOMAIN www.$MAIN_DOMAIN;
    server_tokens off;
    client_max_body_size 15M;

    root $WEB_DIR;
    index index.html;

    location /api/ {
        proxy_pass http://otbeta_backend_cluster/api/;
        proxy_http_version 1.1;
        proxy_set_header Connection "";
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
    }

    location / {
        try_files \$uri \$uri/ /index.html;
    }
}
EOF

ln -sf /etc/nginx/sites-available/$APP_NAME /etc/nginx/sites-enabled/$APP_NAME
rm -f /etc/nginx/sites-enabled/default
nginx -t && systemctl reload nginx
echo -e "${GREEN}✓ Frontend deployed at http://$MAIN_DOMAIN${NC}"

read -p "Provision Let's Encrypt HTTPS/TLS for $MAIN_DOMAIN & www.$MAIN_DOMAIN with Certbot? (y/n) [default: n]: " SETUP_TLS
SETUP_TLS=${SETUP_TLS:-n}
if [ "$SETUP_TLS" = "y" ] || [ "$SETUP_TLS" = "Y" ]; then
    read -p "Enter admin email for Let's Encrypt notifications: " TLS_EMAIL
    certbot --nginx -d "$MAIN_DOMAIN" -d "www.$MAIN_DOMAIN" --non-interactive --agree-tos --email "$TLS_EMAIL" --redirect || \
        echo -e "${YELLOW}! Certbot failed (ensure DNS points to this server and ports 80/443 are open).${NC}"
fi

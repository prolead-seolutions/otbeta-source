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
apt-get install -y -qq nginx rsync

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

read -p "Configure Cloudflare Origin SSL (copy & paste cert/key) for $MAIN_DOMAIN? (y/n) [default: y]: " SETUP_SSL
SETUP_SSL=${SETUP_SSL:-y}

if [ "$SETUP_SSL" = "y" ] || [ "$SETUP_SSL" = "Y" ]; then
    mkdir -p "/etc/nginx/ssl/$MAIN_DOMAIN"
    if [ ! -f "/etc/nginx/ssl/$MAIN_DOMAIN/cert.pem" ]; then
        echo -e "${CYAN}Paste your Cloudflare Origin Certificate for $MAIN_DOMAIN, then press Ctrl+D on a new line:${NC}"
        cat </dev/tty > "/etc/nginx/ssl/$MAIN_DOMAIN/cert.pem"
    else
        echo -e "${GREEN}✓ Existing certificate found at /etc/nginx/ssl/$MAIN_DOMAIN/cert.pem${NC}"
    fi
    if [ ! -f "/etc/nginx/ssl/$MAIN_DOMAIN/key.pem" ]; then
        echo -e "${CYAN}Paste your Cloudflare Origin Private Key for $MAIN_DOMAIN, then press Ctrl+D on a new line:${NC}"
        cat </dev/tty > "/etc/nginx/ssl/$MAIN_DOMAIN/key.pem"
    else
        echo -e "${GREEN}✓ Existing private key found at /etc/nginx/ssl/$MAIN_DOMAIN/key.pem${NC}"
    fi
    chmod 600 "/etc/nginx/ssl/$MAIN_DOMAIN/key.pem"

    cat << EOF > /etc/nginx/sites-available/$APP_NAME
server {
    listen 80;
    server_name $MAIN_DOMAIN www.$MAIN_DOMAIN;
    server_tokens off;
    return 301 https://\$host\$request_uri;
}

server {
    listen 443 ssl;
    http2 on;
    server_name $MAIN_DOMAIN www.$MAIN_DOMAIN;
    server_tokens off;
    client_max_body_size 35M;

    ssl_certificate /etc/nginx/ssl/$MAIN_DOMAIN/cert.pem;
    ssl_certificate_key /etc/nginx/ssl/$MAIN_DOMAIN/key.pem;
    ssl_protocols TLSv1.2 TLSv1.3;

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
else
    cat << EOF > /etc/nginx/sites-available/$APP_NAME
server {
    listen 80;
    server_name $MAIN_DOMAIN www.$MAIN_DOMAIN;
    server_tokens off;
    client_max_body_size 35M;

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
fi

ln -sf /etc/nginx/sites-available/$APP_NAME /etc/nginx/sites-enabled/$APP_NAME
rm -f /etc/nginx/sites-enabled/default
nginx -t && systemctl reload nginx
echo -e "${GREEN}✓ Frontend deployed for $MAIN_DOMAIN${NC}"

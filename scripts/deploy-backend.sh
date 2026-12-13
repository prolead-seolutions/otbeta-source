#!/bin/bash
# ==============================================================================
# OT Beta — Production Backend Deployment Script
# Multi-Instance Go Cluster & Nginx Upstream Load Balancing
# Usage: sudo bash scripts/deploy-backend.sh
# ==============================================================================

set -e
trap 'echo -e "\033[0;31m[ERROR] deploy-backend.sh failed at line $LINENO — exit code $?\033[0m" >&2' ERR

APP_NAME="otbeta-backend"
APP_DIR="/opt/otbeta/backend"
SERVICE_USER="otbeta"
GROUP="www-data"
DEFAULT_INSTANCES=3
BASE_PORT=6250 # Instances run on 6251, 6252, ...
DEFAULT_API_DOMAIN="api.otbeta.com"

DB_NAME="cdi_platform"
DB_USER="cdi"
DB_PASSWORD=""

GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
BLUE='\033[0;34m'
CYAN='\033[0;36m'
NC='\033[0m'

if [ "$EUID" -ne 0 ]; then
    echo -e "${RED}Please run as root (use: sudo bash scripts/deploy-backend.sh)${NC}"
    exit 1
fi

echo -e "${BLUE}================================================================${NC}"
echo -e "${CYAN}         OT Beta - Production Backend Cluster Deploy           ${NC}"
echo -e "${BLUE}================================================================${NC}"

read -p "How many backend API worker instances? [default: $DEFAULT_INSTANCES]: " NUM_INSTANCES
NUM_INSTANCES=${NUM_INSTANCES:-$DEFAULT_INSTANCES}
if ! [[ "$NUM_INSTANCES" =~ ^[0-9]+$ ]] || [ "$NUM_INSTANCES" -lt 1 ]; then
    NUM_INSTANCES=$DEFAULT_INSTANCES
fi
echo -e "${GREEN}✓ Cluster size: $NUM_INSTANCES instance(s) (Ports $((BASE_PORT + 1))..$((BASE_PORT + NUM_INSTANCES)))${NC}"

if ! id "$SERVICE_USER" &>/dev/null; then
    useradd -m -s /bin/bash "$SERVICE_USER" || true
fi

# Ensure Go 1.22+
export PATH=$PATH:/usr/local/go/bin
if ! command -v go &> /dev/null; then
    echo -e "${YELLOW}Go is not installed. Installing Go 1.22.10...${NC}"
    wget -q https://go.dev/dl/go1.22.10.linux-amd64.tar.gz
    rm -rf /usr/local/go
    tar -C /usr/local -xzf go1.22.10.linux-amd64.tar.gz
    rm -f go1.22.10.linux-amd64.tar.gz
    echo "export PATH=\$PATH:/usr/local/go/bin" >> /etc/profile
fi
echo -e "${GREEN}✓ Go toolchain: $(go version)${NC}"

echo -e "${YELLOW}Installing system packages (gcc, sqlite, tesseract-ocr, poppler-utils, postgresql, nginx, ufw, rsync)...${NC}"
apt-get update -qq
apt-get install -y -qq git curl gcc libc6-dev libsqlite3-dev tesseract-ocr poppler-utils postgresql postgresql-contrib nginx ufw rsync

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
SRC_DIR="$REPO_ROOT/backend"

if [ ! -f "$SRC_DIR/go.mod" ]; then
    echo -e "${RED}Error: backend/go.mod not found at $SRC_DIR${NC}"
    exit 1
fi

mkdir -p "$APP_DIR/logs"
rsync -a --delete --exclude='.env' --exclude='*.db' "$SRC_DIR/" "$APP_DIR/"
chown -R "$SERVICE_USER:$GROUP" "$APP_DIR"

# PostgreSQL Setup (optional)
read -p "Configure PostgreSQL database '$DB_NAME'? (y/n) [default: n]: " CONFIGURE_DB
CONFIGURE_DB=${CONFIGURE_DB:-n}
if [[ "$CONFIGURE_DB" =~ ^[Yy]$ ]]; then
    echo -e "${YELLOW}Configuring PostgreSQL database '$DB_NAME'...${NC}"
    systemctl start postgresql
    systemctl enable postgresql

    if [ -z "$DB_PASSWORD" ]; then
        read -s -p "Enter PostgreSQL password for user '$DB_USER' (leave blank to auto-generate): " DB_PASSWORD
        echo ""
        if [ -z "$DB_PASSWORD" ]; then
            DB_PASSWORD=$(openssl rand -hex 20)
        fi
    fi

    sudo -u postgres psql -tc "SELECT 1 FROM pg_roles WHERE rolname = '$DB_USER'" | grep -q 1 || \
        sudo -u postgres psql -c "CREATE USER $DB_USER WITH ENCRYPTED PASSWORD '$DB_PASSWORD';"
    sudo -u postgres psql -c "ALTER USER $DB_USER WITH ENCRYPTED PASSWORD '$DB_PASSWORD';"
    sudo -u postgres psql -tc "SELECT 1 FROM pg_database WHERE datname = '$DB_NAME'" | grep -q 1 || \
        sudo -u postgres psql -c "CREATE DATABASE $DB_NAME OWNER $DB_USER;"
    sudo -u postgres psql -c "GRANT ALL PRIVILEGES ON DATABASE $DB_NAME TO $DB_USER;"
    echo -e "${GREEN}✓ PostgreSQL ready ($DB_NAME)${NC}"
else
    echo -e "${GREEN}✓ Skipping PostgreSQL database configuration${NC}"
fi

# Environment file (.env)
if [ -s "$APP_DIR/.env" ]; then
    echo -e "${GREEN}✓ Existing $APP_DIR/.env found — skipping .env setup${NC}"
    chown "$SERVICE_USER:$GROUP" "$APP_DIR/.env"
    chmod 600 "$APP_DIR/.env"
else
    if [ -f "$SRC_DIR/.env.example" ]; then
        cp "$SRC_DIR/.env.example" "$APP_DIR/.env"
    else
        touch "$APP_DIR/.env"
    fi

    upsert_env() {
        local key="$1"
        local val="$2"
        if grep -q "^${key}=" "$APP_DIR/.env" 2>/dev/null; then
            sed -i "s|^${key}=.*|${key}=${val}|g" "$APP_DIR/.env"
        else
            echo "${key}=${val}" >> "$APP_DIR/.env"
        fi
    }

    read -p "Enter allowed CORS origin(s) [default: https://otbeta.com,https://www.otbeta.com]: " CORS_ORIGINS
    CORS_ORIGINS=${CORS_ORIGINS:-"https://otbeta.com,https://www.otbeta.com"}

    read -p "Auth mode (enforced / optional) [default: enforced]: " AUTH_MODE
    AUTH_MODE=${AUTH_MODE:-enforced}

    JWT_SECRET=$(grep "^CDI_JWT_SECRET=" "$APP_DIR/.env" | cut -d= -f2- || true)
    if [ -z "$JWT_SECRET" ] || [[ "$JWT_SECRET" == *"change-in-prod"* ]] || [[ "$JWT_SECRET" == *"replace-with"* ]]; then
        JWT_SECRET=$(openssl rand -hex 32)
    fi

    read -p "AI Provider (offline / gemini / openai / ollama) [default: offline]: " AI_PROVIDER
    AI_PROVIDER=${AI_PROVIDER:-offline}

    if [[ "$CONFIGURE_DB" =~ ^[Yy]$ ]]; then
        upsert_env "CDI_DB_DRIVER" "postgres"
        upsert_env "CDI_DB_DSN" "postgres://${DB_USER}:${DB_PASSWORD}@127.0.0.1:5432/${DB_NAME}?sslmode=disable"
    fi
    upsert_env "CDI_CORS_ORIGINS" "$CORS_ORIGINS"
    upsert_env "CDI_AUTH_MODE" "$AUTH_MODE"
    upsert_env "CDI_JWT_SECRET" "$JWT_SECRET"
    upsert_env "CDI_AI_PROVIDER" "$AI_PROVIDER"
    upsert_env "CDI_PHI_RETENTION_DAYS" "2190"
    sed -i '/^CDI_PORT=/d' "$APP_DIR/.env"

    chown "$SERVICE_USER:$GROUP" "$APP_DIR/.env"
    chmod 600 "$APP_DIR/.env"
    echo -e "${GREEN}✓ Configured $APP_DIR/.env${NC}"
fi

# Build Go binaries
echo -e "${YELLOW}Building OT Beta Go API & createsuperuser binaries...${NC}"
cd "$APP_DIR"
CGO_ENABLED=1 go build -o "$APP_DIR/cdi-api" ./cmd/api
CGO_ENABLED=1 go build -o "$APP_DIR/cdi-createsuperuser" ./cmd/createsuperuser
chown "$SERVICE_USER:$GROUP" "$APP_DIR/cdi-api" "$APP_DIR/cdi-createsuperuser"
chmod 750 "$APP_DIR/cdi-api" "$APP_DIR/cdi-createsuperuser"
echo -e "${GREEN}✓ Built $APP_DIR/cdi-api and $APP_DIR/cdi-createsuperuser${NC}"

# Systemd template & target
cat << EOF > /etc/systemd/system/${APP_NAME}@.service
[Unit]
Description=OT Beta CDI API Worker %i
After=network.target postgresql.service
PartOf=${APP_NAME}.target

[Service]
Type=simple
User=${SERVICE_USER}
Group=${GROUP}
WorkingDirectory=${APP_DIR}
EnvironmentFile=${APP_DIR}/.env
ExecStart=/usr/bin/env CDI_PORT=%i ${APP_DIR}/cdi-api
Restart=always
RestartSec=3
LimitNOFILE=65535

[Install]
WantedBy=${APP_NAME}.target
EOF

WANTS_LIST=""
UPSTREAM_SERVERS=""
for ((i=1; i<=NUM_INSTANCES; i++)); do
    PORT=$((BASE_PORT + i))
    WANTS_LIST="${WANTS_LIST} ${APP_NAME}@${PORT}.service"
    UPSTREAM_SERVERS="${UPSTREAM_SERVERS}    server 127.0.0.1:${PORT} max_fails=3 fail_timeout=15s;\n"
done

cat << EOF > /etc/systemd/system/${APP_NAME}.target
[Unit]
Description=OT Beta CDI Backend Cluster
Wants=${WANTS_LIST}

[Install]
WantedBy=multi-user.target
EOF

systemctl daemon-reload
systemctl enable "${APP_NAME}.target"
for ((i=1; i<=NUM_INSTANCES; i++)); do
    PORT=$((BASE_PORT + i))
    systemctl enable "${APP_NAME}@${PORT}.service"
    systemctl restart "${APP_NAME}@${PORT}.service"
done
systemctl restart "${APP_NAME}.target"
echo -e "${GREEN}✓ Started ${NUM_INSTANCES} backend worker(s)${NC}"

# Nginx Upstream Config + Cloudflare Origin SSL
read -p "Enter API domain for Nginx [default: $DEFAULT_API_DOMAIN]: " API_DOMAIN
API_DOMAIN=${API_DOMAIN:-$DEFAULT_API_DOMAIN}

read -p "Configure Cloudflare Origin SSL (copy & paste cert/key) for $API_DOMAIN? (y/n) [default: y]: " SETUP_SSL
SETUP_SSL=${SETUP_SSL:-y}

if [ "$SETUP_SSL" = "y" ] || [ "$SETUP_SSL" = "Y" ]; then
    mkdir -p "/etc/nginx/ssl/$API_DOMAIN"
    if [ ! -f "/etc/nginx/ssl/$API_DOMAIN/cert.pem" ]; then
        echo -e "${CYAN}Paste your Cloudflare Origin Certificate for $API_DOMAIN, then press Ctrl+D on a new line:${NC}"
        cat </dev/tty > "/etc/nginx/ssl/$API_DOMAIN/cert.pem"
    else
        echo -e "${GREEN}✓ Existing certificate found at /etc/nginx/ssl/$API_DOMAIN/cert.pem${NC}"
    fi
    if [ ! -f "/etc/nginx/ssl/$API_DOMAIN/key.pem" ]; then
        echo -e "${CYAN}Paste your Cloudflare Origin Private Key for $API_DOMAIN, then press Ctrl+D on a new line:${NC}"
        cat </dev/tty > "/etc/nginx/ssl/$API_DOMAIN/key.pem"
    else
        echo -e "${GREEN}✓ Existing private key found at /etc/nginx/ssl/$API_DOMAIN/key.pem${NC}"
    fi
    chmod 600 "/etc/nginx/ssl/$API_DOMAIN/key.pem"

    cat << EOF > /etc/nginx/sites-available/$APP_NAME
upstream otbeta_backend_cluster {
$(echo -e "$UPSTREAM_SERVERS")
    keepalive 32;
}

server {
    listen 80;
    server_name $API_DOMAIN;
    server_tokens off;
    return 301 https://\$host\$request_uri;
}

server {
    listen 443 ssl;
    http2 on;
    server_name $API_DOMAIN;
    server_tokens off;
    client_max_body_size 35M;

    ssl_certificate /etc/nginx/ssl/$API_DOMAIN/cert.pem;
    ssl_certificate_key /etc/nginx/ssl/$API_DOMAIN/key.pem;
    ssl_protocols TLSv1.2 TLSv1.3;

    location / {
        proxy_pass http://otbeta_backend_cluster;
        proxy_http_version 1.1;
        proxy_set_header Connection "";
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
    }
}
EOF
else
    cat << EOF > /etc/nginx/sites-available/$APP_NAME
upstream otbeta_backend_cluster {
$(echo -e "$UPSTREAM_SERVERS")
    keepalive 32;
}

server {
    listen 80;
    server_name $API_DOMAIN;
    server_tokens off;
    client_max_body_size 35M;

    location / {
        proxy_pass http://otbeta_backend_cluster;
        proxy_http_version 1.1;
        proxy_set_header Connection "";
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
    }
}
EOF
fi

ln -sf /etc/nginx/sites-available/$APP_NAME /etc/nginx/sites-enabled/$APP_NAME
nginx -t && systemctl reload nginx

FIRST_PORT=$((BASE_PORT + 1))
HEALTH_OK=0
for _ in $(seq 1 15); do
    if curl -sf "http://127.0.0.1:${FIRST_PORT}/api/v1/health" | grep -q '"status":"ok"'; then
        HEALTH_OK=1
        break
    fi
    sleep 1
done

if [ "$HEALTH_OK" -eq 1 ]; then
    echo -e "${GREEN}✓ Backend health check passed on port ${FIRST_PORT}${NC}"
else
    echo -e "${YELLOW}! Health check pending on port ${FIRST_PORT} — recent logs:${NC}"
    journalctl -u "${APP_NAME}@${FIRST_PORT}" -n 20 --no-pager || true
fi

read -p "Do you want to create an initial ADMIN superuser now? (y/n) [default: n]: " CREATE_SUPERUSER </dev/tty || true
CREATE_SUPERUSER=${CREATE_SUPERUSER:-n}
if [ "$CREATE_SUPERUSER" = "y" ] || [ "$CREATE_SUPERUSER" = "Y" ]; then
    sudo -u "$SERVICE_USER" bash -c "cd '$APP_DIR' && ./cdi-createsuperuser" </dev/tty
fi

read -p "Configure daily automated PostgreSQL backups at 02:00 UTC (30-day retention)? (y/n) [default: y]: " SETUP_BACKUPS </dev/tty || true
SETUP_BACKUPS=${SETUP_BACKUPS:-y}
if [ "$SETUP_BACKUPS" = "y" ] || [ "$SETUP_BACKUPS" = "Y" ]; then
    BACKUP_DIR="/opt/otbeta/backups/postgres"
    mkdir -p "$BACKUP_DIR"
    chown -R postgres:postgres /opt/otbeta/backups
    cat << BACKUP_EOF > "$APP_DIR/backup_postgres.sh"
#!/bin/bash
set -e
DATE=\$(date +"%Y%m%d_%H%M%S")
BACKUP_FILE="${BACKUP_DIR}/${DB_NAME}_\${DATE}.sql.gz"
sudo -u postgres pg_dump "${DB_NAME}" | gzip > "\${BACKUP_FILE}"
chmod 600 "\${BACKUP_FILE}"
find "${BACKUP_DIR}" -name "*.sql.gz" -type f -mtime +30 -delete
if [ -f "${APP_DIR}/.env" ]; then
    RCLONE_REMOTE=\$(grep -E "^CDI_BACKUP_RCLONE_REMOTE=" "${APP_DIR}/.env" | cut -d= -f2- | tr -d '"'\'' ')
    if [ -n "\${RCLONE_REMOTE}" ] && command -v rclone &>/dev/null; then
        rclone copy "\${BACKUP_FILE}" "\${RCLONE_REMOTE}" || true
    fi
fi
BACKUP_EOF
    chmod 700 "$APP_DIR/backup_postgres.sh"
    (crontab -l 2>/dev/null | grep -v "backup_postgres.sh"; echo "0 2 * * * $APP_DIR/backup_postgres.sh >> $APP_DIR/logs/backup.log 2>&1") | crontab -
    echo -e "${GREEN}✓ Daily PostgreSQL backup cron installed (02:00 UTC)${NC}"
fi

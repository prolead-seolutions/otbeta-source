#!/bin/bash
# ==============================================================================
# OT Beta — CDI Audit & Compliant Query Automation Platform
# Master Production Deployment Orchestrator
#   1. Backend Go Cluster (Multi-Instance Systemd & Nginx Load Balancer)
#   2. Angular 18 Frontend SPA (Production Build & Nginx Hosting)
#
# Usage: sudo bash scripts/deploy-all.sh
# ==============================================================================

set -e
trap 'echo -e "\033[0;31m\n[ERROR] deploy-all.sh aborted at line $LINENO (exit code $?).\033[0m" >&2' ERR

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
BLUE='\033[0;34m'
CYAN='\033[0;36m'
BOLD='\033[1m'
NC='\033[0m'

if [ "$EUID" -ne 0 ]; then
    echo -e "${RED}Please run as root (use: sudo bash scripts/deploy-all.sh)${NC}"
    exit 1
fi

echo -e "${BLUE}================================================================${NC}"
echo -e "${CYAN}${BOLD}       OT BETA CDI PLATFORM - FULL-STACK DEPLOYMENT            ${NC}"
echo -e "${BLUE}================================================================${NC}"
echo ""
echo -e "${YELLOW}This orchestrator will deploy:${NC}"
echo -e "   1. ${BOLD}Backend Go Cluster${NC}  (OT Beta CDI API + PostgreSQL + Tesseract OCR)"
echo -e "   2. ${BOLD}Angular Frontend SPA${NC} (CDI Audit Workbench, Query Queue, Rules & Guidelines)"
echo ""
read -p "Proceed with full-stack production deployment? (y/n) [default: y]: " CONFIRM_DEPLOY
CONFIRM_DEPLOY=${CONFIRM_DEPLOY:-y}

if [ "$CONFIRM_DEPLOY" != "y" ] && [ "$CONFIRM_DEPLOY" != "Y" ]; then
    echo -e "${YELLOW}Deployment cancelled.${NC}"
    exit 0
fi

START_TIME=$(date +%s)

echo ""
echo -e "${BLUE}>>> STEP 1: Deploying OT Beta Backend Cluster...${NC}"
bash "$SCRIPT_DIR/deploy-backend.sh"

echo ""
echo -e "${BLUE}>>> STEP 2: Deploying OT Beta Angular Frontend...${NC}"
bash "$SCRIPT_DIR/deploy-frontend.sh"

END_TIME=$(date +%s)
DURATION=$((END_TIME - START_TIME))

echo -e "${YELLOW}Performing final Nginx validation...${NC}"
nginx -t && systemctl reload nginx

echo ""
echo -e "${GREEN}================================================================${NC}"
echo -e "${GREEN}${BOLD}   OT BETA FULL-STACK DEPLOYMENT COMPLETED SUCCESSFULLY!       ${NC}"
echo -e "${GREEN}================================================================${NC}"
echo -e "${CYAN}Total Deployment Time:${NC} ${DURATION}s"
echo ""
echo -e "${BOLD}Management Commands:${NC}"
echo -e "  • Cluster Status:   ${CYAN}sudo systemctl status otbeta-backend.target${NC}"
echo -e "  • Cluster Restart:  ${CYAN}sudo systemctl restart otbeta-backend.target${NC}"
echo -e "  • Real-time Logs:   ${CYAN}sudo journalctl -u 'otbeta-backend@*' -f${NC}"
echo -e "  • Nginx Status:     ${CYAN}sudo systemctl status nginx${NC}"
echo -e "  • Health Check:     ${CYAN}curl -s http://127.0.0.1:8081/api/v1/health${NC}"
echo -e "  • Create Superuser: ${CYAN}sudo -u otbeta bash -c 'cd /opt/otbeta/backend && ./cdi-createsuperuser'${NC}"
echo -e "${GREEN}================================================================${NC}"

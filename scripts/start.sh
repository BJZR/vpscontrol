#!/bin/sh
set -e

SVC_DIR="/etc/sv/vpscontrol"
SVC_LINK="/var/service/vpscontrol"

if [ "$(id -u)" -ne 0 ]; then
    echo "Este script necesita root. Ejecuta:"
    echo "  sudo ./scripts/start.sh"
    exit 1
fi

echo "=== VPS Control Panel - Iniciar ==="

if ! sv status vpscontrol >/dev/null 2>&1; then
    sv start vpscontrol
    echo "Servicio vpscontrol iniciado"
else
    echo "Servicio vpscontrol ya esta corriendo"
    sv status vpscontrol
fi

echo ""
echo "Estado:"
sv status vpscontrol

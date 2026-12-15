#!/bin/sh
set -e

if [ "$(id -u)" -ne 0 ]; then
    echo "Este script necesita root. Ejecuta:"
    echo "  sudo ./scripts/stop.sh"
    exit 1
fi

echo "=== VPS Control Panel - Detener ==="

if sv status vpscontrol >/dev/null 2>&1; then
    sv stop vpscontrol
    echo "Servicio vpscontrol detenido"
else
    echo "Servicio vpscontrol no estaba corriendo"
fi

#!/bin/sh
set -e

HELPER_DST="/usr/local/bin/vps-auth-helper"
BIN_DST="/usr/local/bin/vpscontrol"
SVC_DIR="/etc/sv/vpscontrol"
SVC_LINK="/var/service/vpscontrol"
LOG_DIR="/var/log/vpscontrol"
PROJECT_DIR="$(cd "$(dirname "$0")/.." && pwd)"

if [ "$(id -u)" -ne 0 ]; then
    echo "Este script necesita root. Ejecuta:"
    echo "  sudo ./scripts/uninstall.sh"
    exit 1
fi

echo "=== VPS Control Panel - Desinstalar ==="

echo "[1/5] Deteniendo servicio..."
if [ -L "$SVC_LINK" ]; then
    sv stop vpscontrol 2>/dev/null || true
    rm -f "$SVC_LINK"
    echo "      OK -> Servicio deshabilitado y detenido"
elif sv status vpscontrol >/dev/null 2>&1; then
    sv stop vpscontrol 2>/dev/null || true
    echo "      OK -> Servicio detenido"
else
    echo "      Servicio no estaba corriendo"
fi

echo "[2/5] Eliminando servicio runit..."
if [ -d "$SVC_DIR" ]; then
    rm -rf "$SVC_DIR"
    echo "      OK -> $SVC_DIR eliminado"
else
    echo "      Directorio no encontrado, omitido"
fi

echo "[3/5] Eliminando binarios del sistema..."
for f in "$HELPER_DST" "$BIN_DST"; do
    if [ -f "$f" ]; then
        rm -f "$f"
        echo "      OK -> $f eliminado"
    else
        echo "      $f no encontrado, omitido"
    fi
done

echo "[4/5] Eliminando logs..."
if [ -d "$LOG_DIR" ]; then
    rm -rf "$LOG_DIR"
    echo "      OK -> $LOG_DIR eliminado"
else
    echo "      Directorio no encontrado, omitido"
fi

echo "[5/5] Limpiando proyecto local..."
rm -rf "$PROJECT_DIR/bin"

echo ""
echo "=== Desinstalación completa ==="
echo "Los archivos del proyecto en $PROJECT_DIR no se eliminan."
echo "Para eliminar el proyecto completo: rm -rf $PROJECT_DIR"

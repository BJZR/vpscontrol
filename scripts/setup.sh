#!/bin/sh
set -e

HELPER_SRC="./bin/auth-helper"
HELPER_DST="/usr/local/bin/vps-auth-helper"

if [ "$(id -u)" -ne 0 ]; then
    echo "Este script necesita root. Ejecuta:"
    echo "  sudo ./scripts/setup.sh"
    exit 1
fi

echo "=== VPS Control Panel - Setup ==="

echo "[1/3] Instalando auth-helper..."
cp "$HELPER_SRC" "$HELPER_DST"
chown root:root "$HELPER_DST"
chmod 4755 "$HELPER_DST"
echo "      OK -> $HELPER_DST (setuid root)"

echo "[2/3] Instalando binario principal..."
cp ./bin/vpscontrol /usr/local/bin/vpscontrol
chmod 755 /usr/local/bin/vpscontrol
echo "      OK -> /usr/local/bin/vpscontrol"

echo "[3/3] Creando servicio runit..."
mkdir -p /etc/sv/vpscontrol/log
cat > /etc/sv/vpscontrol/run << 'EOF'
#!/bin/sh
exec 2>&1
cd /home/bjzr/Proyectos/ia/vpscontrol
exec /usr/local/bin/vpscontrol
EOF
chmod 755 /etc/sv/vpscontrol/run

cat > /etc/sv/vpscontrol/log/run << 'EOF'
#!/bin/sh
exec svlogd -tt /var/log/vpscontrol/
EOF
chmod 755 /etc/sv/vpscontrol/log/run

mkdir -p /var/log/vpscontrol
echo "      OK -> /etc/sv/vpscontrol/"

echo ""
echo "=== Setup completo ==="
echo "Para iniciar:  sudo sv start vpscontrol"
echo "Para habilitar: sudo ln -s /etc/sv/vpscontrol /var/service/"
echo "Para detener:   sudo sv stop vpscontrol"
echo ""
echo "El auth-helper tiene setuid root para verificar contraseñas del sistema."
echo "Los usuarios pueden loguearse con su usuario y contraseña real del sistema."

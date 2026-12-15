# Frontend Module

Interfaz web SPA con dark theme.

## Archivos

- **index.html** — Estructura principal con sidebar de navegación y 9 secciones
- **css/style.css** — Dark theme completo, responsive, animaciones
- **js/app.js** — Router SPA, llamadas API, renderizado de cada módulo

## Secciones

1. **Dashboard** — Resumen del sistema con métricas en tiempo real
2. **Monitoreo** — Gráficos de CPU, RAM, Disco, Red
3. **Servicios** — Control de servicios systemd
4. **Usuarios** — Gestión de usuarios SSH
5. **Archivos** — Navegador de archivos del servidor
6. **Logs** — Visor de logs del sistema
7. **Firewall** — Gestión de reglas iptables
8. **Backups** — Creación y restauración de backups
9. **Terminal** — Terminal web (en desarrollo)

## APIs consumidas

Todas bajo `/api/*` — ver `cmd/server/README.md` para endpoints.

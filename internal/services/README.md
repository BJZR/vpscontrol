# Services Module

Lógica de negocio para cada funcionalidad del sistema.

## Archivos

- **system.go** — Métricas del sistema desde `/proc`. Gestión de servicios systemd via `systemctl`.
- **files.go** — Operaciones CRUD de archivos. Gestión de usuarios SSH via `/etc/passwd`.
- **logs.go** — Parsing de logs via `journalctl --no-pager -n 100`.
- **firewall.go** — Gestión de reglas iptables via ejecución de comandos.
- **backup.go** — Creación/restauración de backups con `tar.gz`. Tracking en PostgreSQL.

## Dependencias del sistema

- `systemctl` — Para gestión de servicios
- `journalctl` — Para logs del sistema
- `iptables` — Para firewall
- `tar` — Para backups
- Acceso root recomendado para todas las operaciones

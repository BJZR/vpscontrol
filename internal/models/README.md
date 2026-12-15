# Models Module

Define todas las estructuras de datos del sistema.

## Modelos

- **User** — Usuarios del sistema (id, username, password_hash, email, role, created_at)
- **SystemMetrics** — Métricas del sistema: CPU%, RAM (total/used/free/percent), Disk (total/used/free/percent), Network (rx/tx bytes), LoadAvg (1/5/15 min)
- **Service** — Servicios systemd (name, status, enabled, description)
- **SSHUser** — Usuarios SSH del sistema (username, uid, home, shell)
- **FirewallRule** — Reglas iptables (chain, protocol, port, source, action)
- **LogEntry** — Entradas de log (timestamp, service, level, message)
- **Backup** — Registros de backup (id, name, path, size, created_at, status)
- **FileEntry** — Archivos/directorios (name, path, is_dir, size, permissions, mod_time)

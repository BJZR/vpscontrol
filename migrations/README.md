# Migrations Module

Migraciones SQL de PostgreSQL.

## Archivos

- **001_initial.sql** — Schema inicial:
  - `users` — Usuarios del panel (id, username, password_hash, email, role, created_at)
  - `backups` — Registro de backups (id, name, path, size, status, created_at)
  - `audit_logs` — Log de auditoría (id, user_id, action, details, created_at)
  - `settings` — Configuración clave-valor (key, value, updated_at)

## Ejecución

```bash
psql -U postgres -d vpscontrol -f migrations/001_initial.sql
# o
make migrate
```

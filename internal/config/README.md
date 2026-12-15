# Config Module

Loads configuration from environment variables.

## Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `SERVER_PORT` | 8080 | Puerto del servidor |
| `DB_HOST` | localhost | Host de PostgreSQL |
| `DB_PORT` | 5432 | Puerto de PostgreSQL |
| `DB_USER` | postgres | Usuario de PostgreSQL |
| `DB_PASSWORD` | - | Contraseña de PostgreSQL |
| `DB_NAME` | vpscontrol | Nombre de la base de datos |
| `JWT_SECRET` | secret | Secreto para tokens JWT |

## Uso

```go
cfg := config.Load()
fmt.Println(cfg.ServerPort) // "8080"
```

# Handlers Module

Manejadores HTTP para todos los endpoints REST.

## Endpoints

| Método | Ruta | Descripción |
|--------|------|-------------|
| GET | `/api/metrics` | Métricas del sistema |
| WS | `/api/metrics/stream` | Stream WebSocket de métricas |
| GET | `/api/services` | Listar servicios |
| POST | `/api/services/{name}/start` | Iniciar servicio |
| POST | `/api/services/{name}/stop` | Detener servicio |
| POST | `/api/services/{name}/restart` | Reiniciar servicio |
| GET | `/api/users` | Listar usuarios SSH |
| GET | `/api/files?path=` | Navegar archivos |
| GET | `/api/files/content?path=` | Leer contenido de archivo |
| POST | `/api/files/upload` | Subir archivo |
| DELETE | `/api/files/delete?path=` | Eliminar archivo |
| POST | `/api/files/mkdir` | Crear directorio |
| GET | `/api/logs` | Últimas 100 líneas de log |
| GET | `/api/logs/{service}` | Logs de un servicio |
| GET | `/api/firewall/rules` | Reglas del firewall |
| POST | `/api/firewall/enable` | Habilitar firewall |
| POST | `/api/firewall/disable` | Deshabilitar firewall |
| GET | `/api/backups` | Listar backups |
| POST | `/api/backups/create` | Crear backup |
| POST | `/api/backups/{id}/restore` | Restaurar backup |
| GET | `/api/terminal` | Info del terminal |

## Auth

- `POST /api/auth/register` — Registrar usuario
- `POST /api/auth/login` — Login (retorna JWT)

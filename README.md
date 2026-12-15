# VPS Control Panel

Panel de control completo para administración de servidores VPS.

## Stack

- **Backend**: Go 1.21+ con Gorilla Mux
- **Frontend**: HTML5, CSS3, JavaScript vanilla
- **Base de datos**: PostgreSQL
- **Comunicación**: REST API + WebSocket

## Características

### Módulos

| Módulo | Descripción |
|--------|-------------|
| **Dashboard** | Vista general del sistema con métricas en tiempo real |
| **Monitoreo** | CPU, RAM, Disco, Red con gráficas |
| **Servicios** | Gestión de servicios systemd (iniciar, detener, reiniciar) |
| **Usuarios** | Administración de usuarios SSH del sistema |
| **Archivos** | Navegador de archivos con vista de contenido |
| **Logs** | Visor de logs del sistema con journalctl |
| **Firewall** | Gestión de reglas iptables |
| **Backups** | Sistema de respaldo y restauración |
| **Terminal** | Terminal web integrada |

## Estructura del Proyecto

```
vpscontrol/
├── cmd/
│   └── server/
│       └── main.go           # Punto de entrada
├── internal/
│   ├── config/
│   │   └── config.go         # Configuración
│   ├── handlers/
│   │   └── handlers.go       # Endpoints REST
│   ├── middleware/
│   │   └── middleware.go     # Middleware HTTP
│   ├── models/
│   │   └── models.go         # Modelos de datos
│   └── services/
│       ├── system.go         # Métricas del sistema
│       ├── files.go          # Gestión de archivos
│       ├── logs.go           # Sistema de logs
│       ├── firewall.go       # Firewall
│       └── backup.go         # Sistema de backups
├── migrations/
│   └── 001_initial.sql       # Migraciones DB
├── static/
│   ├── index.html            # Frontend principal
│   ├── css/
│   │   └── style.css         # Estilos
│   └── js/
│       └── app.js            # Lógica del cliente
├── Makefile
├── go.mod
├── go.sum
└── README.md
```

## Requisitos

- Go 1.21 o superior
- PostgreSQL 12+
- Linux (para métricas del sistema)

## Instalación

### 1. Clonar el repositorio

```bash
git clone <repository-url>
cd vpscontrol
```

### 2. Configurar entorno

```bash
cp .env.example .env
# Editar .env con tus configuraciones
```

### 3. Configurar base de datos

```bash
# Crear la base de datos
createdb vpscontrol

# Ejecutar migraciones
make migrate
```

### 4. Instalar dependencias y compilar

```bash
make setup
```

## Uso

### Desarrollo

```bash
make dev
```

### Producción

```bash
make build
./bin/vpscontrol
```

El servidor estará disponible en `http://localhost:8080`

## API Endpoints

### Métricas
- `GET /api/metrics` - Obtener métricas del sistema
- `GET /api/metrics/stream` - WebSocket para métricas en tiempo real

### Servicios
- `GET /api/services` - Listar servicios
- `POST /api/services/{name}/start` - Iniciar servicio
- `POST /api/services/{name}/stop` - Detener servicio
- `POST /api/services/{name}/restart` - Reiniciar servicio

### Usuarios
- `GET /api/users` - Listar usuarios SSH
- `POST /api/users` - Crear usuario
- `DELETE /api/users/{id}` - Eliminar usuario

### Archivos
- `GET /api/files?path=` - Listar archivos
- `GET /api/files/content?path=` - Obtener contenido
- `POST /api/files/upload` - Subir archivo
- `DELETE /api/files/delete` - Eliminar archivo
- `POST /api/files/mkdir` - Crear directorio

### Logs
- `GET /api/logs?lines=100` - Obtener logs del sistema
- `GET /api/logs/{service}` - Obtener logs de un servicio

### Firewall
- `GET /api/firewall/rules` - Listar reglas
- `POST /api/firewall/rules` - Agregar regla
- `DELETE /api/firewall/rules/{id}` - Eliminar regla
- `POST /api/firewall/enable` - Habilitar firewall
- `POST /api/firewall/disable` - Deshabilitar firewall

### Backups
- `GET /api/backups` - Listar backups
- `POST /api/backups/create` - Crear backup
- `POST /api/backups/{id}/restore` - Restaurar backup
- `DELETE /api/backups/{id}` - Eliminar backup

### Autenticación
- `POST /api/auth/login` - Iniciar sesión
- `POST /api/auth/register` - Registrar usuario

## Variables de Entorno

| Variable | Descripción | Default |
|----------|-------------|---------|
| `SERVER_PORT` | Puerto del servidor | 8080 |
| `DB_HOST` | Host de PostgreSQL | localhost |
| `DB_PORT` | Puerto de PostgreSQL | 5432 |
| `DB_USER` | Usuario de PostgreSQL | postgres |
| `DB_PASSWORD` | Contraseña de PostgreSQL | - |
| `DB_NAME` | Nombre de la base de datos | vpscontrol |
| `JWT_SECRET` | Secreto para JWT | - |

## Seguridad

- El panel debe ejecutarse con permisos root para acceder a todas las métricas
- Configurar HTTPS en producción
- Cambiar el JWT_SECRET por un valor seguro
- Limitar acceso por IP en producción

## Licencia

MIT

# Server Module

Punto de entrada de la aplicación.

## Función

Inicializa:
1. Configuración desde variables de entorno
2. Conexión a PostgreSQL
3. Router Gorilla Mux con todas las rutas
4. Middleware de logging y content-type
5. CORS habilitado para desarrollo
6. Servidor HTTP en el puerto configurado

## Ejecución

```bash
make run          # Compilar y ejecutar
make dev          # Con auto-reload (air)
./bin/vpscontrol  # Directamente
```

## Puerto

Por defecto: `8080` (configurable via `SERVER_PORT`)

# auth-helper

Helper binario con **setuid root** para verificar contraseñas del sistema.

## Qué hace

Verifica si una contraseña de usuario del sistema es correcta, leyendo `/etc/shadow` y usando `crypt(3)`.

## Por qué existe

El servidor VPS Control (Go) no necesita correr como root para todo. Solo necesita verificar contraseñas al momento del login. En vez de ejecutar todo el servidor como root (mayor superficie de ataque), este pequeño binario tiene setuid root y solo hace una cosa.

## Arquitectura de autenticación

```
┌──────────┐     ┌────────────┐     ┌──────────────┐
│ Browser  │────▶│ vpscontrol │────▶│ auth-helper  │
│ (login)  │     │ (Go, user) │     │ (setuid root)│
└──────────┘     └────────────┘     └──────┬───────┘
                                           │
                                    ┌──────▼───────┐
                                    │ /etc/shadow  │
                                    │ (crypt hash) │
                                    └──────────────┘
```

1. Usuario ingresa usuario + contraseña en el navegador
2. Go recibe la petición POST `/api/auth/login`
3. Go ejecuta `auth-helper <usuario> <contraseña>`
4. auth-helper lee `/etc/shadow`, busca el hash del usuario
5. Usa `crypt()` para re-hashear la contraseña con el salt del hash original
6. Compara: si coinciden → exit 0, si no → exit 1
7. Go recibe el resultado y genera el JWT

## Compilación

```bash
make build-helper
# o directamente:
gcc -o bin/auth-helper cmd/auth-helper/auth-helper.c -lcrypt
```

## Instalación con setuid root

```bash
sudo make install-system
# o manualmente:
sudo cp bin/auth-helper /usr/local/bin/vps-auth-helper
sudo chown root:root /usr/local/bin/vps-auth-helper
sudo chmod 4755 /usr/local/bin/vps-auth-helper
```

El bit **setuid (4755)** hace que el binario se ejecute con los permisos de su owner (root), sin que el usuario que lo llama necesite ser root.

## Desinstalación

```bash
sudo ./scripts/uninstall.sh
```

O manualmente:
```bash
sudo rm /usr/local/bin/vps-auth-helper
```

## Uso desde línea de comandos

```bash
# Verificar contraseña (exit 0 = correcta, 1 = incorrecta, 2 = error)
./bin/auth-helper bjzr mipassword123
echo $?  # 0 = autenticado

# Con un loop:
if ./bin/auth-helper bjzr mipassword; then
    echo "Autenticado"
else
    echo "Credenciales inválidas"
fi
```

## Seguridad

- **Solo lee** `/etc/shadow`, nunca lo modifica
- **No escribe** archivos, no abre puertos, no ejecuta comandos
- **No hay buffering** de contraseñas — se verifica y se descarta inmediatamente
- **No hay forma** de usarlo para ejecutar código arbitrario
- El exit code 2 indica error del helper (no se puede abrir shadow)
- Los usuarios con login bloqueado (`!` o `*`) siempre retornan 1

## Métodos de hash soportados

| Prefijo | Algoritmo | Ejemplo |
|---------|-----------|---------|
| `$6$` | SHA-512 | `$6$rounds=5000$saltsalt$...` |
| `$5$` | SHA-256 | `$5$saltsalt$...` |
| `$1$` | MD5-crypt | `$1$saltsalt$...` |

`crypt(3)` detecta el método automáticamente por el prefijo del hash.

## Por qué no otras soluciones

| Alternativa | Por qué no |
|---|---|
| `su --stdin` | No existe en Void Linux (util-linux) |
| `python crypt` | Removido en Python 3.13+ |
| PAM bindings | Requiere CGO + libpam-dev, más complejo |
| `openssl passwd` | Solo genera hashes, no verifica |
| Todo el server como root | Mayor superficie de ataque innecesaria |
| Leer shadow desde Go | Go no tiene setuid, necesita root el proceso entero |

## Archivos relacionados

- `internal/handlers/auth.go` — Llama a este helper desde el servidor
- `scripts/setup.sh` — Instala con setuid root
- `scripts/uninstall.sh` — Desinstala
- `Makefile` — Targets `build-helper` e `install-system`

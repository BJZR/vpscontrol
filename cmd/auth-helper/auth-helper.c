#include <stdio.h>
#include <string.h>
#include <stdlib.h>
#include <crypt.h>
#include <unistd.h>

/*
 * vps-auth-helper — Verificador de contraseñas del sistema
 *
 * Este programa se ejecuta como setuid root (chmod u+s) para poder
 * leer /etc/shadow y verificar si una contraseña es correcta.
 *
 * POR QUÉ EXISTE:
 * El servidor Go (vpscontrol) no necesita correr como root para todo.
 * Solo necesita verificar contraseñas del sistema para el login.
 * En vez de ejecutar todo el servidor como root, este pequeño binario
 * tiene setuid root y solo hace UNA cosa: verificar una contraseña.
 * Así el servidor corre como usuario normal y llama a este helper
 * cuando necesita autenticar.
 *
 * SEGURIDAD:
 * - Solo lee /etc/shadow, no lo modifica
 * - No escribe archivos, no abre puertos, no hace nada más
 * - El binario está hardcodeado para rechazar usuarios sin password (! o *)
 * - Retorna exit code 0 = autenticado, 1 = credenciales inválidas, 2 = error
 * - No hay forma de usarlo para ejecutar comandos arbitrarios
 *
 * COMPIACIÓN:
 *   gcc -o auth-helper auth-helper.c -lcrypt
 *
 * INSTALACIÓN (requiere root):
 *   cp auth-helper /usr/local/bin/vps-auth-helper
 *   chown root:root /usr/local/bin/vps-auth-helper
 *   chmod 4755 /usr/local/bin/vps-auth-helper
 *
 * USO:
 *   ./auth-helper <username> <password>
 *
 * EJEMPLO:
 *   ./auth-helper bjzr mi_password_real
 *   echo $?  →  0 si es correcta, 1 si no
 *
 * CÓMO FUNCIONA:
 * 1. Abre /etc/shadow en modo lectura
 * 2. Busca la línea del usuario (campo antes del primer ":")
 * 3. Extrae el hash (campo entre el primer y segundo ":")
 * 4. Si el hash es "!", "*", o vacío → el usuario tiene login bloqueado
 * 5. Usa crypt(3) con el hash como "salt" para re-hashear la contraseña
 * 6. Compara el resultado con el hash original
 * 7. Si coinciden → 0 (éxito), si no → 1 (fallo)
 *
 * FORMATO DE /etc/shadow:
 *   usuario:$6$salt$hash:ultima_cambio:min:max:warn:inactive:expire:reservado
 *   --------  ^         ^
 *   |         |         |
 *   user      hash      campos de expiración
 *
 * Los hashes empiezan con $6$ (SHA-512), $5$ (SHA-256), o $1$ (MD5).
 * crypt(3) detecta el método automáticamente por el prefijo del hash.
 *
 * DIFERENCIA CON LA SOLUCIÓN ANTERIOR:
 * La versión anterior leía /etc/shadow desde el servidor Go directamente.
 * Esto fallaba porque el servidor no corre como root (no tiene permiso).
 * La solución anterior con `su` no funcionaba porque `su` en Void Linux
 * no acepta contraseña por stdin (lee de /dev/tty).
 *
 * POR QUÉ NO OTRAS SOLUCIONES:
 * - su --stdin: No existe en la versión de Void Linux (util-linux)
 * - python crypt: Removido en Python 3.13+
 * - PAM: Requiere bindings complejos (CGO + libpam-dev)
 * - openssl passwd: No tiene modo "verificar", solo generar hashes
 * - Ejecutar todo como root: Mayor superficie de ataque innecesaria
 *
 * REVERSION:
 * Para desinstalar:
 *   sudo rm /usr/local/bin/vps-auth-helper
 */

int main(int argc, char *argv[]) {
    if (argc != 3) {
        fprintf(stderr, "Usage: %s <username> <password>\n", argv[0]);
        return 2;
    }

    const char *username = argv[1];
    const char *password = argv[2];

    FILE *fp = fopen("/etc/shadow", "r");
    if (!fp) {
        fprintf(stderr, "Cannot open /etc/shadow\n");
        return 2;
    }

    char line[512];
    while (fgets(line, sizeof(line), fp)) {
        char *saveptr;
        char *user = strtok_r(line, ":", &saveptr);
        if (!user || strcmp(user, username) != 0)
            continue;

        char *hash = strtok_r(NULL, ":", &saveptr);
        fclose(fp);

        /* Usuarios con login bloqueado */
        if (!hash || strcmp(hash, "!") == 0 || strcmp(hash, "*") == 0 || strcmp(hash, "") == 0)
            return 1;

        /* crypt() re-hashea la contraseña con el salt del hash original */
        char *result = crypt(password, hash);
        if (result && strcmp(result, hash) == 0)
            return 0;  /* Autenticado */

        return 1;  /* Contraseña incorrecta */
    }

    fclose(fp);
    return 1;  /* Usuario no encontrado */
}

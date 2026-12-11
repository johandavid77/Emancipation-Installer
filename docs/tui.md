# TUI del instalador

`cmd/emancipation-install-tui` es la interfaz de terminal del motor. No usa
dependencias externas: solo la biblioteca estándar de Go, así que funciona
también por consola serie (`ttyS0`) y sin `TERM` avanzado.

## Idiomas

El primer prompt elige el idioma de la interfaz: `Español` o `English` (el
defecto se toma de `LANG`). El TUI está traducido por completo y también
adapta los nombres de los pasos y los mensajes del motor. Para añadir otro
idioma solo hay que ampliar `catalog` en `lang.go`; el protocolo de eventos
del motor no cambia.

## Flujo

1. Idioma de la interfaz, idioma del sistema, zona horaria y teclado.
2. Disco (se propone el primer disco real) y confirmación escribiendo la ruta
   dos veces; swap y cargador de arranque.
3. Nombre de equipo, escritorio (`sway` o `niri`) y squashfs de origen.
4. Usuario, contraseña (sin eco, se pide dos veces), administración y autologin.
5. Modo: `dry-run` por defecto, o `--execute` previo `EXECUTE`.
6. Resumen con la contraseña enmascarada y confirmación final.
7. El motor se lanza con `--config <temporal 0600>`; sus eventos JSON se pintan
   como progreso por paso y mensajes legibles.
8. Al terminar se ofrece exportar el log a una ruta elegida (por defecto
   `/tmp/emancipation-install-<fecha>.log`) para poder sacarlo con `scp`.
9. Al salir se abre una shell con el usuario live `souljah`.

## Arranque automático en el live

El live arranca directamente en la sesión gráfica mediante Ly, con autologin
del usuario live (`souljah`). Al entrar, `packaging/install-to-rootfs.sh`
añade a sway y a niri el lanzamiento de `/usr/bin/emancipation-live-install`,
que abre el instalador gráfico (`/usr/bin/emancipation-installer`, Calamares
con el branding de Emancipation) a pantalla completa.

En sway (`/etc/sway/config`):

```
exec /usr/bin/emancipation-live-install
for_window [app_id="io.calamares.calamares"] fullscreen enable
```

En niri (`/etc/niri/config.kdl`):

```
spawn-at-startup "/usr/bin/emancipation-live-install"

window-rule {
    match app-id="io.calamares.calamares"
    open-fullscreen true
}
```

`packaging/live-install.sh` comprueba que la raíz es el overlay de la ISO
(`grep -q '^overlay / overlay ' /proc/mounts`). En la sesión gráfica ejecuta
`/usr/bin/emancipation-installer`; si se le pasa un tty (consola), ejecuta el
TUI como root mediante `doas`, que queda como consola de rescate. En el
sistema instalado el script no hace nada, así que reutilizar los mismos
archivos de configuración no relanza el instalador. `openrc-init` no lee
`/etc/inittab`, por lo que el arranque no depende de las líneas `respawn`.

La sesión del autologin se elige con `LIVE_SESSION=sway|niri` al ejecutar
`install-to-rootfs.sh` (por defecto `sway`). Ly necesita el nombre de la
sesión sin el sufijo `.desktop` (`auto_login_session = sway`); con
`sway.desktop` el autologin no encuentra la sesión y se queda en la pantalla
de entrada.

## Compilación

```sh
CGO_ENABLED=0 go build -o bin/emancipation-install-tui-static ./cmd/emancipation-install-tui
```

El binario resultante es estático y se instala en `/usr/bin`.

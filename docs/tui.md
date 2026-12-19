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

El live entra solo en `tty1`: OpenRC levanta `agetty.tty1` con
`--autologin souljah` y el shell de login del usuario live es
`/usr/local/bin/emancipation-live-shell` (instalado desde
`packaging/live-shell`). Ese script arranca **niri** de forma prioritaria y,
si el compositor no publica salidas (por ejemplo en una VM sin DRM/EGL), cae a
**sway** con `WLR_RENDERER=pixman`. En el sistema instalado el mismo script se
comporta como una shell normal.

Al entrar en la sesión, `packaging/install-to-rootfs.sh` añade el lanzamiento
de `/usr/bin/emancipation-live-install`, que abre el instalador gráfico propio
(`/usr/bin/emancipation-install-gui`, Qt) a pantalla completa.

En sway (`/etc/sway/config`):

```
exec /usr/bin/emancipation-live-install
for_window [app_id="emancipation-install-gui"] fullscreen enable
```

En niri (`/etc/niri/config.kdl`):

```
spawn-at-startup "/usr/bin/emancipation-live-install"

window-rule {
    match app-id="emancipation-install-gui"
    open-fullscreen true
}
```

`packaging/live-install.sh` comprueba que la raíz es el overlay de la ISO
(`grep -q '^overlay / overlay ' /proc/mounts`). En la sesión gráfica ejecuta
`/usr/bin/emancipation-install-gui`; si se le pasa un tty (consola), ejecuta el
TUI como root mediante `doas`, que queda como consola de rescate. En el
sistema instalado el script no hace nada, así que reutilizar los mismos
archivos de configuración no relanza el instalador. `openrc-init` no lee
`/etc/inittab`, por lo que el arranque no depende de las líneas `respawn`.

Ly queda desactivado **solo en el live**: `install-to-rootfs.sh` añade un
guard al inicio de `/etc/init.d/ly` que sale cuando la raíz es el overlay de
la ISO (`grep -q '^overlay / overlay ' /proc/mounts`). Sin ese guard Ly toma
la VT visible, muestra su prompt de texto y tapa la sesión de `tty1`, así que
el instalador GUI no se ve. En el sistema instalado el guard no se cumple y Ly
arranca con normalidad.

La sesión live fija un `PATH` completo (`/usr/local/sbin:/usr/local/bin:
/usr/sbin:/usr/bin:/sbin:/bin`) porque `agetty --autologin` puede heredar solo
`/bin:/usr/bin` y el motor de instalación necesita `wipefs`, `sfdisk`,
`mkfs.fat`, `mkswap` y `blkid`, que viven en `/usr/sbin`.

También se instala en el home del usuario live una configuración mínima de
`emancipation-shell` con el bloqueo de pantalla desactivado
(`idle.enabled=false`, `lock.enabled=false`), para que no aparezca el diálogo
de contraseña y no tape el instalador GUI.

La sesión elegida para el live se controla con `LIVE_SESSION=niri|sway` al
ejecutar `install-to-rootfs.sh` (por defecto `niri`). Ly sigue configurado con
ese mismo valor (`auto_login_session = niri`, sin el sufijo `.desktop`) para
el arranque del sistema instalado.

## Compilación

```sh
CGO_ENABLED=0 go build -o bin/emancipation-install-tui-static ./cmd/emancipation-install-tui
```

El binario resultante es estático y se instala en `/usr/bin`.

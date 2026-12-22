#!/bin/sh
# Arranca el instalador del live. En la sesión gráfica abre la GUI propia de
# Emancipation; en consola (con un tty como argumento) usa el TUI. Solo actúa
# en el live: si la raíz no es el overlay de la ISO, no hace nada.
# Las herramientas de disco (wipefs, sfdisk, mkfs.fat, mkswap, blkid) están en
# /usr/sbin; no dependemos del PATH que herede la sesión.
PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin
export PATH
grep -q '^overlay / overlay ' /proc/mounts || exit 0

# Monta el medio live. El initramfs monta el squashfs y luego reemplaza /run,
# así que /run/miso desaparece y el motor no encuentra el sistema de origen.
# Se vuelve a montar la ISO aquí; el montaje dura toda la instalación.
mount_live() {
  SQ=/run/miso/bootmnt/LiveOS/emancipation-rootfs.squashfs
  [ -e "$SQ" ] && return 0
  dev=$(readlink -f /dev/disk/by-label/EMANCIPATION_LIVE 2>/dev/null)
  [ -b "$dev" ] ||
    dev=$(blkid 2>/dev/null | grep 'LABEL="EMANCIPATION_LIVE"' | cut -d: -f1 | head -n 1)
  [ -b "$dev" ] || dev=/dev/sr0
  [ -b "$dev" ] || return 0
  mkdir -p /run/miso/bootmnt
  mount -o ro "$dev" /run/miso/bootmnt 2>/dev/null || true
}

# Todo lo demás (montar el medio, particionar, escribir) necesita root; doas
# sin tty no funciona: se re-ejecuta con `doas -n env` (config nopass del live). Como doas reinicia
# el entorno, las variables de la sesión gráfica se pasan explícitamente; si
# no, la rama de la GUI no las encuentra y se abriría el TUI.
if [ "$(id -u)" -ne 0 ] && [ -x /usr/bin/doas ]; then
  exec /usr/bin/doas -n env \
    PATH="$PATH" \
    HOME="$HOME" USER="${USER:-root}" \
    XDG_RUNTIME_DIR="${XDG_RUNTIME_DIR:-}" \
    WAYLAND_DISPLAY="${WAYLAND_DISPLAY:-}" \
    DISPLAY="${DISPLAY:-}" \
    /usr/bin/emancipation-live-install "$@"
fi

mount_live

TTY=${1:-}
if [ -n "$TTY" ] && [ -c "$TTY" ]; then
  exec <"$TTY" >"$TTY" 2>&1
fi
if [ -z "$TTY" ] && [ -x /usr/bin/emancipation-install-gui ] &&
   [ -n "${WAYLAND_DISPLAY:-}${DISPLAY:-}" ]; then
  exec env \
    XDG_RUNTIME_DIR="${XDG_RUNTIME_DIR:-}" \
    WAYLAND_DISPLAY="${WAYLAND_DISPLAY:-}" \
    DISPLAY="${DISPLAY:-}" \
    QT_QPA_PLATFORM=wayland \
    QT_PLUGIN_PATH=/usr/plugins \
    /usr/bin/emancipation-install-gui
fi
exec /usr/bin/emancipation-install-tui

#!/bin/sh
# Instala el motor, el branding y los ejemplos dentro de un rootfs de
# Emancipation-OS. Uso (con sudo): sh packaging/install-to-rootfs.sh /mnt/lfs/Emancipation-OS
set -eu
ROOT=${1:?uso: $0 <ruta-del-rootfs>}
REPO=$(cd "$(dirname "$0")/.." && pwd)
BIN="$REPO/bin/emancipation-install-static"
TUI="$REPO/bin/emancipation-install-tui-static"
GUI="$REPO/bin/emancipation-install-gui"
[ -x "$BIN" ] || { echo "falta $BIN: compila con CGO_ENABLED=0 go build -o bin/emancipation-install-static ./cmd/emancipation-install" >&2; exit 1; }
[ -x "$TUI" ] || { echo "falta $TUI: compila con CGO_ENABLED=0 go build -o bin/emancipation-install-tui-static ./cmd/emancipation-install-tui" >&2; exit 1; }
[ -x "$GUI" ] || echo "aviso: falta $GUI; el live arrancará el TUI (compílala con packaging/build-gui.sh)" >&2
[ -d "$ROOT/usr/bin" ] || { echo "$ROOT no parece un rootfs" >&2; exit 1; }
SHARE="$ROOT/usr/share/emancipation-installer"
install -Dm755 "$BIN" "$ROOT/usr/bin/emancipation-install"
install -Dm755 "$TUI" "$ROOT/usr/bin/emancipation-install-tui"
if [ -x "$GUI" ]; then install -Dm755 "$GUI" "$ROOT/usr/bin/emancipation-install-gui"; fi
install -Dm755 "$REPO/packaging/ver-eventos.sh" "$ROOT/usr/bin/ver-eventos"
install -Dm755 "$REPO/packaging/live-install.sh" "$ROOT/usr/bin/emancipation-live-install"

# El lanzamiento del instalador desde la sesión gráfica no tiene tty: doas -n
# necesita una regla nopass. Solo afecta al live; /etc/skel no se toca.
DOAS="$ROOT/etc/doas.conf"
[ -e "$DOAS" ] || printf '%s\n' 'permit nopass souljah' > "$DOAS"

# El live arranca el instalador dentro de la sesión gráfica. openrc-init no
# lee /etc/inittab, así que no se toca: se añade el lanzamiento a sway y niri y
# se deja Ly con autologin en la sesión elegida (LIVE_SESSION, sin .desktop).
LIVE_SESSION=${LIVE_SESSION:-niri}
case "$LIVE_SESSION" in
  niri|sway) ;;
  *) echo "LIVE_SESSION debe ser niri o sway" >&2; exit 1 ;;
esac
SWAY="$ROOT/etc/sway/config"
# Asegura que la shell arranque en la sesión sway (fallback).
if [ -f "$SWAY" ] && ! grep -q 'emancipation-shell' "$SWAY"; then
  printf '\n# Shell de escritorio Emancipation.\nexec emancipation-shell\n' >> "$SWAY"
fi
if [ -f "$SWAY" ] && ! grep -q 'emancipation-live-install' "$SWAY"; then
  printf '\n# Instalador del live al entrar. El guard del script evita que corra en\n# el sistema instalado.\nexec /usr/bin/emancipation-live-install\nfor_window [app_id="emancipation-install-gui"] fullscreen enable\n' >> "$SWAY"
fi
NIRI="$ROOT/etc/niri/config.kdl"
# Asegura que la shell arranque en la sesión niri del live/instalado.
if [ -f "$NIRI" ] && ! grep -q 'emancipation-shell' "$NIRI"; then
  printf '\n// Shell de escritorio Emancipation.\nspawn-at-startup "emancipation-shell"\n' >> "$NIRI"
fi
if [ -f "$NIRI" ] && ! grep -q 'emancipation-live-install' "$NIRI"; then
  printf '\n// Instalador del live al entrar. El guard del script evita que corra en\n// el sistema instalado.\nspawn-at-startup "/usr/bin/emancipation-live-install"\n\nwindow-rule {\n    match app-id="emancipation-install-gui"\n    open-fullscreen true\n}\n' >> "$NIRI"
fi
# El live no muestra el pop-up "Important Hotkeys" al arrancar: los atajos
# solo interesan una vez instalado, y para entonces el usuario recibe la
# config de /etc/skel (que no se toca).
if [ -f "$NIRI" ]; then
  sed -i 's|^\([[:space:]]*\)// skip-at-startup|\1skip-at-startup|' "$NIRI"
fi

# El live trae udhcpc y getty en el initramfs, pero el sistema instalado los
# usa desde el rootfs: sin estos enlaces no hay red ni consola tras instalar.
for applet in udhcpc getty; do
  if [ -e "$ROOT/bin/busybox" ] && [ ! -e "$ROOT/sbin/$applet" ]; then
    ln -sf ../bin/busybox "$ROOT/sbin/$applet"
  fi
done
# El script de ly busca /sbin/getty primero; con el enlace de arriba lo
# encuentra. Si existiera una versión que solo mira /bin, se corrige igual.
LY_INIT="$ROOT/etc/init.d/ly"
if [ -f "$LY_INIT" ] && grep -q 'commandB="/sbin/getty"' "$LY_INIT" &&
   [ ! -x "$ROOT/sbin/getty" ]; then
  sed -i 's|commandB="/sbin/getty"|commandB="/bin/getty"|' "$LY_INIT"
fi
# En el live Ly toma la VT visible (tty2) y tapa el autologin de tty1 que
# lanza niri/sway con el instalador GUI. Se desactiva solo cuando la raíz es
# el overlay de la ISO; en el sistema instalado arranca con normalidad.
LY_LIVE_GUARD="grep -q '^overlay / overlay ' /proc/mounts && exit 0"
if [ -f "$LY_INIT" ] && ! grep -qF "$LY_LIVE_GUARD" "$LY_INIT"; then
  sed -i "2i $LY_LIVE_GUARD" "$LY_INIT"
fi
# dbus arranca con --nofork; sin command_background se queda en primer plano y
# bloquea el resto del runlevel.
DBUS_INIT="$ROOT/etc/init.d/dbus"
if [ -f "$DBUS_INIT" ]; then
  grep -q '^command_background=' "$DBUS_INIT" || \
    sed -i '/^command_args=/a command_background="yes"' "$DBUS_INIT"
  # OpenRC escribe el pidfile vía start-stop-daemon antes de lanzar el daemon.
  # Sin --nopidfile, dbus-daemon encuentra su propio pid ya creado y aborta con
  # "The pid file ... exists", dejando el servicio sin socket: sin bus no hay
  # elogind, ni /run/user, ni sesión Wayland.
  grep -q -- '--nopidfile' "$DBUS_INIT" || \
    sed -i 's|^\(command_args="[^"]*\)"$|\1 --nopidfile"|' "$DBUS_INIT"
fi
# seatd depende de 'dev', un servicio que no existe en este OpenRC.
SEATD_INIT="$ROOT/etc/init.d/seatd"
if [ -f "$SEATD_INIT" ]; then
  sed -i 's/^\([[:space:]]*\)need dev$/\1need localmount/' "$SEATD_INIT"
fi

LY="$ROOT/etc/ly/config.ini"
if [ -f "$LY" ]; then
  sed -i "s|^auto_login_session = .*|auto_login_session = $LIVE_SESSION|" "$LY"
fi
rm -rf "$SHARE"
install -d -m755 "$SHARE"
cp -r "$REPO/branding" "$SHARE/branding"
rm -rf "$SHARE/branding/emancipation/slides-src" # fuentes SVG no se necesitan en el live
# Fondos propios: se añaden a /usr/share/wallpapers sin tocar los existentes.
if [ -d "$REPO/branding/emancipation/wallpapers" ]; then
  install -d -m755 "$ROOT/usr/share/wallpapers"
  for f in "$REPO"/branding/emancipation/wallpapers/*.png; do
    [ -e "$f" ] || continue
    install -Dm644 "$f" "$ROOT/usr/share/wallpapers/$(basename "$f")"
  done
  rm -rf "$SHARE/branding/emancipation/wallpapers"
fi
cp -r "$REPO/examples" "$SHARE/examples"
chown -R root:root "$SHARE"

# El home del usuario live está en el subvolumen @home, que no viaja en el
# squashfs. Sin este directorio, login falla con "failed to change current
# directory". Se crea vacío y con el dueño correcto dentro del rootfs.
LIVE_USER=souljah
LIVE_UID=$(awk -F: -v u="$LIVE_USER" '$1==u {print $3}' "$ROOT/etc/passwd")
LIVE_GID=$(awk -F: -v u="$LIVE_USER" '$1==u {print $4}' "$ROOT/etc/passwd")
[ -n "$LIVE_UID" ] && [ -n "$LIVE_GID" ] || { echo "no se encontró $LIVE_USER en $ROOT/etc/passwd" >&2; exit 1; }
install -d -m700 -o "$LIVE_UID" -g "$LIVE_GID" "$ROOT/home/$LIVE_USER"
# En el live no debe activarse el bloqueo de pantalla: tapa el instalador GUI.
install -d -m700 -o "$LIVE_UID" -g "$LIVE_GID" "$ROOT/home/$LIVE_USER/.config/emancipation-shell"
cat > "$ROOT/home/$LIVE_USER/.config/emancipation-shell/config.toml" <<'TOML'
[idle]
enabled = false
lock_timeout = 0
screen_off_timeout = 0

[lock]
enabled = false
TOML
chown -R "$LIVE_UID:$LIVE_GID" "$ROOT/home/$LIVE_USER/.config"

# Arranque gráfico automático: autologin en tty1 y sesión niri (fallback sway).
# Sin esto el live se queda en una tty negra y no se ve el instalador GUI.
LIVE_SHELL=/usr/local/bin/emancipation-live-shell
install -Dm755 "$REPO/packaging/live-shell" "$ROOT$LIVE_SHELL"
sed -i "s|^$LIVE_USER:\([^:]*\):\([^:]*\):\([^:]*\):\([^:]*\):\([^:]*\):.*|$LIVE_USER:\1:\2:\3:\4:\5:$LIVE_SHELL|" "$ROOT/etc/passwd"
if [ -x "$ROOT/usr/sbin/agetty" ] && [ ! -e "$ROOT/sbin/agetty" ]; then
  ln -sf ../usr/sbin/agetty "$ROOT/sbin/agetty"
fi
cat > "$ROOT/etc/conf.d/agetty.tty1" <<EOF
baud="38400"
term_type="linux"
agetty_options="--autologin $LIVE_USER --noclear"
EOF
install -d -m755 "$ROOT/etc/runlevels/default"
ln -sfn agetty "$ROOT/etc/init.d/agetty.tty1"
ln -sfn /etc/init.d/agetty.tty1 "$ROOT/etc/runlevels/default/agetty.tty1"
cat > "$ROOT/etc/local.d/runtime.start" <<EOF
#!/bin/sh
mkdir -p /run/user/$LIVE_UID
chown $LIVE_UID:$LIVE_GID /run/user/$LIVE_UID
chmod 700 /run/user/$LIVE_UID
EOF
chmod 755 "$ROOT/etc/local.d/runtime.start"

echo "instalado en $ROOT:"
ls -l "$ROOT/usr/bin/emancipation-install" "$ROOT/usr/bin/emancipation-install-tui" "$ROOT/usr/bin/emancipation-live-install" "$ROOT/usr/bin/ver-eventos"
[ -x "$GUI" ] && ls -l "$ROOT/usr/bin/emancipation-install-gui" || true
du -sh "$SHARE"

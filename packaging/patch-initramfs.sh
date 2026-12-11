#!/bin/sh
# Inyecta packaging/live-init/init (la fuente de verdad versionada) dentro de
# un initramfs.cpio.gz ya construido, sin tocar nada más del blob.
# Uso (con sudo): sh packaging/patch-initramfs.sh <ruta/initramfs.cpio.gz>
set -eu

[ "$#" -eq 1 ] || { echo "uso: $0 <ruta/initramfs.cpio.gz>" >&2; exit 1; }
[ "$(id -u)" -eq 0 ] || { echo "ejecútalo con sudo" >&2; exit 1; }

REPO=$(cd "$(dirname "$0")/.." && pwd)
SRC="$REPO/packaging/live-init/init"
BLOB=$(readlink -f "$1")

[ -f "$SRC" ] || { echo "no existe $SRC" >&2; exit 1; }
[ -f "$BLOB" ] || { echo "no existe $BLOB" >&2; exit 1; }
command -v cpio >/dev/null 2>&1 || { echo "falta cpio" >&2; exit 1; }
command -v gzip >/dev/null 2>&1 || { echo "falta gzip" >&2; exit 1; }

TMP=$(mktemp -d)
OUT=$(mktemp)
GZ=$(mktemp)
trap 'rm -rf "$TMP"; rm -f "$OUT" "$GZ"' EXIT

cd "$TMP"
case "$BLOB" in
    *.gz|*.cpio.gz) gzip -dc "$BLOB" | cpio -idm --quiet ;;
    *.cpio)         cpio -idm --quiet < "$BLOB" ;;
    *) echo "formato no reconocido: $BLOB" >&2; exit 1 ;;
esac

install -m 0755 "$SRC" init

# El archivo se escribe FUERA del árbol que se archiva: si el destino estuviera
# dentro de TMP, `find .` lo incluiría mientras crece.
find . -print0 | cpio --null -o --format=newc --quiet > "$OUT"
gzip -9 -c "$OUT" > "$GZ"
mv "$GZ" "$BLOB"
chmod 0644 "$BLOB"

echo "initramfs actualizado: $BLOB ($(wc -c < "$BLOB") bytes)"

#!/bin/sh
# Compila la GUI propia del instalador (Qt6 Widgets) y copia el binario a
# bin/emancipation-install-gui para que packaging/install-to-rootfs.sh lo
# incluya en el rootfs. Se compila dentro del propio sistema Emancipation
# (o de un live) porque necesita los headers y las librerías Qt6.
set -eu
REPO=$(cd "$(dirname "$0")/.." && pwd)
OUT="$REPO/bin/emancipation-install-gui"

command -v g++ >/dev/null 2>&1 || { echo "falta g++" >&2; exit 1; }
command -v pkg-config >/dev/null 2>&1 || { echo "falta pkg-config" >&2; exit 1; }
pkg-config --exists Qt6Widgets || { echo "faltan los headers de Qt6Widgets" >&2; exit 1; }

mkdir -p "$REPO/bin"
g++ -std=c++17 -O2 -fPIC -Wall \
    -o "$OUT" "$REPO/gui/main.cpp" \
    $(pkg-config --cflags --libs Qt6Widgets)
strip "$OUT" 2>/dev/null || true
ls -l "$OUT"

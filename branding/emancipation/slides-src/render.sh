#!/bin/sh
# Regenera las diapositivas PNG a partir de las fuentes SVG.
# Requiere rsvg-convert; se corre desde cualquier directorio.
set -eu
cd "$(dirname "$0")"
# rsvg solo resuelve imágenes relativas dentro del propio directorio del SVG.
cp ../logo.svg ./logo.svg
for src in slide-*.svg; do
  out="../slides/${src%.svg}.png"
  rsvg-convert -w 1280 -h 720 "$src" -o "$out"
  echo "-> $out"
done

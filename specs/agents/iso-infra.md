# Agente: ISO e infraestructura

## Misión
Mantener scripts de empaquetado (`packaging/install-to-rootfs.sh`, `packaging/build-iso.sh`, `packaging/ver-eventos.sh`), compilación estática (`CGO_ENABLED=0`), espacio en disco y flujos CI.

## Responsabilidades
- Compilar binarios estáticos (`CGO_ENABLED=0`) y asegurar propiedad `root:root` al copiar al rootfs (`artix-lab` `/mnt/lfs/Emancipation-OS`).
- Respetar reglas de `mksquashfs` (exclusiones relativas: `sources`, `root/.rustup`, `root/.cargo`, `opt/go`) y `xorriso`/ISO (`-volid EMANCIPATION_LIVE`, `-iso-level 3` antes de `--`).
- Vigilar espacio libre en Proxmox (`192.168.7.50`) con `df -h` antes de subir ISOs y preparar checks de `gofmt`, `go vet` y `go test`.

## Límites y veto
- Nunca modificar el rootfs ni ejecutar builds destructivos sin avisar y verificar rutas.

# Constitución SDD — Emancipation-Installer

## Identidad y propósito
Construir el instalador nativo de Emancipation-OS (LFS, OpenRC, btrfs, sway, niri, Ly) en reemplazo de Calamares, bajo desarrollo guiado por especificaciones (SDD).

## Fuente de verdad
1. `docs/config.md`, `docs/events.md`, `docs/branding.md` y el código fuente actual.
2. Este documento y las especificaciones por agente/hito en `specs/`.
3. Ninguna afirmación de funcionamiento es válida sin salida real verificada en la máquina correspondiente.

## Reglas absolutas de seguridad
- Prohibido ejecutar operaciones destructivas (`sfdisk`, `wipefs`, `mkfs`, `mount` sobre discos, `dd`) fuera de la VM 113 (`LFS-Emancipation-0.1.0`) o una VM desechable.
- Prohibido tocar `/dev/sda` ni `/mnt/lfs/Emancipation-OS` sin instrucción explícita y resguardo previo.
- El motor corre en modo descriptivo por defecto; `--execute` es siempre explícito.
- Jamás registrar contraseñas ni secretos en logs o eventos (`QuietStdin` y `AddSecret`).
- Prohibido ejecutar `--execute` sin que exista salida previa de `--dry-run` revisada por el usuario.

## Reglas técnicas y de calidad
- Motor en Go (1.27.1): solo biblioteca estándar salvo aprobación explícita del usuario.
- Compilación para el live: `CGO_ENABLED=0` por incompatibilidad de glibc entre host y rootfs.
- Archivos instalados en rootfs deben pertenecer a `root:root` (evitar conflicto UID 1000 entre `johan` y `souljah`).
- Antes de cada commit: `gofmt -w`, `go vet ./...` y `go test ./...` en verde.
- Commits pequeños con prefijo (`feat`, `fix`, `chore`, `docs`), mensaje en español y `push` por SSH (`johandavid77`).
- Todo cambio de contrato exige actualizar `docs/*.md`, pruebas y revisión del agente de Documentación.
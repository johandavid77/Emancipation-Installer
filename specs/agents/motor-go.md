# Agente: Motor (Go)

## Misión

Implementar los pasos restantes del plan de 12 pasos y el montaje automático del medio live en Go, respetando el contrato v1 y escribiendo pruebas primero.

## Alcance

- Pasos pendientes: `fstab`, `system` (locale, teclado, zona horaria, hostname), `user` (`useradd` y `chpasswd` vía stdin sin loggear), `desktop` (Ly con `sway` o `niri`), `bootloader` (`grub-install` UEFI/BIOS/híbrido, `efivarfs`, `grub-mkconfig`, `os-prober`), `services` (`rc-update` en `default`: `udev`, `dbus`, `seatd`, `elogind`, `ly`, `sshd`) y `finish` (desmontar, `swapoff`, copiar log).
- Montaje automático del medio live (`LABEL=EMANCIPATION_LIVE` -> `/run/miso/bootmnt`).
- Pruebas unitarias con discos simulados (ej. `/dev/nodisk0`) y `DryRunner` / `ExecRunner`.

## Límites y veto

- Solo biblioteca estándar de Go salvo aprobación explícita del usuario.
- No debilitar barreras de seguridad ni `--stop-after`.
- `gofmt -w`, `go vet ./...` y `go test ./...` obligatorios antes de commit.

# Initramfs del live

El medio live arranca con un `initramfs` propio hecho con busybox estático.
La pieza que contiene la lógica de arranque es su `init`, que:

1. monta `proc`, `sys`, `dev` y `run`;
2. busca el medio por `LABEL=EMANCIPATION_LIVE` y monta su squashfs;
3. monta un overlay en tmpfs para que el live se pueda escribir sin tocar la ISO;
4. aplica parches de arranque sobre el sistema del overlay (dbus con
   `--nopidfile`, ly, seatd);
5. fija la contraseña del usuario live y hace `switch_root` al sistema real.

La fuente de verdad de ese script es `packaging/live-init/init`. El blob
`boot/initramfs.cpio.gz` que viaja en la ISO es un binario construido a partir
de un árbol con busybox y los módulos del kernel, así que no se versiona: se
regenera y luego se le inyecta el `init` del repo.

## Aplicar el `init` a un initramfs ya construido

```sh
sudo sh packaging/patch-initramfs.sh /ruta/a/boot/initramfs.cpio.gz
```

El script extrae el blob a un directorio temporal, reemplaza `init` por el del
repo, lo vuelve a empaquetar en formato `newc` y lo comprime con gzip. Solo
cambia el `init`; busybox y los módulos quedan intactos.

## Contraseña del live

El usuario live es `souljah` y su contraseña es `123`, fija y documentada.
El `init` la aplica con `/bin/busybox chroot ... /usr/sbin/chpasswd`: `chroot`
es un applet de `/usr/sbin`, que no existe en el initramfs, así que no queda
enlazado; y dentro del chroot el `PATH` no incluye `/usr/sbin`, por eso
`chpasswd` va con ruta absoluta. Llamarlos por nombre fallaba en silencio y
dejaba la contraseña horneada en el squashfs.

## Orden de reconstrucción

```sh
# 1. el rootfs (incluye instalador y GUI si bin/emancipation-install-gui existe)
sudo sh packaging/install-to-rootfs.sh /mnt/lfs/Emancipation-OS

# 2. el init del initramfs del árbol de la ISO
sudo sh packaging/patch-initramfs.sh ~/emancipation-build/iso-root/boot/initramfs.cpio.gz

# 3. la ISO
sudo sh packaging/build-iso.sh 0.1.12 /mnt/lfs/Emancipation-OS
```

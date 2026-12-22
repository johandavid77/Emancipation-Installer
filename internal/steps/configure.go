package steps

import (
	"fmt"
	"path"
	"sort"
	"strings"

	"github.com/johandavid77/Emancipation-Installer/internal/config"
)

// writeFile construye un comando que escribe contenido en un archivo del
// destino usando tee, para no depender de redirecciones de shell.
func writeFileCmd(target, rel, content string) Cmd {
	return Cmd{Args: []string{"tee", path.Join(target, rel)}, Stdin: content}
}

// languageCode convierte "es_ES.UTF-8" en "es", que es lo que espera Ly.
func languageCode(lang string) string {
	base := strings.SplitN(lang, "_", 2)[0]
	return strings.ToLower(base)
}

// FstabCmds escribe un fstab basado en etiquetas. Las etiquetas las crea el
// paso format, así que no hace falta consultar UUIDs después de formatear.
func FstabCmds(parts []Part, target string) []Cmd {
	var b strings.Builder
	b.WriteString("# Generado por el instalador de Emancipation-OS\n")
	for _, p := range parts {
		if p.Mount != "/" {
			continue
		}
		switch p.FS {
		case "btrfs":
			for _, s := range RootSubvolumes(parts) {
				pass := 2
				if s.Mount == "/" {
					pass = 1
				}
				fmt.Fprintf(&b, "LABEL=%s %s btrfs subvol=%s,defaults 0 %d\n", p.Label, s.Mount, s.Name, pass)
			}
		case "ext4":
			fmt.Fprintf(&b, "LABEL=%s / ext4 defaults 0 1\n", p.Label)
		}
		break
	}
	for _, p := range parts {
		switch {
		case p.Mount == "/" || p.Mount == "" && p.FS != "swap":
			continue
		case p.Mount == "/boot/efi":
			fmt.Fprintf(&b, "LABEL=%s %s vfat umask=0077 0 2\n", p.Label, p.Mount)
		case p.FS == "swap":
			fmt.Fprintf(&b, "LABEL=%s none swap pri=1 0 0\n", p.Label)
		case p.Mount != "":
			fmt.Fprintf(&b, "LABEL=%s %s %s defaults 0 2\n", p.Label, p.Mount, p.FS)
		}
	}
	return []Cmd{
		cmd("mkdir", "-p", path.Join(target, "etc")),
		writeFileCmd(target, "etc/fstab", b.String()),
	}
}

// SystemCmds aplica hostname, locale, teclado, zona horaria y la configuración
// básica de GRUB dentro del sistema recién descomprimido.
func SystemCmds(c *config.Config, target string) []Cmd {
	grub := strings.Join([]string{
		"GRUB_DEFAULT=0",
		"GRUB_TIMEOUT=5",
		"GRUB_DISTRIBUTOR=\"Emancipation-OS\"",
		"GRUB_CMDLINE_LINUX_DEFAULT=\"quiet\"",
		"GRUB_CMDLINE_LINUX=\"\"",
		"GRUB_DISABLE_OS_PROBER=true",
		"",
	}, "\n")
	return []Cmd{
		cmd("mkdir", "-p", path.Join(target, "etc")),
		writeFileCmd(target, "etc/hostname", c.Hostname+"\n"),
		writeFileCmd(target, "etc/locale.conf", "LANG="+c.Locale.Language+"\n"),
		writeFileCmd(target, "etc/vconsole.conf", "KEYMAP="+c.Locale.Keymap+"\n"),
		cmd("ln", "-sfn", "/usr/share/zoneinfo/"+c.Locale.Timezone, path.Join(target, "etc/localtime")),
		cmd("sed", "-i", `s|^keymap=.*|keymap="`+c.Locale.Keymap+`"|`, path.Join(target, "etc/conf.d/keymaps")),
		cmd("mkdir", "-p", path.Join(target, "etc/default")),
		writeFileCmd(target, "etc/default/grub", grub),
		// dbus necesita un machine-id propio de cada instalación; sin él no
		// arranca en un sistema recién instalado.
		{Args: []string{"sh", "-c",
			`od -An -N16 -tx1 /dev/urandom | tr -d ' \n' > "$1" && chmod 444 "$1"`,
			"sh", path.Join(target, "etc/machine-id")}},
	}
}

// UserCmds crea el usuario y le asigna la contraseña. La contraseña viaja por
// la entrada estándar de chpasswd y queda marcada como secreta para el log.
func UserCmds(c *config.Config, target string) []Cmd {
	cmds := []Cmd{
		cmd("chroot", target, "/usr/sbin/useradd", "-m", "-c", c.User.FullName, "-s", "/usr/bin/zsh", c.User.Name),
	}
	if c.IsAdmin() {
		cmds = append(cmds, cmd("chroot", target, "/usr/sbin/usermod", "-aG", "wheel", c.User.Name))
	}
	// Wayland necesita acceso a la GPU y a la sesión. Sin estos grupos sway no
	// puede abrir /dev/dri ni registrar la sesión y sale al instante. Se añaden
	// solo los que existan en el rootfs para no romper la instalación.
	cmds = append(cmds, Cmd{Args: []string{"chroot", target, "/bin/sh", "-c",
		`g=""; for x in video seat audio input render; do grep -q "^$x:" /etc/group && g="$g,$x"; done; g="${g#,}"; [ -z "$g" ] || /usr/sbin/usermod -aG "$g" "$1"`,
		"sh", c.User.Name}})
	cmds = append(cmds, Cmd{
		Args:       []string{"chroot", target, "/usr/sbin/chpasswd"},
		Stdin:      c.User.Name + ":" + c.User.Password + "\n",
		QuietStdin: true,
	})
	return cmds
}

// DesktopCmds deja la sesión elegida como sesión por defecto de Ly y ajusta
// el idioma de la pantalla de entrada. Ly espera el nombre de la sesión sin
// el sufijo .desktop; con él, el autologin no encuentra la sesión y falla.
func DesktopCmds(c *config.Config, target string) []Cmd {
	ly := path.Join(target, "etc/ly/config.ini")
	return []Cmd{
		cmd("sed", "-i", "s|^auto_login_session = .*|auto_login_session = "+c.Desktop.Default+"|", ly),
		cmd("sed", "-i", "s|^lang = .*|lang = "+languageCode(c.Locale.Language)+"|", ly),
	}
}

// ServicesCmds sustituye el inittab del live por el del sistema instalado,
// configura el autologin de Ly y asegura los servicios de OpenRC.
func ServicesCmds(c *config.Config, target string) []Cmd {
	inittab := strings.Join([]string{
		"id:3:initdefault:",
		"",
		"si::sysinit:/sbin/openrc sysinit",
		"rc::bootwait:/sbin/openrc boot",
		"wait::wait:/sbin/openrc default",
		"",
		"ca::ctrlaltdel:/bin/reboot",
		"",
		"c1:12345:respawn:/sbin/agetty 38400 tty1 linux",
		"s0:12345:respawn:/sbin/agetty -L 115200 ttyS0 vt100",
		"",
		"su:once:/sbin/sulogin",
		"::shutdown:/sbin/openrc shutdown",
		"",
	}, "\n")
	user := "null"
	if c.User.Autologin {
		user = c.User.Name
	}
	ly := path.Join(target, "etc/ly/config.ini")
	cmds := []Cmd{
		writeFileCmd(target, "etc/inittab", inittab),
		cmd("sed", "-i", "/^[0-9][0-9]*$/d", ly),
		cmd("sed", "-i", "s|^auto_login_user = .*|auto_login_user = "+user+"|", ly),
		cmd("sed", "-i", "/^[0-9][0-9]*$/d", path.Join(target, "etc/rc.conf")),
	}
	for _, svc := range []string{"ly", "dbus", "elogind", "seatd", "sshd", "dhcp-auto", "network"} {
		cmds = append(cmds, cmd("chroot", target, "/sbin/rc-update", "add", svc, "default"))
	}
	return cmds
}

// BootloaderCmds instala GRUB y regenera su configuración. Los montajes de
// /dev, /proc y /sys se hacen y se deshacen en el mismo comando para que no
// queden ligados si falla cualquier paso intermedio.
func BootloaderCmds(bootTarget, disk, target string) []Cmd {
	script := `set -e
T=$1
D=$2
MODE=$3
mkdir -p "$T/dev" "$T/proc" "$T/sys" "$T/boot/grub"
mount --bind /dev "$T/dev"
mount --bind /proc "$T/proc"
mount --bind /sys "$T/sys"
cleanup() {
  umount "$T/sys" 2>/dev/null || true
  umount "$T/proc" 2>/dev/null || true
  umount "$T/dev" 2>/dev/null || true
}
trap cleanup EXIT INT TERM
if [ "$MODE" = uefi ] || [ "$MODE" = hybrid ]; then
  chroot "$T" /usr/sbin/grub-install --target=x86_64-efi --efi-directory=/boot/efi --bootloader-id=emancipation --no-nvram
  mkdir -p "$T/boot/efi/EFI/BOOT"
  cp "$T/boot/efi/EFI/emancipation/grubx64.efi" "$T/boot/efi/EFI/BOOT/BOOTX64.EFI"
fi
if [ "$MODE" = bios ] || [ "$MODE" = hybrid ]; then
  chroot "$T" /usr/sbin/grub-install --target=i386-pc --boot-directory=/boot "$D"
fi
chroot "$T" /usr/sbin/grub-mkconfig -o /boot/grub/grub.cfg
`
	return []Cmd{{Args: []string{"sh", "-c", script, "sh", target, disk, bootTarget}}}
}

// FinishCmds libera el swap y desmonta el destino en orden inverso al que se
// montó, de modo que el sistema quede consistente antes de reiniciar.
func FinishCmds(parts []Part, target string) []Cmd {
	var cmds []Cmd
	for _, p := range parts {
		if p.FS == "swap" {
			cmds = append(cmds, cmd("swapoff", p.Dev))
		}
	}
	var mounts []string
	seen := map[string]bool{}
	add := func(m string) {
		if m != "" && !seen[m] {
			seen[m] = true
			mounts = append(mounts, m)
		}
	}
	rootBtrfs := false
	hasHome := false
	for _, p := range parts {
		if p.Mount == "/" && p.FS == "btrfs" {
			rootBtrfs = true
		}
		if p.Mount == "/" || p.FS == "swap" {
			continue
		}
		if p.Mount == "/home" {
			hasHome = true
		}
		add(p.Mount)
	}
	if rootBtrfs {
		if !hasHome {
			add("/home")
		}
		add("/.snapshots")
	}
	sort.SliceStable(mounts, func(i, j int) bool {
		return mountDepth(mounts[i]) > mountDepth(mounts[j])
	})
	for _, m := range mounts {
		cmds = append(cmds, cmd("umount", path.Join(target, m)))
	}
	return append(cmds, cmd("umount", target), cmd("sync"))
}

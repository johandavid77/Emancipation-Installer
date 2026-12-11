package steps

import (
	"strings"
	"testing"

	"github.com/johandavid77/Emancipation-Installer/internal/config"
)

func testConfig() *config.Config {
	swap := 2048
	admin := true
	return &config.Config{
		Version:  1,
		Locale:   config.Locale{Language: "es_ES.UTF-8", Timezone: "America/Bogota", Keymap: "es"},
		Disk:     config.Disk{Device: "/dev/sda", ConfirmErase: "/dev/sda", SwapMiB: &swap},
		Hostname: "prueba-pc",
		User: config.User{
			Name: "usuario", FullName: "Usuario Prueba", Password: "secreto", Admin: &admin,
		},
		Desktop: config.Desktop{Default: "sway"},
	}
}

func stdinFor(cmds []Cmd, suffix string) string {
	for _, c := range cmds {
		if len(c.Args) > 0 && strings.HasSuffix(c.Args[len(c.Args)-1], suffix) {
			return c.Stdin
		}
	}
	return ""
}

func TestFstabCmds(t *testing.T) {
	parts := Layout("/dev/sda", 2048, "uefi")
	fstab := stdinFor(FstabCmds(parts, "/dest"), "etc/fstab")
	for _, want := range []string{
		"LABEL=emancipation-root / btrfs subvol=@,defaults",
		"LABEL=emancipation-root /home btrfs subvol=@home",
		"LABEL=emancipation-root /.snapshots btrfs subvol=@snapshots",
		"LABEL=EFI /boot/efi vfat",
		"LABEL=swap none swap",
	} {
		if !strings.Contains(fstab, want) {
			t.Fatalf("fstab no contiene %q:\n%s", want, fstab)
		}
	}
}

func TestSystemCmds(t *testing.T) {
	cmds := SystemCmds(testConfig(), "/dest")
	if got := stdinFor(cmds, "etc/hostname"); got != "prueba-pc\n" {
		t.Fatalf("hostname = %q", got)
	}
	if got := stdinFor(cmds, "etc/locale.conf"); got != "LANG=es_ES.UTF-8\n" {
		t.Fatalf("locale.conf = %q", got)
	}
	found := false
	for _, c := range cmds {
		if len(c.Args) >= 4 && c.Args[0] == "ln" && c.Args[3] == "/dest/etc/localtime" {
			found = true
		}
	}
	if !found {
		t.Fatal("falta el enlace de localtime")
	}
	// dbus no arranca sin un machine-id propio: debe generarse en cada
	// instalación.
	machineID := false
	for _, c := range cmds {
		if len(c.Args) >= 4 && c.Args[0] == "sh" && c.Args[len(c.Args)-1] == "/dest/etc/machine-id" {
			machineID = true
			if !strings.Contains(c.Args[2], "urandom") {
				t.Fatalf("machine-id no se genera aleatorio: %q", c.Args[2])
			}
		}
	}
	if !machineID {
		t.Fatal("falta la generación de /etc/machine-id")
	}
}

func TestUserCmds(t *testing.T) {
	cmds := UserCmds(testConfig(), "/dest")
	joined := ""
	for _, c := range cmds {
		joined += strings.Join(c.Args, " ") + " "
		if strings.Contains(strings.Join(c.Args, " "), "secreto") {
			t.Fatal("la contraseña no debe aparecer en los argumentos")
		}
		if strings.HasSuffix(strings.Join(c.Args, " "), "chpasswd") {
			if c.Stdin != "usuario:secreto\n" || !c.QuietStdin {
				t.Fatalf("chpasswd = %+v", c)
			}
		}
	}
	if !strings.Contains(joined, "/usr/sbin/useradd") || !strings.Contains(joined, "wheel") {
		t.Fatalf("faltan useradd o wheel: %s", joined)
	}
}

func TestBootloaderCmds(t *testing.T) {
	for _, tc := range []struct {
		mode string
		want []string
	}{
		{"uefi", []string{"--target=x86_64-efi", "BOOTX64.EFI"}},
		{"bios", []string{"--target=i386-pc", `"$D"`}},
		{"hybrid", []string{"--target=x86_64-efi", "--target=i386-pc", "BOOTX64.EFI"}},
	} {
		cmds := BootloaderCmds(tc.mode, "/dev/sda", "/dest")
		if len(cmds) != 1 || len(cmds[0].Args) < 3 {
			t.Fatalf("%s: comandos = %+v", tc.mode, cmds)
		}
		script := cmds[0].Args[2]
		if len(cmds[0].Args) < 6 || cmds[0].Args[5] != "/dev/sda" {
			t.Fatalf("%s: el disco no se pasa al script: %+v", tc.mode, cmds[0].Args)
		}
		if !strings.Contains(script, "trap cleanup") {
			t.Fatalf("%s: falta la limpieza de montajes", tc.mode)
		}
		for _, want := range tc.want {
			if !strings.Contains(script, want) {
				t.Fatalf("%s: falta %q en el script", tc.mode, want)
			}
		}
	}
}

func TestDesktopCmds(t *testing.T) {
	joined := ""
	for _, cmd := range DesktopCmds(testConfig(), "/dest") {
		joined += strings.Join(cmd.Args, " ") + "\n"
	}
	if !strings.Contains(joined, "auto_login_session = sway") {
		t.Fatalf("falta la sesión por defecto: %s", joined)
	}
	if strings.Contains(joined, ".desktop") {
		t.Fatalf("Ly no debe recibir el sufijo .desktop: %s", joined)
	}
}

func TestServicesCmds(t *testing.T) {
	cmds := ServicesCmds(testConfig(), "/dest")
	inittab := stdinFor(cmds, "etc/inittab")
	if strings.Contains(inittab, "emancipation-live-install") {
		t.Fatal("el sistema instalado no debe arrancar el instalador del live")
	}
	if !strings.Contains(inittab, "agetty 38400 tty1") {
		t.Fatalf("falta la consola tty1: %s", inittab)
	}
	c := testConfig()
	c.User.Autologin = true
	joined := ""
	for _, cmd := range ServicesCmds(c, "/dest") {
		joined += strings.Join(cmd.Args, " ") + "\n"
	}
	if !strings.Contains(joined, "auto_login_user = usuario") {
		t.Fatalf("falta el autologin: %s", joined)
	}
}

func TestFinishCmds(t *testing.T) {
	parts := Layout("/dev/sda", 2048, "uefi")
	cmds := FinishCmds(parts, "/dest")
	want := []string{"swapoff /dev/sda2", "umount /dest/boot/efi", "umount /dest/home", "umount /dest/.snapshots", "umount /dest", "sync"}
	if len(cmds) != len(want) {
		t.Fatalf("comandos = %+v", cmds)
	}
	for i, c := range cmds {
		if got := strings.Join(c.Args, " "); got != want[i] {
			t.Fatalf("comando %d = %q, quiere %q", i, got, want[i])
		}
	}
}

func TestLanguageCode(t *testing.T) {
	if got := languageCode("es_ES.UTF-8"); got != "es" {
		t.Fatalf("languageCode = %q", got)
	}
	if got := languageCode("en_US.UTF-8"); got != "en" {
		t.Fatalf("languageCode = %q", got)
	}
}

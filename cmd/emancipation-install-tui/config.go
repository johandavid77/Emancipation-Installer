package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"strconv"
	"strings"

	"github.com/johandavid77/Emancipation-Installer/internal/config"
)

func intPtr(v int) *int    { return &v }
func boolPtr(v bool) *bool { return &v }

// defaultDisk propone el primer disco real que ve el kernel, sin loop, RAM
// ni el dispositivo del live (sr).
func defaultDisk() string {
	entries, err := os.ReadDir("/sys/block")
	if err == nil {
		for _, e := range entries {
			n := e.Name()
			if strings.HasPrefix(n, "loop") || strings.HasPrefix(n, "ram") ||
				strings.HasPrefix(n, "sr") || strings.HasPrefix(n, "dm-") {
				continue
			}
			if strings.HasPrefix(n, "sd") || strings.HasPrefix(n, "nvme") ||
				strings.HasPrefix(n, "vd") || strings.HasPrefix(n, "xvd") {
				return "/dev/" + n
			}
		}
	}
	return "/dev/sda"
}

// collectConfig recorre el flujo guiado y devuelve una configuración ya
// validada por el paquete config (defaults incluidos).
func collectConfig(a asker) (*config.Config, error) {
	for attempt := 0; attempt < 3; attempt++ {
		c := &config.Config{Version: config.Version}

		a.say("")
		a.say("%s", tr("ui.locale"))
		c.Locale.Language = a.ask(tr("ui.language"), "es_ES.UTF-8")
		c.Locale.Timezone = a.ask(tr("ui.timezone"), "America/Bogota")
		c.Locale.Keymap = a.ask(tr("ui.keymap"), "es")

		a.say("")
		a.say("%s", tr("ui.disk"))
		disk := a.ask(tr("ui.disk_device"), defaultDisk())
		c.Disk.Device = disk
		c.Disk.ConfirmErase = a.ask(tr("ui.confirm_erase"), "")
		swap := 0
		if s, err := strconv.Atoi(a.ask(tr("ui.swap"), "2048")); err == nil {
			swap = s
		} else {
			swap = config.DefaultSwapMiB
		}
		c.Disk.SwapMiB = intPtr(swap)
		bootloaders := []string{"auto", "uefi", "bios", "hybrid"}
		c.Bootloader.Target = bootloaders[a.choose(tr("ui.bootloader"), bootloaders, 0)]

		a.say("")
		a.say("%s", tr("ui.system"))
		c.Hostname = a.ask(tr("ui.hostname"), "emancipation-pc")
		desktops := []string{tr("ui.desktop_sway"), tr("ui.desktop_niri")}
		c.Desktop.Default = []string{"sway", "niri"}[a.choose(tr("ui.desktop"), desktops, 0)]
		// choose devuelve el índice; el valor guardado es el id corto.
		if strings.HasPrefix(c.Desktop.Default, "sway") {
			c.Desktop.Default = "sway"
		} else {
			c.Desktop.Default = "niri"
		}
		c.Source.Squashfs = a.ask(tr("ui.source"), config.DefaultSquashfs)

		a.say("")
		a.say("%s", tr("ui.user"))
		c.User.Name = a.ask(tr("ui.username"), "usuario")
		c.User.FullName = a.ask(tr("ui.fullname"), "Usuario")
		c.User.Password = a.askSecret(tr("ui.password"))
		c.User.Admin = boolPtr(a.askBool(tr("ui.admin"), true))
		c.User.Autologin = a.askBool(tr("ui.autologin"), false)

		a.say("")
		a.say("%s", tr("ui.run"))
		mode := a.choose(tr("ui.mode"), []string{tr("ui.mode_dry"), tr("ui.mode_execute")}, 0)
		c.Options.DryRun = mode == 0
		c.Options.LogPath = a.ask(tr("ui.log_path"), config.DefaultLogPath)
		if !c.Options.DryRun {
			if a.ask(tr("ui.execute_confirm"), "") != "EXECUTE" {
				a.say("%s", tr("ui.cancelled_dry"))
				c.Options.DryRun = true
			}
		}

		data, err := json.Marshal(c)
		if err != nil {
			return nil, err
		}
		loaded, err := config.Load(bytes.NewReader(data))
		if err == nil {
			return loaded, nil
		}
		a.say(tr("ui.invalid_config"), err)
		if attempt < 2 {
			a.say("%s", tr("ui.review_again"))
		}
	}
	return nil, errors.New(tr("err.invalid_config"))
}

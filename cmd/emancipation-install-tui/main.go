package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"syscall"

	"github.com/johandavid77/Emancipation-Installer/internal/config"
)

func printSummary(a asker, cfg *config.Config) {
	data, err := json.MarshalIndent(cfg.Redacted(), "", "  ")
	if err != nil {
		a.say(tr("ui.err_summary"), err)
		return
	}
	a.say("%s", string(data))
	if cfg.Options.DryRun {
		a.say("%s", tr("ui.warning_dry"))
	} else {
		a.say(tr("ui.warning_real"), cfg.Disk.Device)
	}
}

func execShell() {
	path, err := exec.LookPath("/bin/login")
	if err == nil {
		_ = syscall.Exec(path, []string{"login", "-f", "souljah"}, os.Environ())
	}
	_ = syscall.Exec("/bin/sh", []string{"sh"}, os.Environ())
	fmt.Fprintln(os.Stderr, tr("ui.shell_failed"))
}

func main() {
	u := newUI()

	labels := make([]string, len(languageOptions))
	defLang := 0
	for i, o := range languageOptions {
		labels[i] = o.Label
		if o.Lang == current {
			defLang = i
		}
	}
	setLanguage(languageOptions[u.choose(tr("ui.select_language"), labels, defLang)].Lang)
	u.header(tr("ui.title"))

	for {
		cfg, err := collectConfig(u)
		if err != nil {
			u.say(tr("ui.err_prefix"), err)
			if !u.askBool(tr("ui.retry"), true) {
				break
			}
			continue
		}

		u.header(tr("ui.summary"))
		printSummary(u, cfg)
		if !u.askBool(tr("ui.continue"), false) {
			if u.askBool(tr("ui.review"), true) {
				continue
			}
			break
		}

		code := runEngine(u, cfg)
		u.say(tr("ui.engine_exit"), code)
		exportLog(u, cfg.Options.LogPath)
		if !u.askBool(tr("ui.repeat"), false) {
			break
		}
	}

	u.say("%s", tr("ui.shell"))
	execShell()
}

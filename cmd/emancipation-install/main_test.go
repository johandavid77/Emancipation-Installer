package main

import (
	"testing"

	"github.com/johandavid77/Emancipation-Installer/internal/config"
	"github.com/johandavid77/Emancipation-Installer/internal/events"
	"github.com/johandavid77/Emancipation-Installer/internal/steps"
)

func TestAllPlanStepsImplemented(t *testing.T) {
	for _, s := range events.DefaultPlan() {
		if !implemented[s.ID] {
			t.Errorf("el paso %q del plan no está implementado", s.ID)
		}
		if stepError[s.ID] == "" && s.ID != "validate" {
			t.Errorf("el paso %q no tiene código de error", s.ID)
		}
	}
}

func TestBuildCmdsCoversPlan(t *testing.T) {
	cfg := &config.Config{Version: 1}
	cfg.Disk.Device = "/dev/sda"
	cfg.Bootloader.Target = "auto"
	cfg.Source.Squashfs = "/run/miso/bootmnt/LiveOS/emancipation-rootfs.squashfs"
	cfg.Hostname = "prueba"
	cfg.User.Name = "usuario"
	cfg.User.Password = "secreto"
	cfg.Desktop.Default = "sway"
	parts := steps.Layout("/dev/sda", 0, "uefi")
	for _, s := range events.DefaultPlan() {
		if s.ID == "validate" {
			continue // validate se ejecuta dentro del motor, no con comandos
		}
		cmds, known, err := buildCmds(s.ID, cfg, parts, "uefi")
		if err != nil {
			t.Errorf("%s: %v", s.ID, err)
		}
		if !known {
			t.Errorf("%s no está implementado", s.ID)
		}
		if len(cmds) == 0 {
			t.Errorf("%s no devuelve comandos", s.ID)
		}
	}
}

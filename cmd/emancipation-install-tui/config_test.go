package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/johandavid77/Emancipation-Installer/internal/events"
)

type fakeAsker struct {
	lines []string
}

func (f *fakeAsker) say(format string, args ...any) {
	f.lines = append(f.lines, sprintf(format, args...))
}

func (f *fakeAsker) ask(label, def string) string {
	switch {
	case strings.HasPrefix(label, "Disco donde"):
		return "/dev/sda"
	case strings.HasPrefix(label, "Escribe el disco"):
		return "/dev/sda"
	case strings.HasPrefix(label, "Swap"):
		return "1024"
	case strings.HasPrefix(label, "Nombre de la máquina"):
		return "prueba-pc"
	case strings.HasPrefix(label, "Nombre de usuario"):
		return "usuario"
	case strings.HasPrefix(label, "Nombre completo"):
		return "Usuario Prueba"
	default:
		return def
	}
}

func (f *fakeAsker) askSecret(label string) string { return "secreto" }
func (f *fakeAsker) askBool(label string, def bool) bool {
	return def
}
func (f *fakeAsker) choose(label string, options []string, def int) int {
	return def
}

func sprintf(format string, args ...any) string {
	return fmt.Sprintf(format, args...)
}

func TestCollectConfig(t *testing.T) {
	setLanguage(ES)
	f := &fakeAsker{}
	c, err := collectConfig(f)
	if err != nil {
		t.Fatalf("collectConfig: %v", err)
	}
	if c.Version != 1 {
		t.Fatalf("version = %d, quiere 1", c.Version)
	}
	if c.Disk.Device != "/dev/sda" || c.Disk.ConfirmErase != "/dev/sda" {
		t.Fatalf("disco = %+v", c.Disk)
	}
	if c.Swap() != 1024 {
		t.Fatalf("swap = %d, quiere 1024", c.Swap())
	}
	if c.Desktop.Default != "sway" {
		t.Fatalf("desktop = %q, quiere sway", c.Desktop.Default)
	}
	if !c.Options.DryRun {
		t.Fatal("el modo por defecto debe ser dry-run")
	}
	if c.User.Password != "secreto" || !c.IsAdmin() || c.User.Autologin {
		t.Fatalf("usuario = %+v", c.User)
	}
	if c.Options.LogPath == "" || c.Source.Squashfs == "" {
		t.Fatal("faltan defaults del motor")
	}
}

func TestProgressPercent(t *testing.T) {
	p := newProgress()
	p.setPlan([]events.Step{
		{ID: "validate", Weight: 10},
		{ID: "unpack", Weight: 80},
		{ID: "finish", Weight: 10},
	})
	if got := p.percent("validate", 50); got != 5 {
		t.Fatalf("validate al 50%% = %v, quiere 5", got)
	}
	p.done["validate"] = true
	if got := p.percent("unpack", 25); got != 30 {
		t.Fatalf("unpack al 25%% = %v, quiere 30", got)
	}
	p.done["unpack"] = true
	if got := p.percent("finish", 100); got != 100 {
		t.Fatalf("finish al 100%% = %v, quiere 100", got)
	}
}

func TestLanguageSwitch(t *testing.T) {
	setLanguage(EN)
	defer setLanguage(ES)
	if got := tr("ui.continue"); got != "Continue?" {
		t.Fatalf("ui.continue = %q", got)
	}
	if got := trStep("unpack"); got != "Copying the system" {
		t.Fatalf("step.unpack = %q", got)
	}
	if got := trMessage("no hay partición raíz"); got != "no root partition" {
		t.Fatalf("mensaje traducido = %q", got)
	}
}

func TestDisplayEvent(t *testing.T) {
	setLanguage(ES)
	f := &fakeAsker{}
	p := newProgress()
	displayEvent(f, p, `{"v":1,"type":"done","success":true,"reboot_required":false,"elapsed_ms":12}`)
	if len(f.lines) == 0 || !strings.Contains(f.lines[len(f.lines)-1], "success=true") {
		t.Fatalf("salida = %v", f.lines)
	}
	displayEvent(f, p, "esto no es json")
	if !strings.Contains(f.lines[len(f.lines)-1], "esto no es json") {
		t.Fatalf("línea no JSON perdida: %v", f.lines)
	}
}

package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/johandavid77/Emancipation-Installer/internal/config"
	"github.com/johandavid77/Emancipation-Installer/internal/events"
)

const exitInternal = 3

type event struct {
	events.Header
	Engine         string        `json:"engine,omitempty"`
	DryRun         bool          `json:"dry_run,omitempty"`
	LogPath        string        `json:"log_path,omitempty"`
	Steps          []events.Step `json:"steps,omitempty"`
	Step           string        `json:"step,omitempty"`
	Percent        *float64      `json:"percent,omitempty"`
	Detail         string        `json:"detail,omitempty"`
	Level          string        `json:"level,omitempty"`
	Message        string        `json:"message,omitempty"`
	Code           string        `json:"code,omitempty"`
	Fatal          bool          `json:"fatal,omitempty"`
	OK             bool          `json:"ok,omitempty"`
	ElapsedMS      int64         `json:"elapsed_ms,omitempty"`
	Success        bool          `json:"success,omitempty"`
	RebootRequired bool          `json:"reboot_required,omitempty"`
}

type progress struct {
	plan    map[string]events.Step
	weights map[string]int
	done    map[string]bool
}

func newProgress() *progress {
	return &progress{
		plan:    map[string]events.Step{},
		weights: map[string]int{},
		done:    map[string]bool{},
	}
}

func (p *progress) setPlan(steps []events.Step) {
	for _, s := range steps {
		p.plan[s.ID] = s
		p.weights[s.ID] = s.Weight
	}
}

func (p *progress) percent(step string, current float64) float64 {
	if current < 0 {
		current = 0
	}
	if current > 100 {
		current = 100
	}
	total := 0
	for id, w := range p.weights {
		if p.done[id] {
			total += w
		}
	}
	if w, ok := p.weights[step]; ok && !p.done[step] {
		total += int(float64(w) * current / 100)
	}
	if total > 100 {
		total = 100
	}
	return float64(total)
}

func (p *progress) label(id string) string {
	if v, ok := catalog[current]["step."+id]; ok {
		return v
	}
	if s, ok := p.plan[id]; ok && s.Label != "" {
		return s.Label
	}
	return id
}

// displayEvent pinta un evento del protocolo en texto plano, válido también
// en consola serie. Las líneas que no son JSON se muestran como salida del motor.
func displayEvent(a asker, p *progress, line string) {
	if line == "" {
		return
	}
	var ev event
	if err := json.Unmarshal([]byte(line), &ev); err != nil {
		a.say("  motor: %s", line)
		return
	}
	switch ev.Type {
	case "hello":
		mode := tr("ui.mode_real")
		if ev.DryRun {
			mode = tr("ui.mode_sim")
		}
		a.say(tr("ui.engine"), ev.Engine, mode, ev.LogPath)
	case "plan":
		p.setPlan(ev.Steps)
		a.say(tr("ui.plan"), len(ev.Steps))
	case "step_start":
		a.say(">> %s", p.label(ev.Step))
	case "step_progress":
		pct := 0.0
		if ev.Percent != nil {
			pct = *ev.Percent
		}
		msg := fmt.Sprintf("[%5.1f%%] %s: %.0f%%", p.percent(ev.Step, pct), p.label(ev.Step), pct)
		if ev.Detail != "" {
			msg += " " + trMessage(ev.Detail)
		}
		a.say("%s", msg)
	case "step_done":
		p.done[ev.Step] = true
		if ev.OK {
			a.say(tr("ui.done_step"), p.label(ev.Step), ev.ElapsedMS)
		} else {
			a.say(tr("ui.failed_step"), p.label(ev.Step), ev.ElapsedMS)
		}
	case "log":
		if ev.Level != "debug" && ev.Message != "" {
			a.say("  %s: %s", ev.Level, trMessage(ev.Message))
		}
	case "warning":
		a.say(tr("ui.warning"), ev.Code, p.label(ev.Step), trMessage(ev.Message))
	case "error":
		a.say(tr("ui.error"), ev.Code, p.label(ev.Step), fatalMark(ev.Fatal), trMessage(ev.Message))
		if ev.Detail != "" {
			a.say("       %s", trMessage(ev.Detail))
		}
	case "done":
		a.say(tr("ui.finish"), ev.Success, ev.RebootRequired, ev.ElapsedMS)
	default:
		if ev.Type != "" {
			a.say(tr("ui.event"), ev.Type)
		}
	}
}

func fatalMark(fatal bool) string {
	if fatal {
		return tr("ui.fatal")
	}
	return ""
}

// runEngine escribe el JSON en un archivo temporal, lanza el motor y pinta
// sus eventos mientras llegan. Devuelve el código de salida del motor.
func runEngine(a asker, cfg *config.Config) int {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		a.say(tr("ui.err_marshal"), err)
		return events.ExitConfigInvalid
	}
	f, err := os.CreateTemp("", "emancipation-config-*.json")
	if err != nil {
		a.say(tr("ui.err_temp"), err)
		return exitInternal
	}
	name := f.Name()
	defer os.Remove(name)
	if err := f.Chmod(0600); err != nil {
		a.say(tr("ui.err_chmod"), err)
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		a.say(tr("ui.err_write"), err)
		return exitInternal
	}
	f.Close()

	args := []string{"--config", name}
	if cfg.Options.DryRun {
		args = append(args, "--dry-run")
	} else {
		args = append(args, "--execute")
	}
	cmd := exec.Command("/usr/bin/emancipation-install", args...)
	pr, pw := io.Pipe()
	cmd.Stdout = pw
	cmd.Stderr = pw
	if err := cmd.Start(); err != nil {
		pr.Close()
		pw.Close()
		a.say(tr("ui.err_start"), err)
		return exitInternal
	}
	done := make(chan error, 1)
	go func() {
		done <- cmd.Wait()
		pw.Close()
	}()

	sc := bufio.NewScanner(pr)
	sc.Buffer(make([]byte, 64*1024), 1<<20)
	state := newProgress()
	for sc.Scan() {
		displayEvent(a, state, sc.Text())
	}
	pr.Close()
	err = <-done
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return ee.ExitCode()
		}
		a.say(tr("ui.err_engine"), err)
		return exitInternal
	}
	return events.ExitOK
}

func defaultLogName() string {
	return filepath.Join("/tmp", "emancipation-install-"+time.Now().Format("20060102-150405")+".log")
}

// exportLog copia el log del motor a una ruta elegida por el usuario. En el
// live todo está en RAM, así que esta copia es la que se puede sacar con scp.
func exportLog(a asker, src string) {
	if src == "" {
		return
	}
	if _, err := os.Stat(src); err != nil {
		a.say(tr("ui.export_missing"), src, err)
		return
	}
	dst := a.ask(tr("ui.export_copy"), defaultLogName())
	if dst == "" {
		dst = defaultLogName()
	}
	if dst == src {
		return
	}
	if _, err := os.Stat(dst); err == nil && !a.askBool(tr("ui.export_overwrite"), false) {
		a.say("%s", tr("ui.export_cancelled"))
		return
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		a.say(tr("ui.export_mkdir"), err)
		return
	}
	in, err := os.Open(src)
	if err != nil {
		a.say(tr("ui.export_open"), err)
		return
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0644)
	if err != nil {
		a.say(tr("ui.export_create"), dst, err)
		return
	}
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		a.say(tr("ui.export_copy_failed"), err)
		return
	}
	a.say(tr("ui.export_ok"), dst)
	a.say(tr("ui.export_scp"), dst)
}

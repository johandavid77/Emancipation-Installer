package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

// asker abstrae la entrada para poder probar el flujo sin una terminal.
type asker interface {
	ask(label, def string) string
	askSecret(label string) string
	askBool(label string, def bool) bool
	choose(label string, options []string, def int) int
	say(format string, args ...any)
}

// UI es una interfaz por líneas: funciona en tty1 y en ttyS0 sin modo raw.
type UI struct {
	in  *bufio.Reader
	out io.Writer
}

func newUI() *UI {
	return &UI{in: bufio.NewReader(os.Stdin), out: os.Stdout}
}

func (u *UI) say(format string, args ...any) {
	fmt.Fprintf(u.out, format+"\n", args...)
}

func (u *UI) header(title string) {
	u.say("")
	u.say("== %s ==", title)
	u.say("")
}

func (u *UI) ask(label, def string) string {
	if def != "" {
		u.say("%s [%s]:", label, def)
	} else {
		u.say("%s:", label)
	}
	s, err := u.in.ReadString('\n')
	if err != nil {
		return def
	}
	s = strings.TrimRight(s, "\r\n")
	if strings.TrimSpace(s) == "" {
		return def
	}
	return s
}

func (u *UI) askSecret(label string) string {
	secret := readSecret(u.in, label, u.out)
	for {
		again := readSecret(u.in, label+tr("ui.repeat_word"), u.out)
		if secret == again {
			return secret
		}
		u.say("%s", tr("ui.passwords_differ"))
		secret = readSecret(u.in, label, u.out)
	}
}

func (u *UI) askBool(label string, def bool) bool {
	tip := tr("ui.yn")
	if def {
		tip = tr("ui.Yn")
	}
	for {
		s := strings.ToLower(strings.TrimSpace(u.ask(label+" ("+tip+")", "")))
		if s == "" {
			return def
		}
		switch s {
		case "s", "si", "sí", "y", "yes":
			return true
		case "n", "no":
			return false
		}
		u.say("%s", tr("ui.answer_yn"))
	}
}

func (u *UI) choose(label string, options []string, def int) int {
	u.say("%s:", label)
	for i, o := range options {
		mark := " "
		if i == def {
			mark = "*"
		}
		u.say("  %d) %s %s", i+1, mark, o)
	}
	for {
		s := strings.TrimSpace(u.ask(tr("ui.option"), strconv.Itoa(def+1)))
		n, err := strconv.Atoi(s)
		if err == nil && n >= 1 && n <= len(options) {
			return n - 1
		}
		u.say("%s", tr("ui.bad_option"))
	}
}

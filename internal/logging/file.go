// Package logging escribe el log persistente de la instalación.
package logging

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

// File es un log de texto que hace fsync en cada línea, para que un cuelgue o
// un reinicio no pierda el final (en el live /var/log vive en RAM).
type File struct {
	mu sync.Mutex
	f  *os.File
}

// Open abre (o crea) el archivo de log, creando antes el directorio si falta.
// Solo acepta rutas bajo /var/log o /tmp y exige un archivo regular: un log
// nunca debe poder apuntar a un dispositivo ni seguir un symlink.
func Open(path string) (*File, error) {
	p := filepath.Clean(path)
	if !strings.HasPrefix(p, "/var/log/") && !strings.HasPrefix(p, "/tmp/") {
		return nil, fmt.Errorf("ruta de log no permitida: %s", path)
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return nil, fmt.Errorf("creando el directorio del log: %w", err)
	}
	if st, err := os.Lstat(p); err == nil {
		if !st.Mode().IsRegular() {
			return nil, fmt.Errorf("la ruta de log no es un archivo regular: %s", p)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("comprobando el log: %w", err)
	}
	f, err := os.OpenFile(p, os.O_CREATE|os.O_WRONLY|os.O_APPEND|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0o600)
	if err != nil {
		return nil, fmt.Errorf("abriendo el log: %w", err)
	}
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() {
		_ = f.Close()
		return nil, fmt.Errorf("el log no es un archivo regular: %s", p)
	}
	return &File{f: f}, nil
}

// Path devuelve la ruta del archivo.
func (l *File) Path() string { return l.f.Name() }

// Line escribe una línea con marca de tiempo y la sincroniza a disco. Los
// saltos de línea del mensaje se escapan para mantener una línea por entrada.
func (l *File) Line(ts time.Time, level, step, msg string) error {
	if step == "" {
		step = "-"
	}
	msg = strings.ReplaceAll(strings.ReplaceAll(msg, "\r", ""), "\n", `\n`)
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, err := fmt.Fprintf(l.f, "%s %-5s [%s] %s\n", ts.Format(time.RFC3339), level, step, msg); err != nil {
		return err
	}
	return l.f.Sync()
}

// Close cierra el archivo.
func (l *File) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.f.Close()
}

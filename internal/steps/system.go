package steps

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/johandavid77/Emancipation-Installer/internal/config"
	"github.com/johandavid77/Emancipation-Installer/internal/events"
)

// LiveLabel es la etiqueta del medio de arranque (el volid de la ISO).
const LiveLabel = "EMANCIPATION_LIVE"

// Env agrupa las rutas del sistema que consultan las comprobaciones, para
// poder sustituirlas por directorios falsos en las pruebas.
type Env struct {
	SysBlock string // /sys/block
	SysClass string // /sys/class/block
	Mounts   string // /proc/self/mounts
	Swaps    string // /proc/swaps
	LabelDir string // /dev/disk/by-label
	EFIDir   string // /sys/firmware/efi

	// Funciones opcionales: permiten sustituir las herramientas del live en
	// las pruebas. Si son nil, esa comprobación se omite.
	LookupLabel func(string) string            // alternativa a by-label (blkid -L)
	ListSource  func(string) ([]string, error) // lista de archivos del squashfs
	Locales     func() (string, error)         // locales disponibles (locale -a)
}

// DefaultEnv devuelve las rutas reales del sistema.
func DefaultEnv() Env {
	return Env{
		SysBlock:    "/sys/block",
		SysClass:    "/sys/class/block",
		Mounts:      "/proc/self/mounts",
		Swaps:       "/proc/swaps",
		LabelDir:    "/dev/disk/by-label",
		EFIDir:      "/sys/firmware/efi",
		LookupLabel: lookupLabel,
		ListSource:  listSource,
		Locales:     listLocales,
	}
}

// Problem es un fallo de las comprobaciones previas.
type Problem struct {
	Code    string
	Message string
}

// HasEFI indica si el sistema arrancó en modo UEFI.
func (e Env) HasEFI() bool {
	_, err := os.Stat(e.EFIDir)
	return err == nil
}

// IsWholeDisk indica si dev (/dev/sda) es un disco entero y no una partición.
func (e Env) IsWholeDisk(dev string) bool {
	if !strings.HasPrefix(dev, "/dev/") {
		return false
	}
	_, err := os.Stat(filepath.Join(e.SysBlock, strings.TrimPrefix(dev, "/dev/")))
	return err == nil
}

// DiskSizeMiB lee el tamaño del disco entero desde /sys/block.
func (e Env) DiskSizeMiB(dev string) (int64, bool) {
	if !e.IsWholeDisk(dev) {
		return 0, false
	}
	data, err := os.ReadFile(filepath.Join(e.SysBlock, strings.TrimPrefix(dev, "/dev/"), "size"))
	if err != nil {
		return 0, false
	}
	sectors, err := strconv.ParseInt(strings.TrimSpace(string(data)), 10, 64)
	if err != nil || sectors <= 0 {
		return 0, false
	}
	return sectors / 2048, true // sectores de 512 bytes
}

// isPartOf indica si src es el disco o una de sus particiones: sda1 es
// partición de sda, pero sdaa1 no; nvme0n1p2 lo es de nvme0n1, y nvme0n10p1 no.
func isPartOf(disk, src string) bool {
	if disk == "" {
		return false
	}
	if src == disk {
		return true
	}
	if !strings.HasPrefix(src, disk) {
		return false
	}
	rest := strings.TrimPrefix(src, disk)
	if last := disk[len(disk)-1]; last >= '0' && last <= '9' {
		if !strings.HasPrefix(rest, "p") {
			return false
		}
		rest = rest[1:]
	}
	if rest == "" {
		return false
	}
	for _, r := range rest {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// Busy devuelve los dispositivos del disco que están montados o en uso como swap.
func (e Env) Busy(disk string) []string {
	var out []string
	seen := map[string]bool{}
	for _, file := range []string{e.Mounts, e.Swaps} {
		fh, err := os.Open(file)
		if err != nil {
			continue
		}
		sc := bufio.NewScanner(fh)
		for sc.Scan() {
			f := strings.Fields(sc.Text())
			if len(f) > 0 && isPartOf(disk, f[0]) && !seen[f[0]] {
				seen[f[0]] = true
				out = append(out, f[0])
			}
		}
		fh.Close()
	}
	return out
}

// bootSource devuelve el dispositivo del medio live y si se ha podido
// identificar. Primero prueba by-label y, si no está, usa blkid (en el live
// donde /dev/disk/by-label puede no existir).
func (e Env) bootSource() (string, bool) {
	if real, err := filepath.EvalSymlinks(filepath.Join(e.LabelDir, LiveLabel)); err == nil {
		return real, true
	}
	if _, err := os.Lstat(filepath.Join(e.LabelDir, LiveLabel)); err == nil {
		return "", false
	}
	if e.LookupLabel != nil {
		if out := strings.TrimSpace(e.LookupLabel(LiveLabel)); out != "" {
			return out, true
		}
	}
	return "", false
}

// BootDisk devuelve el disco (o la partición, si no se puede subir al disco)
// que contiene el medio live; "" si no se ha podido identificar.
func (e Env) BootDisk() string {
	src, known := e.bootSource()
	if !known || src == "" {
		return ""
	}
	name := filepath.Base(src)
	p, err := filepath.EvalSymlinks(filepath.Join(e.SysClass, name))
	if err != nil {
		return "/dev/" + name
	}
	if _, err := os.Stat(filepath.Join(p, "partition")); err == nil {
		return "/dev/" + filepath.Base(filepath.Dir(p))
	}
	return "/dev/" + name
}

// Preflight comprueba la configuración contra el sistema y devuelve todos los
// problemas encontrados. En la instalación real cualquiera de ellos es fatal.
func Preflight(c *config.Config, e Env) []Problem {
	var ps []Problem
	add := func(code, msg string) { ps = append(ps, Problem{Code: code, Message: msg}) }

	dev := c.Disk.Device
	if !e.IsWholeDisk(dev) {
		add(events.ErrDiskNotFound, fmt.Sprintf("%s no existe o no es un disco entero", dev))
	} else {
		if busy := e.Busy(dev); len(busy) > 0 {
			add(events.ErrDiskBusy, fmt.Sprintf("%s tiene particiones en uso: %s", dev, strings.Join(busy, ", ")))
		}
		if _, known := e.bootSource(); !known {
			add(events.ErrInternal, "no se pudo identificar el medio de arranque ("+LiveLabel+"); por seguridad no se puede instalar")
		} else if boot := e.BootDisk(); boot != "" && isPartOf(dev, boot) {
			add(events.ErrDiskBusy, fmt.Sprintf("%s es el medio de arranque (%s)", dev, LiveLabel))
		}
		if c.IsManual() {
			if size, ok := e.DiskSizeMiB(dev); ok {
				sum := 0
				for _, p := range c.Disk.Partitions {
					sum += p.SizeMiB
				}
				if int64(sum) > size {
					add(events.ErrConfigInvalid, fmt.Sprintf("las particiones manuales suman %d MiB y %s tiene %d MiB", sum, dev, size))
				}
			}
		}
	}
	if c.Bootloader.Target == "uefi" && !e.HasEFI() {
		add(events.ErrConfigInvalid, "bootloader.target es uefi pero el sistema arrancó en modo BIOS")
	}
	if _, err := os.Stat(c.Source.Squashfs); err != nil {
		add(events.ErrConfigInvalid, fmt.Sprintf("no se encuentra el sistema de origen %s", c.Source.Squashfs))
	} else if e.ListSource != nil {
		ps = e.checkSource(ps, c)
	}
	return ps
}

// checkSource comprueba que el squashfs trae la sesión, el teclado y el locale
// pedidos. Agrega los problemas a ps y lo devuelve.
func (e Env) checkSource(ps []Problem, c *config.Config) []Problem {
	add := func(msg string) { ps = append(ps, Problem{Code: events.ErrConfigInvalid, Message: msg}) }
	files, err := e.ListSource(c.Source.Squashfs)
	if err != nil {
		add(fmt.Sprintf("no se pudo leer el sistema de origen: %v", err))
		return ps
	}
	has := func(suffix string) bool {
		for _, f := range files {
			if strings.HasSuffix(f, suffix) {
				return true
			}
		}
		return false
	}
	if !has("/" + c.Desktop.Default + ".desktop") {
		add(fmt.Sprintf("falta la sesión %s en el sistema de origen", c.Desktop.Default))
	}
	if !has("/"+c.Locale.Keymap+".map") && !has("/"+c.Locale.Keymap+".map.gz") {
		add(fmt.Sprintf("falta el teclado %s en el sistema de origen", c.Locale.Keymap))
	}
	base := strings.SplitN(c.Locale.Language, ".", 2)[0]
	localeOK := false
	if e.Locales != nil {
		if out, err := e.Locales(); err == nil {
			for _, line := range strings.Split(out, "\n") {
				l := strings.TrimSpace(line)
				if l == base || strings.EqualFold(l, base+".utf8") {
					localeOK = true
					break
				}
			}
		}
	}
	if !localeOK && !has("/usr/share/i18n/locales/"+base) {
		add(fmt.Sprintf("falta el locale %s en el sistema de origen", c.Locale.Language))
	}
	return ps
}

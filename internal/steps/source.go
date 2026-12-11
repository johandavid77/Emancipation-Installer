package steps

import (
	"fmt"
	"os/exec"
	"strings"
)

// lookupLabel localiza el dispositivo con la etiqueta del medio live cuando
// /dev/disk/by-label no existe (usa blkid, presente en el live). El live trae
// el blkid de busybox, que no acepta -L: en ese caso se busca la etiqueta en
// la salida de blkid sin argumentos.
func lookupLabel(label string) string {
	if out, err := exec.Command("blkid", "-L", label).Output(); err == nil {
		if dev := strings.TrimSpace(string(out)); dev != "" {
			return dev
		}
	}
	out, err := exec.Command("blkid").Output()
	if err != nil {
		return ""
	}
	return parseLabel(string(out), label)
}

// parseLabel devuelve el dispositivo cuya etiqueta coincide en la salida de
// blkid (líneas tipo `/dev/sr0: LABEL="EMANCIPATION_LIVE" TYPE="iso9660"`).
func parseLabel(out, label string) string {
	want := `LABEL="` + label + `"`
	for _, line := range strings.Split(out, "\n") {
		dev, rest, ok := strings.Cut(line, ":")
		if !ok || !strings.Contains(rest, want) {
			continue
		}
		if dev = strings.TrimSpace(dev); dev != "" {
			return dev
		}
	}
	return ""
}

// listSource devuelve la lista de archivos del squashfs de origen.
func listSource(path string) ([]string, error) {
	out, err := exec.Command("unsquashfs", "-l", path).Output()
	if err != nil {
		return nil, fmt.Errorf("listando el squashfs: %w", err)
	}
	var files []string
	for _, line := range strings.Split(string(out), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			files = append(files, line)
		}
	}
	return files, nil
}

// listLocales devuelve la salida de locale -a del sistema live, que comparte
// el locale-archive con el sistema de origen.
func listLocales() (string, error) {
	out, err := exec.Command("locale", "-a").Output()
	return string(out), err
}

package steps

import (
	"fmt"

	"github.com/johandavid77/Emancipation-Installer/internal/config"
)

// LayoutFor devuelve la disposición que debe usar el motor: la automática o
// la que el usuario definió a mano en la configuración.
func LayoutFor(c *config.Config, target string) ([]Part, error) {
	if c.IsManual() {
		return ManualLayout(c, target)
	}
	return Layout(c.Disk.Device, c.Swap(), target), nil
}

// ManualLayout convierte las particiones de la configuración en el plan que
// consumen los pasos. En GPT con arranque BIOS añade la partición bios_grub
// de 1 MiB, igual que el modo automático. Las etiquetas vacías se generan
// aquí para que fstab siempre tenga una etiqueta estable.
func ManualLayout(c *config.Config, target string) ([]Part, error) {
	table := c.Disk.Table
	if table == "" {
		table = "gpt"
	}
	parts := make([]Part, 0, len(c.Disk.Partitions)+1)
	used := map[string]bool{}
	add := func(p Part) {
		p.Num = len(parts) + 1
		p.Dev = PartPath(c.Disk.Device, p.Num)
		parts = append(parts, p)
	}
	addLabel := func(label string) string {
		if label == "" {
			label = "data"
		}
		if !used[label] {
			used[label] = true
			return label
		}
		for i := 2; ; i++ {
			candidate := fmt.Sprintf("%s-%d", label, i)
			if !used[candidate] {
				used[candidate] = true
				return candidate
			}
		}
	}

	if (target == "bios" || target == "hybrid") && table == "gpt" {
		add(Part{Name: "bios_grub", Type: "ef02", SizeMiB: 1})
	}

	for i, mp := range c.Disk.Partitions {
		fs := mp.Filesystem
		mount := mp.Mount
		if fs == "swap" {
			mount = ""
		}
		name := fmt.Sprintf("part%d", i+1)
		typ := "8300"
		label := mp.Label
		switch {
		case mount == "/boot/efi":
			name, typ = "ESP", "ef00"
			if label == "" {
				label = "EFI"
			}
		case fs == "swap":
			name, typ = "swap", "8200"
			if label == "" {
				label = "swap"
			}
		case mount == "/":
			name = "root"
			if label == "" {
				if fs == "ext4" {
					label = "emancipation"
				} else {
					label = "emancipation-root"
				}
			}
		default:
			if label == "" {
				label = fmt.Sprintf("data-%d", i+1)
			}
		}
		add(Part{
			Name:    name,
			Type:    typ,
			SizeMiB: mp.SizeMiB,
			FS:      fs,
			Label:   addLabel(label),
			Mount:   mount,
		})
	}

	if table == "mbr" && len(parts) > 4 {
		return nil, fmt.Errorf("una tabla MBR admite como máximo 4 particiones primarias")
	}
	if len(parts) == 0 {
		return nil, fmt.Errorf("el modo manual necesita al menos una partición")
	}

	var root, esp bool
	for _, p := range parts {
		if p.Mount == "/" {
			root = true
			if p.FS != "btrfs" && p.FS != "ext4" {
				return nil, fmt.Errorf("la partición raíz debe ser btrfs o ext4")
			}
		}
		if p.Mount == "/boot/efi" {
			esp = true
			if p.FS != "fat32" {
				return nil, fmt.Errorf("la partición /boot/efi debe ser fat32")
			}
		}
	}
	if !root {
		return nil, fmt.Errorf("falta la partición raíz montada en /")
	}
	if (target == "uefi" || target == "hybrid") && !esp {
		return nil, fmt.Errorf("el arranque %s necesita una partición /boot/efi", target)
	}
	return parts, nil
}

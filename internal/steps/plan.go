package steps

import (
	"errors"
	"path"
	"sort"
	"strings"
)

// BtrfsOpts son las opciones de montaje de la raíz btrfs.
const BtrfsOpts = "discard=async,space_cache=v2"

// Cmd es un comando externo que un paso pide ejecutar. Los pasos solo
// construyen comandos; quien los ejecuta (el ejecutor real o el dry-run) es
// otra pieza, así los pasos se prueban sin privilegios ni discos.
type Cmd struct {
	Args       []string
	Stdin      string // entrada estándar; vacío = ninguna
	QuietStdin bool   // no registrar la entrada en el log (contraseñas)
}

// String devuelve el comando como se escribiría en una shell.
func (c Cmd) String() string {
	q := make([]string, len(c.Args))
	for i, a := range c.Args {
		q[i] = quote(a)
	}
	return strings.Join(q, " ")
}

func cmd(args ...string) Cmd { return Cmd{Args: args} }

func quote(s string) string {
	if s == "" {
		return "''"
	}
	for _, r := range s {
		ok := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' ||
			strings.ContainsRune("_@%+=:,./-", r)
		if !ok {
			return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
		}
	}
	return s
}

// FormatCmds crea los sistemas de archivos y el swap de cada partición.
func FormatCmds(parts []Part) []Cmd {
	var cmds []Cmd
	for _, p := range parts {
		switch p.FS {
		case "fat32":
			cmds = append(cmds, cmd("mkfs.fat", "-F", "32", "-n", p.Label, p.Dev))
		case "swap":
			cmds = append(cmds, cmd("mkswap", "-L", p.Label, p.Dev))
		case "btrfs":
			cmds = append(cmds, cmd("mkfs.btrfs", "-f", "-L", p.Label, p.Dev))
		case "ext4":
			cmds = append(cmds, cmd("mkfs.ext4", "-F", "-L", p.Label, p.Dev))
		}
	}
	return cmds
}

// RootSubvolumes devuelve los subvolúmenes que hay que crear en la raíz
// btrfs. Si hay una partición separada para /home no se crea @home: /home se
// monta desde su propia partición.
func RootSubvolumes(parts []Part) []Subvol {
	hasHome := false
	for _, p := range parts {
		if p.Mount == "/home" {
			hasHome = true
			break
		}
	}
	subs := []Subvol{{"@", "/"}}
	if !hasHome {
		subs = append(subs, Subvol{"@home", "/home"})
	}
	return append(subs, Subvol{"@snapshots", "/.snapshots"})
}

func mountDepth(m string) int {
	m = strings.Trim(m, "/")
	if m == "" {
		return 0
	}
	return strings.Count(m, "/") + 1
}

// MountCmds crea los subvolúmenes btrfs (si la raíz es btrfs) y monta todo
// bajo target: raíz, subvolúmenes, particiones extra y la ESP.
func MountCmds(parts []Part, target string) ([]Cmd, error) {
	var root, esp, swap *Part
	var extras []Part
	for i := range parts {
		p := &parts[i]
		switch {
		case p.Mount == "/":
			root = p
		case p.Mount == "/boot/efi":
			esp = p
		case p.FS == "swap":
			swap = p
		case p.Mount != "":
			extras = append(extras, *p)
		}
	}
	if root == nil {
		return nil, errors.New("no hay partición raíz")
	}
	if root.FS != "btrfs" && root.FS != "ext4" {
		return nil, errors.New("la raíz debe ser btrfs o ext4")
	}
	if esp != nil && esp.FS != "fat32" {
		return nil, errors.New("la ESP debe ser fat32")
	}
	sort.SliceStable(extras, func(i, j int) bool {
		di, dj := mountDepth(extras[i].Mount), mountDepth(extras[j].Mount)
		if di != dj {
			return di < dj
		}
		return extras[i].Mount < extras[j].Mount
	})

	cmds := []Cmd{cmd("mkdir", "-p", target)}
	if root.FS == "btrfs" {
		subs := RootSubvolumes(parts)
		mountSub := func(s Subvol) Cmd {
			return cmd("mount", "-o", "subvol="+s.Name+","+BtrfsOpts, root.Dev, path.Join(target, s.Mount))
		}
		cmds = append(cmds, cmd("mount", root.Dev, target))
		for _, s := range subs {
			cmds = append(cmds, cmd("btrfs", "subvolume", "create", target+"/"+s.Name))
		}
		cmds = append(cmds, cmd("umount", target), mountSub(subs[0]))

		mk := []string{"mkdir", "-p"}
		for _, s := range subs[1:] {
			mk = append(mk, path.Join(target, s.Mount))
		}
		for _, p := range extras {
			mk = append(mk, path.Join(target, p.Mount))
		}
		if esp != nil {
			mk = append(mk, path.Join(target, esp.Mount))
		}
		if len(mk) > 3 {
			cmds = append(cmds, cmd(mk...))
		}
		for _, s := range subs[1:] {
			cmds = append(cmds, mountSub(s))
		}
	} else {
		cmds = append(cmds, cmd("mount", root.Dev, target))
		mk := []string{"mkdir", "-p"}
		for _, p := range extras {
			mk = append(mk, path.Join(target, p.Mount))
		}
		if esp != nil {
			mk = append(mk, path.Join(target, esp.Mount))
		}
		if len(mk) > 3 {
			cmds = append(cmds, cmd(mk...))
		}
	}

	for _, p := range extras {
		cmds = append(cmds, cmd("mount", p.Dev, path.Join(target, p.Mount)))
	}
	if esp != nil {
		cmds = append(cmds, cmd("mount", esp.Dev, path.Join(target, esp.Mount)))
	}
	if swap != nil {
		cmds = append(cmds, cmd("swapon", swap.Dev))
	}
	return cmds, nil
}

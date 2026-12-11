package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
	"syscall"
	"unsafe"
)

// readSecret lee una contraseña sin eco. Si la entrada no es una terminal
// (consola serie redirigida, pruebas), cae a lectura normal.
func readSecret(r *bufio.Reader, label string, out io.Writer) string {
	fd := int(os.Stdin.Fd())
	var old syscall.Termios
	hidden := false
	if ioctl(fd, syscall.TCGETS, unsafe.Pointer(&old)) == nil {
		n := old
		n.Lflag &^= syscall.ECHO
		if ioctl(fd, syscall.TCSETS, unsafe.Pointer(&n)) == nil {
			hidden = true
		}
	}
	fmt.Fprintf(out, "%s: ", label)
	line, err := r.ReadString('\n')
	if hidden {
		_ = ioctl(fd, syscall.TCSETS, unsafe.Pointer(&old))
		fmt.Fprintln(out)
	}
	if err != nil {
		return ""
	}
	return strings.TrimRight(line, "\r\n")
}

func ioctl(fd int, req uint, arg unsafe.Pointer) error {
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), uintptr(req), uintptr(arg))
	if errno != 0 {
		return errno
	}
	return nil
}

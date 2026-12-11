package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"9front-mcp/rcexec"
)

// disk drivers: sd(3), floppy, ATA over Ethernet
const diskDevs = "Sfæ"

// diskGuard returns the rc lines that take the disks away from a command's
// name space before it runs: unmount every bind of a disk driver the server's
// name space has (/dev/sdE0 & co.), then chdev(1)'s mask in #c/drivers, so that
// no '#S' can be bound again. The mask holds for the name group and all its
// children, and only the kernel could lift it. File systems already mounted
// from a disk stay as they are.
//
// paths are what the server's own file tools must not write: the disk
// drivers' files where they are bound, and the drivers themselves.
func diskGuard() (guard string, paths []string, err error) {
	ns, err := os.ReadFile("/proc/" + strconv.Itoa(os.Getpid()) + "/ns")
	if err != nil {
		return "", nil, err
	}
	for _, r := range diskDevs {
		paths = append(paths, "#"+string(r))
	}
	var b strings.Builder
	for _, line := range strings.Split(string(ns), "\n") {
		f := tokenize(line)
		// bind [-abc] '#S' /dev; mount lines have a server, not a driver
		if len(f) < 3 || f[0] != "bind" {
			continue
		}
		src, dst := f[len(f)-2], f[len(f)-1]
		if strings.HasPrefix(src, "#") && strings.ContainsAny(firstRune(src[1:]), diskDevs) {
			b.WriteString("unmount " + rcexec.Quote(src) + " " + rcexec.Quote(dst) + " >[2]/dev/null\n")
			ents, _ := os.ReadDir(src)
			for _, e := range ents {
				paths = append(paths, filepath.Join(dst, e.Name()))
			}
		}
	}
	b.WriteString("echo 'chdev &~ " + diskDevs + "' >'#c/drivers' || exit 'no disk guard'\n")
	return b.String(), paths, nil
}

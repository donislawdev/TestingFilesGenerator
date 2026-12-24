//go:build linux

package core

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

// movesItsHead reads what the kernel says about the disk a path is on. A
// partition has no queue of its own, so it is asked of the disk it is on, which
// is the folder above it. The kernel says "rotational" of a USB disk it knows
// nothing about, which here costs a little speed and nothing else.
func movesItsHead(path string) (moving, known bool) {
	var st syscall.Stat_t
	if err := syscall.Stat(path, &st); err != nil {
		return false, false
	}
	major, minor := deviceNumbers(st.Dev)
	device, err := filepath.EvalSymlinks(fmt.Sprintf("/sys/dev/block/%d:%d", major, minor))
	if err != nil {
		return false, false
	}
	for _, disk := range []string{device, filepath.Dir(device)} {
		said, err := os.ReadFile(filepath.Join(disk, "queue", "rotational"))
		if err == nil {
			return strings.TrimSpace(string(said)) == "1", true
		}
	}
	return false, false
}

// deviceNumbers splits a device number the way the C library does
// (gnu_dev_major and gnu_dev_minor in sys/sysmacros.h).
func deviceNumbers(dev uint64) (major, minor uint64) {
	major = dev>>8&0xfff | dev>>32&^uint64(0xfff)
	minor = dev&0xff | dev>>12&^uint64(0xff)
	return major, minor
}

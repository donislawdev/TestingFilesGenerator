//go:build windows

package core

import (
	"strings"
	"syscall"
	"unsafe"
)

// The question and its answer, from the pages IOCTL_STORAGE_QUERY_PROPERTY,
// STORAGE_PROPERTY_QUERY and DEVICE_SEEK_PENALTY_DESCRIPTOR on
// learn.microsoft.com.
const (
	ioctlStorageQueryProperty = 0x002D1400
	seekPenaltyProperty       = 7
)

type storagePropertyQuery struct {
	property, query uint32
	more            [4]byte
}

type seekPenalty struct {
	version, size uint32
	incurs        bool
}

// movesItsHead asks Windows whether the disk under a path pays for seeking. The
// volume is opened for no access at all, which is enough for the question and
// needs no rights.
func movesItsHead(path string) (moving, known bool) {
	volume, err := volumeOf(path)
	if err != nil {
		return false, false
	}
	name, err := syscall.UTF16PtrFromString(strings.TrimSuffix(volume, `\`))
	if err != nil {
		return false, false
	}
	h, err := syscall.CreateFile(name, 0, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE, nil, syscall.OPEN_EXISTING, 0, 0)
	if err != nil {
		return false, false
	}
	defer func() { _ = syscall.CloseHandle(h) }()

	ask := storagePropertyQuery{property: seekPenaltyProperty}
	var answer seekPenalty
	var got uint32
	err = syscall.DeviceIoControl(h, ioctlStorageQueryProperty,
		(*byte)(unsafe.Pointer(&ask)), uint32(unsafe.Sizeof(ask)),
		(*byte)(unsafe.Pointer(&answer)), uint32(unsafe.Sizeof(answer)), &got, nil)
	if err != nil || got < uint32(unsafe.Offsetof(answer.incurs))+1 {
		return false, false
	}
	return answer.incurs, true
}

// volumeOf is the volume a path is on, by the name that opens it: a folder may
// be the place another disk is mounted at, so its letter does not say.
func volumeOf(path string) (string, error) {
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return "", err
	}
	at := make([]uint16, syscall.MAX_LONG_PATH)
	if r, _, e := getVolumePath.Call(uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&at[0])), uintptr(len(at))); r == 0 {
		return "", e
	}
	name := make([]uint16, 64)
	if r, _, e := getVolumeName.Call(uintptr(unsafe.Pointer(&at[0])), uintptr(unsafe.Pointer(&name[0])), uintptr(len(name))); r == 0 {
		return "", e
	}
	return syscall.UTF16ToString(name), nil
}

var (
	getVolumePath = kernel32.NewProc("GetVolumePathNameW")
	getVolumeName = kernel32.NewProc("GetVolumeNameForVolumeMountPointW")
)

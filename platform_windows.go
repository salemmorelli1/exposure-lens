package main

import (
	"errors"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

var kernel = syscall.NewLazyDLL("kernel32.dll")
var errFolder = errors.New("Windows did not provide a usable local folder")

func systemDir() (string, error) {
	var buf [32768]uint16
	n, _, _ := kernel.NewProc("GetSystemDirectoryW").Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if n == 0 || n >= uintptr(len(buf)) {
		return "", errFolder
	}
	return syscall.UTF16ToString(buf[:]), nil
}
func localBase() (string, error) {
	sys, err := systemDir()
	if err != nil {
		return "", err
	}
	shell := syscall.NewLazyDLL(filepath.Join(sys, "shell32.dll"))
	var buf [260]uint16
	// CSIDL_LOCAL_APPDATA, current user's local application folder, no creation.
	hr, _, _ := shell.NewProc("SHGetFolderPathW").Call(0, 0x001c, 0, 0, uintptr(unsafe.Pointer(&buf[0])))
	if hr != 0 {
		return "", errFolder
	}
	path := syscall.UTF16ToString(buf[:])
	if !filepath.IsAbs(path) || strings.HasPrefix(path, "\\") {
		return "", errFolder
	}
	root, err := syscall.UTF16PtrFromString(filepath.VolumeName(path) + "\\")
	if err != nil {
		return "", err
	}
	kind, _, _ := kernel.NewProc("GetDriveTypeW").Call(uintptr(unsafe.Pointer(root)))
	runtime.KeepAlive(root)
	if kind != 3 {
		return "", errFolder
	}
	return path, nil
}
func ordinary(path string) bool {
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return false
	}
	attr, err := syscall.GetFileAttributes(p)
	return err == nil && attr&syscall.FILE_ATTRIBUTE_REPARSE_POINT == 0 && attr&syscall.FILE_ATTRIBUTE_DIRECTORY != 0
}
func openLocal(path string) bool {
	sys, err := systemDir()
	if err != nil {
		return false
	}
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return false
	}
	verb, err := syscall.UTF16PtrFromString("open")
	if err != nil {
		return false
	}
	shell := syscall.NewLazyDLL(filepath.Join(sys, "shell32.dll"))
	result, _, _ := shell.NewProc("ShellExecuteW").Call(0, uintptr(unsafe.Pointer(verb)), uintptr(unsafe.Pointer(p)), 0, 0, 1)
	runtime.KeepAlive(verb)
	runtime.KeepAlive(p)
	return result > 32
}

func localInput(path string) bool {
	vol := filepath.VolumeName(path)
	if len(vol) != 2 || vol[1] != ':' || strings.Contains(path[2:], ":") {
		return false
	}
	root, e := syscall.UTF16PtrFromString(vol + "\\")
	if e != nil {
		return false
	}
	kind, _, _ := kernel.NewProc("GetDriveTypeW").Call(uintptr(unsafe.Pointer(root)))
	runtime.KeepAlive(root)
	if kind != 2 && kind != 3 {
		return false
	}
	if ensureDir(filepath.Dir(path)) != nil {
		return false
	}
	p, e := syscall.UTF16PtrFromString(path)
	if e != nil {
		return false
	}
	attr, e := syscall.GetFileAttributes(p)
	return e == nil && attr&syscall.FILE_ATTRIBUTE_REPARSE_POINT == 0
}

package main

import (
	"os"
	"os/exec"
	"syscall"
	"unsafe"
)

// CustomBoxLocation specifies the parent directory, not the Box folder.
func boxParent() string {
	var key syscall.Handle
	err := syscall.RegOpenKeyEx(syscall.HKEY_LOCAL_MACHINE, syscall.StringToUTF16Ptr(`SOFTWARE\Box\Box`), 0, syscall.KEY_QUERY_VALUE, &key)
	if err != nil {
		return os.Getenv("USERPROFILE")
	}
	defer syscall.RegCloseKey(key)
	buf := make([]uint16, 32768)
	size := uint32(len(buf) * 2)
	var kind uint32
	err = syscall.RegQueryValueEx(key, syscall.StringToUTF16Ptr("CustomBoxLocation"), nil, &kind, (*byte)(unsafe.Pointer(&buf[0])), &size)
	if err != nil || kind != syscall.REG_SZ || size < 4 {
		return os.Getenv("USERPROFILE")
	}
	return syscall.UTF16ToString(buf[:size/2])
}

func runHidden(cmd *exec.Cmd) error {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return cmd.Run()
}

func unsafeEntry(info os.FileInfo) bool {
	data, ok := info.Sys().(*syscall.Win32FileAttributeData)
	return !ok || data.FileAttributes&syscall.FILE_ATTRIBUTE_REPARSE_POINT != 0
}
func canRemove(path string) bool {
	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return false
	}
	h, err := syscall.CreateFile(name, syscall.GENERIC_READ, 0, nil, syscall.OPEN_EXISTING, syscall.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return false
	}
	syscall.CloseHandle(h)
	return true
}

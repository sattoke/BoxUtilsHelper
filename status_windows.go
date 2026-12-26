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

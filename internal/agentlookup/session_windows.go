//go:build windows

package agentlookup

import (
	"os"
	"os/exec"
	"strings"
	"syscall"
	"unsafe"
)

var expandProc = syscall.NewLazyDLL("kernel32.dll").NewProc("ExpandEnvironmentStringsW")

func ownSession(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}

func registryValue(root syscall.Handle, key, name string) string {
	keyPtr, err := syscall.UTF16PtrFromString(key)
	if err != nil {
		return ""
	}
	namePtr, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return ""
	}
	var opened syscall.Handle
	if syscall.RegOpenKeyEx(root, keyPtr, 0, syscall.KEY_READ, &opened) != nil {
		return ""
	}
	defer syscall.RegCloseKey(opened)
	var kind, size uint32
	if syscall.RegQueryValueEx(opened, namePtr, nil, &kind, nil, &size) != nil || size < 2 {
		return ""
	}
	buf := make([]uint16, size/2+1)
	if syscall.RegQueryValueEx(opened, namePtr, nil, &kind, (*byte)(unsafe.Pointer(&buf[0])), &size) != nil {
		return ""
	}
	raw := syscall.UTF16ToString(buf)
	src, err := syscall.UTF16PtrFromString(raw)
	if err != nil {
		return raw
	}
	out := make([]uint16, 32768)
	n, _, _ := expandProc.Call(uintptr(unsafe.Pointer(src)), uintptr(unsafe.Pointer(&out[0])), uintptr(len(out)))
	if n == 0 || int(n) > len(out) {
		return raw
	}
	return syscall.UTF16ToString(out[:n])
}

func ShortName(path string) string {
	if _, err := os.Stat(path); err != nil {
		return path
	}
	long, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return path
	}
	size, err := syscall.GetShortPathName(long, nil, 0)
	if err != nil || size == 0 {
		return path
	}
	buf := make([]uint16, size)
	n, err := syscall.GetShortPathName(long, &buf[0], size)
	if err != nil || n == 0 || n > size {
		return path
	}
	short := syscall.UTF16ToString(buf[:n])
	if short == "" || strings.ContainsAny(short, " \t") {
		return path
	}
	return short
}

func registryPath() []string {
	values := []string{
		registryValue(syscall.HKEY_CURRENT_USER, "Environment", "Path"),
		registryValue(syscall.HKEY_LOCAL_MACHINE, `SYSTEM\CurrentControlSet\Control\Session Manager\Environment`, "Path"),
	}
	out := []string{}
	for _, value := range values {
		for _, p := range strings.Split(value, ";") {
			if p = strings.TrimSpace(p); p != "" {
				out = append(out, p)
			}
		}
	}
	return unique(out)
}

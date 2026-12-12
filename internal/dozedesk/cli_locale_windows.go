package dozedesk

import (
	"syscall"
	"unsafe"
)

func systemCLILocale() string {
	var buf [85]uint16
	p := syscall.NewLazyDLL("kernel32.dll").NewProc("GetUserDefaultLocaleName")
	if p.Find() != nil {
		return ""
	}
	n, _, _ := p.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if n == 0 || n > uintptr(len(buf)) {
		return ""
	}
	return syscall.UTF16ToString(buf[:])
}

package dozedesk

import (
	"errors"
	"fmt"
	"syscall"
	"time"
	"unsafe"
)

var dxva2 = syscall.NewLazyDLL("dxva2.dll")

type physicalMonitor struct {
	Handle      uintptr
	Description [128]uint16
}

// Refuse ambiguous cloned/multi-physical primary monitor mappings. Do not
// silently select another monitor or send arbitrary MCCS VCP commands.
func withMonitor(f func(uintptr, uint32, uint32, uint32) error) error {
	h, _, _ := user32.NewProc("MonitorFromPoint").Call(0, 1)
	if h == 0 {
		return errors.New("primary monitor unavailable")
	}
	var n uint32
	r, _, e := dxva2.NewProc("GetNumberOfPhysicalMonitorsFromHMONITOR").Call(h, uintptr(unsafe.Pointer(&n)))
	if r == 0 || n != 1 {
		return fmt.Errorf("no unambiguous DDC monitor: %v", e)
	}
	var m physicalMonitor
	r, _, e = dxva2.NewProc("GetPhysicalMonitorsFromHMONITOR").Call(h, 1, uintptr(unsafe.Pointer(&m)))
	if r == 0 {
		return e
	}
	defer dxva2.NewProc("DestroyPhysicalMonitor").Call(m.Handle)
	var caps, temps uint32
	r, _, e = dxva2.NewProc("GetMonitorCapabilities").Call(m.Handle, uintptr(unsafe.Pointer(&caps)), uintptr(unsafe.Pointer(&temps)))
	if r == 0 || caps&2 == 0 {
		return errors.New("DDC brightness not supported")
	}
	var lo, cur, hi uint32
	r, _, e = dxva2.NewProc("GetMonitorBrightness").Call(m.Handle, uintptr(unsafe.Pointer(&lo)), uintptr(unsafe.Pointer(&cur)), uintptr(unsafe.Pointer(&hi)))
	if r == 0 || hi <= lo || cur < lo || cur > hi {
		return errors.New("DDC brightness range unavailable")
	}
	return f(m.Handle, lo, cur, hi)
}
func readBrightness() (n int, e error) {
	e = withMonitor(func(_ uintptr, lo, cur, hi uint32) error {
		n = int((uint64(cur-lo)*100 + uint64(hi-lo)/2) / uint64(hi-lo))
		return nil
	})
	return
}
func setBrightness(n int) error {
	return withMonitor(func(h uintptr, lo, _, hi uint32) error {
		value := uint64(lo) + (uint64(hi-lo)*uint64(n)+50)/100
		r, _, e := dxva2.NewProc("SetMonitorBrightness").Call(h, uintptr(value))
		if r == 0 {
			return e
		}
		return nil
	})
}

func readBrightnessInfo() (int, string, error) {
	v, e := readBrightness()
	if e != nil {
		return 0, "", e
	}
	return v, "hardware", nil
}

func restoreOwnedBrightness() error { return nil }

func (a *agent) displayLeasePending(time.Time) bool { return false }

func nativeBrightnessCapabilities() brightnessCapabilities {
	v, e := readBrightness()
	if e != nil {
		return brightnessCapabilities{}
	}
	return brightnessCapabilities{Hardware: intPtr(v)}
}
func setNativeBrightness(kind string, v int) error {
	if kind != "hardware" || v < 5 || v > 100 {
		return errors.New("unsupported brightness method")
	}
	return setBrightness(v)
}
func releaseNativeBrightness() error { return errors.New("software dimming unavailable") }

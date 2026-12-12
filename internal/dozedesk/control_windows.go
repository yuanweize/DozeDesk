package dozedesk

import (
	"errors"
	"fmt"
	"github.com/ebitengine/purego"
	"math"
	"runtime"
	"sync"
	"syscall"
	"unsafe"
)

type guid struct {
	A    uint32
	B, C uint16
	D    [8]byte
}

var clsidEnumerator = guid{0xbcde0395, 0xe52f, 0x467c, [8]byte{0x8e, 0x3d, 0xc4, 0x57, 0x92, 0x91, 0x69, 0x2e}}
var iidEnumerator = guid{0xa95664d2, 0x9614, 0x4f35, [8]byte{0xa7, 0x46, 0xde, 0x8d, 0xb6, 0x36, 0x17, 0xe6}}
var iidVolume = guid{0x5cdf2c82, 0x841e, 0x4546, [8]byte{0x97, 0x22, 0x0c, 0xf7, 0x40, 0x78, 0x22, 0x9a}}
var ole32 = syscall.NewLazyDLL("ole32.dll")

func hr(v uintptr) error {
	if int32(v) < 0 {
		return fmt.Errorf("CoreAudio HRESULT 0x%08x", uint32(v))
	}
	return nil
}
func comMethod(obj unsafe.Pointer, index int) uintptr {
	table := *(*unsafe.Pointer)(obj)
	return *(*uintptr)(unsafe.Add(table, uintptr(index)*unsafe.Sizeof(uintptr(0))))
}
func releaseCOM(obj unsafe.Pointer) {
	if obj != nil {
		syscall.SyscallN(comMethod(obj, 2), uintptr(obj))
	}
}
func withVolume(f func(unsafe.Pointer) error) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	r, _, _ := ole32.NewProc("CoInitializeEx").Call(0, 0)
	if e := hr(r); e != nil {
		return e
	}
	defer ole32.NewProc("CoUninitialize").Call()
	var en, dev, vol unsafe.Pointer
	r, _, _ = ole32.NewProc("CoCreateInstance").Call(uintptr(unsafe.Pointer(&clsidEnumerator)), 0, 23, uintptr(unsafe.Pointer(&iidEnumerator)), uintptr(unsafe.Pointer(&en)))
	if e := hr(r); e != nil {
		return e
	}
	defer releaseCOM(en)
	r, _, _ = syscall.SyscallN(comMethod(en, 4), uintptr(en), 0, 1, uintptr(unsafe.Pointer(&dev)))
	if e := hr(r); e != nil {
		return e
	}
	defer releaseCOM(dev)
	r, _, _ = syscall.SyscallN(comMethod(dev, 3), uintptr(dev), uintptr(unsafe.Pointer(&iidVolume)), 23, 0, uintptr(unsafe.Pointer(&vol)))
	if e := hr(r); e != nil {
		return e
	}
	defer releaseCOM(vol)
	return f(vol)
}
func readAudio() (s AudioState, e error) {
	e = withVolume(func(v unsafe.Pointer) error {
		var level float32
		var mute int32
		r, _, _ := syscall.SyscallN(comMethod(v, 9), uintptr(v), uintptr(unsafe.Pointer(&level)))
		if e := hr(r); e != nil {
			return e
		}
		r, _, _ = syscall.SyscallN(comMethod(v, 15), uintptr(v), uintptr(unsafe.Pointer(&mute)))
		if e := hr(r); e != nil {
			return e
		}
		if math.IsNaN(float64(level)) || level < 0 || level > 1 {
			return errors.New("invalid endpoint volume")
		}
		s = AudioState{int(math.Round(float64(level) * 100)), mute != 0}
		return nil
	})
	return
}

// The ARM64 ABI passes float32 in a SIMD register, not a general-purpose
// integer register. Verify the pinned FFI against the OS C runtime before
// advertising absolute volume; no audio endpoint is modified by this probe.
var armVolumeProbe struct {
	once sync.Once
	ok   bool
}

func armVolumeABI() bool {
	if runtime.GOARCH != "arm64" {
		return false
	}
	armVolumeProbe.once.Do(func() {
		defer func() {
			if recover() != nil {
				armVolumeProbe.ok = false
			}
		}()
		dll := syscall.NewLazyDLL("ucrtbase.dll")
		p := dll.NewProc("modff")
		if p.Find() != nil {
			return
		}
		var modff func(float32, *float32) float32
		purego.RegisterFunc(&modff, p.Addr())
		var integral float32
		frac := modff(3.25, &integral)
		armVolumeProbe.ok = frac == .25 && integral == 3
	})
	return armVolumeProbe.ok
}
func setAudioVolume(n int) error {
	if n < 0 || n > 100 {
		return errors.New("invalid endpoint volume")
	}
	if !volumeWritable() {
		return errors.New("absolute volume setter unavailable on this architecture")
	}
	return withVolume(func(v unsafe.Pointer) error {
		scalar := float32(n) / 100
		if runtime.GOARCH == "arm64" {
			var set func(unsafe.Pointer, float32, unsafe.Pointer) int32
			purego.RegisterFunc(&set, comMethod(v, 7))
			return hr(uintptr(uint32(set(v, scalar, nil))))
		}
		r, _, _ := syscall.SyscallN(comMethod(v, 7), uintptr(v), uintptr(math.Float32bits(scalar)), 0)
		return hr(r)
	})
}
func setAudioMute(b bool) error {
	var n uintptr
	if b {
		n = 1
	}
	return withVolume(func(v unsafe.Pointer) error {
		r, _, _ := syscall.SyscallN(comMethod(v, 14), uintptr(v), n, 0)
		return hr(r)
	})
}

// Media transport hotkeys are global requests, not confirmation of player state.
func mediaAvailable() bool { return user32.NewProc("keybd_event").Find() == nil }
func mediaAction(a string) error {
	keys := map[string]uintptr{"media.toggle": 0xb3, "media.next": 0xb0, "media.previous": 0xb1}
	k, ok := keys[a]
	if !ok {
		return errors.New("explicit pause unsupported by global media keys")
	}
	p := user32.NewProc("keybd_event")
	if e := p.Find(); e != nil {
		return e
	}
	p.Call(k, 0, 0, 0)
	p.Call(k, 0, 2, 0)
	return nil
}
func volumeWritable() bool         { return runtime.GOARCH == "amd64" || armVolumeABI() }
func explicitPauseAvailable() bool { return false }

func nativeMediaInfo() *PlayerInfo {
	if mediaAvailable() {
		return &PlayerInfo{Kind: "system"}
	}
	return nil
}
func nativeMediaActionFor(expected, a string) error {
	if expected != "" && expected != "system" {
		return errors.New("media player changed")
	}
	return mediaAction(a)
}

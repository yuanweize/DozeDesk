package dozedesk

import (
	"runtime"
	"testing"
)

// Resolve the actual native API on Windows. Do not send a broadcast power message
// to a shared CI desktop or assume a virtual monitor represents physical hardware.
func TestWin32MonitorAPIAvailable(t *testing.T) {
	if err := postMessage.Find(); err != nil {
		t.Fatal(err)
	}
}

func TestWindowsARM64VolumeABI(t *testing.T) {
	if runtime.GOARCH != "arm64" {
		t.Skip("ARM64-specific ABI")
	}
	if !armVolumeABI() || !volumeWritable() {
		t.Fatal("ARM64 typed float/pointer ABI failed")
	}
	t.Log("PASS: native ARM64 UCRT modff float argument, pointer argument and float return")
}

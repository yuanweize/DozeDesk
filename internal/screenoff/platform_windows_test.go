package screenoff

import "testing"

// Resolve the actual native API on Windows. Do not send a broadcast power message
// to a shared CI desktop or assume a virtual monitor represents physical hardware.
func TestWin32MonitorAPIAvailable(t *testing.T) {
	if err := postMessage.Find(); err != nil {
		t.Fatal(err)
	}
}

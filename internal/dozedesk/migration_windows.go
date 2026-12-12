package dozedesk

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

func stopLegacy(dir string) (restore, cleanup func() error, err error) {
	key := `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`
	bin := filepath.Join(dir, "bin", "screenoff-agent.exe")
	registered := exec.Command("reg.exe", "query", key, "/v", "ScreenOff").Run() == nil
	restore = func() error {
		if registered {
			if b, e := exec.Command("reg.exe", "add", key, "/v", "ScreenOff", "/t", "REG_SZ", "/d", `"`+bin+`" serve`, "/f").CombinedOutput(); e != nil {
				return fmt.Errorf("restore old registration: %w (%s)", e, b)
			}
		}
		if registered {
			c := exec.Command(bin, "serve")
			c.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 8, HideWindow: true}
			if e := c.Start(); e != nil {
				return e
			}
			return c.Process.Release()
		}
		return nil
	}
	c := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", "$ErrorActionPreference='Stop'; Get-CimInstance Win32_Process -Filter \"Name='screenoff-agent.exe'\" | Where-Object { $_.ExecutablePath -eq $env:DOZEDESK_LEGACY_AGENT } | ForEach-Object { Stop-Process -Id $_.ProcessId -ErrorAction Stop }")
	c.Env = append(os.Environ(), "DOZEDESK_LEGACY_AGENT="+bin)
	if b, e := c.CombinedOutput(); e != nil {
		return nil, nil, fmt.Errorf("stop old agent: %w (%s)", e, b)
	}
	if registered {
		if b, e := exec.Command("reg.exe", "delete", key, "/v", "ScreenOff", "/f").CombinedOutput(); e != nil {
			return nil, nil, errors.Join(fmt.Errorf("remove legacy registration: %w (%s)", e, b), restore())
		}
	}
	cleanup = func() error {
		newDir := filepath.Join(filepath.Dir(dir), "DozeDesk", "bin")
		var es []error
		for _, n := range []string{"screenoff.exe", "screenoff-agent.exe"} {
			if e := os.Remove(filepath.Join(newDir, n)); e != nil && !os.IsNotExist(e) {
				es = append(es, e)
			}
		}
		return errors.Join(es...)
	}
	return restore, cleanup, nil
}

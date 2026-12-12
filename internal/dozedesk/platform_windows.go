package dozedesk

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

var user32 = syscall.NewLazyDLL("user32.dll")
var postMessage = user32.NewProc("PostMessageW")

func sleepDisplay() error {
	// Broadcast WM_SYSCOMMAND / SC_MONITORPOWER / off to the logged-in desktop.
	// Returns acceptance, not proof of physical monitor power state.
	r, _, e := postMessage.Call(0xffff, 0x0112, 0xf170, 2)
	if r == 0 {
		return fmt.Errorf("PostMessageW: %v", e)
	}
	return nil
}
func windowsBin(dir string) string { return filepath.Join(dir, "bin", "dozedesk-agent.exe") }
func stopWindowsAgent(path string) error {
	// Stop only processes with the exact installed executable path, never by name alone.
	c := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", "$ErrorActionPreference='Stop'; Get-CimInstance Win32_Process -Filter \"Name='dozedesk-agent.exe'\" | Where-Object { $_.ExecutablePath -eq $env:DOZEDESK_AGENT_PATH } | ForEach-Object { Stop-Process -Id $_.ProcessId -ErrorAction Stop }")
	c.Env = append(os.Environ(), "DOZEDESK_AGENT_PATH="+path)
	if out, e := c.CombinedOutput(); e != nil {
		return fmt.Errorf("stop old agent: %w (%s)", e, out)
	}
	return nil
}
func installAutostart(dir string, _ func() error) error {
	self, e := os.Executable()
	if e != nil {
		return e
	}
	src := filepath.Join(filepath.Dir(self), "dozedesk-agent.exe")
	b, e := os.ReadFile(src)
	if e != nil {
		return fmt.Errorf("missing dozedesk-agent.exe next to CLI; use release ZIP or scripts/install.ps1: %w", e)
	}
	dst := windowsBin(dir)
	if _, e = os.Stat(dst); e == nil {
		if e = stopWindowsAgent(dst); e != nil {
			return e
		}
	}
	if !strings.EqualFold(filepath.Clean(src), filepath.Clean(dst)) {
		if e = writeAtomic(dst, b, 0700); e != nil {
			return e
		}
	}
	cli, e := os.ReadFile(self)
	if e != nil {
		return e
	}
	cliPath := filepath.Join(dir, "bin", "dozedesk.exe")
	if !strings.EqualFold(filepath.Clean(self), filepath.Clean(cliPath)) {
		if e = writeAtomic(cliPath, cli, 0700); e != nil {
			return e
		}
	}
	// HKCU Run starts the native GUI-subsystem agent in the user's interactive desktop.
	if out, e := exec.Command("reg.exe", "add", `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`, "/v", "DozeDesk", "/t", "REG_SZ", "/d", `"`+dst+`" serve`, "/f").CombinedOutput(); e != nil {
		return fmt.Errorf("register autostart: %w (%s)", e, out)
	}
	c := exec.Command(dst, "serve")
	c.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x00000008, HideWindow: true}
	if e = c.Start(); e != nil {
		return e
	}
	_ = c.Process.Release()
	fmt.Println("  CLI:", cliPath)
	fmt.Println("  " + cliText("If iPhone cannot connect, allow DozeDesk on Private networks in Windows Firewall."))
	return nil
}
func uninstallAutostart(dir string) error {
	if e := stopWindowsAgent(windowsBin(dir)); e != nil {
		return e
	}
	key := `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`
	if exec.Command("reg.exe", "query", key, "/v", "DozeDesk").Run() == nil {
		if out, e := exec.Command("reg.exe", "delete", key, "/v", "DozeDesk", "/f").CombinedOutput(); e != nil {
			return fmt.Errorf("remove autostart: %w (%s)", e, out)
		}
	}
	return nil
}

package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"howett.net/plist"
)

func sleepDisplay() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, "/usr/bin/pmset", "displaysleepnow").Run()
}
func launchTarget() string { return fmt.Sprintf("gui/%d/%s", os.Getuid(), label) }
func plistPath() (string, error) {
	h, e := os.UserHomeDir()
	return filepath.Join(h, "Library", "LaunchAgents", label+".plist"), e
}
func installAutostart(dir string) error {
	h, e := os.UserHomeDir()
	if e != nil {
		return e
	}
	path := filepath.Join(h, ".local", "bin", "screenoff")
	self, e := os.Executable()
	if e != nil {
		return e
	}
	data, e := os.ReadFile(self)
	if e != nil {
		return e
	}
	if e = writeAtomic(path, data, 0755); e != nil {
		return e
	}
	pp, e := plistPath()
	if e != nil {
		return e
	}
	b, e := plist.Marshal(M{"Label": label, "ProgramArguments": []string{path, "serve"}, "RunAtLoad": true, "KeepAlive": true, "ThrottleInterval": 10, "StandardOutPath": "/dev/null", "StandardErrorPath": filepath.Join(dir, "agent.log")}, plist.XMLFormat)
	if e != nil {
		return e
	}
	if e = writeAtomic(pp, b, 0600); e != nil {
		return e
	}
	target := launchTarget()
	if exec.Command("/bin/launchctl", "print", target).Run() == nil {
		if out, e := exec.Command("/bin/launchctl", "bootout", target).CombinedOutput(); e != nil {
			return fmt.Errorf("stop existing agent: %w (%s)", e, out)
		}
	}
	domain := fmt.Sprintf("gui/%d", os.Getuid())
	if out, e := exec.Command("/bin/launchctl", "bootstrap", domain, pp).CombinedOutput(); e != nil {
		return fmt.Errorf("launchctl bootstrap: %w (%s)", e, out)
	}
	fmt.Println("  CLI:", path)
	return nil
}
func uninstallAutostart(dir string) error {
	if exec.Command("/bin/launchctl", "print", launchTarget()).Run() == nil {
		if out, e := exec.Command("/bin/launchctl", "bootout", launchTarget()).CombinedOutput(); e != nil {
			return fmt.Errorf("launchctl: %w (%s)", e, out)
		}
	}
	p, e := plistPath()
	if e != nil {
		return e
	}
	if e = os.Remove(p); e != nil && !os.IsNotExist(e) {
		return e
	}
	return nil
}

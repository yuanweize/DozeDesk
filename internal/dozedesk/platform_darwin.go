package dozedesk

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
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
func installAutostart(dir string, restoreConfig func() error) error {
	h, e := os.UserHomeDir()
	if e != nil {
		return e
	}
	path := filepath.Join(h, ".local", "bin", "dozedesk")
	self, e := os.Executable()
	if e != nil {
		return e
	}
	data, e := os.ReadFile(self)
	if e != nil {
		return e
	}
	oldBin, oldBinErr := os.ReadFile(path)
	if oldBinErr != nil && !os.IsNotExist(oldBinErr) {
		return oldBinErr
	}
	pp, e := plistPath()
	if e != nil {
		return e
	}
	c, e := loadConfig(dir)
	if e != nil {
		return e
	}
	b, e := plist.Marshal(M{"Label": label, "ProgramArguments": []string{path, "serve-activated"}, "Sockets": socketSpec(c), "RunAtLoad": false, "KeepAlive": M{"PathState": M{timerPath(dir): true}}, "ThrottleInterval": 2, "ProcessType": "Background", "StandardOutPath": "/dev/null", "StandardErrorPath": filepath.Join(dir, "agent.log")}, plist.XMLFormat)
	if e != nil {
		return e
	}
	old, oldErr := os.ReadFile(pp)
	if oldErr != nil && !os.IsNotExist(oldErr) {
		return oldErr
	}
	target := launchTarget()
	domain := fmt.Sprintf("gui/%d", os.Getuid())
	wasLoaded := exec.Command("/bin/launchctl", "print", target).Run() == nil
	// The exact same launchd definition can retain its socket ownership.
	// Atomically replace the executable, drain the previous worker, and verify
	// the new worker's actual version rather than tearing down the listener.
	if wasLoaded && oldErr == nil && oldBinErr == nil && bytes.Equal(old, b) {
		if e = writeAtomic(path, data, 0755); e != nil {
			return e
		}
		restart := func() { _ = exec.Command("/bin/launchctl", "kill", "SIGTERM", target).Run() }
		restart()
		deadline := time.Now().Add(25 * time.Second)
		for {
			if e = localCheckVersion(c, version); e == nil {
				fmt.Println("  CLI:", path, "(existing launchd sockets retained)")
				return nil
			}
			if time.Now().After(deadline) {
				break
			}
			time.Sleep(250 * time.Millisecond)
		}
		cause := fmt.Errorf("upgraded worker version check: %w", e)
		restoreErr := errors.Join(restoreConfig(), writeAtomic(path, oldBin, 0755))
		restart()
		if restoreErr != nil {
			return errors.Join(cause, restoreErr)
		}
		return cause
	}
	if wasLoaded {
		if out, e := exec.Command("/bin/launchctl", "bootout", target).CombinedOutput(); e != nil {
			return fmt.Errorf("stop existing agent: %w (%s)", e, out)
		}
	}
	rollback := func() error {
		var problems []error
		if exec.Command("/bin/launchctl", "print", target).Run() == nil {
			if out, err := exec.Command("/bin/launchctl", "bootout", target).CombinedOutput(); err != nil {
				problems = append(problems, fmt.Errorf("rollback bootout: %w (%s)", err, out))
			}
		}
		// Restore the configuration before any old worker reads it.
		if err := restoreConfig(); err != nil {
			problems = append(problems, err)
		}
		if oldBinErr == nil {
			if err := writeAtomic(path, oldBin, 0755); err != nil {
				problems = append(problems, err)
			}
		} else {
			if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
				problems = append(problems, err)
			}
		}
		if oldErr == nil {
			if err := writeAtomic(pp, old, 0600); err != nil {
				problems = append(problems, err)
			}
			if wasLoaded && len(problems) == 0 {
				// launchd may still be releasing inherited descriptors.
				time.Sleep(250 * time.Millisecond)
				if out, err := exec.Command("/bin/launchctl", "bootstrap", domain, pp).CombinedOutput(); err != nil {
					problems = append(problems, fmt.Errorf("rollback bootstrap: %w (%s)", err, out))
				}
			}
		} else {
			if err := os.Remove(pp); err != nil && !os.IsNotExist(err) {
				problems = append(problems, err)
			}
		}
		return errors.Join(problems...)
	}
	fail := func(cause error) error {
		if r := rollback(); r != nil {
			return errors.Join(cause, fmt.Errorf("rollback failed: %w", r))
		}
		return cause
	}
	// bootout may return before the previous process releases the address.
	deadline := time.Now().Add(8 * time.Second)
	for _, ep := range c.Endpoints {
		address := net.JoinHostPort(ep.IP, fmt.Sprint(c.Port))
		for {
			ln, err := net.Listen("tcp4", address)
			if err == nil {
				_ = ln.Close()
				break
			}
			if time.Now().After(deadline) {
				return fail(fmt.Errorf("socket unavailable at %s: %w", address, err))
			}
			time.Sleep(100 * time.Millisecond)
		}
	}
	if e = writeAtomic(path, data, 0755); e != nil {
		return fail(e)
	}
	if e = writeAtomic(pp, b, 0600); e != nil {
		return fail(e)
	}
	if out, e := exec.Command("/bin/launchctl", "bootstrap", domain, pp).CombinedOutput(); e != nil {
		return fail(fmt.Errorf("launchctl bootstrap: %w (%s)", e, out))
	}
	deadline = time.Now().Add(12 * time.Second)
	for {
		if err := localCheck(c); err == nil {
			break
		} else if time.Now().After(deadline) {
			return fail(fmt.Errorf("activated service health check: %w", err))
		}
		time.Sleep(250 * time.Millisecond)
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

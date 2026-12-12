package dozedesk

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

func stopLegacy(_ string) (restore, cleanup func() error, err error) {
	home, e := os.UserHomeDir()
	if e != nil {
		return nil, nil, e
	}
	domain := fmt.Sprintf("gui/%d", os.Getuid())
	target := domain + "/eu.hktse.screenoff"
	pp := filepath.Join(home, "Library", "LaunchAgents", "eu.hktse.screenoff.plist")
	bin := filepath.Join(home, ".local", "bin", "screenoff")
	loaded := exec.Command("/bin/launchctl", "print", target).Run() == nil
	restore = func() error {
		if !loaded {
			return nil
		}
		time.Sleep(250 * time.Millisecond)
		return exec.Command("/bin/launchctl", "bootstrap", domain, pp).Run()
	}
	if loaded {
		if b, e := exec.Command("/bin/launchctl", "bootout", target).CombinedOutput(); e != nil {
			return nil, nil, fmt.Errorf("stop legacy service: %w (%s)", e, b)
		}
	}
	cleanup = func() error {
		var es []error
		for _, p := range []string{pp, bin} {
			if e := os.Remove(p); e != nil && !os.IsNotExist(e) {
				es = append(es, e)
			}
		}
		return errors.Join(es...)
	}
	return restore, cleanup, nil
}

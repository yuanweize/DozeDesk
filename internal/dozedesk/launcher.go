package dozedesk

import (
	"os"
	"path/filepath"
)

// Versioned, endpoint-specific cache. Old signed launchers with incorrect
// action parameters are never reused, even for an already-paired phone.
func launcherPath(dir, base string) string {
	return filepath.Join(dir, "launchers-v2", digest(base)+".shortcut")
}
func launcherReady(dir, base string) bool {
	f, e := os.Stat(launcherPath(dir, base))
	return e == nil && f.Mode().IsRegular() && f.Size() > 1000
}
func prepareLauncher(dir, base string) error {
	if launcherReady(dir, base) {
		return nil
	}
	return signShortcut(openWorkflow(base, false), launcherPath(dir, base))
}
func launcherFile(dir, base string) ([]byte, bool, error) {
	if b, e := os.ReadFile(launcherPath(dir, base)); e == nil && len(b) > 1000 {
		return b, true, nil
	}
	b, e := assets.ReadFile("assets/templates/remote.shortcut")
	return b, false, e
}

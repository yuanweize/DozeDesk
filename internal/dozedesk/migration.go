package dozedesk

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

func installMigrated(args []string, dir string) error {
	old := filepath.Join(filepath.Dir(dir), "ScreenOff")
	if _, e := os.Stat(filepath.Join(old, "config.json")); os.IsNotExist(e) {
		return install(args, dir)
	} else if e != nil {
		return e
	}
	if _, e := os.Stat(dir); e == nil {
		return errors.New("both ScreenOff and DozeDesk state exist; resolve conflict before installation")
	} else if !os.IsNotExist(e) {
		return e
	}
	if len(args) != 0 && !(len(args) == 1 && args[0] == "--no-pair") {
		return errors.New("migrate with plain dozedesk install first; reconfigure after migration")
	}
	if _, e := loadConfig(old); e != nil {
		return fmt.Errorf("legacy config validation: %w", e)
	}
	if _, e := os.Stat(timerPath(old)); e == nil {
		return errors.New("cancel or finish the active ScreenOff sleep timer before migration")
	} else if !os.IsNotExist(e) {
		return e
	}
	restore, cleanup, e := stopLegacy(old)
	if e != nil {
		return e
	}
	if _, err := os.Stat(timerPath(old)); err == nil {
		return errors.Join(errors.New("a timer was scheduled during migration; cancel it first"), restore())
	} else if !os.IsNotExist(err) {
		return errors.Join(err, restore())
	}
	if e = os.Rename(old, dir); e != nil {
		return errors.Join(e, restore())
	}
	rollback := func(cause error) error {
		if e := uninstallAutostart(dir); e != nil {
			return errors.Join(cause, fmt.Errorf("cannot stop new service; retained state at %s: %w", dir, e))
		}
		if e := os.Rename(dir, old); e != nil {
			return errors.Join(cause, e)
		}
		return errors.Join(cause, restore())
	}
	fmt.Println(cliText("Migrating existing ScreenOff state to DozeDesk."))
	if e = install(args, dir); e != nil {
		return rollback(e)
	}
	if e = cleanup(); e != nil {
		return fmt.Errorf("DozeDesk is installed; legacy cleanup incomplete: %w", e)
	}
	return nil
}

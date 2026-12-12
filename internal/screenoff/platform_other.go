//go:build !darwin && !windows

package screenoff

import "errors"

func sleepDisplay() error                         { return errors.New("unsupported OS") }
func installAutostart(string, func() error) error { return errors.New("unsupported OS") }
func uninstallAutostart(string) error             { return errors.New("unsupported OS") }

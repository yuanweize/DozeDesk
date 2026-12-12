//go:build !darwin

package main

import "errors"

func serveActivated(string, Config) error {
	return errors.New("launchd socket activation is available only on macOS")
}

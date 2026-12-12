//go:build !darwin

package screenoff

import "errors"

func serveActivated(string, Config) error {
	return errors.New("launchd socket activation is available only on macOS")
}

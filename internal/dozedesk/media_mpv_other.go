//go:build !darwin && !linux

package dozedesk

import "errors"

func mediaSocketCommand(string, []string) error {
	return errors.New("private mpv socket integration currently supports macOS")
}

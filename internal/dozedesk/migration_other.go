//go:build !darwin && !windows

package dozedesk

import "errors"

func stopLegacy(string) (func() error, func() error, error) {
	return nil, nil, errors.New("unsupported OS")
}

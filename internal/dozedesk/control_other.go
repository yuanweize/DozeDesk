//go:build !darwin && !windows

package dozedesk

import (
	"errors"
	"time"
)

func readAudio() (AudioState, error) { return AudioState{}, errors.New("unsupported") }
func setAudioVolume(int) error       { return errors.New("unsupported") }
func setAudioMute(bool) error        { return errors.New("unsupported") }
func readBrightness() (int, error)   { return 0, errors.New("unsupported") }
func setBrightness(int) error        { return errors.New("unsupported") }
func mediaAvailable() bool           { return false }
func mediaAction(string) error       { return errors.New("unsupported") }

func volumeWritable() bool         { return false }
func explicitPauseAvailable() bool { return false }

func readBrightnessInfo() (int, string, error) {
	v, e := readBrightness()
	if e != nil {
		return 0, "", e
	}
	return v, "hardware", nil
}

func restoreOwnedBrightness() error { return nil }

func (a *agent) displayLeasePending(time.Time) bool { return false }
